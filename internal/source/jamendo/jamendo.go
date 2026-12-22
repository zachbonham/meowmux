// Package jamendo implements source.Source using the Jamendo API v3.0.
package jamendo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/version"
)

// DefaultTrackID is "Inside the Nebula" by PeerGynt Lobogris, an instrumental
// space rock track.
const DefaultTrackID = "1826705"

const (
	defaultBaseURL = "https://api.jamendo.com/v3.0"
	defaultLimit   = 20
	maxLimit       = 200
)

type Client struct {
	clientID string
	baseURL  string
	http     *http.Client
}

var _ source.Source = (*Client)(nil)

func New(clientID string) *Client {
	return &Client{
		clientID: clientID,
		baseURL:  defaultBaseURL,
		http:     &http.Client{Timeout: 15 * time.Second},
	}
}

// APIError is a failure reported by Jamendo in the response body.
type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jamendo error %d: %s", e.Code, e.Message)
}

// Unwrap lets callers test for the errors that package source defines.
// The codes are listed at https://developer.jamendo.com/v3.0/response-codes.
func (e *APIError) Unwrap() error {
	switch e.Code {
	case 5, 11: // invalid client ID, suspended application
		return source.ErrUnauthorized
	case 6:
		return source.ErrRateLimited
	}
	return nil
}

func (c *Client) Search(ctx context.Context, q source.Query) ([]source.Track, error) {
	params := url.Values{}
	set := func(key, value string) {
		if value = strings.TrimSpace(value); value != "" {
			params.Set(key, value)
		}
	}
	set("search", q.Text)
	set("namesearch", q.Title)
	set("artist_name", q.Artist)
	set("tags", normalizeGenre(q.Genre))

	limit := q.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	params.Set("limit", strconv.Itoa(min(limit, maxLimit)))
	return c.tracks(ctx, params)
}

func (c *Client) Track(ctx context.Context, id string) (source.Track, error) {
	tracks, err := c.tracks(ctx, url.Values{"id": {id}})
	if err != nil {
		return source.Track{}, err
	}
	if len(tracks) == 0 {
		return source.Track{}, fmt.Errorf("jamendo track %s: %w", id, source.ErrNotFound)
	}
	return tracks[0], nil
}

// normalizeGenre turns "Space Rock" or "hip-hop" into Jamendo's tag form,
// "spacerock" or "hiphop".
func normalizeGenre(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

type response struct {
	Headers struct {
		Status       string `json:"status"`
		Code         int    `json:"code"`
		ErrorMessage string `json:"error_message"`
	} `json:"headers"`
	Results []struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Duration   int    `json:"duration"`
		ArtistName string `json:"artist_name"`
		AlbumName  string `json:"album_name"`
		LicenseURL string `json:"license_ccurl"`
		Audio      string `json:"audio"`
		Image      string `json:"image"`
		ShareURL   string `json:"shareurl"`
		MusicInfo  struct {
			Tags struct {
				Genres []string `json:"genres"`
			} `json:"tags"`
		} `json:"musicinfo"`
	} `json:"results"`
}

func (c *Client) tracks(ctx context.Context, params url.Values) ([]source.Track, error) {
	params.Set("client_id", c.clientID)
	params.Set("format", "json")
	params.Set("audioformat", "mp32")
	params.Set("imagesize", "500") // sharp enough for high-DPI terminals
	params.Set("include", "musicinfo")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/tracks/?"+params.Encode(), nil)
	if err != nil {
		return nil, errors.New("jamendo: invalid request URL")
	}
	req.Header.Set("User-Agent", version.UserAgent)
	res, err := c.http.Do(req)
	if err != nil {
		// url.Error prints the full URL, which contains the client ID.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("jamendo request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("jamendo request: %w", source.ErrRateLimited)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jamendo request: HTTP %s", res.Status)
	}

	var body response
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode jamendo response: %w", err)
	}
	// Jamendo reports failures such as a bad client ID with HTTP 200.
	if body.Headers.Status != "success" {
		return nil, &APIError{Code: body.Headers.Code, Message: source.Clean(body.Headers.ErrorMessage)}
	}

	tracks := make([]source.Track, 0, len(body.Results))
	for _, r := range body.Results {
		genres := make([]string, len(r.MusicInfo.Tags.Genres))
		for i, g := range r.MusicInfo.Tags.Genres {
			genres[i] = source.Clean(g)
		}
		tracks = append(tracks, source.Track{
			ID:         source.Clean(r.ID),
			Title:      source.Clean(r.Name),
			Artist:     source.Clean(r.ArtistName),
			Album:      source.Clean(r.AlbumName),
			Genres:     genres,
			Duration:   time.Duration(r.Duration) * time.Second,
			StreamURL:  r.Audio,
			ArtworkURL: r.Image,
			PageURL:    source.Clean(r.ShareURL),
			License:    licenseName(source.Clean(r.LicenseURL)),
			LicenseURL: source.Clean(r.LicenseURL),
			Provider:   "Jamendo",
		})
	}
	return tracks, nil
}

// licenseName shortens a Creative Commons URL, such as
// http://creativecommons.org/licenses/by-nc/3.0/, to "CC BY-NC 3.0".
func licenseName(url string) string {
	_, path, ok := strings.Cut(url, "creativecommons.org/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if !ok || len(parts) < 3 {
		return url
	}
	if parts[0] == "publicdomain" {
		if parts[1] == "zero" {
			return "CC0 " + parts[2]
		}
		return "Public domain"
	}
	return "CC " + strings.ToUpper(parts[1]) + " " + parts[2]
}
