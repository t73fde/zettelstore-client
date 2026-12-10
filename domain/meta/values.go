//-----------------------------------------------------------------------------
// Copyright (c) 2020-present Detlef Stern
//
// This file is part of zettelstore-client.
//
// Zettelstore Client is licensed under the latest version of the EUPL
// (European Union Public License). Please see file LICENSE.txt for your rights
// and obligations under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2020-present Detlef Stern
//-----------------------------------------------------------------------------

package meta

import (
	"fmt"
	"iter"
	"slices"
	"strings"
	"time"

	zeroiter "t73f.de/r/zero/iter"
	"t73f.de/r/zsc/domain/id"
	"t73f.de/r/zsx"
	"t73f.de/r/zsx/input"
)

// Value ist a single metadata value.
type Value string

// AsBool returns the value interpreted as a bool.
func (val Value) AsBool() bool {
	if len(val) > 0 {
		switch val[0] {
		case '0', 'f', 'F', 'n', 'N':
			return false
		}
	}
	return true
}

// AsTime returns the value as a point in time, and whether it is a valid
// timestamp.
//
// A value with less than 14 digits is parsed with the matching layout prefix.
// Components that are not given default to their smallest value, resulting in
// January 1st and midnight, as specified for timestamp values.
//
// Timestamps denote local time, therefore the result is located in time.Local.
// Parsing them as UTC would shift the instant by the local offset, which shows
// up wherever the result is formatted with a time zone, e.g. in a feed.
//
// Callers must check the second result before using the time.
func (val Value) AsTime() (time.Time, bool) {
	// A prefix of even length is a valid layout, since every component of
	// id.TimestampLayout ends at an even position.
	if l := len(val); isTimestampLen(l) {
		if t, err := time.ParseInLocation(id.TimestampLayout[:l], string(val), time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// isTimestampLen reports whether a timestamp value may have l digits.
func isTimestampLen(l int) bool { return l >= 4 && l <= 14 && l&1 == 0 }

var daysPerMonth = [13]byte{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func daysInMonth(year uint16, month byte) byte {
	if month == 2 && year%4 == 0 && (year%100 != 0 || year%400 == 0) {
		return 29
	}
	return daysPerMonth[month]
}

// IsTimestamp reports whether s is a valid timestamp value.
//
// A timestamp is a sequence of 4, 6, 8, 10, 12, or 14 digits following the
// pattern YYYYMMDDhhmmss. A shorter sequence denotes a reduced precision;
// only the components present are checked. Each component must be within its
// usual range, where the day is checked against the length of the given month
// in the proleptic Gregorian calendar, including the leap year rule.
//
// Year 0000 is valid and denotes 1 BC in astronomical year numbering.
// A sequence longer than 14 digits is not valid; truncating a search value to
// 14 digits is up to the caller.
//
// A timestamp denotes local time, no time zone is involved.
func IsTimestamp(s string) bool {
	l := len(s)
	if !isTimestampLen(l) {
		return false
	}
	year := uint16(0)
	for i := range 4 {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return false
		}
		year = year*10 + uint16(ch-'0')
	}

	var month byte // will be set at pos 4 which occurs before pos 6, where it is used
	for pos := 4; pos < l; pos += 2 {
		hiCh, loCh := s[pos], s[pos+1]
		if hiCh < '0' || hiCh > '9' || loCh < '0' || loCh > '9' {
			return false
		}
		v := (hiCh-'0')*10 + (loCh - '0')
		switch pos {
		case 4:
			if v < 1 || v > 12 {
				return false
			}
			month = v
		case 6:
			if v < 1 || v > daysInMonth(year, month) {
				return false
			}
		case 8:
			if v > 23 {
				return false
			}
		default:
			if v > 59 {
				return false
			}
		}
	}
	return true
}

// IsTimestamp returns true if the value is a valid timestamp.
func (val Value) IsTimestamp() bool { return IsTimestamp(string(val)) }

// ExpandTimestamp makes a short-form timestamp larger.
func ExpandTimestamp(val Value) string {
	switch l := len(val); l {
	case 4: // YYYY
		return string(val) + "0101000000"
	case 6: // YYYYMM
		return string(val) + "01000000"
	case 8, 10, 12: // YYYYMMDD, YYYYMMDDhh, YYYYMMDDhhmm
		return string(val) + "000000"[:14-l]
	case 14: // YYYYMMDDhhmmss
		return string(val)
	default:
		if l > 14 {
			return string(val[:14])
		}
		return string(val)
	}
}

// Fields iterates over the value as a list/set of strings.
func (val Value) Fields() iter.Seq[string] {
	return strings.FieldsSeq(string(val))
}

// Elems iterates over the value as a list/set of values.
func (val Value) Elems() iter.Seq[Value] {
	return zeroiter.MapSeq(val.Fields(), func(s string) Value { return Value(s) })
}

// AsSlice transforms a value into a slice of strings.
func (val Value) AsSlice() []string {
	return strings.Fields(string(val))
}

// ToLower maps the value to lowercase runes.
func (val Value) ToLower() Value { return Value(strings.ToLower(string(val))) }

// TrimSpace removes all leading and remaining space from value
func (val Value) TrimSpace() Value {
	return Value(strings.TrimFunc(string(val), input.IsSpace))
}

// AsTags returns the value as a sequence of normalized tags.
func (val Value) AsTags() []string {
	return slices.Collect(zeroiter.MapSeq(
		val.Fields(),
		func(e string) string { return string(Value(e).ToLower().CleanTag()) }))
}

// CleanTag removes the number character ('#') from a tag value.
func (val Value) CleanTag() Value {
	if len(val) > 1 && val[0] == '#' {
		return val[1:]
	}
	return val
}

// NormalizeTag adds a missing prefix "#" to the tag
func (val Value) NormalizeTag() Value {
	if len(val) > 0 && val[0] == '#' {
		return val
	}
	return "#" + val
}

// Predefined metadata values.
const (
	ValueFalse                = "false"
	ValueTrue                 = "true"
	ValueIndexStateIncomplete = "incomplete"    // the index is not ready
	ValueIndexStateUnindexed  = "unindexed"     // the zettel is not known to the index
	ValueLangEN               = "en"            // Default for "lang"
	ValueRoleConfiguration    = "configuration" // A role for internal zettel
	ValueRoleTag              = "tag"           // A role for tag zettel
	ValueRoleRole             = "role"          // A role for role zettel
	ValueRoleZettel           = "zettel"        // A role for zettel
	ValueSyntaxCMark          = "cmark"         // Syntax: CommonMark
	ValueSyntaxCommonMark     = "commonmark"    // Syntax: CommonMark
	ValueSyntaxCSS            = "css"           // Syntax: CSS
	ValueSyntaxDraw           = "draw"          // Syntax: Drawing
	ValueSyntaxEMark          = "emark"         // Syntax: extended CommonMark
	ValueSyntaxGif            = "gif"           // Syntax: GIF image
	ValueSyntaxHTML           = "html"          // Syntax: HTML
	ValueSyntaxJPEG           = "jpeg"          // Syntax: JPEG image
	ValueSyntaxJPG            = "jpg"           // Syntax: JPEG image
	ValueSyntaxJS             = "js"            // Syntax: JavaScript
	ValueSyntaxMarkdown       = "markdown"      // Syntax: generic Markdown
	ValueSyntaxMD             = "md"            // Syntax: generic Markdown
	ValueSyntaxNone           = "none"          // Syntax: no syntax / content, just metadata
	ValueSyntaxPlain          = "plain"         // Syntax: plain text
	ValueSyntaxPNG            = "png"           // Syntax: PNG image
	ValueSyntaxSVG            = zsx.SyntaxSVG   // Syntax: SVG
	ValueSyntaxSxn            = "sxn"           // Syntax: S-Expression
	ValueSyntaxText           = "text"          // Syntax: plain text
	ValueSyntaxTxt            = "txt"           // Syntax: plain text
	ValueSyntaxWebp           = "webp"          // Syntax: WEBP image
	ValueSyntaxZmk            = "zmk"           // Syntax: Zettelmarkup
	ValueUserRoleCreator      = "creator"
	ValueUserRoleOwner        = "owner"
	ValueUserRoleReader       = "reader"
	ValueUserRoleWriter       = "writer"
	ValueVisibilityCreator    = "creator"
	ValueVisibilityExpert     = "expert"
	ValueVisibilityLogin      = "login"
	ValueVisibilityOwner      = "owner"
	ValueVisibilityPublic     = "public"
)

// DefaultSyntax is the default value for metadata 'syntax'.
const DefaultSyntax = ValueSyntaxPlain

// Visibility enumerates the variations of the 'visibility' meta key.
type Visibility int

// Supported values for visibility.
const (
	_ Visibility = iota
	VisibilityUnknown
	VisibilityPublic
	VisibilityCreator
	VisibilityLogin
	VisibilityOwner
	VisibilityExpert
)

var visMap = map[Value]Visibility{
	ValueVisibilityPublic:  VisibilityPublic,
	ValueVisibilityCreator: VisibilityCreator,
	ValueVisibilityLogin:   VisibilityLogin,
	ValueVisibilityOwner:   VisibilityOwner,
	ValueVisibilityExpert:  VisibilityExpert,
}
var revVisMap = map[Visibility]Value{}

func init() {
	for k, v := range visMap {
		revVisMap[v] = k
	}
}

// AsVisibility returns the visibility value of the given value string
func (val Value) AsVisibility() Visibility {
	if vis, ok := visMap[val]; ok {
		return vis
	}
	return VisibilityUnknown
}

func (v Visibility) String() string {
	if s, ok := revVisMap[v]; ok {
		return string(s)
	}
	return fmt.Sprintf("Unknown (%d)", v)
}

// UserRole enumerates the supported values of meta key 'user-role'.
type UserRole int

// Supported values for user roles.
const (
	_ UserRole = iota
	UserRoleUnknown
	UserRoleCreator
	UserRoleReader
	UserRoleWriter
	UserRoleOwner
)

var urMap = map[Value]UserRole{
	ValueUserRoleCreator: UserRoleCreator,
	ValueUserRoleReader:  UserRoleReader,
	ValueUserRoleWriter:  UserRoleWriter,
	ValueUserRoleOwner:   UserRoleOwner,
}

// AsUserRole role returns the user role of the given string.
func (val Value) AsUserRole() UserRole {
	if ur, ok := urMap[val]; ok {
		return ur
	}
	return UserRoleUnknown
}
