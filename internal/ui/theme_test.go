package ui

import (
	"image/color"
	"testing"
)

func TestThemesAreComplete(t *testing.T) {
	for _, th := range themes {
		for _, dark := range []bool{false, true} {
			s := th.p.styles(dark)
			if len(s.bars) != barRows {
				t.Errorf("%s dark=%v: %d bar colors, want %d", th.Name, dark, len(s.bars), barRows)
			}
			for name, c := range map[string]color.Color{"progress": s.progress, "track": s.track} {
				if _, _, _, a := c.RGBA(); a == 0 {
					t.Errorf("%s dark=%v: %s color is unset", th.Name, dark, name)
				}
			}
		}
	}
	if ThemeNames()[0] != DefaultTheme {
		t.Errorf("first theme is %q, want the default %q", ThemeNames()[0], DefaultTheme)
	}
}

func TestChoosingAndCyclingThemes(t *testing.T) {
	if got := New(testOptions(&fakeAudio{})).Theme(); got != DefaultTheme {
		t.Errorf("no theme chosen: got %q, want %q", got, DefaultTheme)
	}
	if got := New(Options{Theme: "nope"}).Theme(); got != DefaultTheme {
		t.Errorf("unknown theme: got %q, want %q", got, DefaultTheme)
	}
	m := New(Options{Theme: "ember"})
	if m.Theme() != "ember" {
		t.Fatalf("got %q, want ember", m.Theme())
	}
	seen := []string{m.Theme()}
	for range themes {
		m, _ = press(m, 't')
		seen = append(seen, m.Theme())
	}
	if seen[0] != seen[len(seen)-1] {
		t.Errorf("cycling through every theme did not return to the first: %v", seen)
	}
	if seen[1] == seen[0] {
		t.Errorf("t did not change the theme: %v", seen)
	}
}
