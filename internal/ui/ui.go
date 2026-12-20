// Package ui is the terminal interface.
package ui

import (
	"context"
	"image"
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

// Loader finds the track to play.
type Loader func(context.Context) (source.Track, error)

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
	load   Loader
	fetch  CoverFetcher

	state    state
	track    source.Track // zero until found
	cover    image.Image  // nil until downloaded, or if that failed
	playback Playback     // set exactly when state is statePlaying
	attempt  int          // identifies the current playback; older messages are stale
	err      error
	analyzer *visualizer.Analyzer // set with playback
	samples  []float64
	levels   []float64 // visualizer bars, from 0 to 1
	lastTick time.Time
	muted    float64 // level to restore on unmute; zero when not muted

	width, height int
	keys          keyMap
	styles        styles
	help          help.Model
	progress      progress.Model
}

func New(audio Audio, load Loader, fetch CoverFetcher) Model {
	ctx, cancel := context.WithCancel(context.Background())
	m := Model{
		ctx:      ctx,
		cancel:   cancel,
		audio:    audio,
		samples:  make([]float64, visualizer.WindowSize),
		load:     load,
		fetch:    fetch,
		keys:     defaultKeys(),
		help:     help.New(),
		progress: progress.New(progress.WithoutPercentage(), progress.WithFillCharacters('━', '─')),
	}
	m.setStyles(defaultStyles(true))
	return m
}

func (m *Model) setStyles(s styles) {
	m.styles = s
	m.progress.FullColor, m.progress.EmptyColor = s.progress, s.track
	m.help.Styles = help.Styles{
		Ellipsis: s.muted, ShortKey: s.helpKey, ShortDesc: s.muted, ShortSeparator: s.muted,
		FullKey: s.helpKey, FullDesc: s.muted, FullSeparator: s.muted,
	}
}

type (
	foundMsg struct {
		track source.Track
		err   error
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
	if m.playback == nil {
		return idleInterval
	}
	m.playback.Samples(m.samples)
	infoWidth, _ := m.layout()
	m.levels = m.analyzer.Update(m.samples, barCount(infoWidth), elapsed)
	if m.playback.Paused() && (len(m.levels) == 0 || slices.Max(m.levels) < 0.01) {
		return idleInterval // the bars have finished falling
	}
	return frameInterval
}

func (m Model) find() tea.Cmd {
	return func() tea.Msg {
		track, err := m.load(m.ctx)
		return foundMsg{track, err}
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.find(), tick(0), tea.RequestBackgroundColor)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		m.setStyles(defaultStyles(msg.IsDark()))
	case tickMsg:
		next := m.animate(time.Time(msg))
		return m, tick(next)

	case foundMsg:
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		m.track = msg.track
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
		m.state = stateEnded

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		// Keep m.playback: one more frame is drawn before the program exits.
		if m.playback != nil {
			m.playback.Stop()
		}
		m.cancel()
		return m, tea.Quit
	case key.Matches(msg, m.keys.Pause):
		switch m.state {
		case statePlaying:
			m.playback.SetPaused(!m.playback.Paused())
		case stateEnded, stateFailed:
			return m.restart()
		}
	case key.Matches(msg, m.keys.Restart):
		return m.restart()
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
	case m.track.StreamURL == "":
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
	open := func() tea.Msg {
		pb, err := m.audio.Play(m.ctx, url)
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
	if m.playback != nil {
		m.playback.Stop()
		m.playback, m.levels = nil, nil
	}
}

func (m Model) fail(err error) Model {
	m.state, m.err = stateFailed, err
	return m
}
