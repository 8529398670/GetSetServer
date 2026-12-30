package routes

import (
	json "encoding/json"
	fmt "fmt"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	alerts "github.com/8529398670/GetSetServer/server/alerts"
	config "github.com/8529398670/GetSetServer/server/config"
	models "github.com/8529398670/GetSetServer/server/models"
)

// phone is a stand-in for Pushover and iPB: it keeps what it was sent and
// answers with status.
type phone struct {
	server *httptest.Server
	lock   sync.Mutex
	status int
	got    []map[ string ]any
}

func newPhone( t *testing.T ) ( result *phone ) {
	result = &phone{ status: 200 }
	result.server = httptest.NewServer( http.HandlerFunc( func( out http.ResponseWriter , in *http.Request ) {
		fields := map[ string ]any{}
		json.NewDecoder( in.Body ).Decode( &fields )
		fields[ "path" ] = in.URL.Path
		result.lock.Lock()
		defer result.lock.Unlock()
		result.got = append( result.got , fields )
		out.WriteHeader( result.status )
		// Rude enough to quote the token back.
		fmt.Fprintf( out , `{"errors":["token %v is bad"]}` , fields[ "token" ] )
	} ) )
	t.Cleanup( result.server.Close )
	return
}

func newAlertsFixture( t *testing.T ) ( fixture *authFixture , user_key string , target *phone , sender *alerts.Sender ) {
	t.Helper()
	fixture , _ , user_key = newKVFixture( t )
	target = newPhone( t )
	fixture.cfg.Alerts = config.AlertsConfig{ Enabled: true , MaxWatchesPerAccount: 5 , MaxPerAccountPerHour: 60 , PushoverURL: target.server.URL , PublicURL: "https://store.example.com" }
	fixture.cfg.Webhooks.Timeout , fixture.cfg.Webhooks.AllowPrivateTargets = 5 * time.Second , true
	sender = alerts.New( fixture.handlers.Instances , fixture.handlers.Settings )
	return
}

func run( t *testing.T , sender *alerts.Sender ) {
	t.Helper()
	if _ , err := sender.Run() ; err != nil { t.Fatal( err ) }
}

func recentAlerts( t *testing.T , fixture *authFixture , key string ) ( rows []map[ string ]any ) {
	t.Helper()
	status , reply := fixture.withKey( t , key , http.MethodGet , "/api/alerts" , nil )
	if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	for _ , row := range reply[ "alerts" ].( []any ) { rows = append( rows , row.( map[ string ]any ) ) }
	return
}

func TestAlertsReachPushoverAndIPB( t *testing.T ) {
	fixture , user_key , target , sender := newAlertsFixture( t )
	owner , alice := fixture.signIn( t , fixture.owner.ID ) , fixture.signIn( t , fixture.alice.ID )

	// The token never goes to an address it was not given for.
	if status , reply := send( t , owner , "/api/owner/alert-settings" , fiber.Map{ "ipb_url": target.server.URL } ) ; status != 400 { t.Fatalf( "no token: %d %v" , status , reply ) }
	if status , reply := send( t , owner , "/api/owner/alert-settings" , fiber.Map{ "pushover_token": "owner-po" , "ipb_url": target.server.URL + "/" , "ipb_token": "owner-ipb" } ) ; status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , "/api/alert-settings" , fiber.Map{ "pushover_user": "alice-po" , "ipb_user": "alice-ipb" , "ipb_token": "alice-own" } ) ; status != 200 { t.Fatalf( "%d %v" , status , reply ) }

	status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/watches" , fiber.Map{ "name": "Hot" , "key": "temp" , "urgency": "emergency" , "conditions": []fiber.Map{ { "op": "gt" , "value": "80" } } } )
	if status != 201 || reply[ "on" ].( []any )[ 0 ] != "start" { t.Fatalf( "%d %v" , status , reply ) }
	for _ , value := range []string{ "70" , "85" , "86" } { fixture.raw( t , user_key , http.MethodPut , "/api/kv/temp" , value ) }
	run( t , sender )

	if len( target.got ) != 2 { t.Fatalf( "%d sent: %v" , len( target.got ) , target.got ) }
	for _ , got := range target.got {
		want := map[ string ]any{ "token": "owner-po" , "user": "alice-po" }
		if got[ "path" ] == "/api/v1/messages" { want = map[ string ]any{ "token": "alice-own" , "user": "alice-ipb" } }
		want[ "title" ] , want[ "priority" ] , want[ "retry" ] , want[ "expire" ] , want[ "url" ] = "Hot" , 2.0 , 60.0 , 3600.0 , "https://store.example.com/store"
		want[ "message" ] = "temp now matches (by key alice)\nNow: 85\nWas: 70"
		for field , value := range want {
			if got[ field ] != value { t.Errorf( "%s %s: %v, want %v" , got[ "path" ] , field , got[ field ] , value ) }
		}
	}
	for _ , row := range recentAlerts( t , fixture , user_key ) {
		if row[ "status" ] != "sent" { t.Errorf( "%v" , row ) }
	}
	run( t , sender )
	if len( target.got ) != 2 { t.Fatalf( "sent again: %d" , len( target.got ) ) }
}

func TestAlertFailures( t *testing.T ) {
	for _ , each := range []struct { status int ; want string }{ { 400 , "failed" } , { 429 , "failed" } , { 503 , "pending" } , { 302 , "failed" } } {
		fixture , user_key , target , sender := newAlertsFixture( t )
		target.status = each.status
		send( t , fixture.signIn( t , fixture.alice.ID ) , "/api/alert-settings" , fiber.Map{ "pushover_user": "u-key" , "pushover_token": "own-token" } )
		fixture.withKey( t , user_key , http.MethodPost , "/api/watches" , fiber.Map{ "name": "w" , "key": "k" } )
		fixture.raw( t , user_key , http.MethodPut , "/api/kv/k" , "v" )
		run( t , sender )
		rows := recentAlerts( t , fixture , user_key )
		if len( rows ) != 1 || rows[ 0 ][ "status" ] != each.want { t.Fatalf( "%d: %v" , each.status , rows ) }
		if text := fmt.Sprint( rows ) ; strings.Contains( text , "own-token" ) || strings.Contains( text , fmt.Sprint( each.status ) ) == false { t.Errorf( "%d: %s" , each.status , text ) }
	}
}

func TestAlertPrivateAddressIsRefused( t *testing.T ) {
	fixture , user_key , target , sender := newAlertsFixture( t )
	owner := fixture.signIn( t , fixture.owner.ID )
	send( t , owner , "/api/owner/alert-settings" , fiber.Map{ "ipb_url": target.server.URL , "ipb_token": "x" } )
	send( t , fixture.signIn( t , fixture.alice.ID ) , "/api/alert-settings" , fiber.Map{ "ipb_user": "u" } )
	fixture.cfg.Webhooks.AllowPrivateTargets = false
	if status , _ := send( t , owner , "/api/owner/alert-settings" , fiber.Map{ "ipb_url": "https://192.168.1.4" , "ipb_token": "x" } ) ; status != 400 { t.Errorf( "saved a private address: %d" , status ) }
	fixture.withKey( t , user_key , http.MethodPost , "/api/watches" , fiber.Map{ "name": "w" , "key": "k" } )
	fixture.raw( t , user_key , http.MethodPut , "/api/kv/k" , "v" )
	run( t , sender )
	if len( target.got ) != 0 || recentAlerts( t , fixture , user_key )[ 0 ][ "status" ] != "failed" { t.Fatalf( "%v" , target.got ) }
}

func TestAlertRoutesAccess( t *testing.T ) {
	fixture , user_key , _ , _ := newAlertsFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	send( t , alice , "/api/alert-settings" , fiber.Map{ "pushover_user": "secret-user-key" } )
	_ , settings := alice.do( t , http.MethodGet , "/api/alert-settings" , nil )
	if settings[ "pushover_user_set" ] != true || strings.Contains( fmt.Sprint( settings ) , "secret-user-key" ) { t.Fatalf( "%v" , settings ) }
	// Left out keeps, empty removes.
	send( t , alice , "/api/alert-settings" , fiber.Map{ "ipb_user": "i" } )
	if _ , settings = alice.do( t , http.MethodGet , "/api/alert-settings" , nil ) ; settings[ "pushover_user_set" ] != true || settings[ "ipb_user_set" ] != true { t.Fatalf( "%v" , settings ) }
	send( t , alice , "/api/alert-settings" , fiber.Map{ "pushover_user": "" } )
	if _ , settings = alice.do( t , http.MethodGet , "/api/alert-settings" , nil ) ; settings[ "pushover_user_set" ] != false { t.Fatalf( "%v" , settings ) }

	// An API key cannot see or change where alerts go.
	for path , body := range map[ string ]fiber.Map{ "/api/alert-settings": { "pushover_user": "thief" } , "/api/alert-settings/test": { "channel": "pushover" } } {
		if status , reply := fixture.withKey( t , user_key , http.MethodPost , path , body ) ; status != 403 || reply[ "code" ] != "session_only" { t.Errorf( "%s: %d %v" , path , status , reply ) }
	}
	if status , _ := alice.do( t , http.MethodGet , "/api/owner/alert-settings" , nil ) ; status == 200 { t.Error( "alice read the owner's settings" ) }

	status , watch := fixture.withKey( t , user_key , http.MethodPost , "/api/watches" , fiber.Map{ "name": "w" , "key": "k" } )
	if status != 201 { t.Fatalf( "%d %v" , status , watch ) }
	path := fmt.Sprint( "/api/watches/" , watch[ "id" ] )
	other_key , _ , _ := models.IssueAPIKey( fixture.store , fixture.owner.ID , "other" , models.RoleAdmin , time.Hour )
	viewer_key , _ , _ := models.IssueAPIKey( fixture.store , fixture.alice.ID , "reader" , models.RoleViewer , time.Hour )
	for key , want := range map[ string ]int{ other_key: 404 , viewer_key: 403 } {
		if status , reply := fixture.withKey( t , key , http.MethodPost , path + "/delete" , fiber.Map{} ) ; status != want { t.Errorf( "delete: %d %v, want %d" , status , reply , want ) }
	}
	if status , reply := fixture.withKey( t , viewer_key , http.MethodGet , "/api/watches" , nil ) ; status != 200 || reply[ "total" ] != float64( 1 ) { t.Errorf( "%d %v" , status , reply ) }
	if status , reply := fixture.withKey( t , user_key , http.MethodPost , path , fiber.Map{ "name": "w2" , "key": "k" , "expect": fiber.Map{ "name": "other" , "key": "k" } } ) ; status != 409 { t.Errorf( "%d %v" , status , reply ) }
	if status , reply := fixture.withKey( t , user_key , http.MethodPost , path , fiber.Map{ "name": "w2" , "key": "k" , "expect": fiber.Map{ "name": "w" , "key": "k" } } ) ; status != 200 || reply[ "name" ] != "w2" { t.Errorf( "%d %v" , status , reply ) }
	if status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/watches" , fiber.Map{ "name": "w" , "key": "k" , "on": []string{ "stop" } } ) ; status != 400 { t.Errorf( "%d %v" , status , reply ) }
	for _ , action := range []string{ "/test" , "/enabled" , "/delete" , "/restore" } {
		if status , reply := fixture.withKey( t , user_key , http.MethodPost , path + action , fiber.Map{ "enabled": false } ) ; status >= 300 && action == "/enabled" { t.Errorf( "%s: %d %v" , action , status , reply ) }
	}

	fixture.cfg.Alerts.Enabled = false
	if status , _ := fixture.withKey( t , user_key , http.MethodGet , "/api/watches" , nil ) ; status != 404 { t.Errorf( "switched off: %d" , status ) }
}

// Someone ProjectPortal signed in, through a link its key made, sets their
// alerts like anyone else.
func TestAlertKeysFromAKeysLoginLink( t *testing.T ) {
	fixture , _ , _ , _ := newAlertsFixture( t )
	key , stored , err := models.IssueAPIKey( fixture.store , fixture.alice.ID , "portal" , models.RoleUser , 0 )
	if err != nil { t.Fatal( err ) }
	if status , reply := send( t , fixture.signIn( t , fixture.alice.ID ) , "/api/keys/" + stored.ID + "/sign-in" , fiber.Map{ "may_sign_in": true } ) ; status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	borrowed := keyBornSession( t , fixture , key )
	if status , reply := send( t , borrowed , "/api/alert-settings" , fiber.Map{ "pushover_user": "u-key" } ) ; status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if _ , settings := borrowed.do( t , http.MethodGet , "/api/alert-settings" , nil ) ; settings[ "pushover_user_set" ] != true { t.Fatalf( "%v" , settings ) }
}
