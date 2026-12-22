// Package audius implements source.Source using the Audius API.
//
// Audius's API Terms and Open Music License apply. Tracks carry their artist,
// license and page link so the UI can credit them, and nothing is cached
// beyond the session.
package audius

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

	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/version"
)

const (
	defaultBaseURL = "https://api.audius.co/v1"
	siteURL        = "https://audius.co"
	appName        = "meowmux"
	defaultLimit   = 20
	maxLimit       = 100
	retryDelay     = 500 * time.Millisecond

	// OpenMusicLicenseURL is the license that covers tracks without their own.
	OpenMusicLicenseURL = "https://audius.org/open-music-license.pdf"
	// TermsURL and PrivacyURL are the documents Audius asks apps to show users.
	TermsURL   = "https://audius.co/documents/ApiTerms.pdf"
	PrivacyURL = "https://audius.co/legal/privacy-policy"
)

// Genres are Audius's canonical genre names. Other text is still accepted.
var Genres = []string{
	"Electronic", "Rock", "Metal", "Alternative", "Hip-Hop/Rap", "Experimental",
	"Punk", "Folk", "Pop", "Ambient", "Soundtrack", "World", "Jazz", "Acoustic",
	"Funk", "R&B/Soul", "Devotional", "Classical", "Reggae", "Podcasts", "Country",
	"Spoken Word", "Comedy", "Blues", "Kids", "Audiobooks", "Latin", "Lo-Fi",
	"Hyperpop", "Dancehall", "Techno", "Trap", "House", "Tech House", "Deep House",
	"Disco", "Electro", "Jungle", "Progressive House", "Hardstyle", "Glitch Hop",
	"Trance", "Future Bass", "Future House", "Tropical House", "Downtempo",
	"Drum & Bass", "Dubstep", "Jersey Club", "Vaporwave", "Moombahton",
}

type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

var _ source.Source = (*Client)(nil)

// New returns a client. Without an API key, requests are identified by app
// name only and Audius limits them per IP address.
func New(apiKey string) *Client {
	return &Client{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

// Search finds tracks. Audius has a single search text, so Title and Artist
// join it and then also filter the results.
func (c *Client) Search(ctx context.Context, q source.Query) ([]source.Track, error) {
	params := url.Values{}
	text := strings.Join(nonEmpty(q.Text, q.Title, q.Artist), " ")
	params.Set("query", text)
	if g := genre(q.Genre); g != "" {
		params.Set("genre", g)
	}
	limit := q.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	fetch := limit
	if q.Title != "" || q.Artist != "" {
		fetch = limit * 2 // some results will be filtered out
	}
	params.Set("limit", strconv.Itoa(min(fetch, maxLimit)))

	var body struct {
		Data []track `json:"data"`
	}
	if err := c.get(ctx, "/tracks/search", params, &body); err != nil {
		return nil, err
	}
	var tracks []source.Track
	for _, r := range body.Data {
		t, ok := c.toTrack(r)
		if !ok || !contains(t.Title, q.Title) || !contains(t.Artist, q.Artist) {
			continue
		}
		if tracks = append(tracks, t); len(tracks) == limit {
			break
		}
	}
	return tracks, nil
}

// Trending returns this week's most popular tracks, optionally in one genre.
func (c *Client) Trending(ctx context.Context, genreName string) ([]source.Track, error) {
	params := url.Values{"limit": {strconv.Itoa(defaultLimit)}, "time": {"week"}}
	if g := genre(genreName); g != "" {
		params.Set("genre", g)
	}
	var body struct {
		Data []track `json:"data"`
	}
	if err := c.get(ctx, "/tracks/trending", params, &body); err != nil {
		return nil, err
	}
	var tracks []source.Track
	for _, r := range body.Data {
		if t, ok := c.toTrack(r); ok {
			tracks = append(tracks, t)
		}
	}
	return tracks, nil
}

func (c *Client) Track(ctx context.Context, id string) (source.Track, error) {
	var body struct {
		Data *track `json:"data"`
	}
	err := c.get(ctx, "/tracks/"+url.PathEscape(id), url.Values{}, &body)
	var status statusError
	if errors.As(err, &status) && (status == http.StatusBadRequest || status == http.StatusNotFound) ||
		err == nil && body.Data == nil {
		return source.Track{}, fmt.Errorf("audius track %s: %w", id, source.ErrNotFound)
	}
	if err != nil {
		return source.Track{}, err
	}
	t, ok := c.toTrack(*body.Data)
	if !ok {
		return source.Track{}, fmt.Errorf("audius track %s can't be streamed: %w", id, source.ErrNotFound)
	}
	return t, nil
}

// get fetches and decodes one response, retrying once after a server error,
// as Audius's servers occasionally fail a request that then succeeds.
func (c *Client) get(ctx context.Context, path string, params url.Values, v any) error {
	err := c.getOnce(ctx, path, params, v)
	var status statusError
	if errors.As(err, &status) && status >= 500 {
		select {
		case <-time.After(retryDelay):
		case <-ctx.Done():
			return err
		}
		err = c.getOnce(ctx, path, params, v)
	}
	return err
}

func (c *Client) getOnce(ctx context.Context, path string, params url.Values, v any) error {
	c.identify(params)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path+"?"+params.Encode(), nil)
	if err != nil {
		return errors.New("audius: invalid request URL")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", version.UserAgent)
	res, err := c.http.Do(req)
	if err != nil {
		// url.Error prints the full URL, which contains the API key.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("audius request: %w", err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusTooManyRequests:
		return fmt.Errorf("audius request: %w", source.ErrRateLimited)
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return fmt.Errorf("audius request: %w", source.ErrUnauthorized)
	case res.StatusCode != http.StatusOK:
		return fmt.Errorf("audius request: %w", statusError(res.StatusCode))
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		return fmt.Errorf("decode audius response: %w", err)
	}
	return nil
}

// statusError is an unexpected HTTP status. Audius answers 400 for a
// malformed track ID and 404 for a missing one.
type statusError int

func (e statusError) Error() string {
	return fmt.Sprintf("HTTP %d %s", int(e), http.StatusText(int(e)))
}

// identify adds the API key, or the app name when there is no key.
func (c *Client) identify(params url.Values) {
	if c.apiKey != "" {
		params.Set("api_key", c.apiKey)
	} else {
		params.Set("app_name", appName)
	}
}

func (c *Client) streamURL(id string) string {
	params := url.Values{}
	c.identify(params)
	return c.baseURL + "/tracks/" + url.PathEscape(id) + "/stream?" + params.Encode()
}

type track struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Duration      int    `json:"duration"`
	Genre         string `json:"genre"`
	Permalink     string `json:"permalink"`
	License       string `json:"license"`
	IsStreamable  *bool  `json:"is_streamable"`
	IsStreamGated bool   `json:"is_stream_gated"`
	IsDelete      bool   `json:"is_delete"`
	Access        struct {
		Stream *bool `json:"stream"`
	} `json:"access"`
	Copyright *struct {
		Year string `json:"year"`
		Text string `json:"text"`
	} `json:"copyright_line"`
	Artwork map[string]any `json:"artwork"`
	User    struct {
		Name string `json:"name"`
	} `json:"user"`
}

func (r track) streamable() bool {
	return r.ID != "" && !r.IsDelete && !r.IsStreamGated &&
		(r.IsStreamable == nil || *r.IsStreamable) &&
		(r.Access.Stream == nil || *r.Access.Stream)
}

// toTrack converts an API track, reporting false for one meowmux can't play.
func (c *Client) toTrack(r track) (source.Track, bool) {
	if !r.streamable() {
		return source.Track{}, false
	}
	t := source.Track{
		ID:         source.Clean(r.ID),
		Title:      source.Clean(r.Title),
		Artist:     source.Clean(r.User.Name),
		Duration:   time.Duration(r.Duration) * time.Second,
		StreamURL:  c.streamURL(r.ID),
		ArtworkURL: artwork(r.Artwork),
		Provider:   "Audius",
	}
	if g := source.Clean(r.Genre); g != "" {
		t.Genres = []string{g}
	}
	if p := source.Clean(r.Permalink); strings.HasPrefix(p, "/") {
		t.PageURL = siteURL + p
	}
	if r.Copyright != nil {
		if text := source.Clean(r.Copyright.Text); text != "" {
			t.Copyright = strings.TrimSpace("© " + source.Clean(r.Copyright.Year) + " " + text)
		}
	}
	if t.Copyright == "" && t.Artist != "" {
		t.Copyright = "© " + t.Artist
	}
	t.License = source.Clean(r.License)
	if t.License == "" {
		t.License = "Open Music License"
		t.LicenseURL = OpenMusicLicenseURL
	}
	return t, true
}

// artwork picks the 480 px cover, which suits terminals; others are fallbacks.
func artwork(a map[string]any) string {
	for _, size := range []string{"480x480", "1000x1000", "150x150"} {
		if u, ok := a[size].(string); ok && strings.HasPrefix(u, "https://") {
			return u
		}
	}
	return ""
}

// genre matches a canonical genre name ignoring case and punctuation, so that
// "lofi" finds "Lo-Fi" and "hip hop" finds "Hip-Hop/Rap". Other text is kept.
func genre(s string) string {
	s = strings.TrimSpace(s)
	key := fold(s)
	if key == "" {
		return ""
	}
	for _, g := range Genres {
		if fold(g) == key {
			return g
		}
	}
	for _, g := range Genres {
		if strings.HasPrefix(fold(g), key) {
			return g
		}
	}
	return s
}

func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func contains(s, sub string) bool {
	return sub == "" || strings.Contains(strings.ToLower(s), strings.ToLower(strings.TrimSpace(sub)))
}

func nonEmpty(ss ...string) []string {
	var out []string
	for _, s := range ss {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
