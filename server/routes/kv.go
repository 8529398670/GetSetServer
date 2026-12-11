package routes

import (
	errors "errors"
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
	limits = models.KVLimits{ MaxValueBytes: cfg.KV.MaxValueBytes , MaxKeysPerAccount: cfg.KV.MaxKeysPerAccount }
	return
}

// kvKeyPath is one key of your own store.
type kvKeyPath struct {
	Key string `json:"key" path:"key" jsonschema:"minLength=1,maxLength=200,pattern=^[A-Za-z0-9._~:@-]+$" jsonschema_description:"The key: 1-200 letters, digits and . _ ~ : @ -" error:"a key is 1-200 characters of letters, digits and . _ ~ : @ -"`
}

// kvRow is a value's details without the value, for lists.
type kvRow struct {
	Key       string    `json:"key"`
	Size      int       `json:"size" jsonschema_description:"The value's length in bytes."`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by,omitempty" jsonschema_description:"How the last write came in: browser, or key <name>."`
}

func ( kvRow ) APIName() ( name string ) { name = "StoredValueInfo"; return }

func newKVRow( kv *models.KV ) ( row kvRow ) {
	row = kvRow{ Key: kv.Key , Size: len( kv.Value ) , CreatedAt: kv.CreatedAt , UpdatedAt: kv.UpdatedAt , UpdatedBy: kv.UpdatedBy }
	return
}

// kvValueReply is one value with its details.
type kvValueReply struct {
	kvRow
	Value string `json:"value"`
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
	switch {
	case errors.Is( cause , models.ErrKVKey ) || errors.Is( cause , models.ErrKVNotText ):
		err = refuse( fiber.StatusBadRequest , cause.Error() )
	case errors.Is( cause , models.ErrKVTooBig ):
		err = refuse( fiber.StatusRequestEntityTooLarge , cause.Error() )
	case errors.Is( cause , models.ErrKVLimit ):
		err = refuse( fiber.StatusConflict , cause.Error() )
	case errors.Is( cause , models.ErrKVNotFound ):
		err = refuse( fiber.StatusNotFound , cause.Error() )
	default:
		err = cause
	}
	return
}

// setKV is every set, from either door.
func ( handlers *Handlers ) setKV( c fiber.Ctx , key string , value []byte ) ( reply *kvSetReply , err error ) {
	user := security.UserFrom( c )
	kv , created , set_err := models.SetKV( handlers.store( c ) , user.ID , key , value , kvWriter( c ) , handlers.kvLimits() )
	if set_err != nil {
		err = kvRefusal( set_err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "value set" , fiber.Map{ "key": kv.Key , "size": len( kv.Value ) , "created": created } )
	handlers.Webhooks.EmitAs( handlers.store( c ) , webhookActor( c ) , models.EventKVSet , map[string]any{ "user_id": user.ID , "key": kv.Key , "size": len( kv.Value ) , "created": created } )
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

// getRawKV answers the value itself, byte for byte as it was set, so
// `curl ... > file` gives back exactly what went in.
//
// @route("GET /api/kv/{key}", summary="Get a value as plain text",
//     tag="Store", feature="kv", reply_type="text/plain",
//     description="The value stored under key, exactly as it was set, as text/plain. A key that is not "
//         "there is a 404 (JSON, like every refusal).",
//     reply_description="The value",
//     mcp_http="The plain-text door for curl. Agents use kv_get, which answers the same value in JSON.",
// )
func ( handlers *Handlers ) getRawKV( c fiber.Ctx , in *kvKeyPath ) ( err error ) {
	kv , get_err := models.GetKV( handlers.store( c ) , security.UserFrom( c ).ID , in.Key )
	if get_err != nil {
		err = kvRefusal( get_err )
		return
	}
	c.Set( fiber.HeaderContentType , fiber.MIMETextPlainCharsetUTF8 )
	c.Set( fiber.HeaderCacheControl , "private, no-store" )
	err = c.SendString( kv.Value )
	return
}

const kvRawSetDescription = "The raw body is the value: UTF-8 text, up to kv.max_value_bytes. Use curl --data-binary " +
	"(plain -d drops newlines). An empty body stores an empty value. A browser session sends its csrf token in " +
	"the X-CSRF-Token header. When this instance's admin set a short address (GET /api/kv-url), an API key reaches " +
	"the same value at its base + key too."

// @route("PUT /api/kv/{key}", summary="Set a value from plain text",
//     tag="Store", feature="kv", body_type="text/plain", errors=(409, 413),
//     description="Store the raw body under key, creating it or replacing what is there. "
//         "Same as POST to the same address. 409 once the account keeps kv.max_keys_per_account keys.",
//     mcp_http="The plain-text door for curl. Agents use kv_set, which takes the value in JSON.",
// )
func ( handlers *Handlers ) putRawKV( c fiber.Ctx , in *kvKeyPath ) ( reply *kvSetReply , err error ) {
	reply , err = handlers.setKV( c , in.Key , c.Body() )
	return
}

// postRawKV is putRawKV for `curl --data-binary`, which posts.
//
// @route("POST /api/kv/{key}", summary="Set a value from plain text (POST)",
//     tag="Store", feature="kv", body_type="text/plain", errors=(409, 413),
//     description="Store the raw body under key, creating it or replacing what is there. "
//         "Same as PUT to the same address. 409 once the account keeps kv.max_keys_per_account keys.",
//     mcp_http="The plain-text door for curl. Agents use kv_set, which takes the value in JSON.",
// )
func ( handlers *Handlers ) postRawKV( c fiber.Ctx , in *kvKeyPath ) ( reply *kvSetReply , err error ) {
	reply , err = handlers.setKV( c , in.Key , c.Body() )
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
//     description="The value stored under key, with its size and when it was made and last set.",
//     mcp="kv_get", read_only=True, enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) getKV( c fiber.Ctx , in *kvKeyPath ) ( reply *kvValueReply , err error ) {
	kv , get_err := models.GetKV( handlers.store( c ) , security.UserFrom( c ).ID , in.Key )
	if get_err != nil {
		err = kvRefusal( get_err )
		return
	}
	reply = newKVValueReply( kv )
	return
}

type setKVRequest struct {
	kvKeyPath
	Value string `json:"value" jsonschema_description:"The text to store, up to kv.max_value_bytes bytes. May be empty." error:"value must be a string"`
}

// @route("POST /api/store/{key}", summary="Set a value",
//     tag="Store", feature="kv", errors=(409, 413),
//     description="Store value under key, creating it or replacing what is there. 409 once the account keeps "
//         "kv.max_keys_per_account keys; 413 for a value over kv.max_value_bytes.",
//     mcp="kv_set", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) postKV( c fiber.Ctx , in *setKVRequest ) ( reply *kvSetReply , err error ) {
	reply , err = handlers.setKV( c , in.Key , []byte( in.Value ) )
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
