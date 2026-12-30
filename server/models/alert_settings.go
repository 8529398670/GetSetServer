package models

import (
	errors "errors"
	regexp "regexp"
	strings "strings"

	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
)

// Where alerts go. The owner sets the Pushover app token and the iPB server
// for everyone, kept in control.db; each account adds its own user keys, and
// may use app tokens of its own instead of the owner's. Every one is sealed
// on its own (rekey.go), and no route gives one back.

var ErrAlertCode = errors.New( "a key or token is at most 200 characters, with no spaces" )

// serverAlertsKey is the owner's row. An account's key is 8 bytes, this is not.
var serverAlertsKey = []byte( "server" )

var alertCodeRule = regexp.MustCompile( `^[!-~]{0,200}$` )

// AlertSettings is one account's row, or the owner's: only that one has an
// iPB address, and only accounts have user keys. Stored, the codes are sealed.
type AlertSettings struct {
	PushoverUser  string `json:"pushover_user,omitempty"`
	PushoverToken string `json:"pushover_token,omitempty"`
	IPBURL        string `json:"ipb_url,omitempty"`
	IPBUser       string `json:"ipb_user,omitempty"`
	IPBToken      string `json:"ipb_token,omitempty"`
}

func init() {
	RegisterUserDataNotCopied( "alert_keys" , "the Pushover and iPB keys lead to one person's phone" )
}

func ( settings *AlertSettings ) codes() ( codes []*string ) {
	codes = []*string{ &settings.PushoverUser , &settings.PushoverToken , &settings.IPBUser , &settings.IPBToken }
	return
}

func alertSettingsKey( user_id uint64 ) ( key []byte ) {
	key = serverAlertsKey
	if user_id != 0 { key = encryption.Uint64ToBytes( user_id ) }
	return
}

// alertSettingsTx is the row as stored, still sealed; blank when never set.
func alertSettingsTx( tx *db.Tx , user_id uint64 ) ( settings *AlertSettings , err error ) {
	settings = &AlertSettings{}
	err = tx.Get( db.BucketAlertSettings , alertSettingsKey( user_id ) , settings )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	return
}

func ( settings *AlertSettings ) open( root string ) ( err error ) {
	for _ , code := range settings.codes() {
		if *code == "" { continue }
		if *code , err = encryption.ChaChaDecryptBase64String( encryption.SubKey( root , encryption.PurposeAlerts ) , *code ); err != nil { return }
	}
	return
}

// GetAlertSettings is an account's keys in the clear, for the sender.
func GetAlertSettings( store *db.Store , user_id uint64 ) ( settings *AlertSettings , err error ) {
	err = store.Read( func( tx *db.Tx ) ( tx_err error ) {
		settings , tx_err = alertSettingsTx( tx , user_id )
		return
	} )
	if err == nil { err = settings.open( store.Root() ) }
	return
}

// GetServerAlertSettings is the owner's part, from control.db.
func GetServerAlertSettings( control *db.Store ) ( settings *AlertSettings , err error ) {
	settings , err = GetAlertSettings( control , 0 )
	return
}

// ChangeAlertSettings edits an account's row in one transaction: mutate gets
// the codes in the clear, and they are sealed again after it.
func ChangeAlertSettings( store *db.Store , user_id uint64 , mutate func( settings *AlertSettings ) error ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		settings , tx_err := alertSettingsTx( tx , user_id )
		if tx_err != nil { return }
		if tx_err = settings.open( store.Root() ); tx_err != nil { return }
		if tx_err = mutate( settings ); tx_err != nil { return }
		for _ , code := range settings.codes() {
			*code = strings.TrimSpace( *code )
			if alertCodeRule.MatchString( *code ) == false {
				tx_err = ErrAlertCode
				return
			}
			if *code == "" { continue }
			if *code , tx_err = encryption.ChaChaEncryptString( encryption.SubKey( store.Root() , encryption.PurposeAlerts ) , *code ); tx_err != nil { return }
		}
		tx_err = tx.Put( db.BucketAlertSettings , alertSettingsKey( user_id ) , settings )
		return
	} )
	return
}

// ChangeServerAlertSettings is ChangeAlertSettings for the owner's part.
func ChangeServerAlertSettings( control *db.Store , mutate func( settings *AlertSettings ) error ) ( err error ) {
	err = ChangeAlertSettings( control , 0 , mutate )
	return
}
