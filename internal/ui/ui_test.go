package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"net"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/zachbonham/meowmux/internal/player"
	"github.com/zachbonham/meowmux/internal/source"
)

type fakePlayback struct {
	pos               time.Duration
	paused, buffering bool
	stopped           bool
	sample            float64 // amplitude of the 1 kHz tone Samples returns
}

func (p *fakePlayback) Position() time.Duration     { return p.pos }
func (p *fakePlayback) Buffering() bool             { return p.buffering }
func (p *fakePlayback) Paused() bool                { return p.paused }
func (p *fakePlayback) SetPaused(v bool)            { p.paused = v }
func (p *fakePlayback) Seek(to time.Duration) error { p.pos = max(to, 0); return nil }
func (p *fakePlayback) Stop()                       { p.stopped = true }
func (p *fakePlayback) Wait() error                 { return nil }
func (p *fakePlayback) SampleRate() int             { return 44100 }
func (p *fakePlayback) Samples(dst []float64) {
	for i := range dst {
		dst[i] = p.sample * math.Sin(2*math.Pi*1000*float64(i)/44100)
	}
}

type fakeAudio struct {
	volume float64
	last   *fakePlayback
	err    error
}

func (a *fakeAudio) Play(context.Context, string) (Playback, error) {
	if a.err != nil {
		return nil, a.err
	}
	a.last = &fakePlayback{}
	return a.last, nil
}
func (a *fakeAudio) SetVolume(v float64) { a.volume = min(max(v, 0), 1) }
func (a *fakeAudio) Volume() float64     { return a.volume }

var testTrack = source.Track{
	Title: "Inside the Nebula", Artist: "PeerGynt Lobogris", Album: "Winter Solstice",
	Genres: []string{"spacerock", "rock"}, Duration: 4 * time.Minute, StreamURL: "x", Provider: "Jamendo",
	PageURL: "https://www.jamendo.com/track/1826705", License: "CC BY-NC-ND 3.0", LicenseURL: "http://creativecommons.org/licenses/by-nc-nd/3.0/",
}

func noCover(context.Context, string) (image.Image, error) { return nil, errors.New("no cover") }

func testOptions(audio Audio, tracks ...source.Track) Options {
	return Options{
		Audio:    audio,
		Load:     func(context.Context) ([]source.Track, error) { return tracks, nil },
		Services: []Service{{Name: "Jamendo", Search: func(context.Context, source.Query) ([]source.Track, error) { return nil, nil }}},
		Cover:    noCover,
	}
}

// send updates the model and returns the command without running it.
func send(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func press(m Model, k rune) (Model, tea.Cmd) {
	return send(m, tea.KeyPressMsg{Code: k, Text: string(k)})
}

// playing starts a model playing testTrack, or the given tracks.
func playing(t *testing.T, tracks ...source.Track) (Model, *fakeAudio) {
	t.Helper()
	if len(tracks) == 0 {
		tracks = []source.Track{testTrack}
	}
	audio := &fakeAudio{volume: 0.8}
	return startWith(t, testOptions(audio, tracks...)), audio
}

// startWith starts a model from opts, whose Audio must be a *fakeAudio, and
// waits until it plays.
func startWith(t *testing.T, opts Options) Model {
	t.Helper()
	m := New(opts)
	m, _ = send(m, tea.WindowSizeMsg{Width: 100, Height: 24})
	m, cmd := send(m, m.find()())
	m, _ = send(m, cmd())
	if m.state != statePlaying {
		t.Fatalf("state = %v, want playing", m.state)
	}
	return m
}

func screen(m Model) string { return ansi.Strip(m.View().Content) }

func TestShowsTrackAndCredit(t *testing.T) {
	m, audio := playing(t)
	audio.last.pos = 72 * time.Second
	got := screen(m)
	for _, want := range []string{
		testTrack.Title, testTrack.Artist, testTrack.Album, "spacerock", "1:12", "4:00", "Playing", "Volume 80%",
		"Music from Jamendo", "CC BY-NC-ND 3.0", testTrack.PageURL, "pause",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("screen is missing %q", want)
		}
	}
	t.Log("\n" + got)
}

func TestShowsAudiusCredit(t *testing.T) {
	tr := source.Track{
		Title: "Exoculo", Artist: "Siding Spring", Duration: 269 * time.Second, StreamURL: "x", Provider: "Audius",
		PageURL: "https://audius.co/sidingspring/exoculo", Copyright: "© 2024 Siding Spring", License: "Open Music License",
	}
	m, _ := playing(t, tr)
	got := screen(m)
	for _, want := range []string{"Music from Audius", "© 2024 Siding Spring", "Open Music License", tr.PageURL} {
		if !strings.Contains(got, want) {
			t.Errorf("screen is missing %q", want)
		}
	}
}

func TestFitsAnyWindow(t *testing.T) {
	m, _ := playing(t)
	failed := m.fail(errors.New(strings.Repeat("long error ", 30)))
	for _, model := range []Model{m, failed} {
		for w := 1; w <= 130; w += 8 {
			for h := 1; h <= 40; h += 2 {
				model, _ = send(model, tea.WindowSizeMsg{Width: w, Height: h})
				if gw, gh := lipgloss.Size(screen(model)); gw > w || gh > h {
					t.Fatalf("%dx%d window got %dx%d of content", w, h, gw, gh)
				}
			}
		}
	}
}

func TestPause(t *testing.T) {
	m, audio := playing(t)
	m, _ = send(m, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !audio.last.paused || !strings.Contains(screen(m), "Paused") {
		t.Error("space did not pause")
	}
	_, _ = send(m, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if audio.last.paused {
		t.Error("space did not resume")
	}
}

func TestVolumeAndMute(t *testing.T) {
	m, audio := playing(t)
	for range 10 {
		m, _ = press(m, '+')
	}
	if audio.volume != 1 {
		t.Errorf("volume = %v, want 1", audio.volume)
	}
	m, _ = press(m, '-')
	m, _ = press(m, 'm')
	if audio.volume != 0 || !strings.Contains(screen(m), "Muted") {
		t.Error("m did not mute")
	}
	m, _ = press(m, 'm')
	if audio.volume != 0.95 {
		t.Errorf("volume after unmute = %v, want 0.95", audio.volume)
	}
	m, _ = press(m, 'm')
	_, _ = press(m, '-')
	if audio.volume != 0.9 {
		t.Errorf("volume key while muted gave %v, want 0.9", audio.volume)
	}
}

func TestRestartIgnoresOldPlayback(t *testing.T) {
	m, audio := playing(t)
	old, oldAttempt := audio.last, m.attempt
	m, open := press(m, 'r')
	if !old.stopped {
		t.Error("old playback still running")
	}
	m, _ = send(m, endedMsg{oldAttempt, context.Canceled})
	if m.state != stateOpening {
		t.Errorf("stale end message changed state to %v", m.state)
	}
	// Pressing r again makes the first open stale; its audio must be stopped.
	m, _ = press(m, 'r')
	m, _ = send(m, open())
	if !audio.last.stopped || m.playback != nil {
		t.Error("stale playback was not stopped")
	}
}

func TestEndThenReplay(t *testing.T) {
	m, _ := playing(t)
	m, _ = send(m, endedMsg{m.attempt, nil})
	if !strings.Contains(screen(m), "Ended") {
		t.Error("end is not shown")
	}
	m, cmd := send(m, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if m, _ = send(m, cmd()); m.state != statePlaying {
		t.Errorf("state = %v, want playing", m.state)
	}
}

func TestErrorsCanBeRetried(t *testing.T) {
	loadErr := errors.New("offline")
	audio := &fakeAudio{err: errors.New("no stream")}
	o := testOptions(audio, testTrack)
	o.Load = func(context.Context) ([]source.Track, error) { return []source.Track{testTrack}, loadErr }
	m := New(o)
	m, _ = send(m, tea.WindowSizeMsg{Width: 100, Height: 24})
	m, _ = send(m, m.find()())
	if !strings.Contains(screen(m), "offline") {
		t.Error("search error is not shown")
	}

	loadErr = nil
	m, cmd := press(m, 'r')
	m, cmd = send(m, cmd())
	m, _ = send(m, cmd())
	if !strings.Contains(screen(m), "no stream") {
		t.Error("stream error is not shown")
	}

	audio.err = nil
	m, cmd = press(m, 'r')
	if m, _ = send(m, cmd()); m.state != statePlaying {
		t.Errorf("state = %v, want playing", m.state)
	}
}

func TestQuitStopsPlayback(t *testing.T) {
	m, audio := playing(t)
	m, cmd := press(m, 'q')
	if !audio.last.stopped || cmd == nil {
		t.Error("q did not stop and quit")
	}
	screen(m) // Bubble Tea draws once more after quitting; this must not panic
}

func TestRenderBars(t *testing.T) {
	got := renderBars([]float64{0, 0.25, 0.5, 1}, 2)
	want := []string{"         ██", "▁▁ ▄▄ ██ ██"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestVisualizerFollowsAudio(t *testing.T) {
	m, audio := playing(t)
	now := time.Now()
	run := func(frames int) time.Duration {
		var next time.Duration
		for range frames {
			now = now.Add(frameInterval)
			next = m.animate(now)
		}
		return next
	}

	audio.last.sample = 0.2
	if next := run(30); next != frameInterval {
		t.Errorf("next frame in %v while playing, want %v", next, frameInterval)
	}
	if peak := slices.Max(m.levels); peak < 0.5 {
		t.Errorf("peak = %v for a loud tone", peak)
	}
	if !strings.Contains(screen(m), "█") {
		t.Error("bars are not drawn")
	}

	audio.last.sample, audio.last.paused = 0, true
	if next := run(60); next != idleInterval {
		t.Errorf("next frame in %v after settling while paused, want %v", next, idleInterval)
	}
	if strings.Contains(screen(m), "█") {
		t.Error("bars did not fall while paused")
	}
}

func TestCoverIsDrawnInsideItsFrame(t *testing.T) {
	m, _ := playing(t)
	if len(m.View().Images) != 0 || !strings.Contains(screen(m), "♪") {
		t.Error("want the placeholder before the cover arrives")
	}

	m.track.ArtworkURL = "cover"
	m, _ = send(m, coverMsg{"another track", image.NewGray(image.Rect(0, 0, 1, 1))})
	if m.cover != nil {
		t.Error("accepted a cover for another track")
	}
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	m, _ = send(m, coverMsg{"cover", img})

	failed := m.fail(errors.New(strings.Repeat("a long error ", 60)))
	for _, model := range []Model{m, failed} {
		for w := minWidthForArt; w <= 140; w += 9 {
			for h := minHeightForArt; h <= 40; h += 4 {
				model, _ = send(model, tea.WindowSizeMsg{Width: w, Height: h})
				images := model.View().Images
				if len(images) != 1 || images[0].Image != img {
					t.Fatalf("%dx%d: cover is missing", w, h)
				}
				c := images[0]
				lines := strings.Split(screen(model), "\n")
				cell := func(x, y int) string { return ansi.Cut(lines[y], x, x+1) }
				if cell(c.X-1, c.Y-1) != "╭" || cell(c.X+c.Width, c.Y+c.Height) != "╯" {
					t.Fatalf("%dx%d: cover at %d,%d is not inside the frame", w, h, c.X, c.Y)
				}
			}
		}
	}

	// The box is square on screen, so the picture fills it, whatever the
	// shape of the terminal's cells.
	for _, cell := range [][2]int{{10, 20}, {10, 21}, {9, 22}, {8, 16}, {12, 20}} {
		m, _ := send(m, tea.ImageSupportMsg{CellWidth: cell[0], CellHeight: cell[1]})
		c := m.View().Images[0]
		lines := strings.Split(screen(m), "\n")
		if ansi.Cut(lines[c.Y-1], c.X+c.Width, c.X+c.Width+1) != "╮" {
			t.Errorf("%dx%d cells: frame is not %d columns wide inside", cell[0], cell[1], c.Width)
		}
		w, h := c.Width*cell[0], c.Height*cell[1]
		if d := w - h; 2*max(d, -d) > cell[0] {
			t.Errorf("%dx%d cells: box is %dx%d pixels, want square", cell[0], cell[1], w, h)
		}
	}

	m, _ = send(m, tea.WindowSizeMsg{Width: minWidthForArt - 1, Height: 24})
	if len(m.View().Images) != 0 {
		t.Error("cover is shown without room for it")
	}
}

func TestCoverIsFetchedOnceAndRetriedAfterFailure(t *testing.T) {
	m, _ := playing(t)
	m.track.ArtworkURL = "cover"
	cmd := m.fetchCover()
	if cmd == nil {
		t.Fatal("cover is not fetched")
	}
	m, _ = send(m, cmd())
	if m.cover != nil || m.fetchCover() == nil {
		t.Error("want a retry after a failed download")
	}
	m, _ = send(m, coverMsg{"cover", image.NewGray(image.Rect(0, 0, 1, 1))})
	if m.fetchCover() != nil {
		t.Error("cover is fetched again")
	}
}

func TestSeekKeys(t *testing.T) {
	m, audio := playing(t)
	audio.last.pos = 8 * time.Second
	m, _ = send(m, tea.KeyPressMsg{Code: tea.KeyRight})
	if audio.last.pos != 13*time.Second {
		t.Errorf("right moved to %v, want 13s", audio.last.pos)
	}
	for range 3 {
		m, _ = send(m, tea.KeyPressMsg{Code: tea.KeyLeft})
	}
	if audio.last.pos != 0 {
		t.Errorf("left moved to %v, want 0", audio.last.pos)
	}
	m, _ = send(m, endedMsg{m.attempt, nil})
	_, _ = send(m, tea.KeyPressMsg{Code: tea.KeyRight}) // must not panic
}

func TestCreditSurvivesSmallWindows(t *testing.T) {
	m, _ := playing(t)
	failed := m.fail(errors.New(strings.Repeat("long error ", 30)))
	for name, model := range map[string]Model{"playing": m, "failed": failed} {
		for w := minWidth; w <= 100; w += 5 {
			for h := minHeight; h <= 24; h++ {
				model, _ = send(model, tea.WindowSizeMsg{Width: w, Height: h})
				if got := screen(model); !strings.Contains(got, "Music from Jamendo") || !strings.Contains(got, "search") {
					t.Fatalf("%s at %dx%d lost the credit or help:\n%s", name, w, h, got)
				}
			}
		}
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: minWidth - 1, Height: 24})
	if !strings.Contains(strings.ReplaceAll(screen(m), "\n", " "), "Make the window bigger") {
		t.Error("no message in a tiny window")
	}
}

func TestDescribeErrors(t *testing.T) {
	timeout := &url.Error{Op: "Get", URL: "x", Err: context.DeadlineExceeded}
	refused := &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	for _, tt := range []struct {
		err  error
		want string
	}{
		{fmt.Errorf("a: %w", source.ErrRateLimited), "request limit"},
		{source.ErrUnauthorized, "client ID"},
		{timeout, "too long"},
		{fmt.Errorf("playback: %w", player.ErrStalled), "too long"},
		{fmt.Errorf("playback: %w", io.ErrUnexpectedEOF), "connection was lost"},
		{fmt.Errorf("open stream: %w", refused), "internet connection"},
		{&net.DNSError{Err: "no such host"}, "internet connection"},
		{errors.New("something else"), "something else"},
	} {
		if got := describe(tt.err); !strings.Contains(got, tt.want) {
			t.Errorf("describe(%v) = %q, want it to mention %q", tt.err, got, tt.want)
		}
	}
}

func TestNoRetryHintForBadClientID(t *testing.T) {
	m := New(testOptions(&fakeAudio{}, testTrack))
	m, _ = send(m, tea.WindowSizeMsg{Width: 100, Height: 24})
	m, _ = send(m, foundMsg{nil, source.ErrUnauthorized})
	if got := screen(m); !strings.Contains(got, "client ID") || strings.Contains(got, "to retry") || strings.Contains(got, "skip") {
		t.Errorf("unexpected screen:\n%s", got)
	}
}

func TestLayoutGrowsWithWindow(t *testing.T) {
	m, _ := playing(t)
	m, _ = send(m, tea.ImageSupportMsg{CellWidth: 10, CellHeight: 21})

	m, _ = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	small := m.layout()
	if small.artHeight != minArtHeight || small.barRows != barRows {
		t.Errorf("80x24: art %d rows and bars %d, want %d and %d as before", small.artHeight, small.barRows, minArtHeight, barRows)
	}

	m, _ = send(m, tea.WindowSizeMsg{Width: 142, Height: 33})
	big := m.layout()
	if big.artHeight <= small.artHeight || big.artWidth <= small.artWidth || big.infoWidth <= small.infoWidth || big.barRows <= small.barRows {
		t.Errorf("142x33: %+v did not grow from %+v", big, small)
	}
	if w := big.artWidth + gap + big.infoWidth; w > 142-2 {
		t.Errorf("142x33: %d columns are wider than the window", w)
	}
	// The text, bars included, is as tall as the cover beside it.
	lines := strings.Split(m.info(big, 32), "\n")
	if len(lines) != big.artHeight {
		t.Errorf("142x33: text is %d rows beside a %d-row cover", len(lines), big.artHeight)
	}

	// A tall, narrow window keeps room for the text.
	m, _ = send(m, tea.WindowSizeMsg{Width: 80, Height: 60})
	if l := m.layout(); l.infoWidth < minInfo {
		t.Errorf("80x60: text is %d wide, want at least %d", l.infoWidth, minInfo)
	}
}
