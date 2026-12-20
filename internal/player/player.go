// Package player streams MP3s over HTTP and plays them through the speakers.
package player

import (
	"context"
	"fmt"
	"math"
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
	volume volume
}

// New opens the default audio device. Volume ranges from 0 to 1.
func New(volume float64) (*Player, error) {
	if err := speaker.Init(sampleRate, sampleRate.N(latency)); err != nil {
		return nil, err
	}
	p := &Player{}
	p.SetVolume(volume)
	return p, nil
}

// SetVolume takes effect immediately and carries over to later tracks.
// Values outside 0 to 1 are clamped.
func (p *Player) SetVolume(v float64) { p.volume.set(v) }

func (p *Player) Volume() float64 { return p.volume.get() }

func (p *Player) Close() { speaker.Close() }

// Play starts a track. Canceling ctx or calling Stop ends it.
func (p *Player) Play(ctx context.Context, url string) (*Playback, error) {
	s, err := openStream(ctx, url)
	if err != nil {
		return nil, err
	}
	pb := newPlayback(s, &p.volume)
	speaker.Play(pb.output())
	return pb, nil
}

// volume is a level from 0 to 1 shared with the audio thread.
type volume struct{ bits atomic.Uint64 }

func (v *volume) set(level float64) {
	v.bits.Store(math.Float64bits(min(max(level, 0), 1)))
}

func (v *volume) get() float64 { return math.Float64frombits(v.bits.Load()) }

// gain is squared because hearing is not linear; it makes steps sound even.
func (v *volume) gain() float64 {
	level := v.get()
	return level * level
}

// Playback is one track being played.
type Playback struct {
	mu        sync.Mutex // guards the stream's decoder, which Seek replaces
	seekMu    sync.Mutex // allows one Seek at a time
	stream    *stream
	volume    *volume
	paused    atomic.Bool
	frames    atomic.Int64 // decoded at the track's own sample rate
	buffering atomic.Bool
	tap       tap
	done      chan struct{}
	endOnce   sync.Once
	err       error // set before done is closed
}

func newPlayback(s *stream, volume *volume) *Playback {
	p := &Playback{stream: s, volume: volume, done: make(chan struct{})}
	p.tap.rate = p.SampleRate()
	return p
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
	if p.paused.Load() {
		clear(samples)
		p.tap.write(samples, time.Now())
		return len(samples), true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.stream.in.ready() {
		p.buffering.Store(true)
		clear(samples)
		p.tap.write(samples, time.Now())
		return len(samples), true
	}
	p.buffering.Store(false)

	n, ok := p.stream.dec.Stream(samples)
	p.tap.write(samples[:n], time.Now()) // before the gain, so volume does not shrink the bars
	gain := p.volume.gain()
	for i := range samples[:n] {
		samples[i][0] *= gain
		samples[i][1] *= gain
	}
	p.frames.Add(int64(n))
	// The decoder only returns fewer samples than asked for at the end. The
	// mixer then drops this streamer, so there is no later call to rely on.
	if n < len(samples) {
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

// SetPaused pauses or resumes. The download continues while paused.
func (p *Playback) SetPaused(paused bool) { p.paused.Store(paused) }

func (p *Playback) Paused() bool { return p.paused.Load() }

// Seek jumps to a position, or as far as has been downloaded.
func (p *Playback) Seek(pos time.Duration) error {
	p.seekMu.Lock()
	defer p.seekMu.Unlock()
	// Prepare outside p.mu, so that the audio thread does not wait for it.
	in, dec, at, err := p.stream.seek(p.stream.format.SampleRate.N(pos))
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stream.in, p.stream.dec = in, dec
	p.frames.Store(int64(at))
	return nil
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

// SampleRate is the rate of the track and of the data from Samples.
func (p *Playback) SampleRate() int { return int(p.stream.format.SampleRate) }

// Samples fills dst with the mono samples most recently heard. It returns
// silence while paused or buffering, and ignores the volume setting.
func (p *Playback) Samples(dst []float64) { p.tap.read(dst, time.Now()) }

// Buffering reports whether playback is waiting for the download.
func (p *Playback) Buffering() bool { return p.buffering.Load() }
