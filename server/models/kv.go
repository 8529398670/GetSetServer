package models

import (
	errors "errors"
	regexp "regexp"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
)

// The key-value store. Every account has a store of its own: text values
// under keys, read and written by the account's sessions and API keys alike.
// A record is stored under <user id, 8 bytes big-endian><key>, so one
// account's values are a prefix of the bucket and listing them is a seek.
//
// Delete is soft, like an API key's: the value stays for RestoreWindow so an
// Undo can put it back, then the purge job removes it. Setting a deleted key
// again simply replaces it.

var (
	ErrKVKey      = errors.New( "a key is 1-200 characters of letters, digits and . _ ~ : @ -" )
	ErrKVNotText  = errors.New( "a value must be UTF-8 text" )
	ErrKVTooBig   = errors.New( "the value is larger than kv.max_value_bytes" )
	ErrKVLimit    = errors.New( "this account already has the most keys it may keep" )
	ErrKVNotFound = errors.New( "no such key" )
)

// KVKeyPattern is what a key may be: one URL path segment that needs no
// escaping, so `curl .../api/kv/<key>` works as typed.
const KVKeyPattern = `^[A-Za-z0-9._~:@-]{1,200}$`

var kvKeyRule = regexp.MustCompile( KVKeyPattern )

// KV is one stored value.
type KV struct {
	UserID    uint64    `json:"user_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// UpdatedBy is how the last write came in: "browser", or "key <name>"
	// for an API key. Shown on the Store screen; never a credential.
	UpdatedBy string `json:"updated_by,omitempty"`
	SoftDelete
}

// KVLimits are the kv section of config.yaml, as the model needs them.
type KVLimits struct {
	MaxValueBytes     int
	MaxKeysPerAccount int
}

func ValidKVKey( key string ) ( result bool ) {
	result = kvKeyRule.MatchString( key )
	return
}

// CheckKVValue is every rule a value must pass, for the routes to ask before
// they write anything.
func CheckKVValue( value []byte , limits KVLimits ) ( err error ) {
	switch {
	case len( value ) > limits.MaxValueBytes:
		err = ErrKVTooBig
	case utf8.Valid( value ) == false:
		err = ErrKVNotText
	}
	return
}

func kvPrefix( user_id uint64 ) ( prefix []byte ) {
	prefix = encryption.Uint64ToBytes( user_id )
	return
}

func kvRecordKey( user_id uint64 , key string ) ( record_key []byte ) {
	record_key = append( kvPrefix( user_id ) , key... )
	return
}

// GetKV is one live value of one account.
func GetKV( store *db.Store , user_id uint64 , key string ) ( kv *KV , err error ) {
	if ValidKVKey( key ) == false {
		err = ErrKVKey
		return
	}
	found := &KV{}
	get_err := store.Get( db.BucketKV , kvRecordKey( user_id , key ) , found )
	switch {
	case errors.Is( get_err , db.ErrNotFound ) || ( get_err == nil && found.Deleted() ):
		err = ErrKVNotFound
	case get_err != nil:
		err = get_err
	default:
		kv = found
	}
	return
}

// SetKV stores value under key, creating it or replacing what is there.
// created says it was not there (or was deleted) before. A new key is refused
// with ErrKVLimit once the account keeps limits.MaxKeysPerAccount live keys.
func SetKV( store *db.Store , user_id uint64 , key string , value []byte , by string , limits KVLimits ) ( kv *KV , created bool , err error ) {
	if ValidKVKey( key ) == false {
		err = ErrKVKey
		return
	}
	if err = CheckKVValue( value , limits ); err != nil { return }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		record_key := kvRecordKey( user_id , key )
		now := time.Now().UTC()
		existing := &KV{}
		get_err := tx.Get( db.BucketKV , record_key , existing )
		switch {
		case get_err != nil && errors.Is( get_err , db.ErrNotFound ) == false:
			tx_err = get_err
			return
		case get_err == nil && existing.Deleted() == false:
			existing.Value = string( value )
			existing.UpdatedAt = now
			existing.UpdatedBy = by
			kv = existing
		default:
			count := 0
			tx_err = tx.ForEachPrefix( db.BucketKV , kvPrefix( user_id ) , func() any { return &KV{} } , func( _ []byte , item any ) bool {
				if item.( *KV ).Deleted() == false { count++ }
				return count < limits.MaxKeysPerAccount
			} )
			if tx_err != nil { return }
			if count >= limits.MaxKeysPerAccount {
				tx_err = ErrKVLimit
				return
			}
			kv = &KV{ UserID: user_id , Key: key , Value: string( value ) , CreatedAt: now , UpdatedAt: now , UpdatedBy: by }
			created = true
		}
		tx_err = tx.Put( db.BucketKV , record_key , kv )
		return
	} )
	if err != nil {
		kv = nil
		created = false
	}
	return
}

// DeleteKV marks a live value deleted. It can be restored for RestoreWindow.
func DeleteKV( store *db.Store , user_id uint64 , key string ) ( err error ) {
	if ValidKVKey( key ) == false {
		err = ErrKVKey
		return
	}
	err = store.UpdateValue( db.BucketKV , kvRecordKey( user_id , key ) , func() any { return &KV{} } , func( item any ) ( mutate_err error ) {
		if item.( *KV ).markDeleted( user_id ) == false { mutate_err = ErrKVNotFound }
		return
	} )
	if errors.Is( err , db.ErrNotFound ) { err = ErrKVNotFound }
	return
}

// RestoreKV puts back a value deleted within RestoreWindow. The errors are
// soft_delete.go's: ErrRestoreGone when there is nothing deleted to restore
// (never deleted, or set again since), ErrRestoreExpired when it is too late.
func RestoreKV( store *db.Store , user_id uint64 , key string ) ( kv *KV , err error ) {
	if ValidKVKey( key ) == false {
		err = ErrKVKey
		return
	}
	err = store.UpdateValue( db.BucketKV , kvRecordKey( user_id , key ) , func() any { return &KV{} } , func( item any ) ( mutate_err error ) {
		found := item.( *KV )
		mutate_err = found.unmarkDeleted( user_id , false , 0 )
		kv = found
		return
	} )
	if errors.Is( err , db.ErrNotFound ) { err = ErrRestoreGone }
	if err != nil { kv = nil }
	return
}

// ListKV is an account's live values whose key starts with prefix, in key
// order. Each comes back with its Value, for the caller to drop or keep.
func ListKV( store *db.Store , user_id uint64 , prefix string ) ( values []KV , err error ) {
	values = []KV{}
	err = store.ForEachPrefix( db.BucketKV , kvRecordKey( user_id , prefix ) , func() any { return &KV{} } , func( _ []byte , item any ) bool {
		found := item.( *KV )
		if found.Deleted() == false && strings.HasPrefix( found.Key , prefix ) {
			values = append( values , *found )
		}
		return true
	} )
	return
}

// PurgeDeletedKV removes values deleted longer ago than RestoreWindow. The
// purge job calls it.
func PurgeDeletedKV( store *db.Store ) ( removed int , err error ) {
	removed , err = store.DeleteWhere( db.BucketKV , func() any { return &KV{} } ,
		func( _ []byte , item any ) bool { return item.( *KV ).deletedLongAgo() } )
	return
}

// deleteKVForUserTx is DeleteUser's: an account's values go with it.
func deleteKVForUserTx( tx *db.Tx , user_id uint64 ) ( err error ) {
	_ , err = tx.DeletePrefix( db.BucketKV , kvPrefix( user_id ) )
	return
}
