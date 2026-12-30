package models

import (
	errors "errors"
	fmt "fmt"
	regexp "regexp"
	strings "strings"

	db "github.com/8529398670/GetSetServer/server/db"
	encryption "github.com/8529398670/GetSetServer/server/encryption"
)

// KVURL is an instance's short address for the plain-text store, set by its
// admin. While Enabled, a request with an API key of this instance reaches
// /api/kv/<key> also at /<slug>/<key>, or at /<key> when Slug is empty.
// /api/kv/<key> always keeps working.
type KVURL struct {
	Enabled bool   `json:"enabled"`
	Slug    string `json:"slug"`
}

const metaKVURLKey = "kv_url"

const (
	MinKVSlugGenerate = 4
	MaxKVSlugGenerate = 32
)

var (
	ErrKVSlug         = errors.New( "a slug is 1-64 characters of a-z, 0-9, - and _, starting with a letter or digit" )
	ErrKVSlugReserved = errors.New( "that slug is already a path of this server" )
	ErrKVSlugLength   = fmt.Errorf( "a generated slug is %d to %d characters" , MinKVSlugGenerate , MaxKVSlugGenerate )
)

var kvSlugRule = regexp.MustCompile( `^[a-z0-9][a-z0-9_-]{0,63}$` )

// kvSlugReserved are first path segments the server already answers, so no
// slug may take them.
var kvSlugReserved = map[string]bool{
	"api": true, "mcp": true, "metrics": true, "login": true, "i": true, "join": true, "docs": true,
	"admin": true, "account": true, "owner": true, "signed-out": true, "css": true, "js": true, "img": true, "vendor": true,
}

// kvRootReserved are single-segment paths the short address leaves alone in
// root mode: the ones a script holding a key may still call for themselves.
// Keys with these names stay reachable at /api/kv/<key>.
var kvRootReserved = map[string]bool{
	"api": true, "mcp": true, "metrics": true, "login": true, "join": true, "docs": true,
	"favicon.ico": true, "icon.svg": true, "icon-192.png": true, "icon-512.png": true,
	"apple-touch-icon.png": true, "site.webmanifest": true, "robots.txt": true,
	"index.html": true, "docs.html": true,
}

// CleanKVSlug checks a slug an admin typed. Empty is the site root.
func CleanKVSlug( slug string ) ( cleaned string , err error ) {
	cleaned = strings.TrimSpace( slug )
	if cleaned == "" { return }
	if kvSlugRule.MatchString( cleaned ) == false {
		err = ErrKVSlug
		return
	}
	if kvSlugReserved[ cleaned ] {
		err = ErrKVSlugReserved
	}
	return
}

// GenerateKVSlug makes a random slug of a-z0-9.
func GenerateKVSlug( slug_length int ) ( slug string , err error ) {
	if slug_length < MinKVSlugGenerate || slug_length > MaxKVSlugGenerate {
		err = ErrKVSlugLength
		return
	}
	for {
		slug = encryption.GenerateSlug( slug_length )
		if kvSlugReserved[ slug ] == false { return }
	}
}

// GetKVURL is the instance's short address; off when none was saved.
func GetKVURL( store *db.Store ) ( value KVURL , err error ) {
	err = store.Get( db.BucketMeta , []byte( metaKVURLKey ) , &value )
	if errors.Is( err , db.ErrNotFound ) {
		value = KVURL{}
		err = nil
	}
	return
}

// SetKVURL saves the instance's short address after checking the slug.
func SetKVURL( store *db.Store , value KVURL ) ( saved KVURL , err error ) {
	if value.Slug , err = CleanKVSlug( value.Slug ); err != nil { return }
	if err = store.Put( db.BucketMeta , []byte( metaKVURLKey ) , value ); err != nil { return }
	saved = value
	return
}

// Base is the path prefix values are reached at: /<slug>/, /, or /api/kv/
// while the short address is off.
func ( value KVURL ) Base() ( base string ) {
	switch {
	case value.Enabled == false:
		base = "/api/kv/"
	case value.Slug == "":
		base = "/"
	default:
		base = "/" + value.Slug + "/"
	}
	return
}

// ShortKVKey says which key path names under this short address, or ok false
// when path is not one of its values.
func ( value KVURL ) ShortKVKey( path string ) ( key string , ok bool ) {
	if value.Enabled == false || strings.HasPrefix( path , "/" ) == false { return }
	rest := path[ 1: ]
	if value.Slug == "" {
		if strings.Contains( rest , "/" ) || kvRootReserved[ rest ] { return }
		key = rest
	} else {
		prefix := value.Slug + "/"
		if strings.HasPrefix( rest , prefix ) == false { return }
		key = rest[ len( prefix ): ]
		if strings.Contains( key , "/" ) { return }
	}
	ok = ValidKVKey( key )
	return
}
