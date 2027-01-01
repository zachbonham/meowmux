package main

import (
	"os/exec"
	"runtime"
	"slices"
	"testing"
)

func TestBrowserCommand(t *testing.T) {
	const url = "https://audius.test/auth?a=1&b=2"
	linux := []string{"xdg-open", url}
	windows := []string{"rundll32", "url.dll,FileProtocolHandler", url}
	for _, tt := range []struct {
		name, goos string
		env        map[string]string
		want       []string // nil when there is no local browser
	}{
		{"linux with X11", "linux", map[string]string{"DISPLAY": ":0"}, linux},
		{"linux with Wayland", "linux", map[string]string{"WAYLAND_DISPLAY": "wayland-0"}, linux},
		{"linux without a display", "linux", nil, nil},
		{"linux over SSH", "linux", map[string]string{"DISPLAY": ":0", "SSH_CONNECTION": "x"}, nil},
		{"windows", "windows", nil, windows},
		{"windows over SSH", "windows", map[string]string{"SSH_CONNECTION": "x"}, nil},
	} {
		got, err := browserCommand(tt.goos, func(k string) string { return tt.env[k] }, url)
		if !slices.Equal(got, tt.want) || (err != nil) != (tt.want == nil) {
			t.Errorf("%s: got %q, %v; want %q", tt.name, got, err, tt.want)
		}
	}

	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath(windows[0]); err != nil {
			t.Error(err)
		}
	}
}
