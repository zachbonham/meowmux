package audius

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/version"
)

// Trimmed from real responses. The first title is altered to exercise
// cleaning; the second track is gated and the third can't be streamed.
const searchJSON = `{"data":[
{"id":"NYy64kQ","title":"Exo &amp; \u001b[31mculo","duration":269,"genre":"Rock",
 "permalink":"/sidingspring/exoculo","license":null,"is_streamable":true,"is_stream_gated":false,
 "access":{"stream":true},"copyright_line":{"year":"2024","text":"Siding Spring"},
 "artwork":{"150x150":"https://c.test/150.jpg","480x480":"https://c.test/480.jpg"},
 "user":{"name":"Siding Spring"}},
{"id":"gated","title":"Paid","duration":10,"is_streamable":true,"is_stream_gated":true,
 "access":{"stream":false},"user":{"name":"Someone"}},
{"id":"off","title":"Off","duration":10,"is_streamable":false,"user":{"name":"Someone"}},
{"id":"KEbpo","title":"Rock Bottom","duration":606,"genre":"Electronic",
 "permalink":"/gspacemusic/rock-bottom","license":"All rights reserved","is_streamable":true,
 "access":{"stream":true},"artwork":{"1000x1000":"https://c.test/1000.jpg"},"user":{"name":"G-Space"}}
]}`

func testClient(t *testing.T, key string, status int, body string) (*Client, *http.Request) {
	t.Helper()
	got := &http.Request{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = *r
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := New(key)
	c.baseURL = srv.URL
	return c, got
}

func TestSearch(t *testing.T) {
	c, req := testClient(t, "secret-key", 200, searchJSON)
	tracks, err := c.Search(context.Background(), source.Query{Text: "space", Genre: "lofi", Limit: 999})
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Path != "/tracks/search" {
		t.Errorf("path = %s", req.URL.Path)
	}
	if ua := req.Header.Get("User-Agent"); ua != version.UserAgent {
		t.Errorf("User-Agent = %q", ua)
	}
	for key, want := range map[string]string{"query": "space", "genre": "Lo-Fi", "limit": "100", "api_key": "secret-key", "app_name": ""} {
		if got := req.URL.Query().Get(key); got != want {
			t.Errorf("param %s = %q, want %q", key, got, want)
		}
	}
	if len(tracks) != 2 {
		t.Fatalf("got %d tracks, want the 2 streamable ones: %+v", len(tracks), tracks)
	}

	want := source.Track{
		ID: "NYy64kQ", Title: "Exo & [31mculo", Artist: "Siding Spring", Genres: []string{"Rock"},
		Duration:   269 * time.Second,
		StreamURL:  c.baseURL + "/tracks/NYy64kQ/stream?api_key=secret-key",
		ArtworkURL: "https://c.test/480.jpg",
		PageURL:    "https://audius.co/sidingspring/exoculo",
		Copyright:  "© 2024 Siding Spring",
		License:    "Open Music License", LicenseURL: OpenMusicLicenseURL,
		Provider: "Audius",
	}
	if got := tracks[0]; !equal(got, want) {
		t.Errorf("track =\n%+v\nwant\n%+v", got, want)
	}
	second := tracks[1]
	if second.License != "All rights reserved" || second.LicenseURL != "" ||
		second.Copyright != "© G-Space" || second.ArtworkURL != "https://c.test/1000.jpg" {
		t.Errorf("second track credits = %+v", second)
	}
}

func TestSearchFiltersByTitleAndArtist(t *testing.T) {
	c, req := testClient(t, "", 200, searchJSON)
	tracks, err := c.Search(context.Background(), source.Query{Title: "rock", Artist: "g-space", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	q := req.URL.Query()
	if q.Get("query") != "rock g-space" || q.Get("limit") != "10" || q.Has("genre") {
		t.Errorf("params = %v", q)
	}
	if len(tracks) != 1 || tracks[0].ID != "KEbpo" {
		t.Errorf("tracks = %+v", tracks)
	}
}

func TestNoKeySendsAppName(t *testing.T) {
	c, req := testClient(t, "  ", 200, searchJSON)
	tracks, err := c.Search(context.Background(), source.Query{Text: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if q := req.URL.Query(); q.Get("app_name") != "meowmux" || q.Has("api_key") {
		t.Errorf("params = %v", q)
	}
	if u := tracks[0].StreamURL; !strings.HasSuffix(u, "/stream?app_name=meowmux") {
		t.Errorf("stream URL = %s", u)
	}
}

func TestTrending(t *testing.T) {
	c, req := testClient(t, "", 200, searchJSON)
	tracks, err := c.Trending(context.Background(), "hip hop")
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Path != "/tracks/trending" || req.URL.Query().Get("genre") != "Hip-Hop/Rap" {
		t.Errorf("request = %s", req.URL)
	}
	if len(tracks) != 2 {
		t.Errorf("got %d tracks, want 2", len(tracks))
	}
}

func TestTrack(t *testing.T) {
	c, req := testClient(t, "", 200, `{"data":{"id":"NYy64kQ","title":"Exoculo","duration":269,
"permalink":"/sidingspring/exoculo","is_streamable":true,"access":{"stream":true},"user":{"name":"Siding Spring"}}}`)
	tr, err := c.Track(context.Background(), "NYy64kQ")
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Path != "/tracks/NYy64kQ" || tr.Artist != "Siding Spring" || tr.PageURL != "https://audius.co/sidingspring/exoculo" {
		t.Errorf("path %s, track %+v", req.URL.Path, tr)
	}
}

func TestTrackNotFound(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{400, `{"code":400,"error":"invalid trackId"}`},
		{404, `{}`},
		{200, `{"data":null}`},
		{200, `{"data":{"id":"off","is_streamable":false}}`},
	} {
		c, _ := testClient(t, "", tc.status, tc.body)
		if _, err := c.Track(context.Background(), "zzz"); !errors.Is(err, source.ErrNotFound) {
			t.Errorf("%d %s: err = %v, want ErrNotFound", tc.status, tc.body, err)
		}
	}
}

func TestErrorKinds(t *testing.T) {
	for status, want := range map[int]error{429: source.ErrRateLimited, 401: source.ErrUnauthorized, 403: source.ErrUnauthorized} {
		c, _ := testClient(t, "", status, `{}`)
		if _, err := c.Search(context.Background(), source.Query{Text: "x"}); !errors.Is(err, want) {
			t.Errorf("HTTP %d: err = %v, want %v", status, err, want)
		}
	}
	c, _ := testClient(t, "", 500, `oops`)
	if _, err := c.Search(context.Background(), source.Query{Text: "x"}); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("HTTP 500: err = %v", err)
	}
}

func TestRetriesServerErrorOnce(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls++; calls == 1 {
			w.WriteHeader(502)
			return
		}
		w.Write([]byte(searchJSON))
	}))
	t.Cleanup(srv.Close)
	c := New("")
	c.baseURL = srv.URL
	tracks, err := c.Search(context.Background(), source.Query{Text: "x"})
	if err != nil || len(tracks) != 2 || calls != 2 {
		t.Errorf("calls %d, tracks %d, err %v", calls, len(tracks), err)
	}
}

func TestNetworkErrorHidesKey(t *testing.T) {
	c := New("secret-key")
	c.baseURL = "http://127.0.0.1:1"
	_, err := c.Search(context.Background(), source.Query{Text: "x"})
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Errorf("err = %v", err)
	}
}

func TestGenre(t *testing.T) {
	for in, want := range map[string]string{
		"": "", " rock ": "Rock", "LOFI": "Lo-Fi", "drum and bass": "drum and bass",
		"dnb": "dnb", "deep": "Deep House", "r&b": "R&B/Soul", "space rock": "space rock",
	} {
		if got := genre(in); got != want {
			t.Errorf("genre(%q) = %q, want %q", in, got, want)
		}
	}
}

func equal(a, b source.Track) bool { return reflect.DeepEqual(a, b) }
