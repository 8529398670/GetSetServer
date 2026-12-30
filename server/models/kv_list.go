package models

import (
	bytes "bytes"
	json "encoding/json"
	errors "errors"
	strings "strings"

	db "github.com/8529398670/GetSetServer/server/db"
)

// A value kept as a list: a JSON array, one item to a line, so it reads well
// as plain text too. Nothing marks a key as a list. A push makes one of a key
// that is not there or is empty, and refuses a value that is not an array
// rather than change text somebody wrote. Pushed items are strings; items of
// other kinds, in an array set by hand, are kept as they are.

var (
	ErrKVNotList = errors.New( "the value is not a list (a JSON array)" )
	ErrKVNoItem  = errors.New( "the list has no item at that index" )
)

// parseKVList is the items of a list. An empty value is an empty list.
func parseKVList( value string ) ( items []json.RawMessage , err error ) {
	trimmed := strings.TrimSpace( value )
	if trimmed == "" { return }
	// "null" would decode into no items, so the bracket is asked for.
	if trimmed[ 0 ] != '[' || json.Unmarshal( []byte( trimmed ) , &items ) != nil {
		items = nil
		err = ErrKVNotList
	}
	return
}

// formatKVList writes items as they are stored, one to a line.
func formatKVList( items []json.RawMessage ) ( value string , err error ) {
	out := bytes.Buffer{}
	out.WriteString( "[" )
	for index , item := range items {
		if index > 0 { out.WriteString( "," ) }
		out.WriteString( "\n  " )
		if err = json.Compact( &out , item ); err != nil { return }
	}
	if len( items ) > 0 { out.WriteString( "\n" ) }
	out.WriteString( "]" )
	value = out.String()
	return
}

// kvListItem is text as an item. <, > and & stay as typed.
func kvListItem( text string ) ( item json.RawMessage , err error ) {
	out := bytes.Buffer{}
	encoder := json.NewEncoder( &out )
	encoder.SetEscapeHTML( false )
	err = encoder.Encode( text )
	item = bytes.TrimSpace( out.Bytes() )
	return
}

// kvListKept says next, a list a push wrote, still has all of before, another
// one, in a row. No raw newline can be inside an item, so the text of before's
// items is only ever found at the start of an item.
func kvListKept( before string , next string ) ( result bool ) {
	kept := strings.TrimSuffix( strings.TrimPrefix( before , "[" ) , "\n]" )
	result = strings.Contains( next , kept + "," ) || strings.Contains( next , kept + "\n" )
	return
}

// PushKV adds text as one item to the list under key, at its top or its end,
// making the list when the key is not there. With keep over 0 the list is then
// cut to that many items, from the other end. items is how many it has now.
func PushKV( store *db.Store , user_id uint64 , key string , text []byte , top bool , keep int , by string , limits KVLimits , expect *uint64 ) ( kv *KV , created bool , items int , err error ) {
	if err = CheckKVValue( text , limits ); err != nil { return }
	item , err := kvListItem( string( text ) )
	if err != nil { return }
	kv , created , err = writeKV( store , user_id , key , by , limits , expect , func( _ *db.Tx , current *KV ) ( next kvEdit , edit_err error ) {
		list := []json.RawMessage{}
		if current != nil {
			if list , edit_err = parseKVList( current.Value ); edit_err != nil { return }
		}
		if top {
			list = append( []json.RawMessage{ item } , list... )
			if keep > 0 && len( list ) > keep { list = list[ :keep ] }
		} else {
			list = append( list , item )
			if keep > 0 && len( list ) > keep { list = list[ len( list ) - keep: ] }
		}
		items = len( list )
		pushed := string( text )
		next.pushed = &pushed
		next.value , edit_err = formatKVList( list )
		if edit_err == nil && len( next.value ) > limits.MaxValueBytes { edit_err = ErrKVTooBig }
		return
	} )
	if err != nil { items = 0 }
	return
}

// KVItem is the item of a list at index: 0 is the first, -1 the last. A string
// comes back as its text, anything else as JSON. items is how many there are.
func KVItem( value string , index int ) ( text string , items int , err error ) {
	list , err := parseKVList( value )
	if err != nil { return }
	items = len( list )
	if index < 0 { index += items }
	if index < 0 || index >= items {
		err = ErrKVNoItem
		return
	}
	if json.Unmarshal( list[ index ] , &text ) == nil && list[ index ][ 0 ] == '"' { return }
	out := bytes.Buffer{}
	err = json.Compact( &out , list[ index ] )
	text = out.String()
	return
}
