package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// themed starts a playing model that records the themes it saves.
func themed(t *testing.T, saveErr error) (Model, *[]string) {
	t.Helper()
	saved := &[]string{}
	opts := testOptions(&fakeAudio{volume: 0.8}, testTrack)
	opts.SaveTheme = func(name string) error {
		*saved = append(*saved, name)
		return saveErr
	}
	return startWith(t, opts), saved
}

// wait ages the notice, and delivers the result of any save.
func wait(m Model, d time.Duration) Model {
	if cmd := m.ageNotice(d); cmd != nil {
		m, _ = send(m, cmd())
	}
	return m
}

func TestThemeNameShowsThenFades(t *testing.T) {
	m, _ := themed(t, nil)
	if strings.Contains(screen(m), "Theme:") {
		t.Error("a theme name shows before t is pressed")
	}
	before := screen(m)
	m, _ = press(m, 't')
	name := "Theme: " + m.Theme()
	if got := screen(m); !strings.Contains(got, name) || !strings.Contains(got, "pause") {
		t.Errorf("want %q as well as the help:\n%s", name, got)
	}
	shown := m.renderNotice()
	m = wait(m, noticeTime-noticeFade/2)
	if !strings.Contains(screen(m), name) || m.renderNotice() == shown {
		t.Error("the name should still show, in a fading color")
	}
	m = wait(m, noticeFade)
	if got := screen(m); got != before {
		t.Errorf("the screen should be as it was, got:\n%s", got)
	}
}

func TestThemeNameFitsSmallWindows(t *testing.T) {
	m, _ := themed(t, nil)
	m, _ = press(m, 't')
	for h := minHeight; h < 30; h++ {
		for _, w := range []int{minWidth, 64, 100} {
			m, _ = send(m, tea.WindowSizeMsg{Width: w, Height: h})
			got := screen(m)
			if !strings.Contains(got, "Theme: "+m.Theme()) || !strings.Contains(got, testTrack.Title[:10]) {
				t.Errorf("%dx%d is missing the theme or title:\n%s", w, h, got)
			}
			if n := strings.Count(got, "\n") + 1; n != h {
				t.Errorf("%dx%d drew %d lines", w, h, n)
			}
		}
	}
}

func TestSavesTheThemeSettledOn(t *testing.T) {
	m, saved := themed(t, nil)
	m, _ = press(m, 't')
	m = wait(m, noticeTime/2)
	m, _ = press(m, 't') // shows the next name, and starts the time again
	m = wait(m, noticeTime/2+time.Millisecond)
	if len(*saved) != 0 {
		t.Errorf("saved %v while still choosing", *saved)
	}
	m = wait(m, noticeTime)
	m = wait(m, noticeTime)
	if want := []string{m.Theme()}; !slices.Equal(*saved, want) {
		t.Errorf("saved %v, want %v", *saved, want)
	}
}

func TestTicksAgeTheNotice(t *testing.T) {
	m, _ := themed(t, nil)
	now := time.Now()
	m, _ = send(m, tickMsg(now))
	m, _ = press(m, 't')
	m, _ = send(m, tickMsg(now.Add(time.Second)))
	if m.notice.text == "" {
		t.Error("the notice went too soon")
	}
	m, _ = send(m, tickMsg(now.Add(noticeTime)))
	if m.notice.text != "" || m.themeUnsaved {
		t.Error("the notice should be gone and the theme being saved")
	}
}

func TestQuittingSavesTheTheme(t *testing.T) {
	m, _ := themed(t, nil)
	if m.flushTheme() != nil {
		t.Error("nothing was picked, so nothing should be saved")
	}
	m, _ = press(m, 't')
	m, cmd := press(m, 'q')
	if m.themeUnsaved || cmd == nil {
		t.Error("quitting should save the theme")
	}
	if _, isQuit := cmd().(tea.QuitMsg); isQuit {
		t.Error("quit without saving first")
	}
}

func TestSaysWhenTheThemeIsNotSaved(t *testing.T) {
	m, _ := themed(t, errors.New("read-only"))
	m, _ = press(m, 't')
	m = wait(m, noticeTime)
	if !strings.Contains(screen(m), "Couldn't save the theme") {
		t.Errorf("no sign of the failure:\n%s", screen(m))
	}
	if m = wait(m, noticeTime); m.notice.text != "" {
		t.Error("the failure should fade too")
	}
}
