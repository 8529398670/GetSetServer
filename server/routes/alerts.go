package routes

import (
	errors "errors"
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "github.com/8529398670/GetSetServer/server/apidoc"
	logs "github.com/8529398670/GetSetServer/server/logs"
	models "github.com/8529398670/GetSetServer/server/models"
	security "github.com/8529398670/GetSetServer/server/security"
	webhooks "github.com/8529398670/GetSetServer/server/webhooks"
)

// Alerts on stored values: an account's watches, what they sent, and where it
// goes. An API key may manage the watches like the values themselves. Where
// alerts go is a browser session's alone, so a leaked key cannot send an
// account's values to another phone.

// RequireAlerts makes every alerts route answer 404 while alerts.enabled or
// kv.enabled is off.
func ( handlers *Handlers ) RequireAlerts( c fiber.Ctx ) ( err error ) {
	if handlers.alertsOn() == false {
		err = notFound( c , "not found" )
		return
	}
	err = c.Next()
	return
}

func ( handlers *Handlers ) alertsOn() ( result bool ) {
	cfg := handlers.cfg()
	result = cfg.Alerts.Enabled && cfg.KV.Enabled
	return
}

func watchRefusal( cause error ) ( err error ) {
	var bad *models.WatchError
	switch {
	case errors.As( cause , &bad ) || errors.Is( cause , models.ErrKVKey ) || errors.Is( cause , models.ErrAlertCode ):
		err = refuse( fiber.StatusBadRequest , cause.Error() )
	case errors.Is( cause , models.ErrWatchNotFound ):
		err = refuse( fiber.StatusNotFound , cause.Error() )
	case errors.Is( cause , models.ErrWatchLimit ) || errors.Is( cause , models.ErrWatchChanged ):
		err = refuse( fiber.StatusConflict , cause.Error() )
	case errors.Is( cause , models.ErrAlertLimit ):
		err = refuse( fiber.StatusTooManyRequests , cause.Error() )
	default:
		err = cause
	}
	return
}

type watchIDPath struct {
	WatchID string `json:"watch_id" path:"watch_id" jsonschema:"minLength=1,maxLength=64" jsonschema_description:"The watch's id, from GET /api/watches (watch_list over MCP)." error:"invalid watch id"`
}

type watchRow struct {
	ID string `json:"id"`
	models.WatchSpec
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	LastAlertAt time.Time `json:"last_alert_at,omitzero" jsonschema_description:"When it last alerted. Left out if it never has."`
}

func ( watchRow ) APIName() ( name string ) { name = "Watch"; return }

func newWatchRow( watch *models.Watch ) ( row *watchRow ) {
	row = &watchRow{ ID: watch.ID , WatchSpec: watch.WatchSpec , Enabled: watch.Enabled , CreatedAt: watch.CreatedAt , LastAlertAt: watch.LastAlertAt }
	return
}

type listWatchesRequest struct {
	Page
	Q    string `json:"q,omitempty" query:"q" jsonschema:"maxLength=200" jsonschema_description:"Keep watches whose name or key contains this, in any case." error:"q is at most 200 characters"`
	Sort string `json:"sort,omitempty" query:"sort" jsonschema:"enum=name,enum=key,enum=enabled,enum=created_at,enum=last_alert_at" jsonschema_description:"Field to sort the whole list by. Default newest first." error:"sort is not a known field"`
	Direction
}

type listWatchesReply struct {
	Watches []watchRow `json:"watches"`
	Paged
}

// @route("GET /api/watches", summary="List your watches",
//     tag="Alerts", feature="alerts",
//     description="What you are alerted about: each watch's key, conditions and events.",
//     mcp="watch_list", read_only=True, enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) listWatches( c fiber.Ctx , in *listWatchesRequest ) ( reply *listWatchesReply , err error ) {
	watches , err := models.ListWatches( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	rows := make( []watchRow , 0 , len( watches ) )
	for _ , watch := range watches { rows = append( rows , *newWatchRow( watch ) ) }
	reply = &listWatchesReply{}
	reply.Watches , reply.Paged = sortedPage( matchRows( rows , in.Q , "name" , "key" ) , in.Sort , in.Direction , in.Page )
	return
}

type createWatchRequest struct {
	models.WatchSpec
}

// @route("POST /api/watches", summary="Watch a key",
//     tag="Alerts", feature="alerts", status=201, errors=(409,),
//     description="Send an alert to the account's phone through Pushover or iPB when a value changes. "
//         "on says when: start and stop go by the conditions (the value begins to match, or no longer does), "
//         "create, change and write are writes the conditions let through, delete and quiet ignore them. One write "
//         "sends at most one alert per watch. Example: key temp, conditions [{op: gt, value: 80}], on [start, stop].",
//     mcp_note="The account's owner sets where alerts go on the Alerts screen; alert_list shows whether they arrive.",
//     mcp="watch_create", enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) createWatch( c fiber.Ctx , in *createWatchRequest ) ( reply *watchRow , err error ) {
	watch , create_err := models.CreateWatch( handlers.store( c ) , security.UserFrom( c ).ID , in.WatchSpec , handlers.cfg().Alerts.MaxWatchesPerAccount )
	if create_err != nil {
		err = watchRefusal( create_err )
		return
	}
	reply = handlers.watchChanged( c , "watch created" , watch )
	return
}

// watchChanged logs an edit, tells open pages, and is its reply.
func ( handlers *Handlers ) watchChanged( c fiber.Ctx , action string , watch *models.Watch ) ( row *watchRow ) {
	handlers.audit( c , logs.KindAdmin , action , fiber.Map{ "watch_id": watch.ID , "key": watch.Key , "enabled": watch.Enabled } )
	handlers.Changes.Tell( security.ScopeFrom( c ) , "alerts" )
	row = newWatchRow( watch )
	return
}

type setWatchRequest struct {
	watchIDPath
	models.WatchSpec
	Expect *models.WatchSpec `json:"expect,omitempty" jsonschema_description:"What you think it has now. Answers 409 if it has something else."`
}

// @route("POST /api/watches/{watch_id}", summary="Change a watch",
//     tag="Alerts", feature="alerts", errors=(409,),
//     description="Replaces everything the watch was set to: send the whole of it, not only what changes. Its cooldown "
//         "starts over, and quiet counts from now.",
//     mcp="watch_update", enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) setWatch( c fiber.Ctx , in *setWatchRequest ) ( reply *watchRow , err error ) {
	watch , set_err := models.SetWatch( handlers.store( c ) , security.UserFrom( c ).ID , in.WatchID , in.WatchSpec , in.Expect )
	if set_err != nil {
		err = watchRefusal( set_err )
		return
	}
	reply = handlers.watchChanged( c , "watch changed" , watch )
	return
}

type watchEnabledRequest struct {
	watchIDPath
	Enabled bool `json:"enabled"`
}

// @route("POST /api/watches/{watch_id}/enabled", summary="Switch a watch on or off",
//     tag="Alerts", feature="alerts",
//     description="A watch that is off sends nothing. Switched on, quiet counts from now.",
//     mcp="watch_set_enabled", enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) setWatchEnabled( c fiber.Ctx , in *watchEnabledRequest ) ( reply *watchRow , err error ) {
	watch , set_err := models.SetWatchEnabled( handlers.store( c ) , security.UserFrom( c ).ID , in.WatchID , in.Enabled )
	if set_err != nil {
		err = watchRefusal( set_err )
		return
	}
	reply = handlers.watchChanged( c , "watch enabled set" , watch )
	return
}

// @route("POST /api/watches/{watch_id}/delete", summary="Delete a watch",
//     tag="Alerts", feature="alerts",
//     description="It can be put back for ten minutes.",
//     mcp_note="watch_restore brings it back.",
//     mcp="watch_delete", destructive=True, enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) deleteWatch( c fiber.Ctx , in *watchIDPath ) ( reply *okReply , err error ) {
	if delete_err := models.DeleteWatch( handlers.store( c ) , security.UserFrom( c ).ID , in.WatchID ); delete_err != nil {
		err = watchRefusal( delete_err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "watch deleted" , fiber.Map{ "watch_id": in.WatchID } )
	handlers.Changes.Tell( security.ScopeFrom( c ) , "alerts" )
	reply = &okReply{ Ok: true }
	return
}

// @route("POST /api/watches/{watch_id}/restore", summary="Restore a deleted watch",
//     tag="Alerts", feature="alerts", errors=(409,),
//     description="Put back a watch deleted in the last ten minutes.",
//     mcp="watch_restore", enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) restoreWatch( c fiber.Ctx , in *watchIDPath ) ( reply *watchRow , err error ) {
	watch , restore_err := models.RestoreWatch( handlers.store( c ) , security.UserFrom( c ).ID , in.WatchID )
	if restore_err != nil {
		err = restoreRefusal( restore_err )
		return
	}
	reply = handlers.watchChanged( c , "watch restored" , watch )
	return
}

// @route("POST /api/watches/{watch_id}/test", summary="Send a watch's test alert",
//     tag="Alerts", feature="alerts", status=202, errors=(429,),
//     description="Queues a test to wherever the watch's alerts go, the value not in it. GET /api/alerts shows how it went.",
//     mcp="watch_test", enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) testWatch( c fiber.Ctx , in *watchIDPath ) ( reply *okReply , err error ) {
	user_id := security.UserFrom( c ).ID
	watch , test_err := models.GetWatch( handlers.store( c ) , user_id , in.WatchID )
	if test_err == nil { test_err = models.QueueTestAlert( handlers.store( c ) , user_id , "" , watch ) }
	if test_err != nil {
		err = watchRefusal( test_err )
		return
	}
	reply = &okReply{ Ok: true }
	return
}

// alertRow leaves out the body, which holds the value.
type alertRow struct {
	ID         string    `json:"id"`
	WatchID    string    `json:"watch_id,omitempty"`
	Title      string    `json:"title"`
	Key        string    `json:"key,omitempty"`
	Event      string    `json:"event" jsonschema_description:"The watch's event, or test."`
	Channel    string    `json:"channel,omitempty" jsonschema_description:"pushover or ipb."`
	Status     string    `json:"status" jsonschema:"enum=pending,enum=sent,enum=failed,enum=skipped" jsonschema_description:"pending is waiting for its next try. skipped: the hourly limit was reached."`
	Attempts   int       `json:"attempts"`
	LastError  string    `json:"last_error,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	FinishedAt time.Time `json:"finished_at,omitzero"`
}

func ( alertRow ) APIName() ( name string ) { name = "Alert"; return }

type listAlertsRequest struct {
	Page
}

type listAlertsReply struct {
	Alerts []alertRow `json:"alerts"`
	Paged
}

// @route("GET /api/alerts", summary="Recent alerts",
//     tag="Alerts", feature="alerts",
//     description="Your alerts of the last seven days, newest first, one row for each channel, and whether each arrived.",
//     mcp="alert_list", read_only=True, enabled=handlers.alertsOn,
// )
func ( handlers *Handlers ) listAlerts( c fiber.Ctx , in *listAlertsRequest ) ( reply *listAlertsReply , err error ) {
	alerts , err := models.ListAlerts( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	rows := make( []alertRow , 0 , len( alerts ) )
	for _ , alert := range alerts {
		row := alertRow{ ID: alert.ID , WatchID: alert.WatchID , Title: alert.Title , Key: alert.Key , Event: alert.Event , Channel: alert.Channel ,
			Status: alert.Status , Attempts: alert.Attempts , LastError: alert.LastError , CreatedAt: alert.CreatedAt }
		if alert.FinishedAt != nil { row.FinishedAt = *alert.FinishedAt }
		rows = append( rows , row )
	}
	reply = &listAlertsReply{}
	reply.Alerts , reply.Paged = cutPage( rows , in.Page )
	return
}

// ---------------------------------------------------------------------------
// Where alerts go
// ---------------------------------------------------------------------------

type alertSettingsReply struct {
	PushoverUserSet     bool `json:"pushover_user_set"`
	PushoverTokenSet    bool `json:"pushover_token_set" jsonschema_description:"Whether you use an app token of your own."`
	IPBUserSet          bool `json:"ipb_user_set"`
	IPBTokenSet         bool `json:"ipb_token_set" jsonschema_description:"Whether you use an app token of your own."`
	PushoverOn          bool `json:"pushover_on" jsonschema_description:"False when alerts.pushover_url is empty."`
	ServerPushoverToken bool `json:"server_pushover_token" jsonschema_description:"Whether the owner has set an app token for everyone."`
	ServerIPB           bool `json:"server_ipb" jsonschema_description:"Whether the owner has connected an iPB server."`
	ServerIPBToken      bool `json:"server_ipb_token" jsonschema_description:"Whether the owner has set an iPB app token for everyone."`
}

func ( alertSettingsReply ) APIName() ( name string ) { name = "AlertSettings"; return }

// @route("GET /api/alert-settings", summary="Where your alerts go",
//     tag="Alerts", access=SESSION_ONLY, feature="alerts",
//     description="Which keys are set. The keys themselves are never shown again.",
// )
func ( handlers *Handlers ) getAlertSettings( c fiber.Ctx , in *apidoc.None ) ( reply *alertSettingsReply , err error ) {
	own , err := models.GetAlertSettings( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	server , err := models.GetServerAlertSettings( handlers.Instances.Control() )
	if err != nil { return }
	reply = &alertSettingsReply{
		PushoverUserSet: own.PushoverUser != "" , PushoverTokenSet: own.PushoverToken != "" , IPBUserSet: own.IPBUser != "" , IPBTokenSet: own.IPBToken != "" ,
		PushoverOn: handlers.cfg().Alerts.PushoverURL != "" , ServerPushoverToken: server.PushoverToken != "" , ServerIPB: server.IPBURL != "" , ServerIPBToken: server.IPBToken != "" ,
	}
	return
}

type setAlertSettingsRequest struct {
	PushoverUser  *string `json:"pushover_user,omitempty" jsonschema:"maxLength=200" jsonschema_description:"Your Pushover user key. Left out, the saved one stays; empty removes it. The same goes for the others."`
	PushoverToken *string `json:"pushover_token,omitempty" jsonschema:"maxLength=200" jsonschema_description:"A Pushover app token of your own, used instead of the owner's."`
	IPBUser       *string `json:"ipb_user,omitempty" jsonschema:"maxLength=200" jsonschema_description:"Your user key in iPB."`
	IPBToken      *string `json:"ipb_token,omitempty" jsonschema:"maxLength=200" jsonschema_description:"An iPB app token of your own, used instead of the owner's."`
}

func setCode( code *string , value *string ) {
	if value != nil { *code = *value }
}

// @route("POST /api/alert-settings", summary="Set where your alerts go",
//     tag="Alerts", access=SESSION_ONLY, feature="alerts",
//     description="Stored encrypted. A field left out keeps what is saved.",
// )
func ( handlers *Handlers ) setAlertSettings( c fiber.Ctx , in *setAlertSettingsRequest ) ( reply *okReply , err error ) {
	if refused := keyBornRefusal( c ); refused != nil {
		err = refused
		return
	}
	set_err := models.ChangeAlertSettings( handlers.store( c ) , security.UserFrom( c ).ID , func( settings *models.AlertSettings ) error {
		setCode( &settings.PushoverUser , in.PushoverUser )
		setCode( &settings.PushoverToken , in.PushoverToken )
		setCode( &settings.IPBUser , in.IPBUser )
		setCode( &settings.IPBToken , in.IPBToken )
		return nil
	} )
	if set_err != nil {
		err = watchRefusal( set_err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "alert keys set" , fiber.Map{} )
	reply = &okReply{ Ok: true }
	return
}

type testAlertRequest struct {
	Channel string `json:"channel" jsonschema:"enum=pushover,enum=ipb" error:"channel must be pushover or ipb"`
}

// @route("POST /api/alert-settings/test", summary="Send yourself a test alert",
//     tag="Alerts", access=SESSION_ONLY, feature="alerts", status=202, errors=(429,),
//     description="Queues it; GET /api/alerts shows how it went.",
// )
func ( handlers *Handlers ) testAlert( c fiber.Ctx , in *testAlertRequest ) ( reply *okReply , err error ) {
	if test_err := models.QueueTestAlert( handlers.store( c ) , security.UserFrom( c ).ID , in.Channel , nil ); test_err != nil {
		err = watchRefusal( test_err )
		return
	}
	reply = &okReply{ Ok: true }
	return
}

type serverAlertSettingsReply struct {
	PushoverTokenSet bool   `json:"pushover_token_set"`
	IPBURL           string `json:"ipb_url" jsonschema_description:"Empty when no iPB server is connected."`
	IPBTokenSet      bool   `json:"ipb_token_set"`
}

func ( serverAlertSettingsReply ) APIName() ( name string ) { name = "ServerAlertSettings"; return }

// @route("GET /api/owner/alert-settings", summary="What everyone's alerts are sent with", tag="Owner", role=OWNER, feature="alerts")
func ( handlers *Handlers ) getServerAlertSettings( c fiber.Ctx , in *apidoc.None ) ( reply *serverAlertSettingsReply , err error ) {
	server , err := models.GetServerAlertSettings( handlers.Instances.Control() )
	if err != nil { return }
	reply = &serverAlertSettingsReply{ PushoverTokenSet: server.PushoverToken != "" , IPBURL: server.IPBURL , IPBTokenSet: server.IPBToken != "" }
	return
}

type setServerAlertSettingsRequest struct {
	PushoverToken *string `json:"pushover_token,omitempty" jsonschema:"maxLength=200" jsonschema_description:"The app token everyone's alerts use, from pushover.net/apps/build. Left out, the saved one stays; empty removes it."`
	IPBURL        *string `json:"ipb_url,omitempty" jsonschema:"maxLength=500" jsonschema_description:"The iPB server's address. A new one needs its token with it, so a saved token never goes to another server. Empty disconnects it." error:"the iPB address is at most 500 characters"`
	IPBToken      *string `json:"ipb_token,omitempty" jsonschema:"maxLength=200" jsonschema_description:"The iPB app token everyone's alerts use."`
}

// @route("POST /api/owner/alert-settings", summary="Set what everyone's alerts are sent with", tag="Owner", role=OWNER, feature="alerts")
func ( handlers *Handlers ) setServerAlertSettings( c fiber.Ctx , in *setServerAlertSettingsRequest ) ( reply *okReply , err error ) {
	set_err := models.ChangeServerAlertSettings( handlers.Instances.Control() , func( settings *models.AlertSettings ) ( change_err error ) {
		setCode( &settings.PushoverToken , in.PushoverToken )
		if in.IPBURL != nil {
			address := strings.TrimRight( strings.TrimSpace( *in.IPBURL ) , "/" )
			if address != "" && ( strings.ContainsAny( address , "?#" ) || webhooks.CheckURL( address , true ) != nil ) {
				change_err = refuse( fiber.StatusBadRequest , "the iPB address must be a full http or https address" )
				return
			}
			if address != "" {
				if check_err := webhooks.CheckURL( address , handlers.cfg().Webhooks.AllowPrivateTargets ); check_err != nil {
					change_err = refuse( fiber.StatusBadRequest , check_err.Error() )
					return
				}
			}
			if address != settings.IPBURL {
				if address != "" && ( in.IPBToken == nil || strings.TrimSpace( *in.IPBToken ) == "" ) {
					change_err = refuse( fiber.StatusBadRequest , "a new iPB address needs its app token" )
					return
				}
				settings.IPBURL , settings.IPBToken = address , ""
			}
		}
		setCode( &settings.IPBToken , in.IPBToken )
		return
	} )
	if set_err != nil {
		err = watchRefusal( set_err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "alert connection set" , fiber.Map{} )
	reply = &okReply{ Ok: true }
	return
}
