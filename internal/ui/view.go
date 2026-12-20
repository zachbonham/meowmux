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
	content, cover := m.render()
	v := tea.NewView(content)
	if cover != nil {
		v.Images = []tea.Image{*cover}
	}
	v.AltScreen = true
	v.WindowTitle = "meowmux"
	if m.track.Title != "" {
		v.WindowTitle = m.track.Title + " · " + m.track.Artist
	}
	return v
}

// render returns the screen's text, and the cover to draw over it if any.
func (m Model) render() (string, *tea.Image) {
	if m.width == 0 || m.height == 0 {
		return "", nil // the size is not known yet
	}
	if m.search.open {
		return m.fit(m.renderSearch()), nil
	}
	infoWidth, showArt := m.layout()
	body := lipgloss.NewStyle().Width(infoWidth).Render(m.info(infoWidth))
	if showArt {
		body = lipgloss.PlaceVertical(artHeight, lipgloss.Center, body)
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.art(), strings.Repeat(" ", gap), body)
	}

	// Place the body by hand, because the cover needs its exact position.
	bodyWidth, bodyHeight := lipgloss.Size(body)
	mainHeight := max(m.height-1, 1)
	x, y := max((m.width-bodyWidth)/2, 0), max((mainHeight-bodyHeight)/2, 0)
	main := lipgloss.NewStyle().Padding(y, 0, 0, x).Render(body)
	main = lipgloss.Place(m.width, mainHeight, lipgloss.Left, lipgloss.Top, main)

	var cover *tea.Image
	if showArt && m.cover != nil {
		cover = &tea.Image{Image: m.cover, X: x + 1, Y: y + 1, Width: artWidth - 2, Height: artHeight - 2}
	}

	m.help.SetWidth(max(m.width-2, 1))
	helpLine := lipgloss.PlaceHorizontal(m.width, lipgloss.Center, m.help.View(m.keys))
	if m.height < 2 {
		helpLine = ""
	}
	return m.fit(strings.TrimSuffix(main+"\n"+helpLine, "\n")), cover
}

// fit cuts anything too big for the window, so that a tiny one cannot wrap.
func (m Model) fit(s string) string {
	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(s)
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

// art is the frame for the cover, holding a placeholder until it arrives.
func (m Model) art() string {
	text := "♪"
	if m.cover != nil {
		text = ""
	}
	return m.styles.art.Width(artWidth).Height(artHeight).
		Align(lipgloss.Center, lipgloss.Center).Render(text)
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
		lines = append(lines, line(m.styles.text, m.status()+m.queuePosition()))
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

func (m Model) queuePosition() string {
	if len(m.queue) < 2 {
		return ""
	}
	return fmt.Sprintf("   Track %d of %d", m.index+1, len(m.queue))
}

func (m Model) status() string {
	var s string
	switch {
	case m.state == stateEnded:
		s = "■ Ended"
	case m.state == stateFailed:
		s = "✕ Failed"
	case m.playback == nil:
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
