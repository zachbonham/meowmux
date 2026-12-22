package audius

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/version"
)

// RedirectPorts are the loopback ports sign-in listens on, tried in order.
// If the Audius app registers any redirect URIs, it must register these, as
// http://127.0.0.1:PORT/callback.
var RedirectPorts = []int{47823, 47824, 47825}

const (
	callbackPath = "/callback"
	// refreshEarly renews the access token this long before it expires.
	refreshEarly = 2 * time.Minute
	// Audius states these lifetimes; they are used if a response omits them.
	accessLifetime = time.Hour
)

var (
	// ErrNoAPIKey means sign-in was attempted without an API key.
	ErrNoAPIKey = errors.New("signing in to Audius needs an API key")
	// ErrDenied means the user declined on Audius's consent page.
	ErrDenied = errors.New("sign-in was declined")
	// ErrSignedOut means the session was signed out or its refresh token expired.
	ErrSignedOut = errors.New("signed out of Audius")
)

// SignIn is a sign-in in progress. Open URL, or the shorter LocalURL, in a
// browser, then call Wait.
// The browser returns to a local address that SignIn listens on; when that
// can't work, as over SSH, pass the address the browser ended up on to Paste.
type SignIn struct {
	client   *Client
	url      string
	local    string // leads to url; short enough to show on one line
	redirect string
	verifier string
	state    string
	server   *http.Server
	codes    chan callback
	once     sync.Once
}

type callback struct {
	code string
	err  error
}

// StartSignIn begins signing in with read access.
func (c *Client) StartSignIn() (*SignIn, error) {
	if c.apiKey == "" {
		return nil, ErrNoAPIKey
	}
	verifier, err := randomString(48)
	if err != nil {
		return nil, err
	}
	state, err := randomString(24)
	if err != nil {
		return nil, err
	}
	ln, port, err := listen()
	if err != nil {
		return nil, err
	}
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	s := &SignIn{
		client:   c,
		local:    base + "/",
		redirect: base + callbackPath,
		verifier: verifier,
		state:    state,
		codes:    make(chan callback, 1),
	}
	sum := sha256.Sum256([]byte(verifier))
	s.url = c.baseURL + "/oauth/authorize?" + url.Values{
		"response_type":         {"code"},
		"response_mode":         {"query"},
		"display":               {"fullScreen"},
		"scope":                 {"read"},
		"api_key":               {c.apiKey},
		"redirect_uri":          {s.redirect},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
		"code_challenge_method": {"S256"},
	}.Encode()

	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, s.handle)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, s.url, http.StatusFound)
	})
	s.server = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go s.server.Serve(ln)
	return s, nil
}

func listen() (net.Listener, int, error) {
	var errs []error
	for _, port := range RedirectPorts {
		ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if err == nil {
			return ln, ln.Addr().(*net.TCPAddr).Port, nil // port 0 picks one, for tests
		}
		errs = append(errs, err)
	}
	return nil, 0, fmt.Errorf("no free port for the sign-in callback: %w", errors.Join(errs...))
}

// URL is Audius's consent page for the user to open.
func (s *SignIn) URL() string { return s.url }

// LocalURL is a short address on this machine that redirects to URL. It
// fits on one line, so terminals don't break it, but only works in a browser
// on the same machine.
func (s *SignIn) LocalURL() string { return s.local }

// handle receives the browser's return from Audius.
func (s *SignIn) handle(w http.ResponseWriter, r *http.Request) {
	cb, ok := s.parse(r.URL.Query())
	if !ok {
		http.Error(w, "This sign-in link is not for the meowmux that is waiting.", http.StatusBadRequest)
		return
	}
	title, text := "Signed in", "You're signed in to Audius. You can close this tab and return to meowmux."
	if cb.err != nil {
		title, text = "Not signed in", cb.err.Error()+". You can close this tab and return to meowmux."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<!doctype html><title>meowmux: %s</title><body style=\"font-family:sans-serif;margin:3em\"><h1>%s</h1><p>%s</p>",
		html.EscapeString(title), html.EscapeString(title), html.EscapeString(text))
	s.deliver(cb)
}

// Paste completes sign-in from the address the browser was sent to, for when
// that address couldn't reach meowmux.
func (s *SignIn) Paste(address string) error {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.RawQuery == "" && u.Fragment == "" {
		return errors.New("that doesn't look like the address from the sign-in page")
	}
	params := u.Query()
	if params.Get("state") == "" && u.Fragment != "" {
		params, _ = url.ParseQuery(u.Fragment)
	}
	cb, ok := s.parse(params)
	if !ok {
		return errors.New("that address is from a different sign-in")
	}
	s.deliver(cb)
	return nil
}

// parse checks the state and returns the code or the error Audius sent.
func (s *SignIn) parse(params url.Values) (callback, bool) {
	if subtle.ConstantTimeCompare([]byte(params.Get("state")), []byte(s.state)) != 1 {
		return callback{}, false
	}
	if e := params.Get("error"); e != "" {
		if e == "access_denied" {
			return callback{err: ErrDenied}, true
		}
		return callback{err: fmt.Errorf("audius sign-in failed: %s", source.Clean(e))}, true
	}
	if params.Get("code") == "" {
		return callback{err: errors.New("audius sign-in returned no code")}, true
	}
	return callback{code: params.Get("code")}, true
}

func (s *SignIn) deliver(cb callback) {
	select {
	case s.codes <- cb:
	default: // already have one
	}
}

// Wait blocks until the user approves or declines, then exchanges the code
// for a session. It closes the local listener.
func (s *SignIn) Wait(ctx context.Context) (*Session, error) {
	defer s.Close()
	var cb callback
	select {
	case cb = <-s.codes:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if cb.err != nil {
		return nil, cb.err
	}
	tokens, err := s.client.token(ctx, map[string]string{
		"grant_type":    "authorization_code",
		"code":          cb.code,
		"code_verifier": s.verifier,
		"client_id":     s.client.apiKey,
		"redirect_uri":  s.redirect,
	})
	if err != nil {
		return nil, err
	}
	session := &Session{client: s.client, tokens: tokens}
	if err := session.loadUser(ctx); err != nil {
		session.SignOut(context.WithoutCancel(ctx))
		return nil, err
	}
	return session, nil
}

// Close stops listening for the browser. Wait calls it.
func (s *SignIn) Close() {
	s.once.Do(func() { s.server.Close() })
}

// Session is a signed-in user. Its tokens are kept only in memory, as Audius's
// API Terms limit storing user data to the session.
type Session struct {
	client *Client
	mu     sync.Mutex
	tokens tokens
	user   User
}

// User is the signed-in Audius account.
type User struct {
	ID     string
	Name   string
	Handle string
}

type tokens struct {
	access, refresh string
	expires         time.Time
}

// User returns the signed-in account.
func (s *Session) User() User {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.user
}

// AccessToken returns a current access token, refreshing it if it is about
// to expire.
func (s *Session) AccessToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tokens.refresh == "" {
		return "", ErrSignedOut
	}
	if time.Until(s.tokens.expires) > refreshEarly {
		return s.tokens.access, nil
	}
	// Audius replaces the refresh token on each use and revokes the whole
	// session if an old one is reused, so refreshes must not overlap.
	t, err := s.client.token(ctx, map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": s.tokens.refresh,
		"client_id":     s.client.apiKey,
	})
	if err != nil {
		var oe *OAuthError
		if errors.As(err, &oe) && oe.Code == "invalid_grant" {
			s.tokens = tokens{}
			return "", ErrSignedOut
		}
		return "", err
	}
	s.tokens = t
	return t.access, nil
}

// SignOut revokes the session at Audius and forgets its tokens. The tokens
// are forgotten even if Audius can't be reached.
func (s *Session) SignOut(ctx context.Context) error {
	s.mu.Lock()
	refresh := s.tokens.refresh
	s.tokens = tokens{}
	s.mu.Unlock()
	if refresh == "" {
		return nil
	}
	body, _ := json.Marshal(map[string]string{"token": refresh, "client_id": s.client.apiKey})
	res, err := s.client.post(ctx, "/oauth/revoke", body)
	if err != nil {
		return err
	}
	res.Body.Close()
	return nil
}

func (s *Session) loadUser(ctx context.Context) error {
	access, err := s.AccessToken(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.client.baseURL+"/me", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", version.UserAgent)
	res, err := s.client.http.Do(req)
	if err != nil {
		return fmt.Errorf("audius request: %w", unwrapURL(err))
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("load Audius account: %w", statusError(res.StatusCode))
	}
	var body struct {
		Data struct {
			ID     json.RawMessage `json:"id"`
			Name   string          `json:"name"`
			Handle string          `json:"handle"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return fmt.Errorf("decode Audius account: %w", err)
	}
	id := strings.Trim(string(body.Data.ID), `"`)
	s.mu.Lock()
	s.user = User{ID: source.Clean(id), Name: source.Clean(body.Data.Name), Handle: source.Clean(body.Data.Handle)}
	s.mu.Unlock()
	return nil
}

// OAuthError is an error that Audius's sign-in endpoints report.
type OAuthError struct {
	Status      int
	Code        string
	Description string
}

func (e *OAuthError) Error() string {
	return strings.TrimSpace(fmt.Sprintf("audius sign-in: %s %s", e.Code, e.Description))
}

// token posts to the token endpoint and returns the tokens it grants.
func (c *Client) token(ctx context.Context, fields map[string]string) (tokens, error) {
	body, _ := json.Marshal(fields)
	res, err := c.post(ctx, "/oauth/token", body)
	if err != nil {
		return tokens{}, err
	}
	defer res.Body.Close()
	var out struct {
		Access      string `json:"access_token"`
		Refresh     string `json:"refresh_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil && res.StatusCode == http.StatusOK {
		return tokens{}, fmt.Errorf("decode audius tokens: %w", err)
	}
	if res.StatusCode != http.StatusOK || out.Access == "" || out.Refresh == "" {
		return tokens{}, &OAuthError{Status: res.StatusCode, Code: source.Clean(out.Error), Description: source.Clean(out.Description)}
	}
	lifetime := time.Duration(out.ExpiresIn) * time.Second
	if lifetime <= 0 {
		lifetime = accessLifetime
	}
	return tokens{access: out.Access, refresh: out.Refresh, expires: time.Now().Add(lifetime)}, nil
}

func (c *Client) post(ctx context.Context, path string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("audius: invalid request URL")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", version.UserAgent)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("audius request: %w", unwrapURL(err))
	}
	return res, nil
}

// unwrapURL drops the URL from a url.Error, as URLs can contain keys.
func unwrapURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}

func randomString(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
