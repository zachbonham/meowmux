package audius

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zachbonham/meowmux/internal/version"
)

// fakeAuth imitates Audius's token, revoke and /me endpoints, including
// refresh-token rotation.
type fakeAuth struct {
	t         *testing.T
	mu        sync.Mutex
	challenge string // from the authorize URL, checked against the verifier
	expiresIn int
	refreshes int
	valid     map[string]bool // refresh tokens that may still be used
	revoked   []string
	meAuth    string
}

func newFakeAuth(t *testing.T) (*fakeAuth, *Client) {
	t.Helper()
	f := &fakeAuth{t: t, expiresIn: 3600, valid: map[string]bool{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := New("the-key")
	c.baseURL = srv.URL
	old := RedirectPorts
	RedirectPorts = []int{0}
	t.Cleanup(func() { RedirectPorts = old })
	return f, c
}

func (f *fakeAuth) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var body map[string]string
	if r.Method == http.MethodPost {
		if r.Header.Get("User-Agent") != version.UserAgent || r.Header.Get("Content-Type") != "application/json" {
			f.t.Errorf("%s headers = %v", r.URL.Path, r.Header)
		}
		json.NewDecoder(r.Body).Decode(&body)
	}
	fail := func(code string) {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": "nope"})
	}
	grant := func() {
		f.refreshes++
		refresh := "refresh-" + string(rune('0'+f.refreshes))
		f.valid[refresh] = true
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": "access-" + string(rune('0'+f.refreshes)), "refresh_token": refresh,
			"expires_in": f.expiresIn, "token_type": "Bearer",
		})
	}
	switch r.URL.Path {
	case "/oauth/token":
		if body["client_id"] != "the-key" {
			fail("invalid_client")
			return
		}
		switch body["grant_type"] {
		case "authorization_code":
			sum := sha256.Sum256([]byte(body["code_verifier"]))
			if body["code"] != "the-code" || base64.RawURLEncoding.EncodeToString(sum[:]) != f.challenge ||
				!strings.HasPrefix(body["redirect_uri"], "http://127.0.0.1:") {
				fail("invalid_grant")
				return
			}
			grant()
		case "refresh_token":
			if !f.valid[body["refresh_token"]] {
				fail("invalid_grant")
				return
			}
			delete(f.valid, body["refresh_token"]) // rotated
			grant()
		default:
			fail("invalid_request")
		}
	case "/oauth/revoke":
		f.revoked = append(f.revoked, body["token"])
		w.Write([]byte(`{}`))
	case "/me":
		f.meAuth = r.Header.Get("Authorization")
		w.Write([]byte(`{"data":{"id":"aBc12","name":"Cat \u001b[31mPerson","handle":"catperson"}}`))
	default:
		http.NotFound(w, r)
	}
}

// start begins a sign-in and records its code challenge with the fake.
func start(t *testing.T, f *fakeAuth, c *Client) (*SignIn, url.Values) {
	t.Helper()
	s, err := c.StartSignIn()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	u, err := url.Parse(s.URL())
	if err != nil || u.Path != "/oauth/authorize" {
		t.Fatalf("sign-in URL %q: %v", s.URL(), err)
	}
	q := u.Query()
	f.mu.Lock()
	f.challenge = q.Get("code_challenge")
	f.mu.Unlock()
	return s, q
}

func wait(t *testing.T, s *SignIn) (*Session, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.Wait(ctx)
}

// browse visits the redirect URI the way a browser would after consent.
func browse(t *testing.T, redirect string, params url.Values) (int, string) {
	t.Helper()
	res, err := http.Get(redirect + "?" + params.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestSignIn(t *testing.T) {
	f, c := newFakeAuth(t)
	s, q := start(t, f, c)
	for key, want := range map[string]string{
		"response_type": "code", "response_mode": "query", "scope": "read", "api_key": "the-key",
		"code_challenge_method": "S256",
	} {
		if q.Get(key) != want {
			t.Errorf("authorize %s = %q, want %q", key, q.Get(key), want)
		}
	}
	if len(q.Get("state")) < 20 || len(q.Get("code_challenge")) != 43 {
		t.Errorf("weak state or challenge: %v", q)
	}

	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := noFollow.Get(s.LocalURL())
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != s.URL() || len(s.LocalURL()) > 30 {
		t.Errorf("local link %s: HTTP %d to %s", s.LocalURL(), res.StatusCode, res.Header.Get("Location"))
	}

	status, _ := browse(t, q.Get("redirect_uri"), url.Values{"code": {"x"}, "state": {"wrong"}})
	if status != 400 {
		t.Errorf("wrong state got HTTP %d", status)
	}
	status, page := browse(t, q.Get("redirect_uri"), url.Values{"code": {"the-code"}, "state": {q.Get("state")}})
	if status != 200 || !strings.Contains(page, "signed in to Audius") {
		t.Errorf("callback page: %d %s", status, page)
	}
	session, err := wait(t, s)
	if err != nil {
		t.Fatal(err)
	}
	if u := session.User(); u != (User{ID: "aBc12", Name: "Cat [31mPerson", Handle: "catperson"}) {
		t.Errorf("user = %+v", u)
	}
	if f.meAuth != "Bearer access-1" {
		t.Errorf("/me auth = %q", f.meAuth)
	}
	// The listener is closed once sign-in finishes.
	if _, err := http.Get(q.Get("redirect_uri")); err == nil {
		t.Error("callback still listening")
	}

	if err := session.SignOut(context.Background()); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.revoked, ",") != "refresh-1" {
		t.Errorf("revoked = %v", f.revoked)
	}
	if _, err := session.AccessToken(context.Background()); !errors.Is(err, ErrSignedOut) {
		t.Errorf("after sign-out: %v", err)
	}
}

func TestSignInByPaste(t *testing.T) {
	f, c := newFakeAuth(t)
	s, q := start(t, f, c)
	if err := s.Paste("not a url"); err == nil {
		t.Error("garbage accepted")
	}
	if err := s.Paste("http://127.0.0.1:47823/callback?code=the-code&state=other"); err == nil {
		t.Error("other sign-in accepted")
	}
	// Fragment form, in case Audius ignores response_mode.
	if err := s.Paste(" http://127.0.0.1:47823/callback#code=the-code&state=" + q.Get("state") + " "); err != nil {
		t.Fatal(err)
	}
	if _, err := wait(t, s); err != nil {
		t.Fatal(err)
	}
}

func TestSignInDenied(t *testing.T) {
	f, c := newFakeAuth(t)
	s, q := start(t, f, c)
	_, page := browse(t, q.Get("redirect_uri"), url.Values{"error": {"access_denied"}, "state": {q.Get("state")}})
	if !strings.Contains(page, "declined") {
		t.Errorf("page = %s", page)
	}
	if _, err := wait(t, s); !errors.Is(err, ErrDenied) {
		t.Errorf("err = %v, want ErrDenied", err)
	}
}

func TestSignInNeedsKey(t *testing.T) {
	if _, err := New("").StartSignIn(); !errors.Is(err, ErrNoAPIKey) {
		t.Errorf("err = %v", err)
	}
}

func TestSignInCancelled(t *testing.T) {
	f, c := newFakeAuth(t)
	s, _ := start(t, f, c)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
}

func TestRefresh(t *testing.T) {
	f, c := newFakeAuth(t)
	f.expiresIn = 60 // inside refreshEarly, so every use refreshes
	s, q := start(t, f, c)
	if err := s.Paste("http://x/callback?code=the-code&state=" + q.Get("state")); err != nil {
		t.Fatal(err)
	}
	session, err := wait(t, s) // loading the user already refreshed once
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 5 { // concurrent uses must not reuse a rotated refresh token
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := session.AccessToken(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if f.refreshes != 7 {
		t.Errorf("refreshes = %d, want 7", f.refreshes)
	}

	f.mu.Lock()
	f.valid = map[string]bool{} // the refresh token expired or was revoked
	f.mu.Unlock()
	if _, err := session.AccessToken(context.Background()); !errors.Is(err, ErrSignedOut) {
		t.Errorf("err = %v, want ErrSignedOut", err)
	}
}

func TestLongLivedTokenIsReused(t *testing.T) {
	f, c := newFakeAuth(t)
	s, q := start(t, f, c)
	s.Paste("http://x/callback?code=the-code&state=" + q.Get("state"))
	session, err := wait(t, s)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if tok, _ := session.AccessToken(context.Background()); tok != "access-1" {
			t.Errorf("token = %q", tok)
		}
	}
}
