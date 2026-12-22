package player

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"

	"github.com/zachbonham/meowmux/internal/version"
)

const stallTimeout = 30 * time.Second

// ErrStalled means the server stopped sending data.
var ErrStalled = errors.New("download stalled")

// There is no overall timeout, because a download may last as long as a track.
var httpClient = &http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
	TLSHandshakeTimeout:   10 * time.Second,
	ResponseHeaderTimeout: 15 * time.Second,
}}

// stream decodes an MP3 while it is still downloading.
type stream struct {
	buf    *buffer
	in     *reader // what dec reads from
	frames frameIndex
	dec    beep.StreamSeekCloser
	format beep.Format
	cancel context.CancelCauseFunc
}

// openStream starts the download and returns once the first audio is decodable.
func openStream(ctx context.Context, streamURL string) (_ *stream, err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer func() {
		if err != nil {
			cancel(nil)
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
	if err != nil {
		return nil, errors.New("open stream: invalid URL")
	}
	req.Header.Set("User-Agent", version.UserAgent)
	res, err := httpClient.Do(req)
	if err != nil {
		// url.Error prints the full URL, which may contain a client ID or key.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("open stream: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("open stream: HTTP %s", res.Status)
	}

	buf := newBuffer()
	go func() {
		defer res.Body.Close()
		stall := time.AfterFunc(stallTimeout, func() { cancel(ErrStalled) })
		defer stall.Stop()
		_, err := io.Copy(buf, &activityReader{res.Body, func() { stall.Reset(stallTimeout) }})
		if err != nil && ctx.Err() != nil {
			err = context.Cause(ctx)
		}
		buf.finish(err)
	}()

	in := &reader{buffer: buf}
	dec, format, err := mp3.Decode(io.NopCloser(in))
	if err != nil {
		if derr := buf.downloadErr(); derr != nil {
			err = derr
		}
		return nil, fmt.Errorf("decode stream: %w", err)
	}
	return &stream{buf: buf, in: in, dec: dec, format: format, cancel: cancel}, nil
}

// warmUp is how many frames to decode before a seek target. A frame can refer
// back to up to 511 bytes of earlier audio, and overlaps the one before it.
const warmUp = 10

// seek prepares decoding from a sample, or from the latest one downloaded if
// that comes first. It returns the new decoder state without applying it.
func (s *stream) seek(sample int) (in *reader, dec beep.StreamSeekCloser, at int, err error) {
	data := s.buf.snapshot()
	s.frames.update(data)
	if len(s.frames.starts) == 0 {
		return nil, nil, 0, errors.New("seek: no frames found")
	}
	sample = max(sample, 0)
	frame, offset := sample/s.frames.samples, sample%s.frames.samples
	if last := len(s.frames.starts) - 1; frame > last {
		frame, offset = last, 0
	}
	first := max(frame-warmUp, 0)

	in = &reader{buffer: s.buf, pos: s.frames.starts[first]}
	dec, _, err = mp3.Decode(io.NopCloser(in))
	if err != nil {
		return nil, nil, 0, fmt.Errorf("seek: %w", err)
	}
	skip := make([][2]float64, (frame-first)*s.frames.samples+offset)
	dec.Stream(skip)
	return in, dec, frame*s.frames.samples + offset, nil
}

// Err returns the reason the stream ended early, or nil if it completed.
func (s *stream) Err() error {
	// The decoder can mistake a cut-off download for the end of the track.
	if err := s.buf.downloadErr(); err != nil {
		return err
	}
	return s.dec.Err()
}

func (s *stream) close() {
	s.cancel(context.Canceled)
	s.buf.finish(context.Canceled)
}

// activityReader calls onRead after each read that returns data.
type activityReader struct {
	r      io.Reader
	onRead func()
}

func (a *activityReader) Read(p []byte) (int, error) {
	n, err := a.r.Read(p)
	if n > 0 {
		a.onRead()
	}
	return n, err
}
