package player

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gopxl/beep/v2"
)

const samplesPerFrame = 1152

// silentMP3 builds valid MPEG-1 Layer III frames: 128 kbps, 44.1 kHz, stereo.
func silentMP3(frames int) []byte {
	frame := make([]byte, 417)
	copy(frame, []byte{0xFF, 0xFB, 0x90, 0x00})
	return bytes.Repeat(frame, frames)
}

func serve(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL
}

// drain pulls samples as the speaker would, without an audio device.
func drain(t *testing.T, p *Playback) error {
	t.Helper()
	samples := make([][2]float64, 512)
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := p.Stream(samples); !ok {
			<-p.Done()
			return p.err
		}
		if p.Buffering() {
			time.Sleep(time.Millisecond)
		}
	}
	t.Fatal("playback did not end")
	return nil
}

func TestPlaysWholeTrack(t *testing.T) {
	const frames = 200
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write(silentMP3(frames)) })
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	if err := drain(t, p); err != nil {
		t.Fatal(err)
	}
	want := sampleRate.D(frames * samplesPerFrame)
	if diff := (p.Position() - want).Abs(); diff > 100*time.Millisecond {
		t.Errorf("position = %v, want about %v", p.Position(), want)
	}
}

func TestTruncatedDownloadIsAnError(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		body := silentMP3(200)
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.Write(body[:len(body)/2])
	})
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	if err := drain(t, newPlayback(s, fullVolume())); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("err = %v, want unexpected EOF", err)
	}
}

func TestSlowDownloadPlaysSilenceWithoutBlocking(t *testing.T) {
	release := make(chan struct{})
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(silentMP3(20))
		w.(http.Flusher).Flush()
		<-release
		w.Write(silentMP3(20))
	})
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	samples := make([][2]float64, 512)
	if n, ok := p.Stream(samples); n != len(samples) || !ok {
		t.Errorf("Stream = %d, %v while buffering", n, ok)
	}
	if !p.Buffering() || p.Position() != 0 {
		t.Errorf("buffering = %v, position = %v", p.Buffering(), p.Position())
	}
	close(release)
	if err := drain(t, p); err != nil {
		t.Fatal(err)
	}
}

func TestStop(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write(silentMP3(200)) })
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	p.Stop()
	p.Stop()
	if err := drain(t, p); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want canceled", err)
	}
}

func TestOpenStreamErrors(t *testing.T) {
	notFound := serve(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	if _, err := openStream(context.Background(), notFound); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("err = %v, want HTTP 404", err)
	}
	notAudio := serve(t, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<html>") })
	if _, err := openStream(context.Background(), notAudio); err == nil {
		t.Error("want an error for a non-MP3 body")
	}
}

func fullVolume() *volume {
	v := &volume{}
	v.set(1)
	return v
}

func TestPauseHoldsPosition(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write(silentMP3(200)) })
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	p.SetPaused(true)
	samples := make([][2]float64, 512)
	samples[0][0] = 1 // stale data the pause must clear
	if n, ok := p.Stream(samples); n != len(samples) || !ok || samples[0][0] != 0 {
		t.Errorf("Stream = %d, %v, first sample %v while paused", n, ok, samples[0][0])
	}
	if p.Position() != 0 {
		t.Errorf("position moved to %v while paused", p.Position())
	}
	p.SetPaused(false)
	if err := drain(t, p); err != nil {
		t.Fatal(err)
	}
}

func TestVolumeIsClamped(t *testing.T) {
	var v volume
	for _, tt := range []struct{ in, want float64 }{{-1, 0}, {0.5, 0.5}, {2, 1}} {
		if v.set(tt.in); v.get() != tt.want {
			t.Errorf("set(%v) = %v, want %v", tt.in, v.get(), tt.want)
		}
	}
}

// The speaker's mixer drops a streamer after a short read without calling it
// again, so the end must be noticed then.
func TestEndIsNoticedThroughTheMixer(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write(silentMP3(20)) })
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	var mixer beep.Mixer
	mixer.Add(p.output())
	samples := make([][2]float64, 500) // not a divisor of the track length
	deadline := time.Now().Add(30 * time.Second)
	for mixer.Len() > 0 && time.Now().Before(deadline) {
		mixer.Stream(samples)
		if p.Buffering() {
			time.Sleep(time.Millisecond)
		}
	}
	select {
	case <-p.Done():
	default:
		t.Error("the mixer finished the track, but Done is not closed")
	}
}
