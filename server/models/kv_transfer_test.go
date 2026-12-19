package models

import (
	bytes "bytes"
	testing "testing"

	db "github.com/8529398670/GetSetServer/server/db"
)

var kvTestLimits = KVLimits{ MaxValueBytes: 1000 , MaxKeysPerAccount: 100 , MaxVersionsPerKey: 5 }

func kvStoreOf( t *testing.T , store *db.Store , user_id uint64 ) ( values map[ string ]string ) {
	t.Helper()
	list , err := ListKV( store , user_id , "" )
	if err != nil { t.Fatal( err ) }
	values = map[ string ]string{}
	for _ , found := range list { values[ found.Key ] = found.Value }
	return
}

func kvImportPart( t *testing.T , report ImportReport ) ( part ImportedPart ) {
	t.Helper()
	for _ , found := range report.Parts {
		if found.Name == "store" { part = found ; return }
	}
	t.Fatalf( "no store part in %+v" , report )
	return
}

func TestKVTransferMovesTheStore( t *testing.T ) {
	source , target := testStore( t ) , testStore( t )
	alice , err := CreateUser( source , "Alice" , RoleUser )
	if err != nil { t.Fatal( err ) }
	bob , _ := CreateUser( source , "Bob" , RoleUser )
	for key , value := range map[ string ]string{ "colour" : "teal" , "note" : "line one\nline two é" , "gone" : "deleted" } {
		if _ , _ , err = SetKV( source , alice.ID , key , []byte( value ) , "browser" , kvTestLimits , nil ); err != nil { t.Fatal( err ) }
	}
	if _ , _ , err = SetKV( source , bob.ID , "colour" , []byte( "bobs" ) , "browser" , kvTestLimits , nil ); err != nil { t.Fatal( err ) }
	if err = DeleteKV( source , alice.ID , "gone" ); err != nil { t.Fatal( err ) }
	dana , _ := CreateUser( target , "Dana" , RoleUser )
	if _ , _ , err = SetKV( target , dana.ID , "colour" , []byte( "danas" ) , "browser" , kvTestLimits , nil ); err != nil { t.Fatal( err ) }

	bundle := &bytes.Buffer{}
	if err = ExportUserData( source , alice.ID , 0 , bundle , func( *TransferManifest ) {} ); err != nil { t.Fatal( err ) }

	// A dry run keeps nothing.
	report , err := ImportUserData( target , dana.ID , 0 , bytes.NewReader( bundle.Bytes() ) , TransferImportOptions{ DryRun: true , OnNameClash: ClashSkip } )
	if err != nil { t.Fatal( err ) }
	if part := kvImportPart( t , report ); part.Imported != 1 || part.Skipped != 1 { t.Fatalf( "dry run part %+v" , part ) }
	if values := kvStoreOf( t , target , dana.ID ) ; len( values ) != 1 { t.Fatalf( "dry run wrote %v" , values ) }

	// A clash is suffixed by default; the deleted key does not travel.
	report , err = ImportUserData( target , dana.ID , 0 , bytes.NewReader( bundle.Bytes() ) , TransferImportOptions{} )
	if err != nil { t.Fatal( err ) }
	if part := kvImportPart( t , report ); part.Imported != 2 || len( part.Clashes ) != 1 { t.Fatalf( "part %+v" , part ) }
	values := kvStoreOf( t , target , dana.ID )
	if len( values ) != 3 || values[ "colour" ] != "danas" || values[ "colour.from-Alice" ] != "teal" || values[ "note" ] != "line one\nline two é" {
		t.Fatalf( "target store %v" , values )
	}

	// Skip leaves the clashing key out.
	erin , _ := CreateUser( target , "Erin" , RoleUser )
	SetKV( target , erin.ID , "note" , []byte( "erins" ) , "browser" , kvTestLimits , nil )
	report , err = ImportUserData( target , erin.ID , 0 , bytes.NewReader( bundle.Bytes() ) , TransferImportOptions{ OnNameClash: ClashSkip } )
	if err != nil { t.Fatal( err ) }
	if part := kvImportPart( t , report ); part.Imported != 1 || part.Skipped != 1 { t.Fatalf( "skip part %+v" , part ) }
	if values = kvStoreOf( t , target , erin.ID ) ; values[ "note" ] != "erins" || values[ "colour" ] != "teal" || len( values ) != 2 { t.Fatalf( "skip store %v" , values ) }

	// The source is untouched by an export, and Bob's store is his own.
	if values = kvStoreOf( t , source , alice.ID ) ; len( values ) != 2 { t.Fatalf( "source after export %v" , values ) }
}

func TestKVLeftRemovesTheMovedStore( t *testing.T ) {
	store := testStore( t )
	alice , _ := CreateUser( store , "Alice" , RoleUser )
	bob , _ := CreateUser( store , "Bob" , RoleUser )
	SetKV( store , alice.ID , "colour" , []byte( "teal" ) , "browser" , kvTestLimits , nil )
	SetKV( store , alice.ID , "gone" , []byte( "x" ) , "browser" , kvTestLimits , nil )
	SetKV( store , bob.ID , "colour" , []byte( "bobs" ) , "browser" , kvTestLimits , nil )
	if err := DeleteKV( store , alice.ID , "gone" ) ; err != nil { t.Fatal( err ) }
	err := store.Write( func( tx *db.Tx ) error { return leftKV( tx , &User{ ID: alice.ID } ) } )
	if err != nil { t.Fatal( err ) }
	if values := kvStoreOf( t , store , alice.ID ) ; len( values ) != 0 { t.Fatalf( "left behind %v" , values )}
	count := 0
	store.Read( func( tx *db.Tx ) error {
		return tx.ForEachPrefix( db.BucketKV , kvPrefix( alice.ID ) , func() any { return &KV{} } , func( _ []byte , _ any ) bool { count++ ; return true } )
	} )
	if count != 0 { t.Fatalf( "%d records left, deleted ones too" , count ) }
	if values := kvStoreOf( t , store , bob.ID ) ; values[ "colour" ] != "bobs" { t.Fatalf( "bob's store %v" , values ) }
}

func TestKVMovedAccountDeleteRemovesTheSourceStore( t *testing.T ) {
	source , target := testStore( t ) , testStore( t )
	owner , _ := CreateUser( source , "Owner" , RoleAdmin )
	alice , _ := CreateUser( source , "Alice" , RoleUser )
	SetKV( source , alice.ID , "colour" , []byte( "teal" ) , "browser" , kvTestLimits , nil )
	moved , err := MoveUserData( source , alice.ID , target , MoveOptions{} )
	if err != nil { t.Fatal( err ) }
	if values := kvStoreOf( t , target , moved.UserID ) ; values[ "colour" ] != "teal" { t.Fatalf( "moved store %v" , values ) }
	if _ , err = DeleteMovedUser( source , alice.ID , owner.ID ) ; err != nil { t.Fatal( err ) }
	if values := kvStoreOf( t , source , alice.ID ) ; len( values ) != 0 { t.Fatalf( "source kept %v" , values ) }
}
