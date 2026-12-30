package models

import (
	binary "encoding/binary"
	hex "encoding/hex"
	errors "errors"
	fmt "fmt"
	log "log"
	slices "slices"
	strings "strings"
	time "time"

	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
)

// The alerts outbox. A write to the store queues its alerts in its own
// transaction, so an alert is saved if and only if the write is, and
// server/alerts sends them afterwards. One row is one alert on one channel,
// under <user id><time><random><channel>: an account's rows are a prefix in
// order of time, and each channel is tried again on its own.

const (
	AlertPending = "pending"
	AlertSent    = "sent"
	AlertFailed  = "failed"
	// AlertSkipped is the one row that says the hourly limit was reached.
	AlertSkipped = "skipped"

	alertRetention  = 7 * 24 * time.Hour
	alertMessageMax = 1024
	alertNewMax     = 500
	alertOldMax     = 200
	// alertGroupKey is how much of a row's key its channels share.
	alertGroupKey = 8 + 8 + 8
)

// alertBackoff is the wait after each failed attempt. An alert is about now,
// so it gives up sooner than a webhook does.
var alertBackoff = []time.Duration{ time.Minute , 5 * time.Minute , 30 * time.Minute }

var ErrAlertLimit = errors.New( "this account has sent the most alerts it may in an hour" )

// AlertRules is config.yaml's alerts section, as the model needs it.
type AlertRules struct {
	Enabled    bool
	MaxPerHour int
}

// CurrentAlertRules is asked at every write: a write may come from a job with
// no request to take it from. The routes set it.
var CurrentAlertRules = func() ( rules AlertRules ) { return AlertRules{ Enabled: true , MaxPerHour: 60 } }

// OnAlertQueued is called once a transaction that queued alerts has
// committed. main.go sets it to wake the sender.
var OnAlertQueued = func() {}

// Alert is one alert on its way to one channel. Body holds the value only
// until the row is finished with.
type Alert struct {
	ID            string     `json:"id"`
	UserID        uint64     `json:"user_id"`
	WatchID       string     `json:"watch_id,omitempty"`
	Title         string     `json:"title"`
	Key           string     `json:"key,omitempty"`
	Event         string     `json:"event"`
	Channel       string     `json:"channel,omitempty"`
	Urgency       string     `json:"urgency"`
	Body          string     `json:"body,omitempty"`
	Status        string     `json:"status"`
	Attempts      int        `json:"attempts"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	LastStatus    int        `json:"last_status,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
}

func newAlertItem() any { return &Alert{} }

func alertKeyTime( key []byte ) ( at time.Time ) {
	if len( key ) < alertGroupKey { return }
	at = time.Unix( 0 , int64( binary.BigEndian.Uint64( key[ 8:16 ] ) ) )
	return
}

// queueAlertTx writes alert once per channel. over says the hourly limit
// stopped it; the first time in an hour that leaves a row saying so.
func queueAlertTx( tx *db.Tx , alert Alert , channels []string , limit int ) ( over bool , err error ) {
	now := time.Now().UTC()
	group := encryption.Uint64ToBytes( alert.UserID )
	group = append( group , encryption.Uint64ToBytes( uint64( now.UnixNano() ) )... )
	group = append( group , encryption.GenerateRandomBytes( 8 )... )

	recent , noted := map[string]bool{} , false
	for _ , key := range tx.KeysWithPrefix( db.BucketAlerts , kvPrefix( alert.UserID ) ) {
		if now.Sub( alertKeyTime( key ) ) >= time.Hour { continue }
		if strings.HasSuffix( string( key ) , AlertSkipped ) {
			noted = true
			continue
		}
		recent[ string( key[ :alertGroupKey ] ) ] = true
	}
	alert.CreatedAt , alert.NextAttemptAt , alert.Status = now , now , AlertPending
	put := func( suffix string ) {
		key := append( slices.Clone( group ) , suffix... )
		alert.ID = hex.EncodeToString( key )
		err = tx.Put( db.BucketAlerts , key , &alert )
	}
	if len( recent ) >= limit {
		over = true
		if noted { return }
		alert.Status , alert.FinishedAt , alert.Body = AlertSkipped , &now , ""
		alert.LastError = fmt.Sprintf( "the limit of %d alerts an hour was reached; others may have been skipped after this one" , limit )
		put( AlertSkipped )
		return
	}
	if len( channels ) == 0 {
		alert.Status , alert.FinishedAt , alert.Body = AlertFailed , &now , ""
		alert.LastError = "no Pushover or iPB key is set up for this account"
		put( "none" )
		return
	}
	for _ , channel := range channels {
		alert.Channel = channel
		if put( channel ); err != nil { return }
	}
	tx.OnCommit( func() { OnAlertQueued() } )
	return
}

// channelsTx is where a watch's alerts go: what it names, or every channel
// the account has a key for.
func channelsTx( tx *db.Tx , user_id uint64 , named []string ) ( channels []string , err error ) {
	channels = named
	if len( named ) > 0 { return }
	settings , err := alertSettingsTx( tx , user_id )
	if err != nil { return }
	if settings.PushoverUser != "" { channels = append( channels , ChannelPushover ) }
	if settings.IPBUser != "" { channels = append( channels , ChannelIPB ) }
	return
}

// fireTx queues one alert of a watch and notes on the watch that it did.
func ( watch *Watch ) fireTx( tx *db.Tx , event string , key string , body string , rules AlertRules ) ( err error ) {
	now := time.Now().UTC()
	cooldown := time.Duration( watch.CooldownMinutes ) * time.Minute
	if last , sent := watch.LastSent[ event ]; sent && now.Sub( last ) < cooldown { return }
	channels , err := channelsTx( tx , watch.UserID , watch.Channels )
	if err != nil { return }
	over , err := queueAlertTx( tx , Alert{ UserID: watch.UserID , WatchID: watch.ID , Title: watch.Name , Key: key , Event: event , Urgency: watch.Urgency , Body: body } , channels , rules.MaxPerHour )
	if err != nil || over { return }
	if watch.LastSent == nil { watch.LastSent = map[string]time.Time{} }
	watch.LastSent[ event ] , watch.LastAlertAt = now , now
	err = tx.Put( db.BucketWatches , []byte( watch.ID ) , watch )
	return
}

// activeWatchesTx is the account's watches that cover key and are on. One
// that does not pass the rules, from a bundle made by hand, is passed over: a
// watch never stops a write.
func activeWatchesTx( tx *db.Tx , user_id uint64 , key string ) ( active []*Watch , err error ) {
	watches , err := watchesOfTx( tx , user_id )
	if err != nil { return }
	for _ , watch := range watches {
		if watch.Enabled == false || watch.covers( key ) == false { continue }
		if check_err := watch.Check(); check_err != nil {
			log.Printf( "[alerts] watch %s is not valid and was passed over: %v" , watch.ID , check_err )
			continue
		}
		active = append( active , watch )
	}
	return
}

func liveKV( kv *KV ) ( live *KV ) {
	if kv != nil && kv.Deleted() == false { live = kv }
	return
}

// kvAlertsTx queues the alerts of one change to a value, in that change's own
// transaction. Every way a value changes comes through here: old and next are
// the record before and after, nil or deleted for not there. An account copy
// or import does not call it.
func kvAlertsTx( tx *db.Tx , old *KV , next *KV ) ( err error ) {
	old , next = liveKV( old ) , liveKV( next )
	rules := CurrentAlertRules()
	if rules.Enabled == false || ( old == nil && next == nil ) { return }
	if next == nil {
		err = kvDeletedAlertsTx( tx , old , rules )
		return
	}
	watches , err := activeWatchesTx( tx , next.UserID , next.Key )
	if err != nil || len( watches ) == 0 { return }
	write := newKVWrite( old , next )
	for _ , watch := range watches {
		event := watch.eventFor( write )
		if event == "" { continue }
		if err = watch.fireTx( tx , event , next.Key , writeBody( &watch.WatchSpec , event , old , next , write ) , rules ); err != nil { return }
	}
	return
}

func kvDeletedAlertsTx( tx *db.Tx , old *KV , rules AlertRules ) ( err error ) {
	watches , err := activeWatchesTx( tx , old.UserID , old.Key )
	if err != nil { return }
	for _ , watch := range watches {
		if watch.wants( WatchQuiet ) && old.UpdatedAt.After( watch.ArmedAt ) {
			// The record goes in the purge, and its time with it.
			watch.ArmedAt = old.UpdatedAt
			if err = tx.Put( db.BucketWatches , []byte( watch.ID ) , watch ); err != nil { return }
		}
		if watch.wants( WatchDelete ) == false { continue }
		body := old.Key + " was deleted"
		if watch.HideValue == false { body += "\nWas: " + shownValue( old.Value , alertNewMax ) }
		if err = watch.fireTx( tx , WatchDelete , old.Key , body , rules ); err != nil { return }
	}
	return
}

// QueueQuietAlerts tells of every watched key that has gone without a write
// for as long as its watch allows. The alerts job calls it.
func QueueQuietAlerts( store *db.Store , now time.Time ) ( err error ) {
	rules := CurrentAlertRules()
	if rules.Enabled == false { return }
	due := func( tx *db.Tx ) ( watches []*Watch , since []time.Time , err error ) {
		err = tx.ForEach( db.BucketWatches , newWatchItem , func( _ []byte , item any ) bool {
			watch := item.( *Watch )
			if watch.Deleted() || watch.Enabled == false || watch.wants( WatchQuiet ) == false || watch.Check() != nil { return true }
			last , kv := watch.ArmedAt , &KV{}
			if tx.Get( db.BucketKV , kvRecordKey( watch.UserID , watch.Key ) , kv ) == nil && kv.UpdatedAt.After( last ) { last = kv.UpdatedAt }
			if last.After( watch.QuietSentFor ) == false || now.Sub( last ) < time.Duration( watch.QuietMinutes ) * time.Minute { return true }
			watches , since = append( watches , watch ) , append( since , last )
			return true
		} )
		return
	}
	// Looked at first without holding up any writer: most runs find nothing.
	found := 0
	err = store.Read( func( tx *db.Tx ) ( tx_err error ) {
		watches , _ , tx_err := due( tx )
		found = len( watches )
		return
	} )
	if err != nil || found == 0 { return }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		watches , since , tx_err := due( tx )
		if tx_err != nil { return }
		for index , watch := range watches {
			watch.QuietSentFor = since[ index ]
			if tx_err = tx.Put( db.BucketWatches , []byte( watch.ID ) , watch ); tx_err != nil { return }
			body := fmt.Sprintf( "%s has not been written for %s\nLast: %s UTC" , watch.Key , quietText( watch.QuietMinutes ) , since[ index ].UTC().Format( "2006-01-02 15:04" ) )
			if tx_err = watch.fireTx( tx , WatchQuiet , watch.Key , body , rules ); tx_err != nil { return }
		}
		return
	} )
	return
}

// QueueTestAlert sends a test to one channel, or for a watch to wherever its
// alerts go.
func QueueTestAlert( store *db.Store , user_id uint64 , channel string , watch *Watch ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		alert := Alert{ UserID: user_id , Title: "Test alert" , Event: AlertTest , Urgency: UrgencyNormal , Body: "Alerts from your store reach you here." }
		channels := []string{ channel }
		if watch != nil {
			alert.WatchID , alert.Title , alert.Key , alert.Urgency = watch.ID , watch.Name , watch.Key , watch.Urgency
			alert.Body = "A test of the watch on " + watch.Key
			if channels , tx_err = channelsTx( tx , user_id , watch.Channels ); tx_err != nil { return }
		}
		over , tx_err := queueAlertTx( tx , alert , channels , CurrentAlertRules().MaxPerHour )
		if tx_err == nil && over { tx_err = ErrAlertLimit }
		return
	} )
	return
}

// ---------------------------------------------------------------------------
// What an alert says
// ---------------------------------------------------------------------------

var writeWords = map[string]string{
	WatchStart: "now matches" , WatchStop: "no longer matches" , WatchCreate: "was created" ,
	WatchChange: "changed" , WatchWrite: "was written" ,
}

func writeBody( spec *WatchSpec , event string , old *KV , next *KV , write *kvWrite ) ( body string ) {
	body = next.Key + " " + writeWords[ event ]
	if next.UpdatedBy != "" { body += " (by " + next.UpdatedBy + ")" }
	if spec.HideValue { return }
	if spec.AddedOnly && write.added != nil {
		body += "\nAdded: " + shownValue( write.added.text , alertNewMax )
		return
	}
	body += "\nNow: " + shownValue( next.Value , alertNewMax )
	if old != nil && old.Value != next.Value { body += "\nWas: " + shownValue( old.Value , alertOldMax ) }
	return
}

func shownValue( value string , limit int ) ( text string ) {
	text = strings.TrimSpace( value )
	if text == "" { text = "(empty)" }
	text = CutText( text , limit )
	return
}

// CutText is text in at most limit characters, ending in "..." when cut.
func CutText( text string , limit int ) ( result string ) {
	result = text
	if len( text ) <= limit { return }
	if runes := []rune( text ); len( runes ) > limit { result = string( runes[ :limit - 3 ] ) + "..." }
	return
}

func quietText( minutes int ) ( text string ) {
	unit , count := "minute" , minutes
	switch {
	case minutes % ( 24 * 60 ) == 0:
		unit , count = "day" , minutes / ( 24 * 60 )
	case minutes % 60 == 0:
		unit , count = "hour" , minutes / 60
	}
	text = fmt.Sprintf( "%d %s" , count , unit )
	if count != 1 { text += "s" }
	return
}

// ---------------------------------------------------------------------------
// The sender's side
// ---------------------------------------------------------------------------

// DueAlerts is what to send now, oldest first, at most limit of them.
func DueAlerts( store *db.Store , now time.Time , limit int ) ( due []*Alert , err error ) {
	err = store.ForEach( db.BucketAlerts , newAlertItem , func( _ []byte , item any ) bool {
		if alert := item.( *Alert ); alert.Status == AlertPending && alert.NextAttemptAt.After( now ) == false { due = append( due , alert ) }
		return true
	} )
	slices.SortStableFunc( due , func( a *Alert , b *Alert ) int { return a.CreatedAt.Compare( b.CreatedAt ) } )
	if len( due ) > limit { due = due[ :limit ] }
	return
}

// RecordAlertAttempt notes how a send went, as RecordWebhookAttempt does. An
// alert whose account was deleted meanwhile is gone, which is no error.
func RecordAlertAttempt( store *db.Store , alert_id string , status int , failure string , retry bool ) ( err error ) {
	key , err := hex.DecodeString( alert_id )
	if err != nil { return }
	err = store.UpdateValue( db.BucketAlerts , key , newAlertItem , func( item any ) error {
		alert , now := item.( *Alert ) , time.Now().UTC()
		alert.Attempts++
		alert.LastStatus , alert.LastError = status , CutText( failure , 300 )
		switch {
		case failure == "":
			alert.Status , alert.FinishedAt , alert.Body = AlertSent , &now , ""
		case retry && alert.Attempts <= len( alertBackoff ):
			alert.NextAttemptAt = now.Add( alertBackoff[ alert.Attempts - 1 ] )
		default:
			alert.Status , alert.FinishedAt , alert.Body = AlertFailed , &now , ""
		}
		return nil
	} )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	return
}

// ListAlerts is an account's recent alerts, newest first.
func ListAlerts( store *db.Store , user_id uint64 ) ( alerts []*Alert , err error ) {
	alerts = []*Alert{}
	err = store.ForEachPrefix( db.BucketAlerts , kvPrefix( user_id ) , newAlertItem , func( _ []byte , item any ) bool {
		alerts = append( alerts , item.( *Alert ) )
		return true
	} )
	slices.Reverse( alerts )
	return
}

// PurgeAlerts drops alerts finished longer than alertRetention ago and
// watches deleted past RestoreWindow.
func PurgeAlerts( store *db.Store ) ( removed int , err error ) {
	cutoff := time.Now().UTC().Add( -alertRetention )
	alerts , alerts_err := store.DeleteWhere( db.BucketAlerts , newAlertItem , func( _ []byte , item any ) bool {
		finished := item.( *Alert ).FinishedAt
		return finished != nil && finished.Before( cutoff )
	} )
	watches , watches_err := store.DeleteWhere( db.BucketWatches , newWatchItem , func( _ []byte , item any ) bool { return item.( *Watch ).deletedLongAgo() } )
	removed , err = alerts + watches , errors.Join( alerts_err , watches_err )
	return
}

// deleteAlertsForUserTx is DeleteUser's: watches, alerts and keys all go.
func deleteAlertsForUserTx( tx *db.Tx , user_id uint64 ) ( err error ) {
	if _ , err = tx.DeleteWhere( db.BucketWatches , newWatchItem , func( _ []byte , item any ) bool { return item.( *Watch ).UserID == user_id } ); err != nil { return }
	if _ , err = tx.DeletePrefix( db.BucketAlerts , kvPrefix( user_id ) ); err != nil { return }
	err = tx.Delete( db.BucketAlertSettings , encryption.Uint64ToBytes( user_id ) )
	return
}
