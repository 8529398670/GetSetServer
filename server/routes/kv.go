package routes

import (
	errors "errors"
	strconv "strconv"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	logs "github.com/8529398670/GetSetServer/server/logs"
	models "github.com/8529398670/GetSetServer/server/models"
	security "github.com/8529398670/GetSetServer/server/security"
)

// The key-value store. Every account has its own (models/kv.go); its sessions
// and every one of its API keys read and write the same values, at the key's
// role, so a viewer key reads and the view_only guard stops it writing.
//
// Two doors onto the same store, sharing every rule below:
//
//   - /api/kv/{key} is for curl: the value is the raw body going in and the
//     raw body coming out, as text/plain.
//   - /api/store/... is JSON, for the Store screen and the MCP tools.

// RequireKV makes every store route answer 404 while kv.enabled is off.
func ( handlers *Handlers ) RequireKV( c fiber.Ctx ) ( err error ) {
	if handlers.kvOn() == false {
		err = notFound( c , "not found" )
		return
	}
	err = c.Next()
	return
}

func ( handlers *Handlers ) kvOn() ( result bool ) {
	result = handlers.cfg().KV.Enabled
	return
}

func ( handlers *Handlers ) kvLimits() ( limits models.KVLimits ) {
	cfg := handlers.cfg()
	limits = models.KVLimits{ MaxValueBytes: cfg.KV.MaxValueBytes , MaxKeysPerAccount: cfg.KV.MaxKeysPerAccount , MaxVersionsPerKey: cfg.KV.MaxVersionsPerKey }
	return
}

// kvKeyPath is one key of your own store.
type kvKeyPath struct {
	Key string `json:"key" path:"key" jsonschema:"minLength=1,maxLength=200,pattern=^[A-Za-z0-9._~:@-]+$" jsonschema_description:"The key: 1-200 letters, digits and . _ ~ : @ -" error:"a key is 1-200 characters of letters, digits and . _ ~ : @ -"`
}

// kvExpect is the optional check every write takes: save only if nobody has
// written since.
type kvExpect struct {
	IfRevision *uint64 `json:"if_revision,omitempty" jsonschema:"minimum=0" jsonschema_description:"Write only if the value is still at this revision, the one you read; 409 if it is not. 0: only if there is no such key." error:"if_revision must be a revision, or 0"`
}

// kvTail reads only the end of a value.
type kvTail struct {
	TailLines int `json:"tail_lines,omitempty" query:"tail_lines" jsonschema:"minimum=1" jsonschema_description:"Only the last this many lines." error:"tail_lines must be 1 or more"`
	TailBytes int `json:"tail_bytes,omitempty" query:"tail_bytes" jsonschema:"minimum=1" jsonschema_description:"Only the last this many bytes, less any part of a character at the cut. Not together with tail_lines." error:"tail_bytes must be 1 or more"`
}

func ( tail kvTail ) check() ( err error ) {
	if tail.TailLines > 0 && tail.TailBytes > 0 { err = refuse( fiber.StatusBadRequest , "give tail_lines or tail_bytes, not both" ) }
	return
}

// kvRead is what to read of a value: all of it, its end, or one item of a list.
type kvRead struct {
	kvTail
	Index *int `json:"index,omitempty" query:"index" jsonschema_description:"Only this item, when the value is a list (a JSON array, as pushes make): 0 is the first, -1 the last. Not together with tail_lines or tail_bytes." error:"index must be a whole number"`
}

// part is what of kv was asked for. items is the length of the list, set only
// when an index was given.
func ( read kvRead ) part( kv *models.KV ) ( text string , partial bool , items int , err error ) {
	if err = read.check(); err != nil { return }
	if read.Index == nil {
		text , partial = models.TailKV( kv.Value , read.TailLines , read.TailBytes )
		return
	}
	if read.TailLines > 0 || read.TailBytes > 0 {
		err = refuse( fiber.StatusBadRequest , "give index or tail_lines or tail_bytes, not both" )
		return
	}
	text , items , item_err := models.KVItem( kv.Value , *read.Index )
	if item_err != nil { err = kvRefusal( item_err ) }
	partial = true
	return
}

// kvRow is a value's details without the value, for lists.
type kvRow struct {
	Key       string    `json:"key"`
	Size      int       `json:"size" jsonschema_description:"The value's length in bytes."`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by,omitempty" jsonschema_description:"How the last write came in: browser, or key <name>."`
	Revision  uint64    `json:"revision" jsonschema_description:"Changes with every write. Send it back as if_revision to write only if nobody else has."`
}

func ( kvRow ) APIName() ( name string ) { name = "StoredValueInfo"; return }

func newKVRow( kv *models.KV ) ( row kvRow ) {
	row = kvRow{ Key: kv.Key , Size: len( kv.Value ) , CreatedAt: kv.CreatedAt , UpdatedAt: kv.UpdatedAt , UpdatedBy: kv.UpdatedBy , Revision: kv.CurrentRevision() }
	return
}

// kvValueReply is one value with its details.
type kvValueReply struct {
	kvRow
	Value   string `json:"value"`
	Partial bool   `json:"partial,omitempty" jsonschema_description:"True when value is only a part of it, as tail_lines, tail_bytes or index asked. size is always the whole value's."`
	Items   int    `json:"items,omitempty" jsonschema_description:"How many items the list has, when index was given."`
}

func ( kvValueReply ) APIName() ( name string ) { name = "StoredValue"; return }

func newKVValueReply( kv *models.KV ) ( reply *kvValueReply ) {
	reply = &kvValueReply{ kvRow: newKVRow( kv ) , Value: kv.Value }
	return
}

// kvSetReply is what a set answers: no value, which the caller just sent.
type kvSetReply struct {
	Ok bool `json:"ok"`
	kvRow
	Created bool `json:"created" jsonschema_description:"True when the key was not there before."`
	Items   int  `json:"items,omitempty" jsonschema_description:"How many items the list has now, after a push."`
}

// kvWriter is how a write came in, for UpdatedBy: never the credential.
func kvWriter( c fiber.Ctx ) ( by string ) {
	by = "browser"
	if actor := security.ActorFrom( c ); actor != nil && actor.APIKey != nil {
		by = "key " + actor.APIKey.Name
	}
	return
}

// kvRefusal answers each way the model can refuse.
func kvRefusal( cause error ) ( err error ) {
	var conflict *models.KVConflict
	var many *models.KVManyMatches
	switch {
	case errors.As( cause , &conflict ):
		err = refuse( fiber.StatusConflict , cause.Error() , fiber.Map{ "revision": conflict.Revision } )
	case errors.As( cause , &many ):
		err = refuse( fiber.StatusConflict , cause.Error() , fiber.Map{ "matches": many.Count } )
	case errors.Is( cause , models.ErrKVKey ) || errors.Is( cause , models.ErrKVNotText ) || errors.Is( cause , models.ErrKVFind ):
		err = refuse( fiber.StatusBadRequest , cause.Error() )
	case errors.Is( cause , models.ErrKVTooBig ):
		err = refuse( fiber.StatusRequestEntityTooLarge , cause.Error() )
	case errors.Is( cause , models.ErrKVLimit ) || errors.Is( cause , models.ErrKVNoMatch ) || errors.Is( cause , models.ErrKVNotList ):
		err = refuse( fiber.StatusConflict , cause.Error() )
	case errors.Is( cause , models.ErrKVNotFound ) || errors.Is( cause , models.ErrKVNoItem ) || errors.Is( cause , models.ErrKVVersionNotFound ):
		err = refuse( fiber.StatusNotFound , cause.Error() )
	default:
		err = cause
	}
	return
}

// setKV is every set, from either door.
func ( handlers *Handlers ) setKV( c fiber.Ctx , key string , value []byte , expect *uint64 ) ( reply *kvSetReply , err error ) {
	kv , created , set_err := models.SetKV( handlers.store( c ) , security.UserFrom( c ).ID , key , value , kvWriter( c ) , handlers.kvLimits() , expect )
	if set_err != nil {
		err = kvRefusal( set_err )
		return
	}
	reply = handlers.kvWritten( c , "value set" , kv , created )
	return
}

// appendKV is every append, from either door.
func ( handlers *Handlers ) appendKV( c fiber.Ctx , key string , text []byte , expect *uint64 ) ( reply *kvSetReply , err error ) {
	kv , created , append_err := models.AppendKV( handlers.store( c ) , security.UserFrom( c ).ID , key , text , kvWriter( c ) , handlers.kvLimits() , expect )
	if append_err != nil {
		err = kvRefusal( append_err )
		return
	}
	reply = handlers.kvWritten( c , "value appended to" , kv , created )
	return
}

// pushKV is every push, from either door. to is "top" or "end".
func ( handlers *Handlers ) pushKV( c fiber.Ctx , key string , text []byte , to string , keep int , expect *uint64 ) ( reply *kvSetReply , err error ) {
	kv , created , items , push_err := models.PushKV( handlers.store( c ) , security.UserFrom( c ).ID , key , text , to == "top" , keep , kvWriter( c ) , handlers.kvLimits() , expect )
	if push_err != nil {
		err = kvRefusal( push_err )
		return
	}
	reply = handlers.kvWritten( c , "value pushed to" , kv , created )
	reply.Items = items
	return
}

// kvWritten logs a write, tells the webhooks, and is its reply. The text
// itself goes to neither.
func ( handlers *Handlers ) kvWritten( c fiber.Ctx , action string , kv *models.KV , created bool ) ( reply *kvSetReply ) {
	handlers.audit( c , logs.KindAdmin , action , fiber.Map{ "key": kv.Key , "size": len( kv.Value ) , "created": created } )
	handlers.Webhooks.EmitAs( handlers.store( c ) , webhookActor( c ) , models.EventKVSet , map[string]any{ "user_id": kv.UserID , "key": kv.Key , "size": len( kv.Value ) , "created": created } )
	reply = &kvSetReply{ Ok: true , kvRow: newKVRow( kv ) , Created: created }
	return
}

// deleteKV is every delete, from either door.
func ( handlers *Handlers ) deleteKV( c fiber.Ctx , key string ) ( reply *okReply , err error ) {
	user := security.UserFrom( c )
	if delete_err := models.DeleteKV( handlers.store( c ) , user.ID , key ); delete_err != nil {
		err = kvRefusal( delete_err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "value deleted" , fiber.Map{ "key": key } )
	handlers.Webhooks.EmitAs( handlers.store( c ) , webhookActor( c ) , models.EventKVDeleted , map[string]any{ "user_id": user.ID , "key": key } )
	reply = &okReply{ Ok: true }
	return
}

// ---------------------------------------------------------------------------
// The curl door: raw text in, raw text out
// ---------------------------------------------------------------------------

type getKVRequest struct {
	kvKeyPath
	kvRead
}

// putRawKVRequest is kvExpect in the query: the body is the value.
type putRawKVRequest struct {
	kvKeyPath
	IfRevision *uint64 `json:"if_revision,omitempty" query:"if_revision" jsonschema:"minimum=0" jsonschema_description:"Write only if the value is still at this revision, the X-Revision of the GET; 409 if it is not. 0: only if there is no such key." error:"if_revision must be a revision, or 0"`
}

type postRawKVRequest struct {
	putRawKVRequest
	Append bool   `json:"append,omitempty" query:"append" jsonschema_description:"true adds the body to the end of the value instead of replacing it." error:"append must be true or false"`
	Push   string `json:"push,omitempty" query:"push" jsonschema:"enum=top,enum=end" jsonschema_description:"Add the body as one item to the list under key, at its top or its end, instead of replacing the value. Not together with append." error:"push must be top or end"`
	Max    int    `json:"max,omitempty" query:"max" jsonschema:"minimum=1" jsonschema_description:"With push: keep only this many items, dropping them from the other end." error:"max must be 1 or more"`
}

// kvRevisionHeader carries the revision where the body is the bare value.
const kvRevisionHeader = "X-Revision"

// getRawKV answers the value itself, byte for byte as it was set, so
// `curl ... > file` gives back exactly what went in.
//
// @route("GET /api/kv/{key}", summary="Get a value as plain text",
//     tag="Store", feature="kv", reply_type="text/plain",
//     description="The value stored under key, exactly as it was set, as text/plain. A key that is not "
//         "there is a 404 (JSON, like every refusal). The X-Revision header is its revision, for if_revision. "
//         "tail_lines or tail_bytes reads only the end. When the value is a list, index reads one item: 0 is the "
//         "first, -1 the last; 404 when there is no such item, 409 when the value is not a list.",
//     reply_description="The value",
//     mcp_http="The plain-text door for curl. Agents use kv_get, which answers the same value in JSON.",
// )
func ( handlers *Handlers ) getRawKV( c fiber.Ctx , in *getKVRequest ) ( err error ) {
	kv , get_err := models.GetKV( handlers.store( c ) , security.UserFrom( c ).ID , in.Key )
	if get_err != nil {
		err = kvRefusal( get_err )
		return
	}
	text , _ , _ , err := in.part( kv )
	if err != nil { return }
	c.Set( fiber.HeaderContentType , fiber.MIMETextPlainCharsetUTF8 )
	c.Set( fiber.HeaderCacheControl , "private, no-store" )
	c.Set( kvRevisionHeader , strconv.FormatUint( kv.CurrentRevision() , 10 ) )
	err = c.SendString( text )
	return
}

const kvRawSetDescription = "The raw body is the value: UTF-8 text, up to kv.max_value_bytes. Use curl --data-binary " +
	"(plain -d drops newlines). An empty body stores an empty value. A browser session sends its csrf token in " +
	"the X-CSRF-Token header. When this instance's admin set a short address (GET /api/kv-url), an API key reaches " +
	"the same value at its base + key too."

// @route("PUT /api/kv/{key}", summary="Set a value from plain text",
//     tag="Store", feature="kv", body_type="text/plain", errors=(409, 413),
//     description="Store the raw body under key, creating it or replacing what is there. "
//         "Same as POST to the same address. 409 once the account keeps kv.max_keys_per_account keys, or when "
//         "if_revision is not the value's revision any more.",
//     mcp_http="The plain-text door for curl. Agents use kv_set, which takes the value in JSON.",
// )
func ( handlers *Handlers ) putRawKV( c fiber.Ctx , in *putRawKVRequest ) ( reply *kvSetReply , err error ) {
	reply , err = handlers.setKV( c , in.Key , c.Body() , in.IfRevision )
	return
}

// postRawKV is putRawKV for `curl --data-binary`, which posts.
//
// @route("POST /api/kv/{key}", summary="Set a value from plain text (POST)",
//     tag="Store", feature="kv", body_type="text/plain", errors=(409, 413),
//     description="Store the raw body under key, creating it or replacing what is there. "
//         "Same as PUT to the same address, except that append=true adds the body to the end instead, and "
//         "push=top or push=end adds it as one item to a list. A list is a JSON array: the first push makes it, max "
//         "keeps it to that many items, and GET with index reads one. 409 for a push to a value that is not a list, "
//         "once the account keeps kv.max_keys_per_account keys, or when if_revision is not the value's revision any more.",
//     mcp_http="The plain-text door for curl. Agents use kv_set, which takes the value in JSON.",
// )
func ( handlers *Handlers ) postRawKV( c fiber.Ctx , in *postRawKVRequest ) ( reply *kvSetReply , err error ) {
	switch {
	case in.Append && in.Push != "":
		err = refuse( fiber.StatusBadRequest , "give append or push, not both" )
		return
	case in.Max > 0 && in.Push == "":
		err = refuse( fiber.StatusBadRequest , "max goes with push" )
		return
	case in.Push != "":
		reply , err = handlers.pushKV( c , in.Key , c.Body() , in.Push , in.Max , in.IfRevision )
		return
	case in.Append:
		reply , err = handlers.appendKV( c , in.Key , c.Body() , in.IfRevision )
		return
	}
	reply , err = handlers.setKV( c , in.Key , c.Body() , in.IfRevision )
	return
}

// @route("DELETE /api/kv/{key}", summary="Delete a value",
//     tag="Store", feature="kv",
//     description="Delete the value stored under key. It can be put back for ten minutes with "
//         "POST /api/store/{key}/restore.",
//     mcp_http="The curl door to the same delete as kv_delete, which agents use.",
// )
func ( handlers *Handlers ) deleteRawKV( c fiber.Ctx , in *kvKeyPath ) ( reply *okReply , err error ) {
	reply , err = handlers.deleteKV( c , in.Key )
	return
}

// ---------------------------------------------------------------------------
// The JSON door: the Store screen and the MCP tools
// ---------------------------------------------------------------------------

type listKVRequest struct {
	Page
	Prefix string `json:"prefix,omitempty" query:"prefix" jsonschema:"maxLength=200" jsonschema_description:"Keep keys that start with this." error:"a prefix is at most 200 characters"`
	Q      string `json:"q,omitempty" query:"q" jsonschema:"maxLength=200" jsonschema_description:"Keep keys that contain this, in any case." error:"q is at most 200 characters"`
	Sort   string `json:"sort,omitempty" query:"sort" jsonschema:"enum=key,enum=size,enum=updated_at,enum=created_at" jsonschema_description:"Field to sort the whole list by. Default key." error:"sort must be key, size, updated_at or created_at"`
	Direction
}

type listKVReply struct {
	Values []kvRow `json:"values"`
	Paged
}

// @route("GET /api/store", summary="List your keys",
//     tag="Store", feature="kv",
//     description="Your keys, a page at a time, without their values: key, size in bytes, and when each was "
//         "made and last set. next is the offset of the following page, or null on the last one.",
//     mcp="kv_list", read_only=True, enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) listKV( c fiber.Ctx , in *listKVRequest ) ( reply *listKVReply , err error ) {
	values , err := models.ListKV( handlers.store( c ) , security.UserFrom( c ).ID , in.Prefix )
	if err != nil { return }
	rows := make( []kvRow , 0 , len( values ) )
	for index := range values {
		rows = append( rows , newKVRow( &values[ index ] ) )
	}
	reply = &listKVReply{}
	reply.Values , reply.Paged = sortedPage( matchRows( rows , in.Q , "key" ) , in.Sort , in.Direction , in.Page )
	return
}

// @route("GET /api/store/{key}", summary="Get a value",
//     tag="Store", feature="kv",
//     description="The value stored under key, with its size, its revision and when it was made and last set. "
//         "tail_lines or tail_bytes reads only the end of it. When it is a list, index reads one item: 0 is the "
//         "first, -1 the last; 404 when there is no such item, 409 when the value is not a list.",
//     mcp="kv_get", read_only=True, enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) getKV( c fiber.Ctx , in *getKVRequest ) ( reply *kvValueReply , err error ) {
	kv , get_err := models.GetKV( handlers.store( c ) , security.UserFrom( c ).ID , in.Key )
	if get_err != nil {
		err = kvRefusal( get_err )
		return
	}
	text , partial , items , err := in.part( kv )
	if err != nil { return }
	reply = newKVValueReply( kv )
	reply.Value , reply.Partial , reply.Items = text , partial , items
	return
}

type setKVRequest struct {
	kvKeyPath
	kvExpect
	Value string `json:"value" jsonschema_description:"The text to store, up to kv.max_value_bytes bytes. May be empty." error:"value must be a string"`
}

// @route("POST /api/store/{key}", summary="Set a value",
//     tag="Store", feature="kv", errors=(409, 413),
//     description="Store value under key, creating it or replacing what is there. 409 once the account keeps "
//         "kv.max_keys_per_account keys, or when if_revision is not the value's revision any more (the reply's "
//         "revision is the one it is at); 413 for a value over kv.max_value_bytes. The value replaced is kept as a "
//         "version.",
//     mcp="kv_set", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) postKV( c fiber.Ctx , in *setKVRequest ) ( reply *kvSetReply , err error ) {
	reply , err = handlers.setKV( c , in.Key , []byte( in.Value ) , in.IfRevision )
	return
}

type appendKVRequest struct {
	kvKeyPath
	kvExpect
	Value string `json:"value" jsonschema_description:"The text to add, exactly as given: start or end it with a newline if it is a line." error:"value must be a string"`
}

// @route("POST /api/store/{key}/append", summary="Append to a value",
//     tag="Store", feature="kv", errors=(409, 413),
//     description="Add text to the end of the value stored under key, creating it when it is not there. Two "
//         "appends at once both land. 413 when the whole value would be over kv.max_value_bytes. A run of appends "
//         "keeps one version, the value before the first.",
//     mcp="kv_append", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) postAppendKV( c fiber.Ctx , in *appendKVRequest ) ( reply *kvSetReply , err error ) {
	reply , err = handlers.appendKV( c , in.Key , []byte( in.Value ) , in.IfRevision )
	return
}

type pushKVRequest struct {
	kvKeyPath
	kvExpect
	Value string `json:"value" jsonschema_description:"The text of the new item, exactly as given. It may have several lines." error:"value must be a string"`
	To    string `json:"to,omitempty" jsonschema:"enum=top,enum=end" jsonschema_description:"Where the item goes. Default top, where index 0 is the newest; at the end, index -1 is." error:"to must be top or end"`
	Max   int    `json:"max,omitempty" jsonschema:"minimum=1" jsonschema_description:"Keep only this many items, dropping them from the other end." error:"max must be 1 or more"`
}

// @route("POST /api/store/{key}/push", summary="Push to a list",
//     tag="Store", feature="kv", errors=(409, 413),
//     description="Add one item to the list stored under key, making the list when the key is not there. A list is "
//         "a value that is a JSON array; kv_get with index reads one item of it. Two pushes at once both land. 409 "
//         "when the value is not a list, 413 when it would be over kv.max_value_bytes. A run of pushes keeps one "
//         "version, the value before the first, and one more for each push that drops an item.",
//     mcp="kv_push", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) postPushKV( c fiber.Ctx , in *pushKVRequest ) ( reply *kvSetReply , err error ) {
	to := in.To
	if to == "" { to = "top" }
	reply , err = handlers.pushKV( c , in.Key , []byte( in.Value ) , to , in.Max , in.IfRevision )
	return
}

type replaceKVRequest struct {
	kvKeyPath
	kvExpect
	Find    string `json:"find" jsonschema:"minLength=1" jsonschema_description:"The exact text to look for, case and spaces included. Not a pattern." error:"find is the text to look for, and may not be empty"`
	Replace string `json:"replace" jsonschema_description:"What to put in its place. Empty removes it." error:"replace must be a string"`
	All     bool   `json:"all,omitempty" jsonschema_description:"Replace every match. Left out, more than one match is refused."`
}

type kvReplaceReply struct {
	Ok bool `json:"ok"`
	kvRow
	Replaced int `json:"replaced" jsonschema_description:"How many matches were replaced."`
}

// @route("POST /api/store/{key}/replace", summary="Find and replace in a value",
//     tag="Store", feature="kv", errors=(409, 413),
//     description="Replace find with replace inside the value stored under key, without sending the rest of it. "
//         "409 when the text is not there, or is there more than once (the reply's matches says how often) and all "
//         "is not set. The value before is kept as a version.",
//     mcp="kv_replace", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) replaceKV( c fiber.Ctx , in *replaceKVRequest ) ( reply *kvReplaceReply , err error ) {
	kv , replaced , replace_err := models.ReplaceKV( handlers.store( c ) , security.UserFrom( c ).ID , in.Key , in.Find , in.Replace , in.All , kvWriter( c ) , handlers.kvLimits() , in.IfRevision )
	if replace_err != nil {
		err = kvRefusal( replace_err )
		return
	}
	written := handlers.kvWritten( c , "value edited" , kv , false )
	reply = &kvReplaceReply{ Ok: true , kvRow: written.kvRow , Replaced: replaced }
	return
}

// kvVersionRow is a version's details without its value, for the list.
type kvVersionRow struct {
	Revision  uint64    `json:"revision"`
	Size      int       `json:"size" jsonschema_description:"The value's length in bytes."`
	UpdatedAt time.Time `json:"updated_at" jsonschema_description:"When this version was written."`
	UpdatedBy string    `json:"updated_by,omitempty" jsonschema_description:"How it was written: browser, or key <name>."`
}

func ( kvVersionRow ) APIName() ( name string ) { name = "StoredVersionInfo"; return }

func newKVVersionRow( version *models.KVVersion ) ( row kvVersionRow ) {
	row = kvVersionRow{ Revision: version.Revision , Size: len( version.Value ) , UpdatedAt: version.UpdatedAt , UpdatedBy: version.UpdatedBy }
	return
}

type listKVVersionsRequest struct {
	kvKeyPath
	Page
}

type listKVVersionsReply struct {
	Versions []kvVersionRow `json:"versions"`
	Paged
}

// @route("GET /api/store/{key}/history", summary="List a value's versions",
//     tag="Store", feature="kv",
//     description="The earlier values of key, newest first, without their text. The value as it is now is not among "
//         "them. The last kv.max_versions_per_key are kept, and go when the key is deleted for good.",
//     mcp="kv_history", read_only=True, enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) listKVVersions( c fiber.Ctx , in *listKVVersionsRequest ) ( reply *listKVVersionsReply , err error ) {
	versions , list_err := models.ListKVVersions( handlers.store( c ) , security.UserFrom( c ).ID , in.Key )
	if list_err != nil {
		err = kvRefusal( list_err )
		return
	}
	rows := make( []kvVersionRow , 0 , len( versions ) )
	for index := range versions {
		rows = append( rows , newKVVersionRow( &versions[ index ] ) )
	}
	reply = &listKVVersionsReply{}
	reply.Versions , reply.Paged = cutPage( rows , in.Page )
	return
}

type kvVersionPath struct {
	kvKeyPath
	Revision uint64 `json:"revision" path:"revision" jsonschema:"minimum=1" jsonschema_description:"The version's revision, from the key's history." error:"invalid revision"`
}

type kvVersionReply struct {
	Key string `json:"key"`
	kvVersionRow
	Value string `json:"value"`
}

func ( kvVersionReply ) APIName() ( name string ) { name = "StoredVersion"; return }

// @route("GET /api/store/{key}/history/{revision}", summary="Get a version of a value",
//     tag="Store", feature="kv",
//     description="One earlier value of key, with its text.",
//     mcp="kv_version", read_only=True, enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) getKVVersion( c fiber.Ctx , in *kvVersionPath ) ( reply *kvVersionReply , err error ) {
	version , get_err := models.GetKVVersion( handlers.store( c ) , security.UserFrom( c ).ID , in.Key , in.Revision )
	if get_err != nil {
		err = kvRefusal( get_err )
		return
	}
	reply = &kvVersionReply{ Key: version.Key , kvVersionRow: newKVVersionRow( version ) , Value: version.Value }
	return
}

type restoreKVVersionRequest struct {
	kvVersionPath
	kvExpect
}

// @route("POST /api/store/{key}/history/{revision}/restore", summary="Restore a version of a value",
//     tag="Store", feature="kv", errors=(409, 413),
//     description="Set key back to an earlier value. The value it replaces is kept as a version, so this can be "
//         "undone the same way.",
//     mcp="kv_restore_version", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) restoreKVVersion( c fiber.Ctx , in *restoreKVVersionRequest ) ( reply *kvValueReply , err error ) {
	kv , restore_err := models.RestoreKVVersion( handlers.store( c ) , security.UserFrom( c ).ID , in.Key , in.Revision , kvWriter( c ) , handlers.kvLimits() , in.IfRevision )
	if restore_err != nil {
		err = kvRefusal( restore_err )
		return
	}
	handlers.kvWritten( c , "value version restored" , kv , false )
	reply = newKVValueReply( kv )
	return
}

// @route("POST /api/store/{key}/delete", summary="Delete a value",
//     bulk=True,
//     tag="Store", feature="kv",
//     description="Delete the value stored under key. It can be put back for ten minutes.",
//     mcp_note="kv_restore brings it back.",
//     mcp="kv_delete", destructive=True, enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) deleteStoreKV( c fiber.Ctx , in *kvKeyPath ) ( reply *okReply , err error ) {
	reply , err = handlers.deleteKV( c , in.Key )
	return
}

// @route("POST /api/store/{key}/restore", summary="Restore a deleted value",
//     bulk=True,
//     tag="Store", feature="kv", errors=(409,),
//     description="Put back a value deleted in the last ten minutes. 404 when there is nothing deleted under "
//         "key (or it was set again since); 409 when it was deleted too long ago.",
//     mcp="kv_restore", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) restoreKV( c fiber.Ctx , in *kvKeyPath ) ( reply *kvValueReply , err error ) {
	kv , restore_err := models.RestoreKV( handlers.store( c ) , security.UserFrom( c ).ID , in.Key )
	if restore_err != nil {
		if errors.Is( restore_err , models.ErrKVKey ) {
			err = kvRefusal( restore_err )
		} else {
			err = restoreRefusal( restore_err )
		}
		return
	}
	handlers.audit( c , logs.KindAdmin , "value restored" , fiber.Map{ "key": kv.Key } )
	handlers.Webhooks.EmitAs( handlers.store( c ) , webhookActor( c ) , models.EventKVSet , map[string]any{ "user_id": kv.UserID , "key": kv.Key , "size": len( kv.Value ) , "created": true } )
	reply = newKVValueReply( kv )
	return
}
