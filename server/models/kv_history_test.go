package models

import (
	errors "errors"
	fmt "fmt"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"

	db "github.com/8529398670/GetSetServer/server/db"
)

func kvSet( t *testing.T , store *db.Store , user_id uint64 , key string , value string ) ( kv *KV ) {
	t.Helper()
	kv , _ , err := SetKV( store , user_id , key , []byte( value ) , "browser" , kvTestLimits , nil )
	if err != nil { t.Fatal( err ) }
	return
}

func kvAppend( t *testing.T , store *db.Store , user_id uint64 , key string , text string ) ( kv *KV ) {
	t.Helper()
	kv , _ , err := AppendKV( store , user_id , key , []byte( text ) , "browser" , kvTestLimits , nil )
	if err != nil { t.Fatal( err ) }
	return
}

// kvVersionsOf is a key's earlier values, newest first, joined by "|".
func kvVersionsOf( t *testing.T , store *db.Store , user_id uint64 , key string ) ( values string ) {
	t.Helper()
	versions , err := ListKVVersions( store , user_id , key )
	if err != nil { t.Fatal( err ) }
	texts := []string{}
	for _ , version := range versions { texts = append( texts , version.Value ) }
	values = strings.Join( texts , "|" )
	return
}

// kvHistoryCount is how many version records an account has, of any key,
// deleted ones too.
func kvHistoryCount( store *db.Store , user_id uint64 ) ( count int ) {
	store.Read( func( tx *db.Tx ) error {
		count = len( tx.KeysWithPrefix( db.BucketKVHistory , kvPrefix( user_id ) ) )
		return nil
	} )
	return
}

// kvAgeDeletion makes a deleted value look deleted an hour ago.
func kvAgeDeletion( t *testing.T , store *db.Store , user_id uint64 , key string ) {
	t.Helper()
	err := store.UpdateValue( db.BucketKV , kvRecordKey( user_id , key ) , func() any { return &KV{} } , func( item any ) error {
		long_ago := time.Now().Add( -time.Hour )
		item.( *KV ).DeletedAt = &long_ago
		return nil
	} )
	if err != nil { t.Fatal( err ) }
}

func TestKVVersionsAreKeptAndTrimmed( t *testing.T ) {
	store := testStore( t )
	for index := 1 ; index <= 8 ; index++ { kvSet( t , store , 1 , "note" , fmt.Sprint( "v" , index ) ) }
	if got := kvVersionsOf( t , store , 1 , "note" ) ; got != "v7|v6|v5|v4|v3" { t.Fatalf( "versions %s" , got ) }
	// The same value again is not a new version. "note" is a prefix of
	// "note2", whose history is its own.
	kvSet( t , store , 1 , "note" , "v8" )
	kvSet( t , store , 1 , "note2" , "a" )
	kvSet( t , store , 1 , "note2" , "b" )
	if got := kvVersionsOf( t , store , 1 , "note" ) ; got != "v7|v6|v5|v4|v3" { t.Fatalf( "after the same value %s" , got ) }
	if got := kvVersionsOf( t , store , 1 , "note2" ) ; got != "a" { t.Fatalf( "note2 %s" , got ) }

	none := kvTestLimits
	none.MaxVersionsPerKey = 0
	if _ , _ , err := SetKV( store , 1 , "note" , []byte( "v9" ) , "browser" , none , nil ) ; err != nil { t.Fatal( err ) }
	if got := kvVersionsOf( t , store , 1 , "note" ) ; got != "" { t.Fatalf( "history off kept %s" , got ) }
}

func TestKVAppendKeepsOneVersionPerRun( t *testing.T ) {
	store := testStore( t )
	if kv := kvAppend( t , store , 1 , "log" , "a\n" ) ; kv.Value != "a\n" { t.Fatalf( "%q" , kv.Value ) }
	kvAppend( t , store , 1 , "log" , "b\n" )
	if got := kvVersionsOf( t , store , 1 , "log" ) ; got != "" { t.Fatalf( "versions %q" , got ) }
	kvSet( t , store , 1 , "log" , "start " )
	kvAppend( t , store , 1 , "log" , "1" )
	kvAppend( t , store , 1 , "log" , "2" )
	kvAppend( t , store , 1 , "log" , "3" )
	if got := kvVersionsOf( t , store , 1 , "log" ) ; got != "start |a\nb\n" { t.Fatalf( "versions %q" , got ) }

	_ , _ , err := AppendKV( store , 1 , "log" , []byte( strings.Repeat( "x" , kvTestLimits.MaxValueBytes ) ) , "browser" , kvTestLimits , nil )
	if errors.Is( err , ErrKVTooBig ) == false { t.Fatalf( "over the limit: %v" , err ) }
	if _ , _ , err = AppendKV( store , 1 , "log" , []byte{ 0xff } , "browser" , kvTestLimits , nil ) ; errors.Is( err , ErrKVNotText ) == false { t.Fatalf( "not text: %v" , err ) }
	if kv , _ := GetKV( store , 1 , "log" ) ; kv.Value != "start 123" { t.Fatalf( "%q" , kv.Value ) }
}

func TestKVConditionalSave( t *testing.T ) {
	store := testStore( t )
	set := func( value string , expect uint64 ) ( kv *KV , err error ) {
		kv , _ , err = SetKV( store , 1 , "k" , []byte( value ) , "browser" , kvTestLimits , &expect )
		return
	}
	first , err := set( "one" , 0 )
	if err != nil { t.Fatal( err ) }
	var conflict *KVConflict
	if _ , err = set( "again" , 0 ) ; errors.As( err , &conflict ) == false || conflict.Revision != first.Revision { t.Fatalf( "0 on a key that is there: %v" , err ) }
	second , err := set( "two" , first.Revision )
	if err != nil { t.Fatal( err ) }
	if _ , err = set( "stale" , first.Revision ) ; errors.As( err , &conflict ) == false || conflict.Revision != second.Revision { t.Fatalf( "stale: %v" , err ) }

	// Deleted is not there, and set again is never an old revision.
	if err = DeleteKV( store , 1 , "k" ) ; err != nil { t.Fatal( err ) }
	if _ , err = set( "x" , second.Revision ) ; errors.As( err , &conflict ) == false || conflict.Revision != 0 { t.Fatalf( "deleted: %v" , err ) }
	kvAgeDeletion( t , store , 1 , "k" )
	if _ , err = PurgeDeletedKV( store ) ; err != nil { t.Fatal( err ) }
	made , err := set( "new" , 0 )
	if err != nil { t.Fatal( err ) }
	if made.Revision <= second.Revision { t.Fatalf( "revision %d was used before %d" , made.Revision , second.Revision ) }

	// Many at once from the same revision: one wins.
	var group sync.WaitGroup
	var mutex sync.Mutex
	won := 0
	for index := 0 ; index < 8 ; index++ {
		group.Add( 1 )
		go func() {
			defer group.Done()
			if _ , set_err := set( fmt.Sprint( "racer " , index ) , made.Revision ) ; set_err == nil {
				mutex.Lock()
				won++
				mutex.Unlock()
			}
		}()
	}
	group.Wait()
	if won != 1 { t.Fatalf( "%d saves won" , won ) }
}

// A value stored before revisions has none, and is at 1.
func TestKVFromBeforeRevisions( t *testing.T ) {
	store := testStore( t )
	old := map[ string ]any{ "user_id": 1 , "key": "old" , "value": "was" , "created_at": time.Now() , "updated_at": time.Now() }
	if err := store.Put( db.BucketKV , kvRecordKey( 1 , "old" ) , old ) ; err != nil { t.Fatal( err ) }
	kv , err := GetKV( store , 1 , "old" )
	if err != nil || kv.CurrentRevision() != 1 { t.Fatalf( "%+v %v" , kv , err ) }
	expect := uint64( 1 )
	kv , _ , err = SetKV( store , 1 , "old" , []byte( "is" ) , "browser" , kvTestLimits , &expect )
	if err != nil || kv.Revision < 2 { t.Fatalf( "%+v %v" , kv , err ) }
	if kv , err = RestoreKVVersion( store , 1 , "old" , 1 , "browser" , kvTestLimits , nil ) ; err != nil || kv.Value != "was" { t.Fatalf( "%+v %v" , kv , err ) }
}

func TestKVReplace( t *testing.T ) {
	store := testStore( t )
	kvSet( t , store , 1 , "k" , "one two two" )
	replace := func( find string , with string , all bool ) ( value string , count int , err error ) {
		kv , count , err := ReplaceKV( store , 1 , "k" , find , with , all , "browser" , kvTestLimits , nil )
		if kv != nil { value = kv.Value }
		return
	}
	if value , count , err := replace( "one" , "1" , false ) ; err != nil || count != 1 || value != "1 two two" { t.Fatalf( "%q %d %v" , value , count , err ) }
	var many *KVManyMatches
	if _ , _ , err := replace( "two" , "2" , false ) ; errors.As( err , &many ) == false || many.Count != 2 { t.Fatalf( "two matches: %v" , err ) }
	if value , count , err := replace( "two" , "2" , true ) ; err != nil || count != 2 || value != "1 2 2" { t.Fatalf( "%q %d %v" , value , count , err ) }
	if _ , _ , err := replace( "three" , "3" , true ) ; errors.Is( err , ErrKVNoMatch ) == false { t.Fatalf( "no match: %v" , err ) }
	if _ , _ , err := replace( "" , "3" , true ) ; errors.Is( err , ErrKVFind ) == false { t.Fatalf( "empty find: %v" , err ) }
	if _ , _ , err := replace( "2" , strings.Repeat( "x" , 600 ) , true ) ; errors.Is( err , ErrKVTooBig ) == false { t.Fatalf( "too big: %v" , err ) }
	if _ , _ , err := ReplaceKV( store , 1 , "nope" , "a" , "b" , false , "browser" , kvTestLimits , nil ) ; errors.Is( err , ErrKVNotFound ) == false { t.Fatalf( "no key: %v" , err ) }
	if got := kvVersionsOf( t , store , 1 , "k" ) ; got != "1 two two|one two two" { t.Fatalf( "versions %q" , got ) }
}

func TestKVHistoryGoesWithItsKey( t *testing.T ) {
	store := testStore( t )
	alice , _ := CreateUser( store , "Alice" , RoleUser )
	bob , _ := CreateUser( store , "Bob" , RoleUser )
	for _ , user := range []*User{ alice , bob } {
		kvSet( t , store , user.ID , "k" , "one" )
		kvSet( t , store , user.ID , "k" , "two" )
	}
	if err := DeleteKV( store , alice.ID , "k" ) ; err != nil { t.Fatal( err ) }
	if _ , err := ListKVVersions( store , alice.ID , "k" ) ; errors.Is( err , ErrKVNotFound ) == false { t.Fatalf( "a deleted key's history: %v" , err ) }
	if _ , err := RestoreKV( store , alice.ID , "k" ) ; err != nil { t.Fatal( err ) }
	if got := kvVersionsOf( t , store , alice.ID , "k" ) ; got != "one" { t.Fatalf( "restored with %q" , got ) }

	// Set again inside the window: the deleted value is a version too.
	DeleteKV( store , alice.ID , "k" )
	kvSet( t , store , alice.ID , "k" , "three" )
	if got := kvVersionsOf( t , store , alice.ID , "k" ) ; got != "two|one" { t.Fatalf( "set again with %q" , got ) }

	// Past the window, purged or not yet, it is gone.
	DeleteKV( store , alice.ID , "k" )
	kvAgeDeletion( t , store , alice.ID , "k" )
	kvSet( t , store , alice.ID , "k" , "four" )
	if got := kvVersionsOf( t , store , alice.ID , "k" ) ; got != "" { t.Fatalf( "after the window %q" , got ) }
	kvSet( t , store , alice.ID , "k" , "five" )
	DeleteKV( store , alice.ID , "k" )
	kvAgeDeletion( t , store , alice.ID , "k" )
	if removed , err := PurgeDeletedKV( store ) ; err != nil || removed != 1 { t.Fatalf( "purge %d %v" , removed , err ) }
	if count := kvHistoryCount( store , alice.ID ) ; count != 0 { t.Fatalf( "%d versions left by the purge" , count ) }

	if count := kvHistoryCount( store , bob.ID ) ; count != 1 { t.Fatalf( "bob has %d versions" , count ) }
	if err := store.Write( func( tx *db.Tx ) error { return deleteKVForUserTx( tx , bob.ID ) } ) ; err != nil { t.Fatal( err ) }
	if count := kvHistoryCount( store , bob.ID ) ; count != 0 { t.Fatalf( "%d versions left with the account gone" , count ) }
}

// A mirror's write over a value keeps the one it replaces, under a revision
// of that side's own, and a sync with nothing new writes nothing.
func TestKVMirrorKeepsVersions( t *testing.T ) {
	store := testStore( t )
	owner , _ := CreateUser( store , "Owner" , RoleAdmin )
	alice , _ := CreateUser( store , "Alice" , RoleUser )
	bob , _ := CreateUser( store , "Bob" , RoleUser )
	kvSet( t , store , alice.ID , "k" , "one" )
	mirror , err := CreateMirror( store , alice.ID , bob.ID , true , ClashSuffix , owner.ID )
	if err != nil { t.Fatal( err ) }
	before , err := GetKV( store , bob.ID , "k" )
	if err != nil { t.Fatal( err ) }
	source := kvSet( t , store , alice.ID , "k" , "two" )
	if _ , err = SyncMirror( store , mirror.ID ) ; err != nil { t.Fatal( err ) }
	after , _ := GetKV( store , bob.ID , "k" )
	if after.Value != "two" || after.Revision == before.Revision || after.Revision == source.Revision { t.Fatalf( "%+v then %+v" , before , after ) }
	if got := kvVersionsOf( t , store , bob.ID , "k" ) ; got != "one" { t.Fatalf( "versions %q" , got ) }
	if _ , err = SyncMirror( store , mirror.ID ) ; err != nil { t.Fatal( err ) }
	if again , _ := GetKV( store , bob.ID , "k" ) ; again.Revision != after.Revision { t.Fatal( "a sync with nothing new wrote again" ) }
	// A log appended to between syncs keeps one version, not one per sync.
	for _ , line := range []string{ "a" , "b" , "c" } {
		kvAppend( t , store , alice.ID , "k" , line )
		if _ , err = SyncMirror( store , mirror.ID ) ; err != nil { t.Fatal( err ) }
	}
	if got := kvVersionsOf( t , store , bob.ID , "k" ) ; got != "two|one" { t.Fatalf( "versions after appends %q" , got ) }
}

func TestTailKV( t *testing.T ) {
	for _ , test := range []struct{ value string ; lines int ; size int ; want string ; partial bool }{
		{ "a\nb\nc\n" , 2 , 0 , "b\nc\n" , true } ,
		{ "a\nb\nc" , 2 , 0 , "b\nc" , true } ,
		{ "a\nb\n" , 2 , 0 , "a\nb\n" , false } ,
		{ "a\nb\n" , 9 , 0 , "a\nb\n" , false } ,
		{ "a\n\n" , 1 , 0 , "\n" , true } ,
		{ "\n" , 1 , 0 , "\n" , false } ,
		{ "" , 3 , 0 , "" , false } ,
		{ "hello" , 0 , 2 , "lo" , true } ,
		{ "hello" , 0 , 5 , "hello" , false } ,
		{ "a💖" , 0 , 4 , "💖" , true } ,
		{ "a💖b" , 0 , 3 , "b" , true } ,
		{ "a💖" , 0 , 2 , "" , true } ,
		{ "all" , 0 , 0 , "all" , false } ,
	} {
		got , partial := TailKV( test.value , test.lines , test.size )
		if got != test.want || partial != test.partial { t.Errorf( "%q lines %d bytes %d: %q %v" , test.value , test.lines , test.size , got , partial ) }
	}
}
