package version

import "testing"

func TestParse(t *testing.T) {
	for build, want := range map[string]string{
		"1.0.0":                                "1.0.0", // set by a release build
		"v1.2.3":                               "1.2.3", // go install at a tag
		"v1.1.0-rc.1":                          "1.1.0-rc.1",
		"":                                     "dev",
		"(devel)":                              "dev",
		"v1.0.0+dirty":                         "dev", // a tag with local changes
		"v0.0.0-20270101120000-0123456789ab":   "dev",
		"v1.0.1-0.20270101120000-0123456789ab": "dev",
		"v1.1.0-rc.1.0.20270101120000-0123456789ab":  "dev",
		"v1.0.1-0.20270101120000-0123456789ab+dirty": "dev",
	} {
		if got := parse(build); got != want {
			t.Errorf("parse(%q) = %q, want %q", build, got, want)
		}
	}
}
