package models

import (
	json "encoding/json"
	math "math"
	regexp "regexp"
	strconv "strconv"
	strings "strings"
)

// Whether a value matches a watch's conditions, and which event a write is.
// Nothing here touches the database.

// patternReadMax is how much of a value a pattern looks at: it runs inside
// the write that triggered it, and every other writer waits for that.
const patternReadMax = 64 * 1024

// subject is a value being tested, parsed as JSON at most once.
type subject struct {
	text   string
	parsed bool
	root   any
	isJSON bool
}

func newSubject( text string ) ( value *subject ) {
	value = &subject{ text: text }
	return
}

// field is the text of a dotted JSON path, "" for the whole value. ok is
// false when it is not there.
func ( value *subject ) field( path string ) ( text string , ok bool ) {
	if path == "" {
		text , ok = value.text , true
		return
	}
	if value.parsed == false {
		value.parsed = true
		decoder := json.NewDecoder( strings.NewReader( value.text ) )
		decoder.UseNumber()
		value.isJSON = decoder.Decode( &value.root ) == nil && decoder.More() == false
	}
	if value.isJSON == false { return }
	found , ok := walkJSON( value.root , path )
	if ok == false { return }
	switch typed := found.( type ) {
	case string:
		text = typed
	case json.Number:
		text = typed.String()
	default:
		encoded , _ := json.Marshal( typed )
		text = string( encoded )
	}
	return
}

// walkJSON follows path. A name that has dots of its own is found first.
func walkJSON( root any , path string ) ( found any , ok bool ) {
	head , rest , more := strings.Cut( path , "." )
	switch typed := root.( type ) {
	case map[string]any:
		if found , ok = typed[ path ]; ok { return }
		next , there := typed[ head ]
		if there && more { found , ok = walkJSON( next , rest ) }
	case []any:
		index , err := strconv.Atoi( head )
		if err != nil || index < 0 || index >= len( typed ) { return }
		if more == false {
			found , ok = typed[ index ] , true
			return
		}
		found , ok = walkJSON( typed[ index ] , rest )
	}
	return
}

// parseNumber reads a plain number, spaces around it allowed.
func parseNumber( text string ) ( number float64 , ok bool ) {
	number , err := strconv.ParseFloat( strings.TrimSpace( text ) , 64 )
	ok = err == nil && math.IsNaN( number ) == false && math.IsInf( number , 0 ) == false
	return
}

func ( condition *WatchCondition ) holds( value *subject ) ( result bool ) {
	text , there := value.field( condition.Field )
	if condition.Op == OpExists {
		result = there != condition.Not
		return
	}
	if there == false { return }
	// `echo 5 | curl --data-binary @-` stores a newline nobody thinks of as
	// part of the value.
	line := strings.TrimSuffix( strings.TrimSuffix( text , "\n" ) , "\r" )
	switch condition.Op {
	case OpEquals:
		result = text == condition.Value || line == condition.Value
	case OpContains:
		result = strings.Contains( text , condition.Value )
	case OpStartsWith:
		result = strings.HasPrefix( text , condition.Value )
	case OpEndsWith:
		result = strings.HasSuffix( text , condition.Value ) || strings.HasSuffix( line , condition.Value )
	case OpMatches:
		pattern , err := regexp.Compile( condition.Value )
		if err != nil { return }
		if len( text ) > patternReadMax { text = text[ :patternReadMax ] }
		result = pattern.MatchString( text )
	default:
		number , is_number := parseNumber( text )
		if is_number == false { return }
		low , _ := parseNumber( condition.Value )
		high , _ := parseNumber( condition.High )
		switch condition.Op {
		case OpAbove:   result = number > low
		case OpAtLeast: result = number >= low
		case OpBelow:   result = number < low
		case OpAtMost:  result = number <= low
		case OpBetween: result = number >= low && number <= high
		default:        return
		}
	}
	result = result != condition.Not
	return
}

// matches says whether a value passes the conditions; with none, any does.
func ( spec *WatchSpec ) matches( value *subject ) ( result bool ) {
	if len( spec.Conditions ) == 0 { return true }
	for index := range spec.Conditions {
		if spec.Conditions[ index ].holds( value ) == spec.Any {
			result = spec.Any
			return
		}
	}
	result = spec.Any == false
	return
}

// kvWrite is one write as the watches see it: before is nil for a new key,
// added is nil unless it was an append or a push.
type kvWrite struct {
	before *subject
	after  *subject
	added  *subject
}

func newKVWrite( old *KV , next *KV ) ( write *kvWrite ) {
	write = &kvWrite{ after: newSubject( next.Value ) }
	if old != nil { write.before = newSubject( old.Value ) }
	if next.pushed != nil { write.added = newSubject( *next.pushed ) }
	if next.Appended {
		before := ""
		if old != nil { before = old.Value }
		if rest , ok := strings.CutPrefix( next.Value , before ); ok { write.added = newSubject( rest ) }
	}
	return
}

// eventFor is the one event a write is to this watch, "" for none.
func ( spec *WatchSpec ) eventFor( write *kvWrite ) ( event string ) {
	if spec.wants( WatchStart ) || spec.wants( WatchStop ) {
		before := write.before != nil && spec.matches( write.before )
		after := spec.matches( write.after )
		if after && before == false && spec.wants( WatchStart ) { return WatchStart }
		if before && after == false && spec.wants( WatchStop ) { return WatchStop }
	}
	created := write.before == nil
	switch {
	case created && spec.wants( WatchCreate ):
		event = WatchCreate
	case ( created || write.before.text != write.after.text ) && spec.wants( WatchChange ):
		event = WatchChange
	case spec.wants( WatchWrite ):
		event = WatchWrite
	default:
		return
	}
	tested := write.after
	if spec.AddedOnly && write.added != nil { tested = write.added }
	if spec.matches( tested ) == false { event = "" }
	return
}
