package models

import (
	json "encoding/json"
	errors "errors"
	fmt "fmt"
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
	ErrKVFind     = errors.New( "find is the text to look for, and may not be empty" )
	ErrKVNoMatch  = errors.New( "the value does not contain that text" )
)

// KVConflict refuses a write that named the revision it read (expect) when
// the value is at another one now. Revision is that one, 0 for no such key.
type KVConflict struct {
	Revision uint64
}

func ( conflict *KVConflict ) Error() ( text string ) {
	text = fmt.Sprintf( "the value has changed since it was read: it is at revision %d now" , conflict.Revision )
	if conflict.Revision == 0 { text = "there is no value under that key now" }
	return
}

// KVManyMatches refuses a replace of one match when the text is there more
// than once.
type KVManyMatches struct {
	Count int
}

func ( many *KVManyMatches ) Error() ( text string ) {
	text = fmt.Sprintf( "the value contains that text %d times: give more of it, or set all to replace every one" , many.Count )
	return
}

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
	// Revision changes with every write and is never used twice in one
	// database, so a key deleted and set again cannot pass for the one it
	// was. 0 is a value stored before revisions: read CurrentRevision.
	Revision uint64 `json:"revision,omitempty"`
	// Appended says the last write was an append. A run of them keeps one
	// version, see keepKVVersionTx.
	Appended bool `json:"appended,omitempty"`
	// Pushed says the last write was a push to a list (kv_list.go). A run of
	// them keeps one version too, while no item is dropped.
	Pushed bool `json:"pushed,omitempty"`
	SoftDelete
	// pushed is the item of the push being written, for the watches. It is
	// not stored.
	pushed *string
}

// CurrentRevision is the value's revision: 1 for one stored before there were
// revisions, as nextKVRevisionTx starts at 2. 0 always means no such key.
func ( kv *KV ) CurrentRevision() ( revision uint64 ) {
	revision = max( kv.Revision , 1 )
	return
}

func nextKVRevisionTx( tx *db.Tx ) ( revision uint64 , err error ) {
	sequence , err := tx.NextSequence( db.BucketKV )
	revision = sequence + 1
	return
}

// KVLimits are the kv section of config.yaml, as the model needs them.
type KVLimits struct {
	MaxValueBytes     int
	MaxKeysPerAccount int
	// MaxVersionsPerKey is how many earlier values a key keeps; 0 is none.
	MaxVersionsPerKey int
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
// expect is the revision the caller read, see KVConflict; nil saves whatever
// is there.
func SetKV( store *db.Store , user_id uint64 , key string , value []byte , by string , limits KVLimits , expect *uint64 ) ( kv *KV , created bool , err error ) {
	if err = CheckKVValue( value , limits ); err != nil { return }
	kv , created , err = writeKV( store , user_id , key , by , limits , expect , func( _ *db.Tx , _ *KV ) ( next kvEdit , edit_err error ) {
		next.value = string( value )
		return
	} )
	return
}

// AppendKV adds text to the end of the value under key, exactly as given,
// creating the key when it is not there. The size limit is the whole value's.
func AppendKV( store *db.Store , user_id uint64 , key string , text []byte , by string , limits KVLimits , expect *uint64 ) ( kv *KV , created bool , err error ) {
	if err = CheckKVValue( text , limits ); err != nil { return }
	kv , created , err = writeKV( store , user_id , key , by , limits , expect , func( _ *db.Tx , current *KV ) ( next kvEdit , edit_err error ) {
		next.appended = true
		if current != nil { next.value = current.Value }
		if len( next.value ) + len( text ) > limits.MaxValueBytes {
			edit_err = ErrKVTooBig
			return
		}
		next.value += string( text )
		return
	} )
	return
}

// ReplaceKV puts replacement where find is in the value under key: exact
// text, not a pattern. More than one match is refused with KVManyMatches
// unless all is set, none with ErrKVNoMatch.
func ReplaceKV( store *db.Store , user_id uint64 , key string , find string , replacement string , all bool , by string , limits KVLimits , expect *uint64 ) ( kv *KV , replaced int , err error ) {
	if find == "" {
		err = ErrKVFind
		return
	}
	if utf8.ValidString( find ) == false || utf8.ValidString( replacement ) == false {
		err = ErrKVNotText
		return
	}
	kv , _ , err = writeKV( store , user_id , key , by , limits , expect , func( _ *db.Tx , current *KV ) ( next kvEdit , edit_err error ) {
		if current == nil {
			edit_err = ErrKVNotFound
			return
		}
		replaced = strings.Count( current.Value , find )
		switch {
		case replaced == 0:
			edit_err = ErrKVNoMatch
		case replaced > 1 && all == false:
			edit_err = &KVManyMatches{ Count: replaced }
		// Measured before it is built: a short find and a long replacement
		// could otherwise ask for far more memory than any value may take.
		case len( current.Value ) + replaced * ( len( replacement ) - len( find ) ) > limits.MaxValueBytes:
			edit_err = ErrKVTooBig
		default:
			next.value = strings.ReplaceAll( current.Value , find , replacement )
		}
		return
	} )
	if err != nil { replaced = 0 }
	return
}

// kvEdit is what an edit makes of a value: the new text, and whether it was
// an append or a push (then pushed is the item).
type kvEdit struct {
	value    string
	appended bool
	pushed   *string
}

// writeKV is every write through the API, in one transaction: it hands edit
// the live value (nil when there is none) and stores what edit answers,
// keeping the value it replaces as a version (kv_history.go).
func writeKV( store *db.Store , user_id uint64 , key string , by string , limits KVLimits , expect *uint64 , edit func( tx *db.Tx , current *KV ) ( next kvEdit , err error ) ) ( kv *KV , created bool , err error ) {
	if ValidKVKey( key ) == false {
		err = ErrKVKey
		return
	}
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		record_key := kvRecordKey( user_id , key )
		now := time.Now().UTC()
		existing := &KV{}
		get_err := tx.Get( db.BucketKV , record_key , existing )
		if errors.Is( get_err , db.ErrNotFound ) {
			existing = nil
		} else if get_err != nil {
			tx_err = get_err
			return
		}
		var current *KV
		if existing != nil && existing.Deleted() == false { current = existing }
		if expect != nil {
			now_at := uint64( 0 )
			if current != nil { now_at = current.CurrentRevision() }
			if now_at != *expect {
				tx_err = &KVConflict{ Revision: now_at }
				return
			}
		}
		next , tx_err := edit( tx , current )
		if tx_err != nil { return }
		made := &KV{ UserID: user_id , Key: key , Value: next.value , CreatedAt: now , UpdatedAt: now , UpdatedBy: by , Appended: next.appended , Pushed: next.pushed != nil , pushed: next.pushed }
		if current != nil {
			made.CreatedAt = current.CreatedAt
		} else {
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
			created = true
		}
		if tx_err = keepKVVersionTx( tx , existing , made , limits.MaxVersionsPerKey ); tx_err != nil { return }
		if made.Revision , tx_err = nextKVRevisionTx( tx ); tx_err != nil { return }
		kv = made
		if tx_err = tx.Put( db.BucketKV , record_key , made ); tx_err != nil { return }
		tx_err = kvAlertsTx( tx , current , made )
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
	err = changeKV( store , user_id , key , func( found *KV ) ( mutate_err error ) {
		if found.markDeleted( user_id ) == false { mutate_err = ErrKVNotFound }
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
	err = changeKV( store , user_id , key , func( found *KV ) ( mutate_err error ) {
		mutate_err = found.unmarkDeleted( user_id , false , 0 )
		kv = found
		return
	} )
	if errors.Is( err , db.ErrNotFound ) { err = ErrRestoreGone }
	if err != nil { kv = nil }
	return
}

// changeKV edits a stored record, deleted or not, and queues the alerts of it
// (alert.go) in the same transaction.
func changeKV( store *db.Store , user_id uint64 , key string , mutate func( found *KV ) error ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		record_key , found := kvRecordKey( user_id , key ) , &KV{}
		if tx_err = tx.Get( db.BucketKV , record_key , found ); tx_err != nil { return }
		before := *found
		if tx_err = mutate( found ); tx_err != nil { return }
		if tx_err = tx.Put( db.BucketKV , record_key , found ); tx_err != nil { return }
		tx_err = kvAlertsTx( tx , &before , found )
		return
	} )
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

// PurgeDeletedKV removes values deleted longer ago than RestoreWindow, and
// their versions. The
// purge job calls it.
func PurgeDeletedKV( store *db.Store ) ( removed int , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		doomed := []*KV{}
		tx_err = tx.ForEach( db.BucketKV , func() any { return &KV{} } , func( _ []byte , item any ) bool {
			if found := item.( *KV ); found.deletedLongAgo() { doomed = append( doomed , found ) }
			return true
		} )
		if tx_err != nil { return }
		for _ , found := range doomed {
			if tx_err = tx.Delete( db.BucketKV , kvRecordKey( found.UserID , found.Key ) ); tx_err != nil { return }
			if tx_err = deleteKVHistoryTx( tx , found.UserID , found.Key ); tx_err != nil { return }
		}
		removed = len( doomed )
		return
	} )
	if err != nil { removed = 0 }
	return
}

// deleteKVForUserTx is DeleteUser's: an account's values go with it.
func deleteKVForUserTx( tx *db.Tx , user_id uint64 ) ( err error ) {
	if _ , err = tx.DeletePrefix( db.BucketKV , kvPrefix( user_id ) ); err != nil { return }
	_ , err = tx.DeletePrefix( db.BucketKVHistory , kvPrefix( user_id ) )
	return
}

// The store's values are one person's, so a copy (user_data.go) and a mirror
// (mirror.go) take them along as the part "store". A value's identity is its
// key inside the account, not a sequence id, so the part is the app's own
// rather than RegisterUserDataRecords: a copy is stored under
// <target user id><key>, where GetKV finds it. A key the target already has
// is a clash; "merge" is "suffix" here, as a value has no items to merge.
// The kv.max_keys_per_account limit applies to writes through the API, not
// to a copy or a mirror. Earlier versions stay behind: only the value as it
// is now goes along, under a revision of the target's own.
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
		if made.Revision , err = nextKVRevisionTx( tx ); err != nil { return }
		// Only a deleted value can be in the way, and its versions are not
		// the copy's.
		if err = deleteKVHistoryTx( tx , to.ID , key ); err != nil { return }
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
		if made.Revision , err = nextKVRevisionTx( tx ); err != nil { return }
		if err = deleteKVHistoryTx( tx , user.ID , key ); err != nil { return }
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
	existing , next := &KV{} , &KV{}
	get_err := tx.Get( db.BucketKV , kvRecordKey( user.ID , new_id ) , existing )
	if errors.Is( get_err , db.ErrNotFound ) {
		existing = nil
	} else if get_err != nil {
		err = get_err
		return
	}
	encoded , _ := json.Marshal( stored )
	if err = json.Unmarshal( encoded , next ); err != nil { return }
	if err = keepKVVersionTx( tx , existing , next , KVMirrorVersions() ); err != nil { return }
	revision , err := nextKVRevisionTx( tx )
	if err != nil { return }
	stored[ "revision" ] , _ = json.Marshal( revision )
	if err = tx.Put( db.BucketKV , kvRecordKey( user.ID , new_id ) , stored ); err != nil { return }
	err = kvAlertsTx( tx , existing , next )
	return
}

func ( kvMirror ) MirrorDelete( tx *db.Tx , user *User , record MirrorRecord , sync *MirrorSync ) ( err error ) {
	key := ""
	json.Unmarshal( record[ "key" ] , &key )
	if key == "" { return }
	existing := &KV{}
	if tx.Get( db.BucketKV , kvRecordKey( user.ID , key ) , existing ) != nil { existing = nil }
	if err = tx.Delete( db.BucketKV , kvRecordKey( user.ID , key ) ); err != nil { return }
	if err = deleteKVHistoryTx( tx , user.ID , key ); err != nil { return }
	err = kvAlertsTx( tx , existing , nil )
	return
}
