// Package alerts sends what the watches found (models/watch.go) to Pushover
// and iPB. iPB takes Pushover's field names, so one request serves both.
//
// A write queues its alerts in its own transaction; the job here sends them,
// so a slow push service never holds up a request and a restart loses
// nothing. Delivery is at least once, as with server/webhooks.
package alerts

import (
	bytes "bytes"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	io "io"
	http "net/http"
	strings "strings"
	sync "sync"
	time "time"

	config "github.com/8529398670/GetSetServer/server/config"
	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
	instances "github.com/8529398670/GetSetServer/server/instances"
	models "github.com/8529398670/GetSetServer/server/models"
	webhooks "github.com/8529398670/GetSetServer/server/webhooks"
)

const (
	JobName = "alerts"
	// JobInterval is how often it looks for retries and for keys gone quiet.
	// A new alert asks for a run straight away.
	JobInterval = time.Minute

	// A run sends in batches until nothing is due, at most this many.
	batchSize  = 40
	batchesMax = 10
	atOnce     = 8

	titleMax   = 250
	messageMax = 1024
	replyMax   = 64 * 1024

	// An emergency repeats every so many seconds, for so many.
	emergencyPriority = 2
	emergencyEvery    = 60
	emergencyFor      = 3600
)

// priorities is Pushover's number for each urgency. iPB takes the same ones.
var priorities = map[string]int{ models.UrgencyQuiet: -1 , models.UrgencyNormal: 0 , models.UrgencyHigh: 1 , models.UrgencyEmergency: emergencyPriority }

// Sender is the job.
type Sender struct {
	instances *instances.Manager
	settings  *config.Holder
	// OnSent hears that a scope's alerts have changed. main.go sets it.
	OnSent func( scope string )
}

func New( manager *instances.Manager , settings *config.Holder ) ( sender *Sender ) {
	sender = &Sender{ instances: manager , settings: settings , OnSent: func( string ) {} }
	return
}

// Run looks for keys gone quiet and sends what is due, in every database. A
// push service being down shows on the alert and does not fail the run.
func ( sender *Sender ) Run() ( note string , err error ) {
	cfg := sender.settings.Get()
	if cfg.Alerts.Enabled == false || cfg.KV.Enabled == false {
		note = "switched off"
		return
	}
	server , err := models.GetServerAlertSettings( sender.instances.Control() )
	if err != nil { return }
	run := &run{ cfg: cfg , server: server , client: webhooks.NewClient( cfg.Webhooks ) }
	failures := sender.instances.EachScope( func( scope string , store *db.Store ) ( scope_err error ) {
		if scope_err = models.QueueQuietAlerts( store , time.Now().UTC() ); scope_err != nil { return }
		tried , scope_err := run.sendDue( store )
		if tried > 0 { sender.OnSent( scope ) }
		return
	} )
	for scope , failure := range failures { err = errors.Join( err , fmt.Errorf( "%s: %w" , scope , failure ) ) }
	note = "nothing to send"
	if run.sent + run.failed > 0 { note = fmt.Sprintf( "sent %d, failed %d" , run.sent , run.failed ) }
	return
}

type run struct {
	cfg    *config.Config
	server *models.AlertSettings
	client *http.Client
	lock   sync.Mutex
	sent   int
	failed int
}

func ( run *run ) sendDue( store *db.Store ) ( tried int , err error ) {
	for batch := 0; batch < batchesMax; batch++ {
		due , due_err := models.DueAlerts( store , time.Now().UTC() , batchSize )
		if due_err != nil || len( due ) == 0 {
			err = due_err
			return
		}
		slots , sending := make( chan struct{} , atOnce ) , sync.WaitGroup{}
		for _ , alert := range due {
			sending.Add( 1 )
			slots <- struct{}{}
			go func() {
				defer func() { <-slots; sending.Done() }()
				status , failure , retry := run.attempt( store , alert )
				record_err := models.RecordAlertAttempt( store , alert.ID , status , failure , retry )
				run.lock.Lock()
				defer run.lock.Unlock()
				if failure == "" { run.sent++ } else { run.failed++ }
				err = errors.Join( err , record_err )
			}()
		}
		sending.Wait()
		tried += len( due )
		if err != nil { return }
	}
	return
}

// attempt makes one try. retry is false for what waiting will not fix.
func ( run *run ) attempt( store *db.Store , alert *models.Alert ) ( status int , failure string , retry bool ) {
	user := &models.User{}
	if store.Get( db.BucketUsers , encryption.Uint64ToBytes( alert.UserID ) , user ) != nil || user.Disabled() {
		failure = "the account is off"
		return
	}
	own , err := models.GetAlertSettings( store , alert.UserID )
	if err != nil {
		failure = "the account's keys could not be read"
		return
	}
	endpoint , token , key , failure := run.target( alert.Channel , own )
	if failure != "" { return }
	status , failure = run.post( endpoint , alert , token , key )
	switch {
	case failure == "":
	case status == 0 || status >= 500:
		retry = true
	case status == http.StatusTooManyRequests:
		// Pushover's 429 is a month's messages used up. iPB's passes.
		retry = alert.Channel == models.ChannelIPB
	}
	return
}

// target is where one channel's alerts go and what they are sent with. An
// account's own app token comes before the owner's, and is never swapped for
// it when it is refused: the account is told instead.
func ( run *run ) target( channel string , own *models.AlertSettings ) ( endpoint string , token string , key string , failure string ) {
	switch channel {
	case models.ChannelPushover:
		if run.cfg.Alerts.PushoverURL == "" {
			failure = "Pushover is switched off on this server"
			return
		}
		endpoint , token , key = run.cfg.Alerts.PushoverURL + "/1/messages.json" , own.PushoverToken , own.PushoverUser
		if token == "" { token = run.server.PushoverToken }
	case models.ChannelIPB:
		if run.server.IPBURL == "" {
			failure = "no iPB server is connected"
			return
		}
		if check_err := webhooks.CheckURL( run.server.IPBURL , run.cfg.Webhooks.AllowPrivateTargets ); check_err != nil {
			failure = check_err.Error()
			return
		}
		endpoint , token , key = run.server.IPBURL + "/api/v1/messages" , own.IPBToken , own.IPBUser
		if token == "" { token = run.server.IPBToken }
	default:
		failure = "no such channel"
		return
	}
	switch {
	case key == "":
		failure = "no user key is set"
	case token == "":
		failure = "no app token is set"
	}
	return
}

func ( run *run ) post( endpoint string , alert *models.Alert , token string , key string ) ( status int , failure string ) {
	fields := map[string]any{
		"token": token , "user": key ,
		"title": models.CutText( alert.Title , titleMax ) , "message": models.CutText( alert.Body , messageMax ) ,
		"priority": priorities[ alert.Urgency ] ,
	}
	if fields[ "priority" ] == emergencyPriority { fields[ "retry" ] , fields[ "expire" ] = emergencyEvery , emergencyFor }
	if base := run.cfg.Alerts.PublicURL; base != "" { fields[ "url" ] , fields[ "url_title" ] = base + "/store" , "Open the store" }
	body , err := json.Marshal( fields )
	if err != nil {
		failure = "the alert could not be written"
		return
	}
	request , err := http.NewRequest( http.MethodPost , endpoint , bytes.NewReader( body ) )
	if err != nil {
		failure = "the address could not be used"
		return
	}
	request.Header.Set( "Content-Type" , "application/json" )
	request.Header.Set( "User-Agent" , "alerts" )
	response , err := run.client.Do( request )
	if err != nil {
		failure = webhooks.Cause( err )
		return
	}
	defer response.Body.Close()
	answer := struct {
		Errors []string `json:"errors"`
	}{}
	json.NewDecoder( io.LimitReader( response.Body , replyMax ) ).Decode( &answer )
	status = response.StatusCode
	if status < 200 || status > 299 {
		failure = strings.TrimSpace( fmt.Sprintf( "status %d %s" , status , strings.Join( answer.Errors , ", " ) ) )
		// A service that quotes what it refused must not put it on a screen.
		for _ , secret := range []string{ token , key } { failure = strings.ReplaceAll( failure , secret , "..." ) }
	}
	return
}
