package models

import (
	errors "errors"
	slices "slices"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
)

// The earlier versions of a stored value. Every write that changes a value
// keeps the one it replaces, under <user id><key><0><revision>: no key has a
// zero byte, so one key's versions are a prefix no other key shares, oldest
// first. The newest KVLimits.MaxVersionsPerKey stay.
//
// Versions live and die with their key: they cannot be read while it is
// deleted, come back when it is restored, and are purged with it.

var ErrKVVersionNotFound = errors.New( "no such version of that key" )

// KVMirrorVersions is kv.max_versions_per_key for a mirror's writes, which
// come from a job with no request to take KVLimits from. The routes set it.
var KVMirrorVersions = func() ( limit int ) { return 20 }

// KVVersion is a value as it was before a later write.
type KVVersion struct {
	UserID    uint64    `json:"user_id"`
	Key       string    `json:"key"`
	Revision  uint64    `json:"revision"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by,omitempty"`
}

func kvHistoryPrefix( user_id uint64 , key string ) ( prefix []byte ) {
	prefix = append( kvRecordKey( user_id , key ) , 0 )
	return
}

func kvVersionKey( user_id uint64 , key string , revision uint64 ) ( version_key []byte ) {
	version_key = append( kvHistoryPrefix( user_id , key ) , encryption.Uint64ToBytes( revision )... )
	return
}

func deleteKVHistoryTx( tx *db.Tx , user_id uint64 , key string ) ( err error ) {
	_ , err = tx.DeletePrefix( db.BucketKVHistory , kvHistoryPrefix( user_id , key ) )
	return
}

// keepKVVersionTx keeps existing, the record next is about to replace (nil
// when there is none), as a version, and drops the oldest past limit.
//
// Two writes keep nothing: one that leaves the value as it was, and an append
// right after an append, whose text is all still there. So a log appended to
// all day keeps the value from before the run, not its last few lines' worth.
// A push right after a push is the same, unless it dropped an item.
// A value deleted past RestoreWindow but not purged yet is gone for good, and
// its versions with it.
func keepKVVersionTx( tx *db.Tx , existing *KV , next *KV , limit int ) ( err error ) {
	if existing == nil { return }
	if existing.deletedLongAgo() {
		err = deleteKVHistoryTx( tx , existing.UserID , existing.Key )
		return
	}
	appending := existing.Appended && next.Appended && existing.Deleted() == false && strings.HasPrefix( next.Value , existing.Value )
	pushing := existing.Pushed && next.Pushed && existing.Deleted() == false && kvListKept( existing.Value , next.Value )
	if limit > 0 && existing.Value != next.Value && appending == false && pushing == false {
		revision := existing.CurrentRevision()
		version := &KVVersion{ UserID: existing.UserID , Key: existing.Key , Revision: revision , Value: existing.Value , UpdatedAt: existing.UpdatedAt , UpdatedBy: existing.UpdatedBy }
		if err = tx.Put( db.BucketKVHistory , kvVersionKey( existing.UserID , existing.Key , revision ) , version ); err != nil { return }
	}
	kept := tx.KeysWithPrefix( db.BucketKVHistory , kvHistoryPrefix( existing.UserID , existing.Key ) )
	for index := 0 ; index < len( kept ) - limit ; index++ {
		if err = tx.Delete( db.BucketKVHistory , kept[ index ] ); err != nil { return }
	}
	return
}

// ListKVVersions is a live key's earlier versions, newest first.
func ListKVVersions( store *db.Store , user_id uint64 , key string ) ( versions []KVVersion , err error ) {
	if _ , err = GetKV( store , user_id , key ); err != nil { return }
	versions = []KVVersion{}
	err = store.ForEachPrefix( db.BucketKVHistory , kvHistoryPrefix( user_id , key ) , func() any { return &KVVersion{} } , func( _ []byte , item any ) bool {
		versions = append( versions , *item.( *KVVersion ) )
		return true
	} )
	slices.Reverse( versions )
	return
}

// GetKVVersion is one earlier version of a live key.
func GetKVVersion( store *db.Store , user_id uint64 , key string , revision uint64 ) ( version *KVVersion , err error ) {
	if _ , err = GetKV( store , user_id , key ); err != nil { return }
	found := &KVVersion{}
	err = store.Get( db.BucketKVHistory , kvVersionKey( user_id , key , revision ) , found )
	if errors.Is( err , db.ErrNotFound ) { err = ErrKVVersionNotFound }
	if err == nil { version = found }
	return
}

// RestoreKVVersion sets a live key back to an earlier version. It is a write
// like any other: the value it replaces becomes a version itself.
func RestoreKVVersion( store *db.Store , user_id uint64 , key string , revision uint64 , by string , limits KVLimits , expect *uint64 ) ( kv *KV , err error ) {
	kv , _ , err = writeKV( store , user_id , key , by , limits , expect , func( tx *db.Tx , current *KV ) ( next kvEdit , edit_err error ) {
		if current == nil {
			edit_err = ErrKVNotFound
			return
		}
		version := &KVVersion{}
		edit_err = tx.Get( db.BucketKVHistory , kvVersionKey( user_id , key , revision ) , version )
		if errors.Is( edit_err , db.ErrNotFound ) { edit_err = ErrKVVersionNotFound }
		if edit_err == nil { edit_err = CheckKVValue( []byte( version.Value ) , limits ) }
		next.value = version.Value
		return
	} )
	return
}

// TailKV is the end of value: its last lines lines (a newline at the very end
// closes the last line, it does not start another), or its last size bytes,
// less any part of a character the cut went through. 0 for both is all of it.
func TailKV( value string , lines int , size int ) ( tail string , partial bool ) {
	start := 0
	switch {
	case lines > 0:
		start = len( strings.TrimSuffix( value , "\n" ) )
		for ; lines > 0 && start >= 0 ; lines-- { start = strings.LastIndexByte( value[ :start ] , '\n' ) }
		start++
	case size > 0 && size < len( value ):
		start = len( value ) - size
		for start < len( value ) && utf8.RuneStart( value[ start ] ) == false { start++ }
	}
	tail , partial = value[ start: ] , start > 0
	return
}
