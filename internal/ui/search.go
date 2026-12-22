package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/zachbonham/meowmux/internal/source"
)

const (
	// searchDelay is how long typing must pause before a search is sent,
	// which keeps the app well inside Jamendo's request limit.
	searchDelay    = 400 * time.Millisecond
	minSearchRunes = 2
	searchLimit    = 50
	maxSearchWidth = 100
)

type filter int

const (
	filterAll filter = iota
	filterTitle
	filterArtist
	filterGenre
	filterCount
)

func (f filter) String() string { return [...]string{"All", "Title", "Artist", "Genre"}[f] }

func (f filter) query(text string) source.Query {
	q := source.Query{Limit: searchLimit}
	switch f {
	case filterTitle:
		q.Title = text
	case filterArtist:
		q.Artist = text
	case filterGenre:
		q.Genre = text
	default:
		q.Text = text
	}
	return q
}

type searchState int

const (
	searchEmpty searchState = iota // nothing to search for yet
	searchPending
	searchDone
	searchFailed
)

// searchBox is the search screen. Its contents are kept while it is closed.
type searchBox struct {
	services []Service
	service  int // index in services
	ctx      context.Context
	cancel   context.CancelFunc // stops the request in flight; may be nil

	open    bool
	input   textinput.Model
	filter  filter
	state   searchState
	id      int // identifies the current search; older messages are stale
	results []source.Track
	cursor  int
	err     error
}

type (
	searchDueMsg struct{ id int }
	resultsMsg   struct {
		id     int
		tracks []source.Track
		err    error
	}
)

func newSearchBox(ctx context.Context, services []Service) searchBox {
	in := textinput.New()
	in.Prompt = "Search: "
	in.Placeholder = "type to find music"
	in.CharLimit = 100
	return searchBox{services: services, ctx: ctx, input: in}
}

func (s *searchBox) setStyles(st styles) {
	state := textinput.StyleState{Text: st.text, Placeholder: st.muted, Suggestion: st.muted, Prompt: st.title}
	ts := s.input.Styles()
	ts.Focused, ts.Blurred, ts.Cursor.Color = state, state, st.progress
	s.input.SetStyles(ts)
}

// serviceName is the selected service's name, or "" if there are none.
func (s *searchBox) serviceName() string {
	if len(s.services) == 0 {
		return ""
	}
	return s.services[s.service].Name
}

// nextService selects the next service and searches it for the same text.
func (s *searchBox) nextService() tea.Cmd {
	if len(s.services) < 2 {
		return nil
	}
	s.service = (s.service + 1) % len(s.services)
	return s.changed()
}

func (s *searchBox) show() tea.Cmd {
	s.open = true
	s.input.CursorEnd()
	return s.input.Focus()
}

func (s *searchBox) hide() {
	s.open = false
	s.input.Blur()
}

// changed discards the old results and schedules a search for the new text.
func (s *searchBox) changed() tea.Cmd {
	s.id++
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.results, s.cursor, s.err = nil, 0, nil
	if len([]rune(strings.TrimSpace(s.input.Value()))) < minSearchRunes {
		s.state = searchEmpty
		return nil
	}
	s.state = searchPending
	id := s.id
	return tea.Tick(searchDelay, func(time.Time) tea.Msg { return searchDueMsg{id} })
}

// submit sends the search now.
func (s *searchBox) submit() tea.Cmd {
	text := strings.TrimSpace(s.input.Value())
	if text == "" || len(s.services) == 0 {
		return nil
	}
	if s.cancel != nil {
		s.cancel()
	}
	s.id++ // also drops a search that is still waiting for typing to pause
	s.state, s.err = searchPending, nil
	ctx, cancel := context.WithCancel(s.ctx)
	s.cancel = cancel
	id, find, q := s.id, s.services[s.service].Search, s.filter.query(text)
	return func() tea.Msg {
		tracks, err := find(ctx, q)
		return resultsMsg{id, tracks, err}
	}
}

func (s *searchBox) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case searchDueMsg:
		if msg.id == s.id {
			return s.submit()
		}
		return nil
	case resultsMsg:
		if msg.id != s.id {
			return nil
		}
		s.cancel()
		s.cancel = nil
		s.results, s.cursor, s.err = msg.tracks, 0, msg.err
		s.state = searchDone
		if msg.err != nil {
			s.state = searchFailed
		}
		return nil
	}

	before := s.input.Value()
	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	if s.input.Value() != before {
		return tea.Batch(cmd, s.changed())
	}
	return cmd
}

func (s *searchBox) move(delta int) {
	s.cursor = max(min(s.cursor+delta, len(s.results)-1), 0)
}

type searchKeyMap struct {
	Play    key.Binding
	Up      key.Binding
	Down    key.Binding
	PgUp    key.Binding
	PgDown  key.Binding
	Filter  key.Binding
	Service key.Binding
	Back    key.Binding
	Quit    key.Binding
}

func defaultSearchKeys() searchKeyMap {
	return searchKeyMap{
		Play:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "play")),
		Up:     key.NewBinding(key.WithKeys("up"), key.WithHelp("↑/↓", "select")),
		Down:   key.NewBinding(key.WithKeys("down")),
		PgUp:   key.NewBinding(key.WithKeys("pgup")),
		PgDown: key.NewBinding(key.WithKeys("pgdown")),
		Filter: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "filter")),
		// Disabled unless there is more than one service.
		Service: key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "service"), key.WithDisabled()),
		Back:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Quit:    key.NewBinding(key.WithKeys("ctrl+c")),
	}
}

func (k searchKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Play, k.Up, k.Filter, k.Service, k.Back}
}

func (k searchKeyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var _ help.KeyMap = searchKeyMap{}

func (m Model) handleSearchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := &m.search
	switch {
	case key.Matches(msg, m.searchKeys.Quit):
		return m.quit()
	case key.Matches(msg, m.searchKeys.Back):
		s.hide()
	case key.Matches(msg, m.searchKeys.Up):
		s.move(-1)
	case key.Matches(msg, m.searchKeys.Down):
		s.move(1)
	case key.Matches(msg, m.searchKeys.PgUp):
		s.move(-m.resultRows())
	case key.Matches(msg, m.searchKeys.PgDown):
		s.move(m.resultRows())
	case key.Matches(msg, m.searchKeys.Service):
		cmd := s.nextService()
		return m, cmd
	case key.Matches(msg, m.searchKeys.Filter):
		s.filter = (s.filter + 1) % filterCount
		cmd := s.changed()
		return m, cmd
	case key.Matches(msg, m.searchKeys.Play):
		if len(s.results) == 0 {
			cmd := s.submit()
			return m, cmd
		}
		s.hide()
		m.setQueue(s.results, s.cursor)
		return m.start()
	default:
		cmd := s.update(msg)
		return m, cmd
	}
	return m, nil
}

// searchChrome is the number of lines on the search screen besides results:
// input, filters, blank, blank, now playing and help.
const searchChrome = 6

func (m Model) resultRows() int { return max(m.height-searchChrome, 1) }

func (m Model) renderSearch() string {
	width := max(min(m.width-2, maxSearchWidth), 1)
	s := m.search
	line := func(st lipgloss.Style, text string) string {
		return st.Render(ansi.Truncate(text, width, "…"))
	}

	s.input.SetWidth(max(width-lipgloss.Width(s.input.Prompt)-1, 1))
	var filters []string
	for f := range filterCount {
		st := m.styles.muted
		if f == s.filter {
			st = m.styles.selected
		}
		filters = append(filters, st.Render(" "+f.String()+" "))
	}
	tabs := strings.Join(filters, " ") + "  " + m.renderServices()
	lines := []string{s.input.View(), ansi.Truncate(tabs, width, "…"), ""}

	rows := m.resultRows()
	var body []string
	switch {
	case s.state == searchPending:
		body = []string{line(m.styles.muted, "Searching…")}
	case s.state == searchFailed:
		text := ansi.Wrap(describe(s.err)+" Press enter to retry.", width, "")
		body = strings.Split(m.styles.err.Render(text), "\n")
	case s.state == searchDone && len(s.results) == 0:
		body = []string{line(m.styles.muted, "No tracks found")}
	case s.state == searchDone:
		// Scroll just enough to keep the selection in the middle.
		first := max(min(s.cursor-rows/2, len(s.results)-rows), 0)
		for i := first; i < min(first+rows, len(s.results)); i++ {
			body = append(body, m.resultLine(s.results[i], i == s.cursor, width))
		}
	}
	for len(body) < rows {
		body = append(body, "")
	}
	lines = append(lines, body[:rows]...)

	playing := "Nothing playing"
	if m.track.Title != "" {
		playing = m.status() + "   " + joinNonEmpty(" · ", m.track.Title, m.track.Artist)
	}
	lines = append(lines, "", line(m.styles.muted, playing))

	m.help.SetWidth(width)
	lines = append(lines, m.help.View(m.searchKeys))
	x := (m.width - width) / 2
	return lipgloss.NewStyle().PaddingLeft(x).Render(strings.Join(lines, "\n"))
}

// renderServices names the service in use, or lists them all with the
// selected one highlighted when there is a choice.
func (m Model) renderServices() string {
	s := m.search
	if len(s.services) < 2 {
		return m.styles.muted.Render(joinNonEmpty(" ", "Music from", s.serviceName()))
	}
	parts := []string{m.styles.muted.Render("Music from")}
	for i, svc := range s.services {
		st := m.styles.muted
		if i == s.service {
			st = m.styles.selected
		}
		parts = append(parts, st.Render(" "+svc.Name+" "))
	}
	return strings.Join(parts, " ")
}

func (m Model) resultLine(t source.Track, selected bool, width int) string {
	mark := "  "
	if t.ID == m.track.ID {
		mark = "♪ "
	}
	length := fmt.Sprintf(" %6s ", clock(t.Duration))
	nameWidth := width - lipgloss.Width(length)
	if nameWidth < 10 {
		nameWidth, length = width, ""
	}
	name := ansi.Truncate(mark+joinNonEmpty(" · ", t.Title, t.Artist), nameWidth, "…")
	name += strings.Repeat(" ", max(nameWidth-lipgloss.Width(name), 0))
	st := m.styles.text
	if selected {
		st = m.styles.selected
	}
	return st.Render(name + length)
}
