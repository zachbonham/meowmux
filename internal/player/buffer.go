package player

import (
	"io"
	"sync"
)

const (
	// Playback pauses to refill when fewer than lowWater bytes are ready, and
	// resumes at highWater. The gap stops it stuttering on a slow connection.
	lowWater  = 32 << 10
	highWater = 128 << 10
)

// buffer holds a download in memory. One goroutine writes while another reads.
type buffer struct {
	mu        sync.Mutex
	cond      *sync.Cond
	data      []byte
	pos       int
	done      bool
	err       error // why the download ended early, if it did
	refilling bool
}

func newBuffer() *buffer {
	b := &buffer{refilling: true}
	b.cond = sync.NewCond(&b.mu)
	return b
}

func (b *buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.done {
		return 0, io.ErrClosedPipe
	}
	b.data = append(b.data, p...)
	b.cond.Broadcast()
	return len(p), nil
}

// finish marks the download as ended. A nil err means it is complete.
func (b *buffer) finish(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.done {
		b.done, b.err = true, err
		b.cond.Broadcast()
	}
}

// Read blocks until data is available or the download has ended.
func (b *buffer) Read(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for b.pos == len(b.data) && !b.done {
		b.cond.Wait()
	}
	if b.pos == len(b.data) {
		if b.err != nil {
			return 0, b.err
		}
		return 0, io.EOF
	}
	n := copy(p, b.data[b.pos:])
	b.pos += n
	return n, nil
}

// ready reports whether enough data is waiting to decode without blocking.
func (b *buffer) ready() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	ahead := len(b.data) - b.pos
	switch {
	case b.done || ahead >= highWater:
		b.refilling = false
	case ahead < lowWater:
		b.refilling = true
	}
	return !b.refilling
}

func (b *buffer) downloadErr() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.err
}
