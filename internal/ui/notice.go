package ui

import (
	"image/color"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	noticeTime = 3 * time.Second // how long a notice shows, including the fade
	noticeFade = time.Second
	fadeSteps  = 16
)

// notice is a short message that fades away. An empty one shows nothing.
type notice struct {
	text   string
	failed bool
	age    time.Duration
}

type themeSavedMsg struct{ err error }

// nextTheme switches theme and shows its name. The theme is saved once the
// name has faded, so that passing through others doesn't save each one.
func (m *Model) nextTheme() {
	m.theme = (m.theme + 1) % len(themes)
	m.applyTheme()
	m.notice = notice{text: "Theme: " + m.Theme()}
	m.themeUnsaved = m.saveTheme != nil
}

// flushTheme saves a newly picked theme. It returns nil if there is none.
func (m *Model) flushTheme() tea.Cmd {
	if !m.themeUnsaved {
		return nil
	}
	m.themeUnsaved = false
	save, name := m.saveTheme, m.Theme()
	return func() tea.Msg { return themeSavedMsg{save(name)} }
}

// ageNotice moves the notice on, and saves the theme when it has faded.
func (m *Model) ageNotice(elapsed time.Duration) tea.Cmd {
	if m.notice.text == "" {
		return nil
	}
	m.notice.age += elapsed
	if m.notice.age < noticeTime {
		return nil
	}
	m.notice = notice{}
	return m.flushTheme()
}

// fading reports whether the notice changes from frame to frame.
func (n notice) fading() bool { return n.text != "" && n.age >= noticeTime-noticeFade }

// renderNotice draws the notice in the middle of a line, or returns "".
func (m Model) renderNotice() string {
	n := m.notice
	if n.text == "" {
		return ""
	}
	style := m.styles.title
	if n.failed {
		style = m.styles.err
	}
	if n.fading() {
		done := float64(n.age-(noticeTime-noticeFade)) / float64(noticeFade)
		shades := lipgloss.Blend1D(fadeSteps, style.GetForeground(), m.backgroundColor())
		style = style.Foreground(shades[min(int(done*fadeSteps), fadeSteps-1)])
	}
	return lipgloss.PlaceHorizontal(m.width, lipgloss.Center, style.Render(ansi.Truncate(n.text, m.width, "…")))
}

// backgroundColor is the terminal's own, or a guess until it says.
func (m Model) backgroundColor() color.Color {
	switch {
	case m.background != nil:
		return m.background
	case m.dark:
		return color.Black
	default:
		return color.White
	}
}
