package player

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/zachbonham/meowmux/internal/config"
	"github.com/zachbonham/meowmux/internal/source/jamendo"
)

// TestLiveFullTrack checks that Jamendo serves whole tracks, not previews.
// It needs a network and client ID: MEOWMUX_LIVE=1 go test ./internal/player
func TestLiveFullTrack(t *testing.T) {
	if os.Getenv("MEOWMUX_LIVE") == "" {
		t.Skip("set MEOWMUX_LIVE=1 to run")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	track, err := jamendo.New(cfg.JamendoClientID).Track(ctx, jamendo.DefaultTrackID)
	if err != nil {
		t.Fatal(err)
	}
	s, err := openStream(ctx, track.StreamURL)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	samples := make([][2]float64, 4096)
	var peak float64
	for {
		n, ok := p.Stream(samples)
		for _, f := range samples[:n] {
			peak = max(peak, f[0], f[1])
		}
		if !ok {
			break
		}
		if p.Buffering() {
			time.Sleep(5 * time.Millisecond)
		}
	}
	if p.err != nil {
		t.Fatal(p.err)
	}
	t.Logf("%s by %s: decoded %v of %v at %d Hz, peak %.2f",
		track.Title, track.Artist, p.Position(), track.Duration, s.format.SampleRate, peak)
	if diff := (p.Position() - track.Duration).Abs(); diff > 2*time.Second {
		t.Errorf("decoded %v, but the track is %v long", p.Position(), track.Duration)
	}
	if peak < 0.05 {
		t.Errorf("audio is silent: peak %.3f", peak)
	}
}
