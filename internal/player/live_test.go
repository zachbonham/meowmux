package player

import (
	"context"
	"math"
	"os"
	"testing"
	"time"

	"github.com/zachbonham/meowmux/internal/config"
	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/source/audius"
	"github.com/zachbonham/meowmux/internal/source/jamendo"
)

// TestLiveFullTrack checks that Jamendo serves whole tracks, not previews.
// It needs a network and, for Jamendo, a client ID: MEOWMUX_LIVE=1 go test ./internal/player
func TestLiveFullTrack(t *testing.T) {
	if os.Getenv("MEOWMUX_LIVE") == "" {
		t.Skip("set MEOWMUX_LIVE=1 to run")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("jamendo", func(t *testing.T) {
		if cfg.JamendoClientID == "" {
			t.Skip("no Jamendo client ID")
		}
		liveFullTrack(t, func(ctx context.Context) (source.Track, error) {
			return jamendo.New(cfg.JamendoClientID).Track(ctx, jamendo.DefaultTrackID)
		})
	})
	t.Run("audius", func(t *testing.T) {
		liveFullTrack(t, func(ctx context.Context) (source.Track, error) {
			// "Exoculo" by Siding Spring: 320 kbps at 48 kHz, with an ID3v2.4 tag.
			return audius.New(cfg.AudiusAPIKey).Track(ctx, "NYy64kQ")
		})
	})
}

func liveFullTrack(t *testing.T, get func(context.Context) (source.Track, error)) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	track, err := get(ctx)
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

// TestLiveSeekIsExact compares audio after a seek with the same part of a
// straight decode, using a real variable-bitrate track.
func TestLiveSeekIsExact(t *testing.T) {
	if os.Getenv("MEOWMUX_LIVE") == "" {
		t.Skip("set MEOWMUX_LIVE=1 to run")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	track, err := jamendo.New(cfg.JamendoClientID).Track(ctx, jamendo.DefaultTrackID)
	if err != nil {
		t.Fatal(err)
	}
	s, err := openStream(ctx, track.StreamURL)
	if err != nil {
		t.Fatal(err)
	}
	whole := make([][2]float64, s.format.SampleRate.N(track.Duration+5*time.Second))
	n, _ := s.dec.Stream(whole)
	whole = whole[:n]
	for _, sec := range []int{0, 1, 37, 120, 200} {
		start := time.Now()
		_, dec, at, err := s.seek(s.format.SampleRate.N(time.Duration(sec)*time.Second) + 123)
		if err != nil {
			t.Fatal(err)
		}
		took := time.Since(start)
		got := make([][2]float64, 4096)
		dec.Stream(got)
		var worst float64
		for i := range got {
			worst = max(worst, math.Abs(got[i][0]-whole[at+i][0]))
		}
		t.Logf("%3ds: seek took %v, largest difference %.5f", sec, took, worst)
		if worst > 0.001 {
			t.Errorf("audio after seeking to %ds differs from playing there", sec)
		}
	}
}
