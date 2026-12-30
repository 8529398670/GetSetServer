package models

import (
	errors "errors"
	fmt "fmt"
	strings "strings"
	sync "sync"
	testing "testing"

	db "github.com/8529398670/GetSetServer/server/db"
)

func kvPush( t *testing.T , store *db.Store , key string , text string , top bool , keep int ) ( kv *KV , items int ) {
	t.Helper()
	kv , _ , items , err := PushKV( store , 1 , key , []byte( text ) , top , keep , "browser" , kvTestLimits , nil )
	if err != nil { t.Fatal( err ) }
	return
}

func TestKVPushAndIndex( t *testing.T ) {
	store := testStore( t )
	kvPush( t , store , "list" , "b" , true , 0 )
	kvPush( t , store , "list" , "c" , false , 0 )
	odd := "a <b> & \"q\"\nsecond line \u2028 é"
	kv , items := kvPush( t , store , "list" , odd , true , 0 )
	if items != 3 || strings.Count( kv.Value , "\n" ) != 4 || strings.Contains( kv.Value , "<b> &" ) == false { t.Fatalf( "%d %s" , items , kv.Value ) }
	for index , want := range map[ int ]string{ 0: odd , 1: "b" , 2: "c" , -1: "c" , -2: "b" , -3: odd } {
		if got , count , err := KVItem( kv.Value , index ) ; err != nil || got != want || count != 3 { t.Errorf( "%d: %q %d %v" , index , got , count , err ) }
	}
	for _ , index := range []int{ 3 , -4 } {
		if _ , _ , err := KVItem( kv.Value , index ) ; errors.Is( err , ErrKVNoItem ) == false { t.Errorf( "%d: %v" , index , err ) }
	}

	// The cap drops from the end the push did not go to.
	if kv , items = kvPush( t , store , "list" , "top" , true , 2 ) ; items != 2 { t.Fatalf( "%d %s" , items , kv.Value ) }
	if got , _ , _ := KVItem( kv.Value , 1 ) ; got != odd { t.Fatalf( "%s" , kv.Value ) }
	if kv , _ = kvPush( t , store , "list" , "end" , false , 2 ) ; kv.Value != "[\n  \"" + `a <b> & \"q\"\nsecond line \u2028 é` + "\",\n  \"end\"\n]" { t.Fatalf( "%s" , kv.Value ) }
}

func TestKVPushToWhatIsThere( t *testing.T ) {
	store := testStore( t )
	for _ , value := range []string{ "plain text" , `{"a":1}` , "null" , "3" , `["a"` , `["a"] x` } {
		kvSet( t , store , 1 , "k" , value )
		if _ , _ , _ , err := PushKV( store , 1 , "k" , []byte( "x" ) , true , 0 , "browser" , kvTestLimits , nil ) ; errors.Is( err , ErrKVNotList ) == false { t.Errorf( "%s: %v" , value , err ) }
		if kv , _ := GetKV( store , 1 , "k" ) ; kv.Value != value { t.Errorf( "changed to %s" , kv.Value ) }
		if _ , _ , err := KVItem( value , 0 ) ; errors.Is( err , ErrKVNotList ) == false { t.Errorf( "index of %s: %v" , value , err ) }
	}
	kvSet( t , store , 1 , "k" , " \n" )
	if kv , _ := kvPush( t , store , "k" , "x" , true , 0 ) ; kv.Value != "[\n  \"x\"\n]" { t.Fatalf( "%s" , kv.Value ) }

	// Items of other kinds stay as they are.
	kvSet( t , store , 1 , "k" , `[ 12345678901234567890 , {"a": [1]} , null ]` )
	kv , _ := kvPush( t , store , "k" , "x" , true , 0 )
	for index , want := range []string{ "x" , "12345678901234567890" , `{"a":[1]}` , "null" } {
		if got , _ , err := KVItem( kv.Value , index ) ; err != nil || got != want { t.Errorf( "%d: %q %v" , index , got , err ) }
	}

	if _ , _ , _ , err := PushKV( store , 1 , "k" , []byte( strings.Repeat( "\n" , 600 ) ) , true , 0 , "browser" , kvTestLimits , nil ) ; errors.Is( err , ErrKVTooBig ) == false { t.Fatalf( "over the limit: %v" , err ) }
	if _ , _ , _ , err := PushKV( store , 1 , "k" , []byte{ 0xff } , true , 0 , "browser" , kvTestLimits , nil ) ; errors.Is( err , ErrKVNotText ) == false { t.Fatalf( "not text: %v" , err ) }
}

func TestKVPushVersions( t *testing.T ) {
	store := testStore( t )
	kvSet( t , store , 1 , "k" , `["start"]` )
	for index := range 4 { kvPush( t , store , "k" , fmt.Sprint( index ) , index % 2 == 0 , 0 ) }
	if got := kvVersionsOf( t , store , 1 , "k" ) ; got != `["start"]` { t.Fatalf( "a run kept %q" , got ) }
	before , _ := GetKV( store , 1 , "k" )
	kvPush( t , store , "k" , "last" , true , 1 )
	if got := kvVersionsOf( t , store , 1 , "k" ) ; got != before.Value + `|["start"]` { t.Fatalf( "a push that dropped items kept %q" , got ) }
}

func TestKVPushesAtOnceAllLand( t *testing.T ) {
	store := testStore( t )
	group := sync.WaitGroup{}
	for index := range 20 {
		group.Go( func() { PushKV( store , 1 , "k" , []byte( fmt.Sprint( index ) ) , true , 0 , "browser" , kvTestLimits , nil ) } )
	}
	group.Wait()
	kv , err := GetKV( store , 1 , "k" )
	if err != nil { t.Fatal( err ) }
	if _ , items , _ := KVItem( kv.Value , 0 ) ; items != 20 { t.Fatalf( "%d items: %s" , items , kv.Value ) }
}

func TestWatchLooksAtThePushedItem( t *testing.T ) {
	item := "disk full"
	write := newKVWrite( &KV{ Value: `["ok"]` } , &KV{ Value: "[\n  \"disk full\",\n  \"ok\"\n]" , Pushed: true , pushed: &item } )
	spec := &WatchSpec{ On: []string{ WatchChange } , AddedOnly: true , Conditions: []WatchCondition{ { Op: OpEquals , Value: "disk full" } } }
	if got := spec.eventFor( write ) ; got != WatchChange { t.Fatalf( "%q" , got ) }
	spec.Conditions[ 0 ].Value = "ok"
	if got := spec.eventFor( write ) ; got != "" { t.Fatalf( "matched an item already there: %q" , got ) }
}
