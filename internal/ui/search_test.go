package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/zachbonham/meowmux/internal/source"
)

func tracks(n int) []source.Track {
	ts := make([]source.Track, n)
	for i := range ts {
		ts[i] = testTrack
		ts[i].ID = fmt.Sprint(i)
		ts[i].Title = fmt.Sprintf("Song %d", i)
		ts[i].StreamURL = fmt.Sprint("url", i)
	}
	return ts
}

// searching returns a model on the search screen. Queries are recorded in *got.
func searching(t *testing.T, results []source.Track, searchErr error) (Model, *fakeAudio, *[]source.Query) {
	t.Helper()
	m, audio := playing(t)
	got := &[]source.Query{}
	m.search.services[0].Search = func(_ context.Context, q source.Query) ([]source.Track, error) {
		*got = append(*got, q)
		return results, searchErr
	}
	m, _ = press(m, '/')
	if !m.search.open {
		t.Fatal("/ did not open search")
	}
	return m, audio, got
}

func typeText(m Model, text string) Model {
	for _, r := range text {
		m, _ = press(m, r)
	}
	return m
}

// due sends the message that arrives when typing pauses, and runs the search.
func due(t *testing.T, m Model) Model {
	t.Helper()
	m, cmd := send(m, searchDueMsg{m.search.id})
	if cmd == nil {
		t.Fatal("no search was sent")
	}
	m, _ = send(m, cmd())
	return m
}

func pressKey(m Model, code rune) (Model, tea.Cmd) { return send(m, tea.KeyPressMsg{Code: code}) }

func TestSearchAndPlay(t *testing.T) {
	m, audio, got := searching(t, tracks(5), nil)
	old := audio.last
	// These letters are player shortcuts, but must be typed here.
	m = typeText(m, "qmp n")
	if m.search.input.Value() != "qmp n" || old.stopped {
		t.Fatalf("input = %q, stopped = %v", m.search.input.Value(), old.stopped)
	}
	m = due(t, m)
	if len(*got) != 1 || (*got)[0] != (source.Query{Text: "qmp n", Limit: searchLimit}) {
		t.Errorf("queries = %+v", *got)
	}
	t.Log("\n" + screen(m))

	m, _ = pressKey(m, tea.KeyDown)
	m, _ = pressKey(m, tea.KeyDown)
	m, _ = pressKey(m, tea.KeyEnter)
	if m.search.open || m.track.Title != "Song 2" || len(m.queue) != 5 || !old.stopped {
		t.Errorf("open = %v, track = %q, queue = %d, old stopped = %v", m.search.open, m.track.Title, len(m.queue), old.stopped)
	}
	if !strings.Contains(screen(m), "Track 3 of 5") {
		t.Error("queue position is not shown")
	}
}

func TestSearchFilters(t *testing.T) {
	m, _, got := searching(t, nil, nil)
	m = typeText(m, "jazz")
	for range filterCount {
		m = due(t, m)
		m, _ = pressKey(m, tea.KeyTab)
	}
	want := []source.Query{{Text: "jazz"}, {Title: "jazz"}, {Artist: "jazz"}, {Genre: "jazz"}}
	for i, q := range *got {
		want[i].Limit = searchLimit
		if q != want[i] {
			t.Errorf("query %d = %+v, want %+v", i, q, want[i])
		}
	}
	if len(*got) != len(want) || m.search.filter != filterAll {
		t.Errorf("sent %d queries, ended on %v", len(*got), m.search.filter)
	}
}

func TestOnlyTheLatestSearchCounts(t *testing.T) {
	m, _, got := searching(t, tracks(1), nil)
	m = typeText(m, "ab")
	firstID := m.search.id
	m = typeText(m, "c")
	if _, cmd := send(m, searchDueMsg{firstID}); cmd != nil {
		t.Error("searched before typing paused")
	}
	m, run := send(m, searchDueMsg{m.search.id})
	m = typeText(m, "d") // the search for "abc" is now out of date
	m, _ = send(m, run())
	if len(m.search.results) != 0 || m.search.state != searchPending {
		t.Error("accepted results for old text")
	}
	if len(*got) != 1 {
		t.Errorf("sent %d queries, want 1", len(*got))
	}
}

func TestSearchCancelsTheOldRequest(t *testing.T) {
	m, _, _ := searching(t, nil, nil)
	var ctx context.Context
	m.search.services[0].Search = func(c context.Context, _ source.Query) ([]source.Track, error) {
		ctx = c
		return nil, nil
	}
	m = typeText(m, "ab")
	m, run := send(m, searchDueMsg{m.search.id})
	run()
	_ = typeText(m, "c")
	if ctx.Err() == nil {
		t.Error("old request was not canceled")
	}
}

func TestSearchErrorCanBeRetried(t *testing.T) {
	m, _, got := searching(t, nil, errors.New("offline"))
	m = due(t, typeText(m, "jazz"))
	if !strings.Contains(screen(m), "offline") {
		t.Error("error is not shown")
	}
	m, cmd := pressKey(m, tea.KeyEnter)
	if cmd == nil {
		t.Fatal("enter did not retry")
	}
	m, _ = send(m, cmd())
	if len(*got) != 2 {
		t.Errorf("sent %d queries, want 2", len(*got))
	}
}

func TestNoResultsAndEscape(t *testing.T) {
	m, audio, _ := searching(t, nil, nil)
	m = due(t, typeText(m, "zzz"))
	if !strings.Contains(screen(m), "No tracks found") {
		t.Error("empty result is not shown")
	}
	m, _ = pressKey(m, tea.KeyEscape)
	if m.search.open || audio.last.stopped || m.track.Title != testTrack.Title {
		t.Error("escape should return to the same playing track")
	}
	m, _ = press(m, '/')
	if m.search.input.Value() != "zzz" {
		t.Error("search text was lost")
	}
}

func TestPasteIntoSearch(t *testing.T) {
	m, _, _ := searching(t, nil, nil)
	m, _ = send(m, tea.PasteMsg{Content: "space rock"})
	if m.search.input.Value() != "space rock" || m.search.state != searchPending {
		t.Errorf("input = %q, state = %v", m.search.input.Value(), m.search.state)
	}
}

func TestSearchFitsAndShowsSelection(t *testing.T) {
	m, _, _ := searching(t, tracks(50), nil)
	m = due(t, typeText(m, "song"))
	for _, cursor := range []int{0, 25, 49} {
		m.search.cursor = cursor
		for w := 1; w <= 130; w += 8 {
			for h := 1; h <= 40; h += 3 {
				m, _ = send(m, tea.WindowSizeMsg{Width: w, Height: h})
				got := screen(m)
				if gw, gh := lipgloss.Size(got); gw > w || gh > h {
					t.Fatalf("%dx%d window got %dx%d of content", w, h, gw, gh)
				}
				if w >= 40 && h >= searchChrome+1 && !strings.Contains(got, fmt.Sprintf("Song %d ", cursor)) {
					t.Fatalf("%dx%d: selected result %d is not visible", w, h, cursor)
				}
			}
		}
	}
}

func queued(t *testing.T, n int) (Model, *fakeAudio) {
	t.Helper()
	m, audio := playing(t)
	m.setQueue(tracks(n), 0)
	m, _ = m.startForTest(t)
	return m, audio
}

func (m Model) startForTest(t *testing.T) (Model, *fakePlayback) {
	t.Helper()
	next, _ := m.start()
	m = next.(Model)
	pb := &fakePlayback{}
	m, _ = send(m, openedMsg{m.attempt, pb, nil})
	return m, pb
}

func TestNextAndPrevious(t *testing.T) {
	m, _ := queued(t, 3)
	for _, tt := range []struct {
		key  rune
		want int
	}{{'p', 0}, {'n', 1}, {'n', 2}, {'n', 2}, {'p', 1}} {
		if m, _ = press(m, tt.key); m.index != tt.want || m.track.Title != m.queue[tt.want].Title {
			t.Errorf("after %c index = %d, want %d", tt.key, m.index, tt.want)
		}
	}
}

func TestSkippingCancelsAnOpeningTrack(t *testing.T) {
	m, _ := queued(t, 3)
	ctxs := []context.Context{}
	m.audio = ctxAudio{m.audio, &ctxs}
	m, cmd := press(m, 'n')
	cmd() // just the open, as these tracks have no cover
	_, _ = press(m, 'n')
	if len(ctxs) != 1 || ctxs[0].Err() == nil {
		t.Error("the skipped track is still downloading")
	}
}

type ctxAudio struct {
	Audio
	ctxs *[]context.Context
}

func (a ctxAudio) Play(ctx context.Context, url string) (Playback, error) {
	*a.ctxs = append(*a.ctxs, ctx)
	return a.Audio.Play(ctx, url)
}

func TestAutoAdvance(t *testing.T) {
	m, _ := queued(t, 2)
	m, _ = send(m, endedMsg{m.attempt, nil})
	if m.index != 1 || m.state != stateOpening {
		t.Errorf("index = %d, state = %v, want the second track opening", m.index, m.state)
	}
	m, _ = m.startForTest(t)
	m, _ = send(m, endedMsg{m.attempt, nil})
	if m.index != 1 || m.state != stateEnded {
		t.Errorf("index = %d, state = %v, want to stop at the end", m.index, m.state)
	}
}

func TestCoverIsKeptOnlyWithinAnAlbum(t *testing.T) {
	m, _ := queued(t, 3)
	m.queue[0].ArtworkURL, m.queue[1].ArtworkURL, m.queue[2].ArtworkURL = "a", "a", "b"
	m.track = m.queue[0]
	m, _ = send(m, coverMsg{"a", image.NewGray(image.Rect(0, 0, 1, 1))})
	if m, _ = press(m, 'n'); m.cover == nil {
		t.Error("cover was dropped within an album")
	}
	if m, _ = press(m, 'n'); m.cover != nil {
		t.Error("old cover is shown for a new album")
	}
}

func TestStartupDoesNotReplaceAChosenResult(t *testing.T) {
	m, _ := queued(t, 3)
	m, _ = send(m, foundMsg{[]source.Track{testTrack}, nil})
	if m.track.Title != "Song 0" {
		t.Errorf("track = %q", m.track.Title)
	}
}

func TestSwitchService(t *testing.T) {
	var got []string
	service := func(name string) Service {
		return Service{Name: name, Search: func(_ context.Context, q source.Query) ([]source.Track, error) {
			got = append(got, name+":"+q.Text)
			return tracks(2), nil
		}}
	}
	opts := testOptions(&fakeAudio{volume: 0.8}, testTrack)
	opts.Services = []Service{service("Jamendo"), service("Audius")}
	m := startWith(t, opts)
	m, _ = press(m, '/')
	m = due(t, typeText(m, "lofi"))

	if s := screen(m); !strings.Contains(s, "Music from  Jamendo   Audius") || !strings.Contains(s, "ctrl+s service") {
		t.Errorf("screen does not offer both services:\n%s", s)
	}
	m, cmd := send(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if cmd == nil || m.search.serviceName() != "Audius" || m.search.state != searchPending {
		t.Fatalf("ctrl+s: service %q, state %v", m.search.serviceName(), m.search.state)
	}
	m = due(t, m)
	if strings.Join(got, ",") != "Jamendo:lofi,Audius:lofi" {
		t.Errorf("searches = %v", got)
	}
	m, _ = send(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.search.serviceName() != "Jamendo" {
		t.Errorf("ctrl+s did not wrap around: %q", m.search.serviceName())
	}
}

func TestOneServiceHasNoSwitch(t *testing.T) {
	m, _, _ := searching(t, tracks(2), nil)
	m, cmd := send(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if cmd != nil || m.search.serviceName() != "Jamendo" {
		t.Errorf("ctrl+s with one service: cmd %v, service %q", cmd, m.search.serviceName())
	}
	if s := screen(m); strings.Contains(s, "ctrl+s") || !strings.Contains(s, "Music from Jamendo") {
		t.Errorf("screen:\n%s", s)
	}
}
