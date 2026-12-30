package models

import (
	errors "errors"
	fmt "fmt"
	reflect "reflect"
	regexp "regexp"
	slices "slices"
	sort "sort"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
)

// Watches: what an account wants to hear about in its own store. A watch
// names a key (or every key with a prefix), may have conditions on the value,
// and says which events alert. watch_match.go decides, alert.go queues what
// is sent, and server/alerts sends it.

// The events a watch can alert on. A write that is several of them at once
// sends one alert, for the first in this order.
const (
	WatchStart  = "start"  // the value matches the conditions and did not before
	WatchStop   = "stop"   // the value matched the conditions and does not now
	WatchCreate = "create" // the key was not there before
	WatchChange = "change" // the value is not what it was
	WatchWrite  = "write"  // any write, the same value again too
	WatchDelete = "delete" // the key was deleted
	WatchQuiet  = "quiet"  // nothing was written for QuietMinutes
	// AlertTest is a test alert's event. No watch asks for it.
	AlertTest = "test"
)

// The operators of a condition.
const (
	OpEquals     = "equals"
	OpContains   = "contains"
	OpStartsWith = "starts_with"
	OpEndsWith   = "ends_with"
	OpMatches    = "matches"
	OpAbove      = "gt"
	OpAtLeast    = "gte"
	OpBelow      = "lt"
	OpAtMost     = "lte"
	OpBetween    = "between"
	OpExists     = "exists"
)

const (
	ChannelPushover = "pushover"
	ChannelIPB      = "ipb"

	UrgencyQuiet     = "quiet"
	UrgencyNormal    = "normal"
	UrgencyHigh      = "high"
	UrgencyEmergency = "emergency"

	watchNameMax       = 80
	watchConditionsMax = 10
	watchFieldMax      = 200
	watchTextMax       = 1000
	watchPatternMax    = 200
	watchMinutesMax    = 60 * 24 * 366
)

var (
	watchEvents    = []string{ WatchStart , WatchStop , WatchCreate , WatchChange , WatchWrite , WatchDelete , WatchQuiet }
	watchOps       = []string{ OpEquals , OpContains , OpStartsWith , OpEndsWith , OpMatches , OpAbove , OpAtLeast , OpBelow , OpAtMost , OpBetween , OpExists }
	alertChannels  = []string{ ChannelPushover , ChannelIPB }
	alertUrgencies = []string{ UrgencyQuiet , UrgencyNormal , UrgencyHigh , UrgencyEmergency }
)

var (
	ErrWatchNotFound = errors.New( "no such watch" )
	ErrWatchLimit    = errors.New( "this account already has the most watches it may keep" )
	ErrWatchChanged  = errors.New( "the watch was changed somewhere else in the meantime" )
)

// WatchError is what is wrong with a watch, worded for the person who made it.
type WatchError struct {
	Text string
}

func ( bad *WatchError ) Error() ( text string ) { text = bad.Text; return }

func badWatch( format string , values ...any ) ( err error ) {
	err = &WatchError{ Text: fmt.Sprintf( format , values... ) }
	return
}

// WatchCondition is one test of a value. One that cannot be asked -- the
// field is not there, or a number is wanted and the text is not one -- is
// false whatever Not says: "not above 80" is a statement about a number.
type WatchCondition struct {
	Field string `json:"field,omitempty" jsonschema:"maxLength=200" jsonschema_description:"Look at this field of a JSON value, dotted: sensors.0.temp. Left out: the whole value."`
	Op    string `json:"op" jsonschema:"enum=equals,enum=contains,enum=starts_with,enum=ends_with,enum=matches,enum=gt,enum=gte,enum=lt,enum=lte,enum=between,enum=exists" jsonschema_description:"matches takes an RE2 pattern and reads the first 64 KiB. gt, gte, lt, lte and between compare numbers. exists asks whether field is there." error:"op is not a known operator"`
	Value string `json:"value,omitempty" jsonschema:"maxLength=1000" jsonschema_description:"What to compare with, as text, numbers too. The low end for between."`
	High  string `json:"high,omitempty" jsonschema:"maxLength=1000" jsonschema_description:"The high end, for between only. Both ends count as inside."`
	Not   bool   `json:"not,omitempty" jsonschema_description:"Turn it around. A field that is not there, or text where a number is wanted, still never matches."`
}

// WatchSpec is the part of a watch a person sets.
type WatchSpec struct {
	Name   string `json:"name" jsonschema:"minLength=1,maxLength=80" jsonschema_description:"The alert's title." error:"name must be 1-80 characters"`
	Key    string `json:"key" jsonschema:"minLength=1,maxLength=200" jsonschema_description:"The key to watch, or with prefix true, the start of the keys to watch." error:"a key is 1-200 characters of letters, digits and . _ ~ : @ -"`
	Prefix bool   `json:"prefix,omitempty" jsonschema_description:"Watch every key that starts with key."`

	Conditions []WatchCondition `json:"conditions,omitempty" jsonschema:"maxItems=10" jsonschema_description:"Tests of the value. They filter write, change and create, and are what start and stop go by."`
	Any        bool             `json:"any,omitempty" jsonschema_description:"One condition is enough. Left out, all of them must hold."`
	AddedOnly  bool             `json:"added_only,omitempty" jsonschema_description:"On an append or a push, test only the text that was added. Not with start or stop."`

	On           []string `json:"on,omitempty" jsonschema:"maxItems=7" jsonschema_description:"When to alert, any of: start (begins to match the conditions), stop (no longer matches), create, change (a different value), write (every write), delete, quiet (nothing written for quiet_minutes). Left out: start with conditions, change without."`
	QuietMinutes int      `json:"quiet_minutes,omitempty" jsonschema:"minimum=0,maximum=527040" jsonschema_description:"For quiet: how many minutes without a write. One key only, not a prefix."`

	Channels        []string `json:"channels,omitempty" jsonschema:"maxItems=2" jsonschema_description:"pushover, ipb or both. Left out: every one the account has set up."`
	Urgency         string   `json:"urgency,omitempty" jsonschema:"enum=quiet,enum=normal,enum=high,enum=emergency" jsonschema_description:"emergency repeats until it is acknowledged, for up to an hour. Default normal." error:"urgency must be quiet, normal, high or emergency"`
	HideValue       bool     `json:"hide_value,omitempty" jsonschema_description:"Leave the value out of the alert."`
	CooldownMinutes int      `json:"cooldown_minutes,omitempty" jsonschema:"minimum=0,maximum=527040" jsonschema_description:"After an alert, how long to say nothing more about the same event. Default 0."`
}

// Watch is one stored watch. What is outside WatchSpec is the server's own.
type Watch struct {
	ID     string `json:"id"`
	UserID uint64 `json:"user_id"`
	WatchSpec
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	// ArmedAt is where quiet counts from when nothing was written since: when
	// the watch was made, switched on or pointed elsewhere, or the last write
	// of a key that was then deleted.
	ArmedAt time.Time `json:"armed_at"`
	// QuietSentFor is the write the last quiet alert was about, so each
	// silence is told once.
	QuietSentFor time.Time `json:"quiet_sent_for,omitzero"`
	// LastSent is when each event last alerted, for the cooldown. Editing the
	// watch or switching it on starts it over.
	LastSent map[string]time.Time `json:"last_sent,omitempty"`
	// LastAlertAt is when the watch last alerted about anything.
	LastAlertAt time.Time `json:"last_alert_at,omitzero"`
	SoftDelete
}

func ( spec *WatchSpec ) wants( event string ) ( result bool ) {
	result = slices.Contains( spec.On , event )
	return
}

func ( spec *WatchSpec ) covers( key string ) ( result bool ) {
	result = key == spec.Key || ( spec.Prefix && strings.HasPrefix( key , spec.Key ) )
	return
}

// Clean fills in what was left out and puts the lists in one order, so two
// ways of saying the same thing compare equal.
func ( spec WatchSpec ) Clean() ( cleaned WatchSpec ) {
	cleaned = spec
	cleaned.Name = strings.TrimSpace( spec.Name )
	cleaned.Conditions = append( []WatchCondition{} , spec.Conditions... )
	for index := range cleaned.Conditions { cleaned.Conditions[ index ].Field = strings.TrimSpace( cleaned.Conditions[ index ].Field ) }
	if len( spec.On ) == 0 {
		spec.On = []string{ WatchChange }
		if len( spec.Conditions ) > 0 { spec.On = []string{ WatchStart } }
	}
	cleaned.On = inOrder( spec.On , watchEvents )
	cleaned.Channels = inOrder( spec.Channels , alertChannels )
	if cleaned.Urgency == "" { cleaned.Urgency = UrgencyNormal }
	if slices.Contains( cleaned.On , WatchQuiet ) == false { cleaned.QuietMinutes = 0 }
	return
}

// inOrder is values without repeats, the known ones first in known's order.
func inOrder( values []string , known []string ) ( ordered []string ) {
	ordered = []string{}
	for _ , each := range known {
		if slices.Contains( values , each ) { ordered = append( ordered , each ) }
	}
	for _ , each := range values {
		if slices.Contains( ordered , each ) == false { ordered = append( ordered , each ) }
	}
	return
}

// Check is every rule a cleaned watch must pass, a *WatchError when it does not.
func ( spec *WatchSpec ) Check() ( err error ) {
	length := utf8.RuneCountInString( spec.Name )
	switch {
	case length < 1 || length > watchNameMax:
		err = badWatch( "name must be 1-80 characters" )
	case ValidKVKey( spec.Key ) == false:
		err = ErrKVKey
	case len( spec.Conditions ) > watchConditionsMax:
		err = badWatch( "a watch has at most %d conditions" , watchConditionsMax )
	case slices.Contains( alertUrgencies , spec.Urgency ) == false:
		err = badWatch( "urgency must be quiet, normal, high or emergency" )
	case spec.CooldownMinutes < 0 || spec.CooldownMinutes > watchMinutesMax:
		err = badWatch( "cooldown_minutes must be 0-%d" , watchMinutesMax )
	case ( spec.wants( WatchStart ) || spec.wants( WatchStop ) ) && len( spec.Conditions ) == 0:
		err = badWatch( "start and stop need at least one condition" )
	case ( spec.wants( WatchStart ) || spec.wants( WatchStop ) ) && spec.AddedOnly:
		err = badWatch( "added_only cannot be used with start or stop" )
	case spec.wants( WatchQuiet ) && spec.Prefix:
		err = badWatch( "quiet watches one key, not a prefix" )
	case spec.wants( WatchQuiet ) && ( spec.QuietMinutes < 1 || spec.QuietMinutes > watchMinutesMax ):
		err = badWatch( "quiet needs quiet_minutes, 1-%d" , watchMinutesMax )
	}
	if err != nil { return }
	for _ , event := range spec.On {
		if slices.Contains( watchEvents , event ) == false { err = badWatch( "%q is not an event: use %s" , event , strings.Join( watchEvents , ", " ) ); return }
	}
	for _ , channel := range spec.Channels {
		if slices.Contains( alertChannels , channel ) == false { err = badWatch( "%q is not a channel: use pushover or ipb" , channel ); return }
	}
	for index := range spec.Conditions {
		if err = spec.Conditions[ index ].check(); err != nil {
			err = badWatch( "condition %d: %s" , index + 1 , err.Error() )
			return
		}
	}
	return
}

func ( condition *WatchCondition ) check() ( err error ) {
	low , low_ok := parseNumber( condition.Value )
	high , high_ok := parseNumber( condition.High )
	switch {
	case slices.Contains( watchOps , condition.Op ) == false:
		err = badWatch( "%q is not an operator" , condition.Op )
	case len( condition.Field ) > watchFieldMax:
		err = badWatch( "field is at most %d characters" , watchFieldMax )
	case len( condition.Value ) > watchTextMax || len( condition.High ) > watchTextMax:
		err = badWatch( "value is at most %d characters" , watchTextMax )
	case condition.Op == OpExists && condition.Field == "":
		err = badWatch( "exists needs a field" )
	case slices.Contains( []string{ OpContains , OpStartsWith , OpEndsWith , OpMatches } , condition.Op ) && condition.Value == "":
		err = badWatch( "value may not be empty" )
	case slices.Contains( []string{ OpAbove , OpAtLeast , OpBelow , OpAtMost , OpBetween } , condition.Op ) && low_ok == false:
		err = badWatch( "value must be a number" )
	case condition.Op == OpBetween && high_ok == false:
		err = badWatch( "high must be a number" )
	case condition.Op == OpBetween && low > high:
		err = badWatch( "value must not be above high" )
	case condition.Op == OpMatches && len( condition.Value ) > watchPatternMax:
		err = badWatch( "a pattern is at most %d characters" , watchPatternMax )
	case condition.Op == OpMatches:
		if _ , compile_err := regexp.Compile( condition.Value ); compile_err != nil { err = badWatch( "the pattern is not valid" ) }
	}
	return
}

// watchRecords is how watches are copied and moved with an account.
var watchRecords = UserDataRecords{ Name: "watches" , Bucket: db.BucketWatches , NameMax: watchNameMax }

func init() {
	RegisterUserData( UserData{ Name: "watches" , Copy: watchRecords.copy , NotMirrored: "every alert would be sent twice" ,
		Export: watchRecords.export , Import: watchRecords.importPart , Left: watchRecords.left } )
}

func newWatchItem() any { return &Watch{} }

func watchesOfTx( tx *db.Tx , user_id uint64 ) ( watches []*Watch , err error ) {
	watches = []*Watch{}
	err = tx.ForEach( db.BucketWatches , newWatchItem , func( _ []byte , item any ) bool {
		if watch := item.( *Watch ); watch.UserID == user_id && watch.Deleted() == false { watches = append( watches , watch ) }
		return true
	} )
	return
}

// ListWatches is an account's watches, newest first, without deleted ones.
func ListWatches( store *db.Store , user_id uint64 ) ( watches []*Watch , err error ) {
	err = store.Read( func( tx *db.Tx ) ( tx_err error ) {
		watches , tx_err = watchesOfTx( tx , user_id )
		return
	} )
	sort.SliceStable( watches , func( i int , j int ) bool { return watches[ i ].CreatedAt.After( watches[ j ].CreatedAt ) } )
	return
}

// GetWatch is one live watch of one account; ErrWatchNotFound for anyone else's.
func GetWatch( store *db.Store , user_id uint64 , watch_id string ) ( watch *Watch , err error ) {
	found := &Watch{}
	err = store.Get( db.BucketWatches , []byte( watch_id ) , found )
	if errors.Is( err , db.ErrNotFound ) || ( err == nil && ( found.UserID != user_id || found.Deleted() ) ) { err = ErrWatchNotFound }
	if err == nil { watch = found }
	return
}

// CreateWatch checks and stores a watch, switched on.
func CreateWatch( store *db.Store , user_id uint64 , spec WatchSpec , limit int ) ( watch *Watch , err error ) {
	spec = spec.Clean()
	if err = spec.Check(); err != nil { return }
	now := time.Now().UTC()
	made := &Watch{ ID: encryption.GenerateURLToken( 12 ) , UserID: user_id , WatchSpec: spec , Enabled: true , CreatedAt: now , ArmedAt: now }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		existing , tx_err := watchesOfTx( tx , user_id )
		if tx_err != nil { return }
		if len( existing ) >= limit {
			tx_err = ErrWatchLimit
			return
		}
		tx_err = tx.Put( db.BucketWatches , []byte( made.ID ) , made )
		return
	} )
	if err == nil { watch = made }
	return
}

// changeWatch edits one of the account's live watches.
func changeWatch( store *db.Store , user_id uint64 , watch_id string , mutate func( watch *Watch ) error ) ( watch *Watch , err error ) {
	err = store.UpdateValue( db.BucketWatches , []byte( watch_id ) , newWatchItem , func( item any ) ( mutate_err error ) {
		watch = item.( *Watch )
		if watch.UserID != user_id || watch.Deleted() {
			mutate_err = ErrWatchNotFound
			return
		}
		mutate_err = mutate( watch )
		return
	} )
	if errors.Is( err , db.ErrNotFound ) { err = ErrWatchNotFound }
	if err != nil { watch = nil }
	return
}

// SetWatch replaces what a person set. expect, when not nil, is what the
// caller believes is stored: ErrWatchChanged if it is not. An edited watch
// starts over: no cooldown, and quiet counts from now.
func SetWatch( store *db.Store , user_id uint64 , watch_id string , spec WatchSpec , expect *WatchSpec ) ( watch *Watch , err error ) {
	spec = spec.Clean()
	if err = spec.Check(); err != nil { return }
	watch , err = changeWatch( store , user_id , watch_id , func( watch *Watch ) ( mutate_err error ) {
		if expect != nil && reflect.DeepEqual( watch.WatchSpec.Clean() , expect.Clean() ) == false {
			mutate_err = ErrWatchChanged
			return
		}
		watch.WatchSpec = spec
		watch.rearm()
		return
	} )
	return
}

func ( watch *Watch ) rearm() {
	watch.ArmedAt , watch.QuietSentFor , watch.LastSent = time.Now().UTC() , time.Time{} , nil
}

// SetWatchEnabled switches a watch on or off. Switched on, quiet counts from now.
func SetWatchEnabled( store *db.Store , user_id uint64 , watch_id string , enabled bool ) ( watch *Watch , err error ) {
	watch , err = changeWatch( store , user_id , watch_id , func( watch *Watch ) error {
		if enabled && watch.Enabled == false { watch.rearm() }
		watch.Enabled = enabled
		return nil
	} )
	return
}

// DeleteWatch marks a watch deleted, restorable for RestoreWindow.
func DeleteWatch( store *db.Store , user_id uint64 , watch_id string ) ( err error ) {
	_ , err = changeWatch( store , user_id , watch_id , func( watch *Watch ) error {
		watch.markDeleted( user_id )
		return nil
	} )
	return
}

// RestoreWatch undoes DeleteWatch, or returns one of soft_delete.go's errors.
func RestoreWatch( store *db.Store , user_id uint64 , watch_id string ) ( watch *Watch , err error ) {
	err = store.UpdateValue( db.BucketWatches , []byte( watch_id ) , newWatchItem , func( item any ) ( mutate_err error ) {
		watch = item.( *Watch )
		if watch.UserID != user_id {
			mutate_err = ErrRestoreGone
			return
		}
		mutate_err = watch.unmarkDeleted( user_id , false , 0 )
		return
	} )
	if errors.Is( err , db.ErrNotFound ) { err = ErrRestoreGone }
	if err != nil { watch = nil }
	return
}
