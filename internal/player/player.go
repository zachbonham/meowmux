// Package player streams MP3s over HTTP and plays them through the speakers.
package player

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
)

const (
	sampleRate = beep.SampleRate(44100)
	latency    = 100 * time.Millisecond
)

// Player owns the audio output. Create only one per process.
type Player struct {
	volume float64
}

// New opens the default audio device. Volume ranges from 0 to 1.
func New(volume float64) (*Player, error) {
	if err := speaker.Init(sampleRate, sampleRate.N(latency)); err != nil {
		return nil, err
	}
	return &Player{volume: volume}, nil
}

func (p *Player) Close() { speaker.Close() }

// Play starts a track. Canceling ctx or calling Stop ends it.
func (p *Player) Play(ctx context.Context, url string) (*Playback, error) {
	s, err := openStream(ctx, url)
	if err != nil {
		return nil, err
	}
	pb := newPlayback(s, p.volume)
	speaker.Play(pb.output())
	return pb, nil
}

// Playback is one track being played.
type Playback struct {
	stream    *stream
	volume    float64
	frames    atomic.Int64 // decoded at the track's own sample rate
	buffering atomic.Bool
	done      chan struct{}
	endOnce   sync.Once
	err       error // set before done is closed
}

func newPlayback(s *stream, volume float64) *Playback {
	return &Playback{stream: s, volume: volume, done: make(chan struct{})}
}

func (p *Playback) output() beep.Streamer {
	if p.stream.format.SampleRate == sampleRate {
		return p
	}
	return beep.Resample(4, p.stream.format.SampleRate, sampleRate, p)
}

// Stream implements beep.Streamer. It runs on the audio thread, so while the
// download is behind it plays silence rather than blocking.
func (p *Playback) Stream(samples [][2]float64) (int, bool) {
	select {
	case <-p.done:
		return 0, false
	default:
	}
	if !p.stream.buf.ready() {
		p.buffering.Store(true)
		clear(samples)
		return len(samples), true
	}
	p.buffering.Store(false)

	n, ok := p.stream.dec.Stream(samples)
	for i := range samples[:n] {
		samples[i][0] *= p.volume
		samples[i][1] *= p.volume
	}
	p.frames.Add(int64(n))
	if !ok {
		p.end(p.stream.Err())
	}
	return n, ok
}

// Err implements beep.Streamer. It is always nil because an error here would
// shut down the shared speaker; use Wait to learn how a track ended.
func (p *Playback) Err() error { return nil }

func (p *Playback) end(err error) {
	p.endOnce.Do(func() {
		p.err = err
		close(p.done)
		p.stream.close()
	})
}

// Stop ends playback early.
func (p *Playback) Stop() { p.end(context.Canceled) }

// Done is closed when the track has ended.
func (p *Playback) Done() <-chan struct{} { return p.done }

// Wait blocks until the track ends. It returns nil if it played to the end.
func (p *Playback) Wait() error {
	<-p.done
	if p.err != nil {
		return fmt.Errorf("playback: %w", p.err)
	}
	time.Sleep(latency) // let the last samples leave the device
	return nil
}

func (p *Playback) Position() time.Duration {
	return p.stream.format.SampleRate.D(int(p.frames.Load()))
}

// Buffering reports whether playback is waiting for the download.
func (p *Playback) Buffering() bool { return p.buffering.Load() }
