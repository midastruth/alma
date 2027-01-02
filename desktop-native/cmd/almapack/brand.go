package main

import "strings"

// brandName is what this fork's app is called where a person reads its name:
// the Dock, the menu bar, the app launcher. The bundle, the executable and
// the identifier keep upstream's, which the packaging, the updater and the
// installed `alma` command all go by.
const brandName = "omalchemy"

// brandDesktopEntry gives a Linux .desktop entry the name brandName.
func brandDesktopEntry(raw string) string {
	lines, main := strings.Split(raw, "\n"), false
	for i, l := range lines {
		if strings.HasPrefix(l, "[") {
			main = strings.TrimSpace(l) == "[Desktop Entry]"
		} else if main && strings.HasPrefix(l, "Name=") {
			lines[i] = "Name=" + brandName
		}
	}
	return strings.Join(lines, "\n")
}
