// Package version says which meowmux this is, to people and to the services
// it calls.
package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

const dev = "dev"

// release is the version of a release build, set with
// -ldflags "-X github.com/zachbonham/meowmux/internal/version.release=1.0.0".
var release string

var (
	// Version is a release's number, such as "1.0.0", or "dev".
	Version = parse(build())
	// UserAgent is sent with every HTTP request.
	UserAgent = "meowmux/" + Version
)

// String describes the build for people. Builds between releases include Go's
// name for them, which holds the commit.
func String() string {
	s := "meowmux " + Version
	if b := build(); Version == dev && b != "" && b != "(devel)" {
		s += " (" + b + ")"
	}
	return s
}

// build is the version this was built as: the release's, or else the one Go
// records, which is the tag for "go install ...@v1.0.0".
func build() string {
	if release != "" {
		return release
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return ""
}

// Go names a commit without a tag by its time and hash, as in
// v1.0.1-0.20270101120000-0123456789ab.
var untagged = regexp.MustCompile(`\d{14}-[0-9a-f]{12}`)

// parse returns the release number in a build's version, or dev if it has none.
func parse(build string) string {
	if build == "" || build == "(devel)" || strings.HasSuffix(build, "+dirty") || untagged.MatchString(build) {
		return dev
	}
	return strings.TrimPrefix(build, "v")
}
