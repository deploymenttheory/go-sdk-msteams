// Package identifier contains shared syntax checks. It never normalizes values
// or chooses a resource's identifier format.
package identifier

import (
	"regexp"
	"strings"
	"unicode"
)

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func UUID(value string) bool { return uuid.MatchString(value) }

func Text(value string) bool {
	return strings.TrimSpace(value) != "" && !strings.ContainsFunc(value, unicode.IsControl)
}

// Opaque accepts slash-bearing identities that the selected protocol escapes
// or splits explicitly. It rejects dot traversal and backslashes.
func Opaque(value string) bool {
	return Text(value) && value != "." && value != ".." && !strings.ContainsRune(value, '\\')
}

// Segment is for endpoints whose identifiers cannot contain a slash.
func Segment(value string) bool { return Opaque(value) && !strings.ContainsRune(value, '/') }
