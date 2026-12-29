package main

import "testing"

func TestBrandDesktopEntryRenamesTheAppOnly(t *testing.T) {
	in := "[Desktop Entry]\nName=Alma\nExec=/opt/Alma/Alma %U\nIcon=alma\n[Desktop Action new]\nName=New chat\n"
	want := "[Desktop Entry]\nName=omalchemy\nExec=/opt/Alma/Alma %U\nIcon=alma\n[Desktop Action new]\nName=New chat\n"
	if got := brandDesktopEntry(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
