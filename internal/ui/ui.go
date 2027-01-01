// Package ui is the terminal interface.
package ui

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"

	"github.com/zachbonham/meowmux/internal/player"
	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/visualizer"
)

const (
	frameInterval = 33 * time.Millisecond // while the visualizer is moving
	idleInterval  = 200 * time.Millisecond
	volumeStep    = 0.05
	seekStep      = 5 * time.Second
)

// Audio plays tracks. Use FromPlayer to adapt a *player.Player.
type Audio interface {
	Play(ctx context.Context, url string) (Playback, error)
	SetVolume(level float64)
	Volume() float64
}

// Playback is one playing track.
type Playback interface {
	Position() time.Duration
	Buffering() bool
	SampleRate() int
	Samples(dst []float64) // the mono samples most recently heard
	Paused() bool
	SetPaused(bool)
	Seek(pos time.Duration) error
	Stop()
	Wait() error
}

type playerAudio struct{ *player.Player }

func FromPlayer(p *player.Player) Audio { return playerAudio{p} }

func (a playerAudio) Play(ctx context.Context, url string) (Playback, error) {
	pb, err := a.Player.Play(ctx, url)
	if err != nil {
		return nil, err // not pb, which would become a non-nil interface
	}
	return pb, nil
}

// CoverFetcher downloads a cover image.
type CoverFetcher func(ctx context.Context, url string) (image.Image, error)

// Service is a music service the search screen can use.
type Service struct {
	Name   string // shown to the user, such as "Jamendo"
	Search func(context.Context, source.Query) ([]source.Track, error)
}

// Options are the parts of the app the interface drives.
type Options struct {
	Audio Audio
	// Load finds the tracks to play at startup. It returns at least one, or an error.
	Load func(context.Context) ([]source.Track, error)
	// Services are the music services to search; the first is selected.
	Services []Service
	Cover    CoverFetcher
	// Theme names the colors to start with; unknown names get DefaultTheme.
	Theme string
	// SaveTheme remembers a theme picked with the theme key, for next time. It
	// may be nil.
	SaveTheme func(name string) error
	// Account offers signing in; nil hides it.
	Account *Account
	// OpenURL opens a link in the user's browser. It may be nil.
	OpenURL func(url string) error
}

type state int

const (
	stateFinding state = iota
	stateOpening
	statePlaying
	stateEnded
	stateFailed
)

type Model struct {
	ctx    context.Context
	cancel context.CancelFunc
	audio  Audio
	load   func(context.Context) ([]source.Track, error)
	fetch  CoverFetcher

	state    state
	queue    []source.Track
	index    int                // of track in queue
	track    source.Track       // zero until found
	stopOpen context.CancelFunc // ends the current attempt, even while it is opening
	cover    image.Image        // nil until downloaded, or if that failed
	playback Playback           // set exactly when state is statePlaying
	attempt  int                // identifies the current playback; older messages are stale
	err      error
	analyzer *visualizer.Analyzer // set with playback
	samples  []float64
	levels   []float64 // visualizer bars, from 0 to 1
	lastTick time.Time
	muted    float64 // level to restore on unmute; zero when not muted

	width, height int
	keys          keyMap
	styles        styles
	theme         int         // index in themes
	dark          bool        // whether the terminal background is dark
	background    color.Color // the terminal's; nil until it says
	saveTheme     func(name string) error
	themeUnsaved  bool // whether the theme was picked but not saved yet
	notice        notice
	searchKeys    searchKeyMap
	search        searchBox
	accountKeys   accountKeyMap
	account       accountBox
	help          help.Model
	progress      progress.Model

	// The size of a cell in pixels, once the terminal tells; see artWidth.
	cellWidth, cellHeight int
}

func New(o Options) Model {
	ctx, cancel := context.WithCancel(context.Background())
	m := Model{
		ctx:         ctx,
		cancel:      cancel,
		audio:       o.Audio,
		samples:     make([]float64, visualizer.WindowSize),
		load:        o.Load,
		fetch:       o.Cover,
		search:      newSearchBox(ctx, o.Services),
		searchKeys:  defaultSearchKeys(),
		account:     newAccountBox(ctx, o.Account, o.OpenURL),
		accountKeys: defaultAccountKeys(),
		keys:        defaultKeys(),
		saveTheme:   o.SaveTheme,
		help:        help.New(),
		progress:    progress.New(progress.WithoutPercentage(), progress.WithFillCharacters('━', '─')),
	}
	m.searchKeys.Service.SetEnabled(len(o.Services) > 1)
	m.keys.Account.SetEnabled(o.Account != nil)
	m.keys.Next.SetEnabled(false) // until there is a queue to move through
	m.keys.Previous.SetEnabled(false)
	m.theme = max(themeIndex(o.Theme), themeIndex(DefaultTheme))
	m.dark = true // until the terminal says otherwise
	m.applyTheme()
	return m
}

// Theme returns the name of the theme in use.
func (m Model) Theme() string { return themes[m.theme].Name }

func (m *Model) applyTheme() {
	s := themes[m.theme].p.styles(m.dark)
	m.styles = s
	m.search.setStyles(s)
	m.account.setStyles(s)
	m.progress.FullColor, m.progress.EmptyColor = s.progress, s.track
	m.help.Styles = help.Styles{
		Ellipsis: s.muted, ShortKey: s.helpKey, ShortDesc: s.muted, ShortSeparator: s.muted,
		FullKey: s.helpKey, FullDesc: s.muted, FullSeparator: s.muted,
	}
}

type (
	foundMsg struct {
		tracks []source.Track
		err    error
	}
	coverMsg struct {
		url string
		img image.Image // nil if the download failed
	}
	openedMsg struct {
		attempt  int
		playback Playback
		err      error
	}
	endedMsg struct {
		attempt int
		err     error
	}
	tickMsg time.Time
)

func tick(after time.Duration) tea.Cmd {
	return tea.Tick(after, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// animate updates the visualizer and returns the time until the next frame.
func (m *Model) animate(now time.Time) time.Duration {
	elapsed := now.Sub(m.lastTick)
	m.lastTick = now
	if m.playback == nil || m.search.open || m.account.visible {
		return idleInterval
	}
	m.playback.Samples(m.samples)
	m.levels = m.analyzer.Update(m.samples, barCount(m.layout().infoWidth), elapsed)
	if m.playback.Paused() && (len(m.levels) == 0 || slices.Max(m.levels) < 0.01) {
		return idleInterval // the bars have finished falling
	}
	return frameInterval
}

func (m Model) find() tea.Cmd {
	return func() tea.Msg {
		tracks, err := m.load(m.ctx)
		return foundMsg{tracks, err}
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.find(), tick(0), tea.RequestBackgroundColor, tea.RequestImageSupport)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ImageSupportMsg:
		m.cellWidth, m.cellHeight = msg.CellWidth, msg.CellHeight
	case tea.BackgroundColorMsg:
		m.dark, m.background = msg.IsDark(), msg.Color
		m.applyTheme()
	case tickMsg:
		now := time.Time(msg)
		save := m.ageNotice(now.Sub(m.lastTick))
		next := m.animate(now)
		if m.notice.fading() {
			next = frameInterval
		}
		return m, tea.Batch(tick(next), save)
	case themeSavedMsg:
		if msg.err != nil {
			m.notice = notice{text: "Couldn't save the theme", failed: true}
		}

	case foundMsg:
		if len(m.queue) > 0 {
			return m, nil // a search result was chosen first
		}
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		m.setQueue(msg.tracks, 0)
		return m.start()
	case coverMsg:
		// Without a cover the placeholder stays, so a failure needs no message.
		if msg.url == m.track.ArtworkURL {
			m.cover = msg.img
		}
	case openedMsg:
		if msg.attempt != m.attempt {
			if msg.playback != nil {
				msg.playback.Stop()
			}
			return m, nil
		}
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		m.state, m.playback = statePlaying, msg.playback
		m.analyzer = visualizer.New(msg.playback.SampleRate())
		return m, func() tea.Msg { return endedMsg{msg.attempt, msg.playback.Wait()} }
	case endedMsg:
		if msg.attempt != m.attempt {
			return m, nil
		}
		m.playback, m.levels = nil, nil
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		if m.index+1 < len(m.queue) {
			return m.skip(1)
		}
		m.state = stateEnded

	case searchDueMsg, resultsMsg:
		cmd := m.search.update(msg)
		return m, cmd
	case signInStartedMsg, signedInMsg, signedOutMsg:
		cmd := m.account.update(msg)
		return m, cmd
	case tea.KeyPressMsg:
		if m.account.visible {
			return m.handleAccountKey(msg)
		}
		if m.search.open {
			return m.handleSearchKey(msg)
		}
		return m.handleKey(msg)
	default:
		if m.account.visible { // pasted text and cursor blinks
			cmd := m.account.update(msg)
			return m, cmd
		}
		if m.search.open {
			cmd := m.search.update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m.quit()
	case key.Matches(msg, m.keys.Search):
		cmd := m.search.show()
		return m, cmd
	case key.Matches(msg, m.keys.Account):
		cmd := m.account.show()
		return m, cmd
	case key.Matches(msg, m.keys.Next):
		return m.skip(1)
	case key.Matches(msg, m.keys.Previous):
		return m.skip(-1)
	case key.Matches(msg, m.keys.Pause):
		switch m.state {
		case statePlaying:
			m.playback.SetPaused(!m.playback.Paused())
		case stateEnded, stateFailed:
			return m.restart()
		}
	case key.Matches(msg, m.keys.Theme):
		m.nextTheme()
	case key.Matches(msg, m.keys.Restart):
		return m.restart()
	case key.Matches(msg, m.keys.Back):
		m.seek(-seekStep)
	case key.Matches(msg, m.keys.Forward):
		m.seek(seekStep)
	case key.Matches(msg, m.keys.VolumeUp):
		m.changeVolume(volumeStep)
	case key.Matches(msg, m.keys.VolumeDown):
		m.changeVolume(-volumeStep)
	case key.Matches(msg, m.keys.Mute):
		if m.muted > 0 {
			m.audio.SetVolume(m.muted)
			m.muted = 0
		} else if v := m.audio.Volume(); v > 0 {
			m.muted = v
			m.audio.SetVolume(0)
		}
	}
	return m, nil
}

func (m *Model) seek(delta time.Duration) {
	if m.playback != nil {
		// On failure the track just keeps playing from where it was.
		_ = m.playback.Seek(m.playback.Position() + delta)
	}
}

func (m Model) quit() (tea.Model, tea.Cmd) {
	// Keep m.playback: one more frame is drawn before the program exits.
	if m.playback != nil {
		m.playback.Stop()
	}
	m.cancel()
	if save := m.flushTheme(); save != nil {
		return m, tea.Sequence(save, tea.Quit)
	}
	return m, tea.Quit
}

// setQueue replaces the queue and selects a track without starting it.
func (m *Model) setQueue(tracks []source.Track, index int) {
	m.queue = tracks
	m.keys.Next.SetEnabled(len(tracks) > 1)
	m.keys.Previous.SetEnabled(len(tracks) > 1)
	m.selectTrack(index)
}

func (m *Model) selectTrack(index int) {
	m.index = index
	if m.track.ArtworkURL != m.queue[index].ArtworkURL {
		m.cover = nil // tracks from one album share a cover
	}
	m.track = m.queue[index]
}

// skip moves through the queue, and does nothing at either end.
func (m Model) skip(delta int) (tea.Model, tea.Cmd) {
	next := m.index + delta
	if next < 0 || next >= len(m.queue) {
		return m, nil
	}
	m.selectTrack(next)
	return m.start()
}

func (m *Model) changeVolume(delta float64) {
	v := m.audio.Volume()
	if m.muted > 0 {
		v, m.muted = m.muted, 0
	}
	// Round to a whole percent so repeated steps do not drift.
	m.audio.SetVolume(math.Round((v+delta)*100) / 100)
}

// restart plays the track from the beginning, or repeats a failed search.
func (m Model) restart() (tea.Model, tea.Cmd) {
	switch {
	case m.state == stateFinding:
		return m, nil
	case len(m.queue) == 0:
		m.state, m.err = stateFinding, nil
		return m, m.find()
	}
	return m.start()
}

func (m Model) start() (tea.Model, tea.Cmd) {
	m.stop()
	m.attempt++
	m.state, m.err = stateOpening, nil
	attempt, url := m.attempt, m.track.StreamURL
	ctx, cancel := context.WithCancel(m.ctx)
	m.stopOpen = cancel
	open := func() tea.Msg {
		pb, err := m.audio.Play(ctx, url)
		return openedMsg{attempt, pb, err}
	}
	return m, tea.Batch(open, m.fetchCover())
}

// fetchCover returns nil if there is nothing to download.
func (m Model) fetchCover() tea.Cmd {
	url := m.track.ArtworkURL
	if url == "" || m.cover != nil {
		return nil
	}
	return func() tea.Msg {
		img, err := m.fetch(m.ctx, url)
		if err != nil {
			img = nil
		}
		return coverMsg{url, img}
	}
}

func (m *Model) stop() {
	if m.stopOpen != nil {
		m.stopOpen()
		m.stopOpen = nil
	}
	if m.playback != nil {
		m.playback.Stop()
		m.playback, m.levels = nil, nil
	}
}

func (m Model) fail(err error) Model {
	m.state, m.err = stateFailed, err
	return m
}
