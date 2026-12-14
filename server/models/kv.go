package models

import (
	json "encoding/json"
	errors "errors"
	regexp "regexp"
	strconv "strconv"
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

// The store's values are one person's, so a copy (user_data.go) and a mirror
// (mirror.go) take them along as the part "store". A value's identity is its
// key inside the account, not a sequence id, so the part is the app's own
// rather than RegisterUserDataRecords: a copy is stored under
// <target user id><key>, where GetKV finds it. A key the target already has
// is a clash; "merge" is "suffix" here, as a value has no items to merge.
// The kv.max_keys_per_account limit applies to writes through the API, not
// to a copy or a mirror.
func init() {
	RegisterUserData( UserData{ Name: "store" , Copy: copyKV , Mirror: kvMirror{} , Export: exportKV , Import: importKV , Left: leftKV } )
}

// kvCopyKey is key with ".from-<name>" added, still a valid key: the clash
// suffix of user_data.go has spaces and brackets, which a key may not. It is
// cut to fit 200 characters and numbered ("-2") while taken says it is in use.
func kvCopyKey( key string , from string , taken func( string ) bool ) ( result string ) {
	slug := []rune{}
	for _ , char := range from {
		switch {
		case char < 128 && kvKeyRule.MatchString( string( char ) ):
			slug = append( slug , char )
		case len( slug ) > 0 && slug[ len( slug ) - 1 ] != '-':
			slug = append( slug , '-' )
		}
	}
	name := strings.Trim( string( slug ) , "-" )
	if name == "" { name = "copy" }
	for number := 1 ; ; number++ {
		suffix := ".from-" + name
		if number > 1 { suffix += "-" + strconv.Itoa( number ) }
		if len( suffix ) > 100 { suffix = suffix[ len( suffix ) - 100: ] }
		base := key
		if len( base ) + len( suffix ) > 200 { base = base[ :200 - len( suffix ) ] }
		result = base + suffix
		if taken( result ) == false { return }
	}
}

// copyKV copies from's live values to to, each under the same key, or under
// kvCopyKey's when to already has that key live.
func copyKV( tx *db.Tx , from *User , to *User , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	theirs := []*KV{}
	err = tx.ForEachPrefix( db.BucketKV , kvPrefix( from.ID ) , func() any { return &KV{} } , func( _ []byte , item any ) bool {
		if found := item.( *KV ); found.Deleted() == false { theirs = append( theirs , found ) }
		return true
	} )
	if err != nil { return }
	taken := map[ string ]bool{}
	err = tx.ForEachPrefix( db.BucketKV , kvPrefix( to.ID ) , func() any { return &KV{} } , func( _ []byte , item any ) bool {
		if found := item.( *KV ); found.Deleted() == false { taken[ found.Key ] = true }
		return true
	} )
	if err != nil { return }
	for _ , value := range theirs {
		key := value.Key
		if taken[ key ] {
			report.Clash( key )
			if options.OnNameClash == ClashSkip {
				report.Skipped++
				continue
			}
			key = kvCopyKey( key , options.FromName , func( candidate string ) bool { return taken[ candidate ] } )
		}
		taken[ key ] = true
		made := *value
		made.UserID , made.Key = to.ID , key
		if err = tx.Put( db.BucketKV , kvRecordKey( to.ID , key ) , &made ); err != nil { return }
		ids.Set( "store" , value.Key , key )
		report.Copied++
	}
	return
}

// exportKV writes each live value as it is kept, one line apiece, soft-deleted
// ones left out as a copy leaves them. The values are held sealed by the
// database layer, so the line carries the plain text and the receiving
// instance seals it again under its own keys when it stores it.
func exportKV( tx *db.Tx , user *User , out *PartWriter ) ( err error ) {
	var write_err error
	err = tx.ForEachPrefix( db.BucketKV , kvPrefix( user.ID ) , func() any { return &KV{} } , func( _ []byte , item any ) bool {
		if found := item.( *KV ); found.Deleted() == false && write_err == nil { write_err = out.Write( found ) }
		return write_err == nil
	} )
	if err == nil { err = write_err }
	return
}

// importKV stores each value as user's, as copyKV does: under its own key, or
// under kvCopyKey's when user already has that key live (the clash rule:
// skip leaves it out, suffix and merge rename). The key limit applies to the
// API, not to a transfer. Source times are kept. A key or value a store
// could never hold is refused as a bad bundle.
func importKV( tx *db.Tx , user *User , in *PartReader , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	taken := map[ string ]bool{}
	err = tx.ForEachPrefix( db.BucketKV , kvPrefix( user.ID ) , func() any { return &KV{} } , func( _ []byte , item any ) bool {
		if found := item.( *KV ); found.Deleted() == false { taken[ found.Key ] = true }
		return true
	} )
	if err != nil { return }
	value := &KV{}
	for in.Next( value ) {
		if ValidKVKey( value.Key ) == false {
			err = BadBundle( "store: " + ErrKVKey.Error() )
			return
		}
		if utf8.ValidString( value.Value ) == false {
			err = BadBundle( "store: " + ErrKVNotText.Error() )
			return
		}
		key := value.Key
		if taken[ key ] {
			report.Clash( key )
			if options.OnNameClash == ClashSkip {
				report.Skipped++
				continue
			}
			key = kvCopyKey( key , options.FromName , func( candidate string ) bool { return taken[ candidate ] } )
		}
		taken[ key ] = true
		made := KV{ UserID: user.ID , Key: key , Value: value.Value , CreatedAt: value.CreatedAt , UpdatedAt: value.UpdatedAt , UpdatedBy: value.UpdatedBy }
		if err = tx.Put( db.BucketKV , kvRecordKey( user.ID , key ) , &made ); err != nil { return }
		ids.Set( "store" , value.Key , key )
		report.Copied++
		value = &KV{}
	}
	return
}

// leftKV removes the account's store when it moved away (AUTH-89): every value
// is the account's alone, deleted ones still inside the restore window too.
func leftKV( tx *db.Tx , user *User ) ( err error ) {
	err = deleteKVForUserTx( tx , user.ID )
	return
}

// kvMirror keeps values in step between two accounts. A record's mirror id
// is its key; the engine compares the value and its times, not the key.
type kvMirror struct{}

func ( kvMirror ) MirrorFields() ( fields MirrorFields ) {
	fields = MirrorFields{ UserField: "user_id" , NameField: "key" ,
		Rename: func( name string , from string , taken func( string ) bool ) string { return kvCopyKey( name , from , taken ) } }
	return
}

func ( kvMirror ) MirrorList( tx *db.Tx , user *User ) ( records map[ string ]MirrorRecord , err error ) {
	records = map[ string ]MirrorRecord{}
	err = tx.ForEachPrefix( db.BucketKV , kvPrefix( user.ID ) , func() any { return &MirrorRecord{} } , func( _ []byte , item any ) bool {
		record := *item.( *MirrorRecord )
		key := ""
		json.Unmarshal( record[ "key" ] , &key )
		if key != "" { records[ key ] = record }
		return true
	} )
	return
}

// MirrorWrite stores record under its key (a new value) or over the value id
// (a copy kept in step), as user's.
func ( kvMirror ) MirrorWrite( tx *db.Tx , user *User , id string , record MirrorRecord , sync *MirrorSync ) ( new_id string , stored MirrorRecord , err error ) {
	new_id = id
	if new_id == "" { json.Unmarshal( record[ "key" ] , &new_id ) }
	if ValidKVKey( new_id ) == false {
		err = ErrMirrorSkip
		return
	}
	stored = cloneRecord( record )
	stored[ "key" ] , _ = json.Marshal( new_id )
	stored[ "user_id" ] , _ = json.Marshal( user.ID )
	err = tx.Put( db.BucketKV , kvRecordKey( user.ID , new_id ) , stored )
	return
}

func ( kvMirror ) MirrorDelete( tx *db.Tx , user *User , record MirrorRecord , sync *MirrorSync ) ( err error ) {
	key := ""
	json.Unmarshal( record[ "key" ] , &key )
	if key == "" { return }
	err = tx.Delete( db.BucketKV , kvRecordKey( user.ID , key ) )
	return
}
