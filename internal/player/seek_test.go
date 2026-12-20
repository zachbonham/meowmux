package player

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"
)

func TestFrameIndex(t *testing.T) {
	tag := append([]byte("ID3\x04\x00\x00\x00\x00\x01\x00"), make([]byte, 128)...) // 128-byte body
	data := append(tag, silentMP3(5)...)

	var x frameIndex
	for n := range data { // arrives one byte at a time
		x.update(data[:n+1])
	}
	if len(x.starts) != 5 || x.samples != samplesPerFrame {
		t.Fatalf("found %d frames of %d samples", len(x.starts), x.samples)
	}
	for i, start := range x.starts {
		if want := 138 + 417*i; start != want {
			t.Errorf("frame %d starts at %d, want %d", i, start, want)
		}
	}
}

func TestParseFrame(t *testing.T) {
	for _, tt := range []struct {
		header        []byte
		size, samples int
		ok            bool
	}{
		{[]byte{0xFF, 0xFB, 0x90, 0}, 417, 1152, true}, // MPEG-1, 128 kbps, 44.1 kHz
		{[]byte{0xFF, 0xFB, 0x92, 0}, 418, 1152, true}, // the same, padded
		{[]byte{0xFF, 0xFB, 0xE4, 0}, 960, 1152, true}, // 320 kbps, 48 kHz
		{[]byte{0xFF, 0xF3, 0x80, 0}, 208, 576, true},  // MPEG-2, 64 kbps, 22.05 kHz
		{[]byte{0xFF, 0xFB, 0xF0, 0}, 0, 0, false},     // invalid bitrate
		{[]byte{0xFF, 0xFD, 0x90, 0}, 0, 0, false},     // Layer II
		{[]byte("ID3\x04"), 0, 0, false},
	} {
		size, samples, ok := parseFrame(tt.header)
		if size != tt.size || samples != tt.samples || ok != tt.ok {
			t.Errorf("% x = %d, %d, %v", tt.header, size, samples, ok)
		}
	}
}

func TestSeek(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write(silentMP3(400)) }) // 10.4 s
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	for len(s.buf.snapshot()) < 417*400 {
		time.Sleep(time.Millisecond)
	}
	for _, tt := range []struct{ to, want time.Duration }{
		{5 * time.Second, 5 * time.Second},
		{time.Second, time.Second},
		{-time.Second, 0},
		{time.Hour, sampleRate.D(399 * samplesPerFrame)},
		{9 * time.Second, 9 * time.Second},
	} {
		if err := p.Seek(tt.to); err != nil {
			t.Fatal(err)
		}
		if diff := (p.Position() - tt.want).Abs(); diff > time.Millisecond {
			t.Errorf("Seek(%v) went to %v, want %v", tt.to, p.Position(), tt.want)
		}
	}
	if err := drain(t, p); err != nil {
		t.Fatal(err)
	}
	if diff := (p.Position() - sampleRate.D(400*samplesPerFrame)).Abs(); diff > 50*time.Millisecond {
		t.Errorf("ended at %v after seeking", p.Position())
	}
}

func TestSeekStopsAtTheDownload(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	body := silentMP3(100)
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(body[:417*50])
		w.(http.Flusher).Flush()
		<-release
	})
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	defer p.Stop()
	for !bytes.Equal(s.buf.snapshot(), body[:417*50]) {
		time.Sleep(time.Millisecond)
	}
	if err := p.Seek(time.Minute); err != nil {
		t.Fatal(err)
	}
	if want := sampleRate.D(49 * samplesPerFrame); p.Position() != want {
		t.Errorf("position = %v, want %v", p.Position(), want)
	}
	if p.Stream(make([][2]float64, 512)); !p.Buffering() {
		t.Error("want to buffer at the edge of the download")
	}
}

func TestSeekDuringPlayback(t *testing.T) { // for the race detector
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write(silentMP3(200)) })
	s, err := openStream(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	p := newPlayback(s, fullVolume())
	go func() {
		for i := range 20 {
			p.Seek(time.Duration(i) * 100 * time.Millisecond)
		}
	}()
	if err := drain(t, p); err != nil {
		t.Fatal(err)
	}
}
