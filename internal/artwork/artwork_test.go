package artwork

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fetch(t *testing.T, status int, body []byte) (image.Image, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write(body)
	}))
	defer srv.Close()
	return Fetch(context.Background(), srv.URL)
}

func TestFetch(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 30, 20))
	var j, p bytes.Buffer
	if err := jpeg.Encode(&j, src, nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&p, src); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"jpeg": j.Bytes(), "png": p.Bytes()} {
		img, err := fetch(t, 200, body)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		} else if img.Bounds().Size() != src.Bounds().Size() {
			t.Errorf("%s: size = %v", name, img.Bounds().Size())
		}
	}
}

func TestFetchRejects(t *testing.T) {
	// A valid PNG header that claims to be 50000x50000.
	huge := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")
	huge = binary.BigEndian.AppendUint32(huge, 50000)
	huge = binary.BigEndian.AppendUint32(huge, 50000)
	huge = append(huge, 8, 2, 0, 0, 0)
	huge = binary.BigEndian.AppendUint32(huge, crc32.ChecksumIEEE(huge[12:]))

	for _, tt := range []struct {
		name   string
		status int
		body   []byte
		want   string
	}{
		{"missing", 404, nil, "404"},
		{"not an image", 200, []byte("<html>"), "decode"},
		{"too many bytes", 200, make([]byte, maxBytes+1), "larger than"},
		{"too many pixels", 200, huge, "too large"},
	} {
		if _, err := fetch(t, tt.status, tt.body); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
}
