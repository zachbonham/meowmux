// Package artwork downloads cover images.
package artwork

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"github.com/zachbonham/meowmux/internal/version"
)

// Covers are uploaded by anyone, so limit what a bad one can cost. A small
// file can still declare a huge picture, so the pixel count is limited too.
const (
	maxBytes = 5 << 20
	maxSide  = 4096
)

var client = &http.Client{Timeout: 15 * time.Second}

// Fetch downloads and decodes a JPEG or PNG.
func Fetch(ctx context.Context, url string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("fetch cover: %w", err)
	}
	req.Header.Set("User-Agent", version.UserAgent)
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch cover: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch cover: HTTP %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("fetch cover: %w", err)
	}
	if len(data) > maxBytes {
		return nil, fmt.Errorf("fetch cover: larger than %d bytes", maxBytes)
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode cover: %w", err)
	}
	if cfg.Width > maxSide || cfg.Height > maxSide {
		return nil, fmt.Errorf("decode cover: %dx%d is too large", cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode cover: %w", err)
	}
	return img, nil
}
