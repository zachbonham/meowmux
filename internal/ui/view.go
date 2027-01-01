package ui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/zachbonham/meowmux/internal/source"
)

const (
	// The cover's frame, border included, takes this share of the window's
	// height, but at least minArtHeight rows. artWidth works out its width.
	artShare     = 0.6
	minArtHeight = 13
	gap          = 3
	// The text beside the cover is at most maxInfo wide for the smallest
	// cover, and wider in step with a bigger one. It gets at least minInfo.
	maxInfo = 72
	minInfo = 33
	// The smallest window that has room for the credit and the search screen.
	minWidth  = 30
	minHeight = 7
	// Below this width or height the art is dropped to make room for text.
	minWidthForArt  = 64
	minHeightForArt = minArtHeight + 2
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
	if m.width < minWidth || m.height < minHeight {
		return m.fit(m.styles.muted.Render(ansi.Wrap("Make the window bigger to see meowmux", m.width, ""))), nil
	}
	if m.account.visible {
		return m.fit(m.renderAccount()), nil
	}
	if m.search.open {
		return m.fit(m.renderSearch()), nil
	}
	l := m.layout()
	mainHeight := m.height - 1 // the last line is for help
	body := lipgloss.NewStyle().Width(l.infoWidth).Render(m.info(l, mainHeight))
	if l.showArt {
		body = lipgloss.PlaceVertical(l.artHeight, lipgloss.Center, body)
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.art(l), strings.Repeat(" ", gap), body)
	}

	// Place the body by hand, because the cover needs its exact position.
	bodyWidth, bodyHeight := lipgloss.Size(body)
	x, y := max((m.width-bodyWidth)/2, 0), max((mainHeight-bodyHeight)/2, 0)
	main := lipgloss.NewStyle().Padding(y, 0, 0, x).Render(body)
	main = lipgloss.Place(m.width, mainHeight, lipgloss.Left, lipgloss.Top, main)

	var cover *tea.Image
	if l.showArt && m.cover != nil {
		cover = &tea.Image{Image: m.cover, X: x + 1, Y: y + 1, Width: l.artWidth - 2, Height: l.artHeight - 2}
	}

	m.help.SetWidth(max(m.width-2, 1))
	helpLine := lipgloss.PlaceHorizontal(m.width, lipgloss.Center, m.help.View(m.keys))
	if n := m.renderNotice(); n != "" {
		if y+bodyHeight < mainHeight { // the line above the help is free
			main = main[:strings.LastIndex(main, "\n")+1] + n
		} else {
			helpLine = n
		}
	}
	return m.fit(main + "\n" + helpLine), cover
}

// fit cuts anything too big for the window, so that a tiny one cannot wrap.
func (m Model) fit(s string) string {
	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(s)
}

// layout is the size of the player screen's parts, which grow with the window.
type layout struct {
	showArt             bool
	artWidth, artHeight int // the cover's frame, border included
	infoWidth           int // the text beside the cover
	barRows             int // the most rows the visualizer may take
}

func (m Model) layout() layout {
	l := layout{artHeight: minArtHeight}
	l.showArt = m.width >= minWidthForArt && m.height >= minHeightForArt
	if l.showArt {
		// The help line is not part of the window's height here.
		h := max(int(float64(m.height-1)*artShare), minArtHeight)
		for h > minArtHeight && m.artWidth(h)+gap+minInfo > m.width-2 {
			h-- // too wide for the window: keep room for the text
		}
		l.artHeight, l.artWidth = h, m.artWidth(h)
	}
	l.infoWidth = m.width - 2
	if l.showArt {
		l.infoWidth -= l.artWidth + gap
	}
	l.infoWidth = max(min(l.infoWidth, maxInfo*l.artHeight/minArtHeight), 1)
	// The visualizer takes the rows the bigger cover adds, so the text beside
	// it stays as tall as the cover.
	l.barRows = barRows + l.artHeight - minArtHeight
	return l
}

// artWidth is the width of the cover's frame, border included. Inside it is
// as wide as it is tall on screen, so that a square cover fills it: Bubble Tea
// centers a picture only to the nearest cell, leaving any spare on the right.
func (m Model) artWidth(height int) int {
	cw, ch := m.cellWidth, m.cellHeight
	if cw <= 0 || ch <= 0 {
		cw, ch = 10, 20 // what Bubble Tea assumes when the terminal doesn't say
	}
	rows := height - 2
	cols := (rows*ch + cw/2) / cw
	return min(max(cols, rows), 3*rows) + 2
}

// art is the frame for the cover, holding a placeholder until it arrives.
func (m Model) art(l layout) string {
	text := "♪"
	if m.cover != nil {
		text = ""
	}
	return m.styles.art.Width(l.artWidth).Height(l.artHeight).
		Align(lipgloss.Center, lipgloss.Center).Render(text)
}

// info renders the track details in at most the given number of lines. When
// short of room it drops the least important ones, but never the credit.
func (m Model) info(l layout, height int) string {
	width := l.infoWidth
	line := func(s lipgloss.Style, text string) string {
		return s.Render(ansi.Truncate(text, width, "…"))
	}
	status := []string{line(m.styles.text, m.status()+m.queuePosition())}
	if m.state == stateFailed {
		hint := " Press r to retry."
		switch {
		case errors.Is(m.err, source.ErrUnauthorized):
			hint = "" // retrying cannot help until the app restarts
		case m.index+1 < len(m.queue):
			hint = " Press r to retry, or n for the next track."
		}
		status = strings.Split(m.styles.err.Render(ansi.Wrap(describe(m.err)+hint, width, "")), "\n")
	}
	t := m.track
	if t.Title == "" {
		if m.state != stateFailed {
			status = []string{line(m.styles.muted, "Finding a track…")}
		}
		return strings.Join(status[:min(len(status), height)], "\n")
	}

	// Title, artist, progress and credit always show; the rest shares spare.
	const fixed = 4
	status = status[:max(min(len(status), height-fixed), 1)]
	spare := height - fixed - len(status)
	take := func(n int) bool {
		if spare < n {
			return false
		}
		spare -= n
		return true
	}
	showLink := take(1)
	gapAboveBars := take(1)
	showGenres := len(t.Genres) > 0 && take(1)
	gapAboveCredit := take(1)
	rows := min(spare, l.barRows)
	if rows < minBarRows || m.state == stateFailed {
		rows = 0
	}

	lines := []string{line(m.styles.title, t.Title), line(m.styles.artist, joinNonEmpty(" · ", t.Artist, t.Album))}
	if showGenres {
		lines = append(lines, line(m.styles.muted, strings.Join(t.Genres, ", ")))
	}
	if gapAboveBars {
		lines = append(lines, "")
	}
	lines = append(lines, m.visualizer(width, rows)...)
	lines = append(lines, m.progressLine(width))
	lines = append(lines, status...)
	if gapAboveCredit {
		lines = append(lines, "")
	}
	// The providers' terms require this credit and a link to the track's page.
	link := m.styles.muted.Hyperlink(t.PageURL)
	lines = append(lines, line(link, joinNonEmpty(" · ", "Music from "+t.Provider, t.Copyright, t.License)))
	if showLink {
		lines = append(lines, line(link, t.PageURL))
	}
	return strings.Join(lines, "\n")
}

func (m Model) visualizer(width, rows int) []string {
	levels := m.levels
	if n := barCount(width); len(levels) != n {
		levels = make([]float64, n) // nothing playing, or just resized
	}
	lines := renderBars(levels, rows)
	colors := lipgloss.Blend1D(rows, m.styles.barsLow, m.styles.barsHigh)
	for i := range lines {
		lines[i] = lipgloss.NewStyle().Foreground(colors[rows-1-i]).Render(lines[i])
	}
	return lines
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
		s += "   Muted"
	} else {
		s += fmt.Sprintf("   Volume %.0f%%", m.audio.Volume()*100)
	}
	if a := m.account; a.state == accountSignedIn {
		s += "   " + a.account.Service + ": " + a.session.Name()
	}
	return s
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

func clock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
