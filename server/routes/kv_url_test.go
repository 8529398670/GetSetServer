package routes

import (
	io "io"
	http "net/http"
	regexp "regexp"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	config "github.com/8529398670/GetSetServer/server/config"
	models "github.com/8529398670/GetSetServer/server/models"
)

// The store's short address (kv_url.go): /<slug>/<key> or /<key> reach
// /api/kv/<key> for an API key of the instance whose admin turned it on.

func newKVFixture( t *testing.T ) ( fixture *authFixture , admin_key string , user_key string ) {
	t.Helper()
	fixture = newAuthFixture( t )
	fixture.cfg.KV = config.KVConfig{ Enabled: true , MaxValueBytes: 4096 , MaxKeysPerAccount: 100 , MaxVersionsPerKey: 5 }
	var err error
	if admin_key , _ , err = models.IssueAPIKey( fixture.store , fixture.owner.ID , "admin" , models.RoleAdmin , time.Hour ); err != nil { t.Fatal( err ) }
	if user_key , _ , err = models.IssueAPIKey( fixture.store , fixture.alice.ID , "alice" , models.RoleUser , time.Hour ); err != nil { t.Fatal( err ) }
	return
}

// raw is a plain-text request with an API key, as curl sends it.
func ( fixture *authFixture ) raw( t *testing.T , key string , method string , path string , body string ) ( status int , text string ) {
	t.Helper()
	request , _ := http.NewRequest( method , path , strings.NewReader( body ) )
	request.Header.Set( "Content-Type" , "text/plain" )
	if key != "" { request.Header.Set( "Authorization" , "Bearer " + key ) }
	response , err := fixture.app.Test( request , fiber.TestConfig{ Timeout: 10 * time.Second } )
	if err != nil { t.Fatal( err ) }
	bytes , _ := io.ReadAll( response.Body )
	status , text = response.StatusCode , string( bytes )
	return
}

func setAddress( t *testing.T , fixture *authFixture , key string , body fiber.Map ) ( reply map[ string ]any ) {
	t.Helper()
	status , reply := fixture.withKey( t , key , http.MethodPost , "/api/admin/kv-url" , body )
	if status != fiber.StatusOK { t.Fatalf( "set address: %d %v" , status , reply ) }
	return
}

func TestShortKVAddressIsOffByDefault( t *testing.T ) {
	fixture , admin_key , _ := newKVFixture( t )
	if status , text := fixture.raw( t , admin_key , http.MethodPost , "/api/kv/greeting" , "hello" ); status != fiber.StatusOK { t.Fatalf( "%d %s" , status , text ) }
	if status , reply := fixture.withKey( t , admin_key , http.MethodGet , "/api/kv-url" , nil ); status != 200 || reply[ "base" ] != "/api/kv/" || reply[ "enabled" ] != false {
		t.Fatalf( "%d %v" , status , reply )
	}
	if _ , text := fixture.raw( t , admin_key , http.MethodGet , "/greeting" , "" ); text == "hello" { t.Fatal( "root address answered while off" ) }
}

func TestShortKVAddressWithSlug( t *testing.T ) {
	fixture , admin_key , user_key := newKVFixture( t )
	reply := setAddress( t , fixture , admin_key , fiber.Map{ "enabled": true , "slug": "kv1" } )
	if reply[ "base" ] != "/kv1/" { t.Fatalf( "%v" , reply ) }

	if status , text := fixture.raw( t , user_key , http.MethodPut , "/kv1/greeting" , "hello" ); status != fiber.StatusOK { t.Fatalf( "put: %d %s" , status , text ) }
	if status , text := fixture.raw( t , user_key , http.MethodGet , "/kv1/greeting" , "" ); status != 200 || text != "hello" { t.Fatalf( "get: %d %q" , status , text ) }
	if status , text := fixture.raw( t , user_key , http.MethodGet , "/api/kv/greeting" , "" ); status != 200 || text != "hello" { t.Fatalf( "old door: %d %q" , status , text ) }
	if status , text := fixture.raw( t , user_key , http.MethodPost , "/kv1/greeting" , "again" ); status != 200 { t.Fatalf( "post: %d %s" , status , text ) }
	if status , _ := fixture.raw( t , user_key , http.MethodDelete , "/kv1/greeting" , "" ); status != 200 { t.Fatalf( "delete: %d" , status ) }
	if status , _ := fixture.raw( t , user_key , http.MethodGet , "/kv1/greeting" , "" ); status != fiber.StatusNotFound { t.Fatalf( "after delete: %d" , status ) }

	fixture.raw( t , user_key , http.MethodPut , "/api/kv/x" , "v" )
	if _ , text := fixture.raw( t , user_key , http.MethodGet , "/kv2/x" , "" ); text == "v" { t.Fatal( "a wrong slug reached the store" ) }
	if _ , text := fixture.raw( t , user_key , http.MethodGet , "/x" , "" ); text == "v" { t.Fatal( "the root reached the store in slug mode" ) }
	if _ , text := fixture.raw( t , "" , http.MethodGet , "/kv1/x" , "" ); text == "v" { t.Fatal( "no key reached the store" ) }
	// A browser is never rewritten: its cookie names an account, not a key.
	client := fixture.signIn( t , fixture.alice.ID )
	if status , _ := client.do( t , http.MethodGet , "/kv1/x" , nil ); status == 200 {
		// The static catch-all may answer the page, but never the value.
		_ , text := fixture.raw( t , "" , http.MethodGet , "/kv1/x" , "" )
		if text == "v" { t.Fatal( "a browser reached the store at the short address" ) }
	}
	if status , _ := fixture.raw( t , "not.a.key" , http.MethodGet , "/kv1/x" , "" ); status == 200 {
		t.Fatal( "a bad key was answered at the short address" )
	}
}

func TestShortKVAddressAtRoot( t *testing.T ) {
	fixture , admin_key , user_key := newKVFixture( t )
	reply := setAddress( t , fixture , admin_key , fiber.Map{ "enabled": true , "slug": "" } )
	if reply[ "base" ] != "/" { t.Fatalf( "%v" , reply ) }
	if status , text := fixture.raw( t , user_key , http.MethodPost , "/greeting" , "hi" ); status != 200 { t.Fatalf( "%d %s" , status , text ) }
	if status , text := fixture.raw( t , user_key , http.MethodGet , "/greeting" , "" ); status != 200 || text != "hi" { t.Fatalf( "%d %q" , status , text ) }
	// Reserved names keep their own meaning, and are still keys at /api/kv.
	fixture.raw( t , user_key , http.MethodPut , "/api/kv/docs" , "d" )
	if _ , text := fixture.raw( t , user_key , http.MethodGet , "/docs" , "" ); text == "d" { t.Fatal( "/docs was rewritten" ) }
	// /api itself is never rewritten.
	if status , reply := fixture.withKey( t , user_key , http.MethodGet , "/api/kv-url" , nil ); status != 200 || reply[ "base" ] != "/" { t.Fatalf( "%d %v" , status , reply ) }
}

func TestShortKVAddressRules( t *testing.T ) {
	fixture , admin_key , user_key := newKVFixture( t )
	for _ , slug := range []string{ "api" , "docs" , "admin" , "Bad" , "-x" , "a/b" , "a.b" , strings.Repeat( "a" , 65 ) } {
		if status , _ := fixture.withKey( t , admin_key , http.MethodPost , "/api/admin/kv-url" , fiber.Map{ "enabled": true , "slug": slug } ); status != fiber.StatusBadRequest {
			t.Fatalf( "slug %q: %d" , slug , status )
		}
	}
	for _ , length := range []int{ 3 , 33 } {
		if status , _ := fixture.withKey( t , admin_key , http.MethodPost , "/api/admin/kv-url" , fiber.Map{ "enabled": true , "generate": length } ); status != fiber.StatusBadRequest {
			t.Fatalf( "generate %d: %d" , length , status )
		}
	}
	reply := setAddress( t , fixture , admin_key , fiber.Map{ "enabled": true , "generate": 12 } )
	if matched , _ := regexp.MatchString( `^[a-z0-9]{12}$` , reply[ "slug" ].( string ) ); matched == false { t.Fatalf( "%v" , reply ) }
	if status , _ := fixture.withKey( t , user_key , http.MethodPost , "/api/admin/kv-url" , fiber.Map{ "enabled": false } ); status != fiber.StatusForbidden {
		t.Fatalf( "a user set the address: %d" , status )
	}
}

// The rewrite reads the key's own instance: another instance's slug means
// nothing to it.
func TestShortKVAddressIsPerInstance( t *testing.T ) {
	fixture , admin_key , _ := newKVFixture( t )
	setAddress( t , fixture , admin_key , fiber.Map{ "enabled": true , "slug": "mine" } )
	other , err := fixture.handlers.Instances.Create( "Other" )
	if err != nil { t.Fatal( err ) }
	store , release , err := fixture.handlers.Instances.Acquire( other.IID )
	if err != nil { t.Fatal( err ) }
	defer release()
	owner_id , err := models.OwnerID( store )
	if err != nil { t.Fatal( err ) }
	other_key , _ , err := models.IssueAPIKey( store , owner_id , "other" , models.RoleAdmin , time.Hour )
	if err != nil { t.Fatal( err ) }
	fixture.raw( t , other_key , http.MethodPut , "/api/kv/x" , "theirs" )
	if _ , text := fixture.raw( t , other_key , http.MethodGet , "/mine/x" , "" ); text == "theirs" {
		t.Fatal( "another instance's slug reached this instance's store" )
	}
}
