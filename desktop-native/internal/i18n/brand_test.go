package i18n

import "testing"

func TestBrandNamesTheAppNotItsArguments(t *testing.T) {
	Name = "omalchemy"
	t.Cleanup(func() { Name = "" })
	for in, want := range map[string]string{
		"Alma를 재시작":                      "omalchemy를 재시작",
		"重启 Alma 即可":                     "重启 omalchemy 即可",
		"Open Alma Computer Use in Alma": "Open Alma Computer Use in omalchemy",
		"Almanac":                        "Almanac",
	} {
		if got := Brand(in); got != want {
			t.Errorf("Brand(%q) = %q, want %q", in, got, want)
		}
	}
	if got := T("no.such.key", "Alma opened {{f}}", "f", "Alma.md"); got != "omalchemy opened Alma.md" {
		t.Errorf("T = %q", got)
	}
}
