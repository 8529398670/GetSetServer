package routes

import (
	errors "errors"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "github.com/8529398670/GetSetServer/server/apidoc"
	db "github.com/8529398670/GetSetServer/server/db"
	logs "github.com/8529398670/GetSetServer/server/logs"
	models "github.com/8529398670/GetSetServer/server/models"
)

// The store's short address. An instance admin may let API keys reach
// /api/kv/<key> also at /<slug>/<key>, or at /<key> with no slug. The path is
// rewritten in security.LoadUser once the key has named its instance
// (shortKVPath), so the short address is the same route with every rule of
// /api/kv. /api/kv/<key> keeps working either way.

// shortKVPath is security.Guard.ShortKVPath.
func shortKVPath( store *db.Store , path string ) ( rewritten string , ok bool ) {
	value , err := models.GetKVURL( store )
	if err != nil { return }
	key , ok := value.ShortKVKey( path )
	if ok { rewritten = "/api/kv/" + key }
	return
}

type kvURLReply struct {
	Enabled bool   `json:"enabled" jsonschema_description:"Whether API keys may use the short address."`
	Slug    string `json:"slug" jsonschema_description:"The first path segment of the short address. Empty: values sit at the site root."`
	Base    string `json:"base" jsonschema_description:"The path values are reached at with an API key: /<slug>/, /, or /api/kv/ while the short address is off. /api/kv/ always works too."`
}

func ( kvURLReply ) APIName() ( name string ) { name = "StoreAddress"; return }

func newKVURLReply( value models.KVURL ) ( reply *kvURLReply ) {
	reply = &kvURLReply{ Enabled: value.Enabled , Slug: value.Slug , Base: value.Base() }
	return
}

// @route("GET /api/kv-url", summary="The store's address",
//     tag="Store", feature="kv",
//     description="Where an API key reaches the plain-text store: /api/kv/<key>, and, when this instance's admin "
//         "turned it on, the short address base + <key>.",
//     mcp="kv_address", read_only=True, enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) getKVURL( c fiber.Ctx , in *apidoc.None ) ( reply *kvURLReply , err error ) {
	value , err := models.GetKVURL( handlers.store( c ) )
	if err != nil { return }
	reply = newKVURLReply( value )
	return
}

type setKVURLRequest struct {
	Enabled  bool   `json:"enabled" jsonschema_description:"Let API keys use the short address."`
	Slug     string `json:"slug,omitempty" jsonschema:"maxLength=64" jsonschema_description:"1-64 characters of a-z, 0-9, - and _. Empty or left out: values sit at the site root. Ignored when generate is given." error:"a slug is at most 64 characters"`
	Generate int    `json:"generate,omitempty" jsonschema:"minimum=0,maximum=32" jsonschema_description:"Make a random slug of this many characters of a-z0-9 (4 to 32) instead of using slug." error:"generate is 4 to 32"`
}

type setKVURLReply struct {
	Ok bool `json:"ok"`
	kvURLReply
}

// @route("POST /api/admin/kv-url", summary="Set the store's short address",
//     tag="Store", role=ADMIN, feature="kv",
//     description="Turn the short address on or off and set its slug: API keys of this instance then reach "
//         "/api/kv/<key> also at /<slug>/<key>, or at /<key> with an empty slug. generate makes a random "
//         "a-z0-9 slug of that length. Some slugs are refused because the server already answers them "
//         "(api, docs, admin, ...). /api/kv/<key> keeps working.",
//     mcp="admin_set_kv_address", enabled=handlers.kvOn,
// )
func ( handlers *Handlers ) setKVURL( c fiber.Ctx , in *setKVURLRequest ) ( reply *setKVURLReply , err error ) {
	value := models.KVURL{ Enabled: in.Enabled , Slug: in.Slug }
	if in.Generate != 0 {
		if value.Slug , err = models.GenerateKVSlug( in.Generate ); err != nil {
			err = refuse( fiber.StatusBadRequest , err.Error() )
			return
		}
	}
	saved , set_err := models.SetKVURL( handlers.store( c ) , value )
	if set_err != nil {
		if errors.Is( set_err , models.ErrKVSlug ) || errors.Is( set_err , models.ErrKVSlugReserved ) {
			err = refuse( fiber.StatusBadRequest , set_err.Error() )
		} else {
			err = set_err
		}
		return
	}
	handlers.audit( c , logs.KindAdmin , "changed the store address" , fiber.Map{ "enabled": saved.Enabled , "base": saved.Base() } )
	reply = &setKVURLReply{ Ok: true , kvURLReply: *newKVURLReply( saved ) }
	return
}
