package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	artWidth  = 26 // including the border; about square, as cells are 1:2
	artHeight = 13
	gap       = 3
	maxInfo   = 72
	// Below this width or height the art is dropped to make room for text.
	minWidthForArt  = 64
	minHeightForArt = artHeight + 2
)

func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = "meowmux"
	if m.track.Title != "" {
		v.WindowTitle = m.track.Title + " · " + m.track.Artist
	}
	return v
}

func (m Model) render() string {
	if m.width == 0 || m.height == 0 {
		return "" // the size is not known yet
	}
	infoWidth, showArt := m.layout()
	body := lipgloss.NewStyle().Width(infoWidth).Render(m.info(infoWidth))
	if showArt {
		body = lipgloss.JoinHorizontal(lipgloss.Center, m.art(), strings.Repeat(" ", gap), body)
	}

	m.help.SetWidth(max(m.width-2, 1))
	helpLine := lipgloss.PlaceHorizontal(m.width, lipgloss.Center, m.help.View(m.keys))
	main := lipgloss.Place(m.width, max(m.height-1, 1), lipgloss.Center, lipgloss.Center, body)
	if m.height < 2 {
		helpLine = ""
	}
	// Cut anything that still does not fit, so a tiny window cannot wrap.
	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(
		strings.TrimSuffix(main+"\n"+helpLine, "\n"))
}

// layout returns the width of the text beside the art, and whether the art fits.
func (m Model) layout() (infoWidth int, showArt bool) {
	showArt = m.width >= minWidthForArt && m.height >= minHeightForArt
	infoWidth = m.width - 2
	if showArt {
		infoWidth -= artWidth + gap
	}
	return max(min(infoWidth, maxInfo), 1), showArt
}

// art is a placeholder until covers are drawn.
func (m Model) art() string {
	return m.styles.art.Width(artWidth).Height(artHeight).
		Align(lipgloss.Center, lipgloss.Center).Render("♪")
}

func (m Model) info(width int) string {
	line := func(s lipgloss.Style, text string) string {
		return s.Render(ansi.Truncate(text, width, "…"))
	}
	t := m.track
	if t.Title == "" {
		if m.state == stateFailed {
			return m.errorText(width)
		}
		return line(m.styles.muted, "Finding a track…")
	}

	lines := []string{line(m.styles.title, t.Title), line(m.styles.artist, joinNonEmpty(" · ", t.Artist, t.Album))}
	if len(t.Genres) > 0 {
		lines = append(lines, line(m.styles.muted, strings.Join(t.Genres, ", ")))
	}
	const below = 5 // lines after the visualizer
	// Keep one line for help and one blank line above the bars.
	if rows := min(m.height-2-len(lines)-below, barRows); rows >= minBarRows && m.state != stateFailed {
		lines = append(lines, "")
		lines = append(lines, m.visualizer(width, rows)...)
	} else {
		lines = append(lines, "")
	}
	lines = append(lines, m.progressLine(width))
	if m.state == stateFailed {
		lines = append(lines, m.errorText(width))
	} else {
		lines = append(lines, line(m.styles.text, m.status()))
	}
	// Jamendo's terms require this credit and a link to the track's page.
	lines = append(lines, "",
		line(m.styles.muted, joinNonEmpty(" · ", "Music from "+t.Provider, licenseName(t.LicenseURL))),
		line(m.styles.muted.Hyperlink(t.PageURL), t.PageURL))
	return strings.Join(lines, "\n")
}

func (m Model) visualizer(width, rows int) []string {
	levels := m.levels
	if n := barCount(width); len(levels) != n {
		levels = make([]float64, n) // nothing playing, or just resized
	}
	lines := renderBars(levels, rows)
	for i := range lines {
		lines[i] = lipgloss.NewStyle().Foreground(m.styles.bars[rows-1-i]).Render(lines[i])
	}
	return lines
}

func (m Model) errorText(width int) string {
	text := "Error: " + m.err.Error() + " (press r to retry)"
	return m.styles.err.Render(ansi.Wrap(text, width, ""))
}

func (m Model) progressLine(width int) string {
	var pos time.Duration
	switch {
	case m.state == stateEnded:
		pos = m.track.Duration
	case m.playback != nil:
		pos = min(m.playback.Position(), m.track.Duration)
	}
	left, right := clock(pos)+" ", " "+clock(m.track.Duration)
	barWidth := width - len(left) - len(right)
	if barWidth < 5 {
		return m.styles.text.Render(ansi.Truncate(left+"/"+right, width, ""))
	}
	var done float64
	if m.track.Duration > 0 {
		done = float64(pos) / float64(m.track.Duration)
	}
	m.progress.SetWidth(barWidth)
	return m.styles.text.Render(left) + m.progress.ViewAs(done) + m.styles.text.Render(right)
}

func (m Model) status() string {
	var s string
	switch {
	case m.state == stateEnded:
		s = "■ Ended"
	case m.state == stateOpening:
		s = "… Loading"
	case m.playback.Paused():
		s = "⏸ Paused"
	case m.playback.Buffering():
		s = "… Buffering"
	default:
		s = "▶ Playing"
	}
	if m.muted > 0 {
		return s + "   Muted"
	}
	return fmt.Sprintf("%s   Volume %.0f%%", s, m.audio.Volume()*100)
}

func joinNonEmpty(sep string, parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, sep)
}

// licenseName shortens a Creative Commons URL, such as
// http://creativecommons.org/licenses/by-nc/3.0/, to "CC BY-NC 3.0".
func licenseName(url string) string {
	_, path, ok := strings.Cut(url, "creativecommons.org/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if !ok || len(parts) < 3 {
		return url
	}
	if parts[0] == "publicdomain" {
		if parts[1] == "zero" {
			return "CC0 " + parts[2]
		}
		return "Public domain"
	}
	return "CC " + strings.ToUpper(parts[1]) + " " + parts[2]
}

func clock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
