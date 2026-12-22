package jamendo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zachbonham/meowmux/internal/source"
)

// Trimmed from a real response; the name is altered to exercise cleaning.
const trackJSON = `{"headers":{"status":"success","code":0,"error_message":"","results_count":1},
"results":[{"id":"1826705","name":"Rock &amp; \u001b[31mSpace","duration":240,"artist_name":"PeerGynt Lobogris",
"album_name":"Nebula","license_ccurl":"http://creativecommons.org/licenses/by-nc-nd/3.0/",
"audio":"https://example.test/a.mp3","image":"https://example.test/a.jpg",
"shareurl":"https://www.jamendo.com/track/1826705",
"musicinfo":{"tags":{"genres":["spacerock","rock"]}}}]}`

func testClient(t *testing.T, status int, body string) (*Client, *url.Values) {
	t.Helper()
	got := &url.Values{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = r.URL.Query()
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := New("secret-id")
	c.baseURL = srv.URL
	return c, got
}

func TestSearch(t *testing.T) {
	c, params := testClient(t, 200, trackJSON)
	tracks, err := c.Search(context.Background(), source.Query{
		Text: "nebula & stars", Title: "inside", Artist: "PeerGynt Lobogris", Genre: "Space Rock", Limit: 999,
	})
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"client_id": "secret-id", "search": "nebula & stars", "namesearch": "inside",
		"artist_name": "PeerGynt Lobogris", "tags": "spacerock", "limit": "200", "audioformat": "mp32",
	} {
		if got := params.Get(key); got != want {
			t.Errorf("param %s = %q, want %q", key, got, want)
		}
	}
	if len(tracks) != 1 {
		t.Fatalf("got %d tracks, want 1", len(tracks))
	}
	tr := tracks[0]
	if tr.Title != "Rock & [31mSpace" {
		t.Errorf("title not cleaned: %q", tr.Title)
	}
	if tr.Duration != 4*time.Minute || tr.StreamURL != "https://example.test/a.mp3" || len(tr.Genres) != 2 {
		t.Errorf("unexpected track: %+v", tr)
	}
}

func TestSearchOmitsEmptyFilters(t *testing.T) {
	c, params := testClient(t, 200, trackJSON)
	if _, err := c.Search(context.Background(), source.Query{Text: "x"}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"namesearch", "artist_name", "tags"} {
		if params.Has(key) {
			t.Errorf("empty filter %s was sent", key)
		}
	}
}

func TestTrackNotFound(t *testing.T) {
	c, _ := testClient(t, 200, `{"headers":{"status":"success"},"results":[]}`)
	if _, err := c.Track(context.Background(), "1"); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestAPIErrorWithHTTP200(t *testing.T) {
	c, _ := testClient(t, 200, `{"headers":{"status":"failed","code":5,"error_message":"bad client"},"results":[]}`)
	_, err := c.Search(context.Background(), source.Query{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 5 {
		t.Errorf("err = %v, want APIError code 5", err)
	}
}

func TestHTTPError(t *testing.T) {
	c, _ := testClient(t, 503, "down")
	if _, err := c.Search(context.Background(), source.Query{}); err == nil || !strings.Contains(err.Error(), "503") {
		t.Errorf("err = %v, want HTTP 503", err)
	}
}

func TestNetworkErrorHidesClientID(t *testing.T) {
	c := New("secret-id")
	c.baseURL = "http://127.0.0.1:1"
	_, err := c.Search(context.Background(), source.Query{})
	if err == nil || strings.Contains(err.Error(), "secret-id") {
		t.Errorf("want an error without the client ID, got %v", err)
	}
}

func TestErrorKinds(t *testing.T) {
	failed := func(code int) string {
		return fmt.Sprintf(`{"headers":{"status":"failed","code":%d,"error_message":"x"},"results":[]}`, code)
	}
	for _, tt := range []struct {
		status int
		body   string
		want   error
	}{
		{200, failed(5), source.ErrUnauthorized},
		{200, failed(11), source.ErrUnauthorized},
		{200, failed(6), source.ErrRateLimited},
		{429, "", source.ErrRateLimited},
	} {
		c, _ := testClient(t, tt.status, tt.body)
		if _, err := c.Search(context.Background(), source.Query{}); !errors.Is(err, tt.want) {
			t.Errorf("HTTP %d %s: err = %v, want %v", tt.status, tt.body, err, tt.want)
		}
	}
}

func TestLicenseName(t *testing.T) {
	for url, want := range map[string]string{
		"http://creativecommons.org/licenses/by-nc-nd/3.0/":  "CC BY-NC-ND 3.0",
		"https://creativecommons.org/publicdomain/zero/1.0/": "CC0 1.0",
		"https://example.com/license":                        "https://example.com/license",
		"":                                                   "",
	} {
		if got := licenseName(url); got != want {
			t.Errorf("licenseName(%q) = %q, want %q", url, got, want)
		}
	}
}
