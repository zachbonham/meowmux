package player

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
)

const stallTimeout = 30 * time.Second

var errStalled = errors.New("download stalled")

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
	dec    beep.StreamSeekCloser
	format beep.Format
	cancel context.CancelCauseFunc
}

// openStream starts the download and returns once the first audio is decodable.
func openStream(ctx context.Context, url string) (_ *stream, err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer func() {
		if err != nil {
			cancel(nil)
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("open stream: %w", err)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("open stream: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("open stream: HTTP %s", res.Status)
	}

	buf := newBuffer()
	go func() {
		defer res.Body.Close()
		stall := time.AfterFunc(stallTimeout, func() { cancel(errStalled) })
		defer stall.Stop()
		_, err := io.Copy(buf, &activityReader{res.Body, func() { stall.Reset(stallTimeout) }})
		if err != nil && ctx.Err() != nil {
			err = context.Cause(ctx)
		}
		buf.finish(err)
	}()

	dec, format, err := mp3.Decode(io.NopCloser(buf))
	if err != nil {
		if derr := buf.downloadErr(); derr != nil {
			err = derr
		}
		return nil, fmt.Errorf("decode stream: %w", err)
	}
	return &stream{buf: buf, dec: dec, format: format, cancel: cancel}, nil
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
