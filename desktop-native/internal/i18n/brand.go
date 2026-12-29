package i18n

import (
	"regexp"
	"strings"
)

// Name is the app name this fork shows where upstream writes "Alma". main
// sets it; it is empty in tests, which read upstream's words. Ids, paths,
// the `alma` command and the bundle keep upstream's name.
var Name string

var brandWord = regexp.MustCompile(`\bAlma\b`)

// Brand is a text of the app's own with the app name in it. Never pass it
// what a person or a model wrote. The Alma Computer Use helper is an app of
// its own, listed by macOS under that name.
func Brand(s string) string {
	if Name == "" || !strings.Contains(s, "Alma") {
		return s
	}
	const helper, mark = "Alma Computer Use", "\x00"
	s = strings.ReplaceAll(s, helper, mark)
	return strings.ReplaceAll(brandWord.ReplaceAllLiteralString(s, Name), mark, helper)
}
