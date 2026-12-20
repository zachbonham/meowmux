package player

import (
	"sync"
	"time"
)

// tapSize must exceed the analysis window plus the output latency.
const tapSize = 1 << 14

// tap remembers recent samples, mixed to mono, for the visualizer.
type tap struct {
	mu      sync.Mutex
	rate    int
	ring    [tapSize]float64
	written int64
	last    time.Time // when samples were last written
}

func (t *tap) write(samples [][2]float64, now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, s := range samples {
		t.ring[t.written%tapSize] = (s[0] + s[1]) / 2
		t.written++
	}
	t.last = now
}

// read fills dst with the samples ending at the one being heard at now.
//
// Samples are written in chunks, ahead of being heard by the output latency.
// Advancing by the time since the last chunk keeps the motion smooth.
func (t *tap) read(dst []float64, now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	behind := latency - now.Sub(t.last)
	end := t.written - int64(max(behind, 0).Seconds()*float64(t.rate))
	oldest := max(t.written-tapSize, 0)
	for i := range dst {
		pos := end - int64(len(dst)-i)
		if pos < oldest {
			dst[i] = 0
		} else {
			dst[i] = t.ring[pos%tapSize]
		}
	}
}
