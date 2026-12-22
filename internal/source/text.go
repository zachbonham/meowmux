package source

import (
	"html"
	"strings"
	"unicode"
)

// Clean decodes HTML entities and drops control characters, so that uploaded
// metadata cannot send escape sequences to the terminal.
func Clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, html.UnescapeString(s)))
}
