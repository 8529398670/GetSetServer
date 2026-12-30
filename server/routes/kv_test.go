package routes

import (
	fmt "fmt"
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	models "github.com/8529398670/GetSetServer/server/models"
)

// Append, tail, conditional saves, find and replace and versions, over HTTP.
// The rules themselves are models/kv_history_test.go's.

func TestKVAppendAndTailByCurl( t *testing.T ) {
	fixture , admin_key , user_key := newKVFixture( t )
	setAddress( t , fixture , admin_key , fiber.Map{ "enabled": true , "slug": "kv1" } )
	for _ , base := range []string{ "/api/kv/log" , "/kv1/log" } {
		for _ , line := range []string{ "one\n" , "two\n" , "three\n" } {
			if status , text := fixture.raw( t , user_key , http.MethodPost , base + "?append=true" , line ) ; status != 200 { t.Fatalf( "%s append: %d %s" , base , status , text ) }
		}
	}
	for path , want := range map[ string ]string{
		"/api/kv/log?tail_lines=2": "two\nthree\n" ,
		"/kv1/log?tail_lines=1": "three\n" ,
		"/api/kv/log?tail_bytes=4": "ree\n" ,
		"/kv1/log": "one\ntwo\nthree\none\ntwo\nthree\n" ,
	} {
		if status , text := fixture.raw( t , user_key , http.MethodGet , path , "" ) ; status != 200 || text != want { t.Errorf( "%s: %d %q" , path , status , text ) }
	}
	for _ , query := range []string{ "?tail_lines=1&tail_bytes=1" , "?tail_lines=0" , "?tail_bytes=x" } {
		if status , text := fixture.raw( t , user_key , http.MethodGet , "/api/kv/log" + query , "" ) ; status != 400 { t.Errorf( "%s: %d %s" , query , status , text ) }
	}
	if status , text := fixture.raw( t , user_key , http.MethodPost , "/api/kv/log?append=true" , strings.Repeat( "x" , 4090 ) ) ; status != fiber.StatusRequestEntityTooLarge { t.Fatalf( "over the limit: %d %s" , status , text ) }
	_ , reply := fixture.withKey( t , user_key , http.MethodGet , "/api/store/log?tail_lines=1" , nil )
	if reply[ "value" ] != "three\n" || reply[ "partial" ] != true || reply[ "size" ] != float64( 28 ) { t.Fatalf( "%v" , reply ) }
}

func TestKVConditionalSaveOverHTTP( t *testing.T ) {
	fixture , _ , user_key := newKVFixture( t )
	status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/store/k" , fiber.Map{ "value": "one" , "if_revision": 0 } )
	if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	revision := reply[ "revision" ].( float64 )

	request , _ := http.NewRequest( http.MethodGet , "/api/kv/k" , nil )
	request.Header.Set( "Authorization" , "Bearer " + user_key )
	response , err := fixture.app.Test( request , fiber.TestConfig{ Timeout: 10 * time.Second } )
	if err != nil { t.Fatal( err ) }
	if got := response.Header.Get( "X-Revision" ) ; got != fmt.Sprint( revision ) { t.Fatalf( "X-Revision %q, want %v" , got , revision ) }

	if status , text := fixture.raw( t , user_key , http.MethodPut , fmt.Sprint( "/api/kv/k?if_revision=" , revision ) , "two" ) ; status != 200 { t.Fatalf( "%d %s" , status , text ) }
	status , reply = fixture.withKey( t , user_key , http.MethodPost , "/api/store/k" , fiber.Map{ "value": "stale" , "if_revision": revision } )
	if status != 409 || reply[ "code" ] != "conflict" || reply[ "revision" ].( float64 ) <= revision { t.Fatalf( "stale: %d %v" , status , reply ) }
	if status , _ := fixture.raw( t , user_key , http.MethodPost , "/api/kv/k?if_revision=0" , "new" ) ; status != 409 { t.Fatalf( "0 on a key that is there: %d" , status ) }
	if _ , text := fixture.raw( t , user_key , http.MethodGet , "/api/kv/k" , "" ) ; text != "two" { t.Fatalf( "%q" , text ) }
}

func TestKVReplaceAndHistoryOverHTTP( t *testing.T ) {
	fixture , admin_key , user_key := newKVFixture( t )
	fixture.raw( t , user_key , http.MethodPut , "/api/kv/k" , "red red blue" )
	if status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/store/k/replace" , fiber.Map{ "find": "red" , "replace": "x" } ) ; status != 409 || reply[ "matches" ] != float64( 2 ) { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/store/k/replace" , fiber.Map{ "find": "gone" , "replace": "x" } ) ; status != 409 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/store/k/replace" , fiber.Map{ "find": "" , "replace": "x" } ) ; status != 400 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/store/k/replace" , fiber.Map{ "find": "blue" , "replace": "" } ) ; status != 200 || reply[ "replaced" ] != float64( 1 ) { t.Fatalf( "%d %v" , status , reply ) }

	status , reply := fixture.withKey( t , user_key , http.MethodGet , "/api/store/k/history" , nil )
	versions , _ := reply[ "versions" ].( []any )
	if status != 200 || len( versions ) != 1 || reply[ "total" ] != float64( 1 ) { t.Fatalf( "%d %v" , status , reply ) }
	if _ , leaked := versions[ 0 ].( map[ string ]any )[ "value" ] ; leaked { t.Fatal( "the list carries values" ) }
	path := fmt.Sprint( "/api/store/k/history/" , versions[ 0 ].( map[ string ]any )[ "revision" ] )
	if status , reply = fixture.withKey( t , user_key , http.MethodGet , path , nil ) ; status != 200 || reply[ "value" ] != "red red blue" { t.Fatalf( "%d %v" , status , reply ) }

	// Nobody else's key finds it, not an admin's either, and a viewer's reads
	// but does not restore.
	if status , _ = fixture.withKey( t , admin_key , http.MethodGet , path , nil ) ; status != 404 { t.Fatalf( "another account: %d" , status ) }
	viewer_key , _ , err := models.IssueAPIKey( fixture.store , fixture.alice.ID , "reader" , models.RoleViewer , time.Hour )
	if err != nil { t.Fatal( err ) }
	if status , _ = fixture.withKey( t , viewer_key , http.MethodGet , path , nil ) ; status != 200 { t.Fatalf( "viewer read: %d" , status ) }
	for path , body := range map[ string ]fiber.Map{
		path + "/restore": {} ,
		"/api/store/k/append": { "value": "x" } ,
		"/api/store/k/replace": { "find": "red" , "replace": "x" , "all": true } ,
	} {
		if status , reply = fixture.withKey( t , viewer_key , http.MethodPost , path , body ) ; status != 403 { t.Fatalf( "viewer %s: %d %v" , path , status , reply ) }
	}

	if status , reply = fixture.withKey( t , user_key , http.MethodPost , path + "/restore" , fiber.Map{} ) ; status != 200 || reply[ "value" ] != "red red blue" { t.Fatalf( "restore: %d %v" , status , reply ) }
	if _ , reply = fixture.withKey( t , user_key , http.MethodGet , "/api/store/k/history" , nil ) ; reply[ "total" ] != float64( 2 ) { t.Fatalf( "%v" , reply ) }
	if status , _ = fixture.withKey( t , user_key , http.MethodGet , "/api/store/k/history/999999" , nil ) ; status != 404 { t.Fatalf( "no such version: %d" , status ) }
}

func TestKVListOverHTTP( t *testing.T ) {
	fixture , admin_key , user_key := newKVFixture( t )
	setAddress( t , fixture , admin_key , fiber.Map{ "enabled": true , "slug": "kv1" } )
	for _ , push := range [][ 2 ]string{ { "/api/kv/list?push=top" , "one" } , { "/kv1/list?push=top" , "two\nlines" } , { "/api/kv/list?push=end" , "old" } } {
		if status , text := fixture.raw( t , user_key , http.MethodPost , push[ 0 ] , push[ 1 ] ) ; status != 200 { t.Fatalf( "%s: %d %s" , push[ 0 ] , status , text ) }
	}
	for path , want := range map[ string ]string{ "/api/kv/list?index=0": "two\nlines" , "/kv1/list?index=-1": "old" , "/api/kv/list?index=1": "one" } {
		if status , text := fixture.raw( t , user_key , http.MethodGet , path , "" ) ; status != 200 || text != want { t.Errorf( "%s: %d %q" , path , status , text ) }
	}
	fixture.raw( t , user_key , http.MethodPut , "/api/kv/text" , "words" )
	for _ , refused := range []struct{ method , path string ; status int }{
		{ http.MethodGet , "/api/kv/list?index=3" , 404 } ,
		{ http.MethodGet , "/api/kv/list?index=x" , 400 } ,
		{ http.MethodGet , "/api/kv/list?index=0&tail_lines=1" , 400 } ,
		{ http.MethodGet , "/api/kv/text?index=0" , 409 } ,
		{ http.MethodPost , "/api/kv/text?push=top" , 409 } ,
		{ http.MethodPost , "/api/kv/list?push=middle" , 400 } ,
		{ http.MethodPost , "/api/kv/list?push=top&max=0" , 400 } ,
		{ http.MethodPost , "/api/kv/list?push=top&append=true" , 400 } ,
		{ http.MethodPost , "/api/kv/list?max=2" , 400 } ,
	} {
		if status , text := fixture.raw( t , user_key , refused.method , refused.path , "x" ) ; status != refused.status { t.Errorf( "%s %s: %d %s" , refused.method , refused.path , status , text ) }
	}

	status , reply := fixture.withKey( t , user_key , http.MethodPost , "/api/store/list/push" , fiber.Map{ "value": "new" , "max": 2 } )
	if status != 200 || reply[ "items" ] != float64( 2 ) || reply[ "created" ] != false { t.Fatalf( "%d %v" , status , reply ) }
	if _ , reply = fixture.withKey( t , user_key , http.MethodGet , "/api/store/list?index=0" , nil ) ; reply[ "value" ] != "new" || reply[ "items" ] != float64( 2 ) || reply[ "partial" ] != true { t.Fatalf( "%v" , reply ) }
	viewer_key , _ , err := models.IssueAPIKey( fixture.store , fixture.alice.ID , "reader" , models.RoleViewer , time.Hour )
	if err != nil { t.Fatal( err ) }
	if status , reply = fixture.withKey( t , viewer_key , http.MethodPost , "/api/store/list/push" , fiber.Map{ "value": "x" } ) ; status != 403 { t.Fatalf( "viewer: %d %v" , status , reply ) }
}
