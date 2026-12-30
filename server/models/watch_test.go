package models

import (
	errors "errors"
	fmt "fmt"
	strings "strings"
	testing "testing"
	time "time"

	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
)

func TestConditions( t *testing.T ) {
	sensor := `{"temp": 85, "name": "kitchen", "on": true, "none": null, "list": [{"v": "7"}], "a.b": 1, "a": {"b": 2}}`
	// want is without not. unaskable stays false with it too.
	for _ , each := range []struct { value , field , op , low , high string ; want , unaskable bool }{
		{ value: "5\n" , op: OpEquals , low: "5" , want: true } ,
		{ value: "5\n" , op: OpEquals , low: "5\n" , want: true } ,
		{ value: "Five" , op: OpEquals , low: "five" } ,
		{ value: "an ERROR here" , op: OpContains , low: "ERROR" , want: true } ,
		{ value: "ok" , op: OpContains , low: "ERROR" } ,
		{ value: "abc\n" , op: OpStartsWith , low: "ab" , want: true } ,
		{ value: "abc\n" , op: OpEndsWith , low: "bc" , want: true } ,
		{ value: "abc" , op: OpEndsWith , low: "ab" } ,
		{ value: "code 503" , op: OpMatches , low: `\b5\d\d$` , want: true } ,
		{ value: "code 200" , op: OpMatches , low: `\b5\d\d$` } ,
		{ value: " 81 \n" , op: OpAbove , low: "80" , want: true } ,
		{ value: "80" , op: OpAbove , low: "80" } ,
		{ value: "80" , op: OpAtLeast , low: "80" , want: true } ,
		{ value: "-1.5" , op: OpBelow , low: "0" , want: true } ,
		{ value: "0" , op: OpAtMost , low: "0" , want: true } ,
		{ value: "10" , op: OpBetween , low: "5" , high: "10" , want: true } ,
		{ value: "11" , op: OpBetween , low: "5" , high: "10" } ,
		{ value: "error" , op: OpAbove , low: "80" , unaskable: true } ,
		{ value: "NaN" , op: OpBelow , low: "80" , unaskable: true } ,
		{ value: sensor , field: "temp" , op: OpAbove , low: "80" , want: true } ,
		{ value: sensor , field: "name" , op: OpEquals , low: "kitchen" , want: true } ,
		{ value: sensor , field: "name" , op: OpAbove , low: "1" , unaskable: true } ,
		{ value: sensor , field: "on" , op: OpEquals , low: "true" , want: true } ,
		{ value: sensor , field: "list.0.v" , op: OpEquals , low: "7" , want: true } ,
		{ value: sensor , field: "list.1.v" , op: OpEquals , low: "7" , unaskable: true } ,
		{ value: sensor , field: "a.b" , op: OpEquals , low: "1" , want: true } ,
		{ value: sensor , field: "gone" , op: OpEquals , low: "" , unaskable: true } ,
		{ value: "not json" , field: "temp" , op: OpEquals , low: "85" , unaskable: true } ,
		{ value: sensor , field: "none" , op: OpExists , want: true } ,
		{ value: sensor , field: "gone" , op: OpExists } ,
	} {
		condition := WatchCondition{ Field: each.field , Op: each.op , Value: each.low , High: each.high }
		if got := condition.holds( newSubject( each.value ) ) ; got != each.want { t.Errorf( "%+v: %v" , each , got ) }
		condition.Not = true
		if got := condition.holds( newSubject( each.value ) ) ; got != ( each.want == false && each.unaskable == false ) { t.Errorf( "not %+v: %v" , each , got ) }
	}
}

func TestAllAndAny( t *testing.T ) {
	spec := WatchSpec{ Conditions: []WatchCondition{ { Op: OpAbove , Value: "1" } , { Op: OpBelow , Value: "5" } } }
	for value , want := range map[ string ][ 2 ]bool{ "3": { true , true } , "9": { false , true } , "x": { false , false } } {
		for index , any_of := range []bool{ false , true } {
			spec.Any = any_of
			if got := spec.matches( newSubject( value ) ) ; got != want[ index ] { t.Errorf( "%s any=%v: %v" , value , any_of , got ) }
		}
	}
}

func TestWatchRules( t *testing.T ) {
	hot := []WatchCondition{ { Op: OpAbove , Value: "80" } }
	for name , spec := range map[ string ]WatchSpec{
		"no name": { Key: "k" } ,
		"bad key": { Name: "n" , Key: "a/b" } ,
		"start without conditions": { Name: "n" , Key: "k" , On: []string{ WatchStart } } ,
		"added with stop": { Name: "n" , Key: "k" , Conditions: hot , AddedOnly: true , On: []string{ WatchStop } } ,
		"quiet prefix": { Name: "n" , Key: "k" , Prefix: true , On: []string{ WatchQuiet } , QuietMinutes: 5 } ,
		"quiet without minutes": { Name: "n" , Key: "k" , On: []string{ WatchQuiet } } ,
		"unknown event": { Name: "n" , Key: "k" , On: []string{ "boom" } } ,
		"unknown channel": { Name: "n" , Key: "k" , Channels: []string{ "fax" } } ,
		"bad pattern": { Name: "n" , Key: "k" , Conditions: []WatchCondition{ { Op: OpMatches , Value: "(" } } } ,
		"not a number": { Name: "n" , Key: "k" , Conditions: []WatchCondition{ { Op: OpAbove , Value: "hot" } } } ,
		"upside down": { Name: "n" , Key: "k" , Conditions: []WatchCondition{ { Op: OpBetween , Value: "9" , High: "1" } } } ,
		"exists without field": { Name: "n" , Key: "k" , Conditions: []WatchCondition{ { Op: OpExists } } } ,
	} {
		spec = spec.Clean()
		if spec.Check() == nil { t.Errorf( "%s was accepted" , name ) }
	}
	if on := ( WatchSpec{} ).Clean().On ; len( on ) != 1 || on[ 0 ] != WatchChange { t.Errorf( "default %v" , on ) }
	if on := ( WatchSpec{ Conditions: hot } ).Clean().On ; len( on ) != 1 || on[ 0 ] != WatchStart { t.Errorf( "default with conditions %v" , on ) }
}

// watchStore is a store with an account, 1, that has a Pushover key.
func watchStore( t *testing.T ) ( store *db.Store ) {
	t.Helper()
	store = testStore( t )
	givePushover( t , store , 1 )
	return
}

func givePushover( t *testing.T , store *db.Store , user_id uint64 ) {
	t.Helper()
	if err := ChangeAlertSettings( store , user_id , func( settings *AlertSettings ) error { settings.PushoverUser = "user-key" ; return nil } ) ; err != nil { t.Fatal( err ) }
}

func addWatch( t *testing.T , store *db.Store , user_id uint64 , spec WatchSpec ) ( watch *Watch ) {
	t.Helper()
	if spec.Name == "" { spec.Name = "w" }
	watch , err := CreateWatch( store , user_id , spec , 100 )
	if err != nil { t.Fatal( err ) }
	return
}

// eventsOf is the account's alerts, oldest first, joined by "|".
func eventsOf( t *testing.T , store *db.Store , user_id uint64 ) ( events string ) {
	t.Helper()
	alerts , err := ListAlerts( store , user_id )
	if err != nil { t.Fatal( err ) }
	names := []string{}
	for index := len( alerts ) - 1 ; index >= 0 ; index-- { names = append( names , alerts[ index ].Event ) }
	events = strings.Join( names , "|" )
	return
}

func wantEvents( t *testing.T , store *db.Store , user_id uint64 , want string ) {
	t.Helper()
	if got := eventsOf( t , store , user_id ) ; got != want { t.Fatalf( "alerts %q, want %q" , got , want ) }
}

func TestWatchEvents( t *testing.T ) {
	hot := []WatchCondition{ { Op: OpAbove , Value: "80" } }
	for name , each := range map[ string ]struct { spec WatchSpec ; want string }{
		"change": { WatchSpec{} , "change|change|change|change|change" } ,
		"write": { WatchSpec{ On: []string{ WatchWrite } } , "write|write|write|write|write|write" } ,
		"create": { WatchSpec{ On: []string{ WatchCreate , WatchWrite } } , "create|write|write|write|write|create" } ,
		"start": { WatchSpec{ Conditions: hot } , "start|start" } ,
		"both ways": { WatchSpec{ Conditions: hot , On: []string{ WatchStart , WatchStop } } , "start|stop|start" } ,
		"every match": { WatchSpec{ Conditions: hot , On: []string{ WatchWrite } } , "write|write|write" } ,
		"inverse": { WatchSpec{ Conditions: []WatchCondition{ { Op: OpAbove , Value: "80" , Not: true } } , On: []string{ WatchWrite } } , "write|write" } ,
		"delete": { WatchSpec{ Conditions: hot , On: []string{ WatchDelete , WatchStop } } , "stop|delete" } ,
	} {
		t.Run( name , func( t *testing.T ) {
			store := watchStore( t )
			each.spec.Key = "temp"
			addWatch( t , store , 1 , each.spec )
			// "error" is neither above 80 nor not above it.
			for _ , value := range []string{ "70" , "85" , "85" , "60" , "error" } { kvSet( t , store , 1 , "temp" , value ) }
			if err := DeleteKV( store , 1 , "temp" ) ; err != nil { t.Fatal( err ) }
			kvSet( t , store , 1 , "temp" , "90" )
			kvSet( t , store , 1 , "other" , "90" )
			kvSet( t , store , 2 , "temp" , "90" )
			wantEvents( t , store , 1 , each.want )
			wantEvents( t , store , 2 , "" )
		} )
	}
}

func TestEveryWayAValueChangesAlerts( t *testing.T ) {
	store := watchStore( t )
	addWatch( t , store , 1 , WatchSpec{ Key: "app." , Prefix: true , On: []string{ WatchChange , WatchDelete } } )
	first := kvSet( t , store , 1 , "app.x" , "one" )
	kvAppend( t , store , 1 , "app.x" , " two" )
	if _ , _ , err := ReplaceKV( store , 1 , "app.x" , "two" , "2" , false , "browser" , kvTestLimits , nil ) ; err != nil { t.Fatal( err ) }
	if _ , err := RestoreKVVersion( store , 1 , "app.x" , first.Revision , "browser" , kvTestLimits , nil ) ; err != nil { t.Fatal( err ) }
	if err := DeleteKV( store , 1 , "app.x" ) ; err != nil { t.Fatal( err ) }
	if _ , err := RestoreKV( store , 1 , "app.x" ) ; err != nil { t.Fatal( err ) }
	wantEvents( t , store , 1 , "change|change|change|change|delete|change" )

	// A write that is refused, or changes nothing, tells nobody.
	stale := uint64( 1 )
	if _ , _ , err := SetKV( store , 1 , "app.x" , []byte( "no" ) , "browser" , kvTestLimits , &stale ) ; err == nil { t.Fatal( "stale write went through" ) }
	kvSet( t , store , 1 , "app.x" , "one" )
	if _ , err := RestoreKV( store , 1 , "app.x" ) ; err == nil { t.Fatal( "nothing to restore, yet it did" ) }
	wantEvents( t , store , 1 , "change|change|change|change|delete|change" )
}

func TestAddedOnlyReadsTheNewText( t *testing.T ) {
	store := watchStore( t )
	addWatch( t , store , 1 , WatchSpec{ Key: "log" , Conditions: []WatchCondition{ { Op: OpContains , Value: "ERROR" } } , On: []string{ WatchWrite } , AddedOnly: true } )
	for _ , line := range []string{ "ERROR a\n" , "fine\n" , "ERROR b\n" } { kvAppend( t , store , 1 , "log" , line ) }
	alerts , _ := ListAlerts( store , 1 )
	if len( alerts ) != 2 || strings.Contains( alerts[ 0 ].Body , "Added: ERROR b" ) == false || strings.Contains( alerts[ 0 ].Body , "ERROR a" ) { t.Fatalf( "%d %+v" , len( alerts ) , alerts[ 0 ] ) }
}

func TestAlertText( t *testing.T ) {
	store := watchStore( t )
	addWatch( t , store , 1 , WatchSpec{ Name: "shown" , Key: "k" } )
	addWatch( t , store , 1 , WatchSpec{ Name: "hidden" , Key: "k" , HideValue: true } )
	kvSet( t , store , 1 , "k" , "old secret" )
	kvSet( t , store , 1 , "k" , strings.Repeat( "é" , kvTestLimits.MaxValueBytes / 2 ) )
	alerts , _ := ListAlerts( store , 1 )
	for _ , alert := range alerts[ :2 ] {
		if alert.Title == "hidden" {
			if alert.Body != "k changed (by browser)" { t.Errorf( "hidden: %q" , alert.Body ) }
			continue
		}
		if strings.Contains( alert.Body , "Was: old secret" ) == false || len( []rune( alert.Body ) ) > alertMessageMax { t.Errorf( "shown: %q" , alert.Body ) }
	}
	// The value goes once the alert is done with.
	if err := RecordAlertAttempt( store , alerts[ 0 ].ID , 200 , "" , false ) ; err != nil { t.Fatal( err ) }
	if after , _ := ListAlerts( store , 1 ) ; after[ 0 ].Status != AlertSent || after[ 0 ].Body != "" { t.Errorf( "%+v" , after[ 0 ] ) }
}

func TestCooldownIsPerEvent( t *testing.T ) {
	store := watchStore( t )
	addWatch( t , store , 1 , WatchSpec{ Key: "k" , Conditions: []WatchCondition{ { Op: OpAbove , Value: "80" } } , On: []string{ WatchStart , WatchStop } , CooldownMinutes: 10 } )
	for _ , value := range []string{ "90" , "70" , "90" , "70" } { kvSet( t , store , 1 , "k" , value ) }
	wantEvents( t , store , 1 , "start|stop" )
}

// An edit starts the cooldown over but keeps when the watch last alerted.
func TestAnEditKeepsTheLastAlertTime( t *testing.T ) {
	store := watchStore( t )
	watch := addWatch( t , store , 1 , WatchSpec{ Key: "k" , CooldownMinutes: 10 } )
	kvSet( t , store , 1 , "k" , "1" )
	kvSet( t , store , 1 , "k" , "2" )
	wantEvents( t , store , 1 , "change" )
	edited , err := SetWatch( store , 1 , watch.ID , watch.WatchSpec , nil )
	if err != nil || edited.LastAlertAt.IsZero() { t.Fatalf( "%+v %v" , edited , err ) }
	kvSet( t , store , 1 , "k" , "3" )
	wantEvents( t , store , 1 , "change|change" )
}

func TestHourlyLimitLeavesOneNote( t *testing.T ) {
	store := watchStore( t )
	addWatch( t , store , 1 , WatchSpec{ Key: "k" , Channels: []string{ ChannelPushover , ChannelIPB } } )
	for index := range 70 { kvSet( t , store , 1 , "k" , fmt.Sprint( index ) ) }
	counts := map[ string ]int{}
	alerts , _ := ListAlerts( store , 1 )
	for _ , alert := range alerts { counts[ alert.Status ]++ }
	if counts[ AlertPending ] != 120 || counts[ AlertSkipped ] != 1 { t.Fatalf( "%v" , counts ) }
	if err := QueueTestAlert( store , 1 , ChannelPushover , nil ) ; errors.Is( err , ErrAlertLimit ) == false { t.Fatalf( "test over the limit: %v" , err ) }
}

func TestQuietIsToldOnceAndRearms( t *testing.T ) {
	store := watchStore( t )
	watch := addWatch( t , store , 1 , WatchSpec{ Key: "backup" , On: []string{ WatchQuiet } , QuietMinutes: 60 } )
	look := func( after time.Duration , want string ) {
		t.Helper()
		if err := QueueQuietAlerts( store , time.Now().UTC().Add( after ) ) ; err != nil { t.Fatal( err ) }
		wantEvents( t , store , 1 , want )
	}
	look( 59 * time.Minute , "" )
	look( 61 * time.Minute , "quiet" )
	look( 5 * time.Hour , "quiet" )
	kvSet( t , store , 1 , "backup" , "done" )
	look( 59 * time.Minute , "quiet" )
	look( 61 * time.Minute , "quiet|quiet" )
	// Purged with its key, the time of the last write still counts.
	kvSet( t , store , 1 , "backup" , "done" )
	if err := DeleteKV( store , 1 , "backup" ) ; err != nil { t.Fatal( err ) }
	kvAgeDeletion( t , store , 1 , "backup" )
	if _ , err := PurgeDeletedKV( store ) ; err != nil { t.Fatal( err ) }
	look( 59 * time.Minute , "quiet|quiet" )
	look( 61 * time.Minute , "quiet|quiet|quiet" )
	if _ , err := SetWatchEnabled( store , 1 , watch.ID , false ) ; err != nil { t.Fatal( err ) }
	kvSet( t , store , 1 , "backup" , "again" )
	look( 5 * time.Hour , "quiet|quiet|quiet" )
}

func TestWatchesBelongToOneAccount( t *testing.T ) {
	store := watchStore( t )
	watch := addWatch( t , store , 1 , WatchSpec{ Key: "k" } )
	if _ , err := GetWatch( store , 2 , watch.ID ) ; errors.Is( err , ErrWatchNotFound ) == false { t.Error( err ) }
	if _ , err := SetWatch( store , 2 , watch.ID , watch.WatchSpec , nil ) ; errors.Is( err , ErrWatchNotFound ) == false { t.Error( err ) }
	if err := DeleteWatch( store , 2 , watch.ID ) ; errors.Is( err , ErrWatchNotFound ) == false { t.Error( err ) }
	if err := DeleteWatch( store , 1 , watch.ID ) ; err != nil { t.Fatal( err ) }
	if _ , err := RestoreWatch( store , 2 , watch.ID ) ; errors.Is( err , ErrRestoreGone ) == false { t.Error( err ) }
	kvSet( t , store , 1 , "k" , "deleted watches say nothing" )
	if _ , err := RestoreWatch( store , 1 , watch.ID ) ; err != nil { t.Fatal( err ) }
	wantEvents( t , store , 1 , "" )

	edited := watch.WatchSpec
	edited.Name = "renamed"
	if _ , err := SetWatch( store , 1 , watch.ID , edited , &watch.WatchSpec ) ; err != nil { t.Fatal( err ) }
	if _ , err := SetWatch( store , 1 , watch.ID , edited , &watch.WatchSpec ) ; errors.Is( err , ErrWatchChanged ) == false { t.Error( err ) }
	if _ , err := CreateWatch( store , 1 , edited , 1 ) ; errors.Is( err , ErrWatchLimit ) == false { t.Error( err ) }
}

func TestAlertKeysSurviveARekey( t *testing.T ) {
	store := watchStore( t )
	raw := &AlertSettings{}
	if err := store.Get( db.BucketAlertSettings , encryption.Uint64ToBytes( 1 ) , raw ) ; err != nil { t.Fatal( err ) }
	if raw.PushoverUser == "" || strings.Contains( raw.PushoverUser , "user-key" ) { t.Fatalf( "stored as %q" , raw.PushoverUser ) }
	new_root := strings.Repeat( "cd" , 32 )
	moved , err := RekeyRecord( store.Root() , new_root )( db.BucketAlertSettings , []byte( `{"pushover_user":"` + raw.PushoverUser + `"}` ) )
	if err != nil { t.Fatal( err ) }
	sealed := &AlertSettings{ PushoverUser: strings.Split( string( moved ) , `"` )[ 3 ] }
	if err = sealed.open( new_root ) ; err != nil || sealed.PushoverUser != "user-key" { t.Fatalf( "%v %q" , err , sealed.PushoverUser ) }
	if err = ChangeAlertSettings( store , 1 , func( settings *AlertSettings ) error { settings.IPBUser = "has space" ; return nil } ) ; errors.Is( err , ErrAlertCode ) == false { t.Errorf( "%v" , err ) }
}

func TestDeletedAccountLeavesNoAlerts( t *testing.T ) {
	store := testStore( t )
	alice , err := CreateUser( store , "Alice" , RoleUser )
	if err != nil { t.Fatal( err ) }
	givePushover( t , store , alice.ID )
	addWatch( t , store , alice.ID , WatchSpec{ Key: "k" } )
	kvSet( t , store , alice.ID , "k" , "v" )
	if _ , err = DeleteUser( store , alice.ID , 0 ) ; err != nil { t.Fatal( err ) }
	store.Read( func( tx *db.Tx ) error {
		for _ , bucket := range []string{ db.BucketWatches , db.BucketAlerts , db.BucketAlertSettings } {
			if left := tx.KeysWithPrefix( bucket , nil ) ; len( left ) != 0 { t.Errorf( "%s: %d rows left" , bucket , len( left ) ) }
		}
		return nil
	} )
}
