package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

type fakeSignIn struct {
	pasted []string
	closed bool
}

func (f *fakeSignIn) URL() string      { return testSignInURL }
func (f *fakeSignIn) LocalURL() string { return "http://127.0.0.1:47823/" }
func (f *fakeSignIn) Paste(a string) error {
	f.pasted = append(f.pasted, a)
	if !strings.Contains(a, "state=s") {
		return errors.New("that address is from a different sign-in")
	}
	return nil
}
func (f *fakeSignIn) Wait(ctx context.Context) (Session, error) { <-ctx.Done(); return nil, ctx.Err() }
func (f *fakeSignIn) Close()                                    { f.closed = true }

type fakeSession struct{ signedOut bool }

func (f *fakeSession) Name() string                  { return "Cat Person (@catperson)" }
func (f *fakeSession) SignOut(context.Context) error { f.signedOut = true; return nil }

// accountModel returns a playing model whose account screen is waiting for
// the browser, and the URL it tried to open.
func accountModel(t *testing.T) (Model, *fakeSignIn, *[]string) {
	t.Helper()
	fake := &fakeSignIn{}
	opened := &[]string{}
	opts := testOptions(&fakeAudio{volume: 0.8}, testTrack)
	opts.Account = &Account{Service: "Audius", Notice: "Using Audius means agreeing to its API Terms.",
		Start: func() (SignIn, error) { return fake, nil }}
	opts.OpenURL = func(u string) error { *opened = append(*opened, u); return nil }
	m := startWith(t, opts)
	if !strings.Contains(screen(m), "a account") {
		t.Errorf("help does not offer the account key:\n%s", screen(m))
	}
	m, cmd := press(m, 'a')
	if !m.account.visible || m.account.state != accountStarting || cmd == nil {
		t.Fatalf("a: visible %v, state %v", m.account.visible, m.account.state)
	}
	m, _ = send(m, cmd())
	if m.account.state != accountWaiting {
		t.Fatalf("state = %v, want waiting", m.account.state)
	}
	return m, fake, opened
}

func TestSignInScreen(t *testing.T) {
	m, fake, opened := accountModel(t)
	if strings.Join(*opened, ",") != fake.URL() {
		t.Errorf("opened %v", *opened)
	}
	got := screen(m)
	for _, want := range []string{"Audius account", "in your browser", fake.LocalURL(), "ctrl+l", "Address:", "API Terms", "enter use address", "esc back"} {
		if !strings.Contains(got, want) {
			t.Errorf("screen is missing %q:\n%s", want, got)
		}
	}

	if strings.Contains(got, fake.URL()) {
		t.Errorf("long link shown, which terminals break:\n%s", got)
	}
	m, cmd := send(m, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if cmd == nil || !strings.Contains(screen(m), "Copied the full link") {
		t.Errorf("ctrl+l did not copy:\n%s", screen(m))
	}

	// Letters go to the address box, not the player.
	m = typeText(m, "http://x/cb?code=c&state=other")
	m, _ = send(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(fake.pasted) != 1 || !strings.Contains(screen(m), "different sign-in") {
		t.Errorf("bad paste: %v\n%s", fake.pasted, screen(m))
	}

	m, _ = send(m, signedInMsg{id: m.account.id, session: &fakeSession{}})
	if m.account.state != accountSignedIn || !strings.Contains(screen(m), "Signed in as Cat Person (@catperson)") {
		t.Fatalf("after sign-in:\n%s", screen(m))
	}
	m, _ = send(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.account.visible || !strings.Contains(screen(m), "Audius: Cat Person") {
		t.Errorf("player does not show the account:\n%s", screen(m))
	}
}

func TestSignOut(t *testing.T) {
	m, _, _ := accountModel(t)
	session := &fakeSession{}
	m, _ = send(m, signedInMsg{id: m.account.id, session: session})
	m, cmd := press(m, 'x')
	if cmd == nil || m.account.state != accountSigningOut {
		t.Fatalf("x: state %v", m.account.state)
	}
	m, _ = send(m, cmd())
	if !session.signedOut || m.account.state != accountSignedOut {
		t.Errorf("signed out %v, state %v", session.signedOut, m.account.state)
	}
	// Opening the screen again starts a new sign-in.
	m, _ = send(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m, _ = press(m, 'a'); m.account.state != accountStarting {
		t.Errorf("state = %v, want starting", m.account.state)
	}
}

func TestCancelSignIn(t *testing.T) {
	m, fake, _ := accountModel(t)
	id := m.account.id
	m, _ = send(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.account.visible || !fake.closed || m.account.state != accountSignedOut {
		t.Errorf("esc: visible %v, closed %v, state %v", m.account.visible, fake.closed, m.account.state)
	}
	// A sign-in that completes after being abandoned is undone.
	late := &fakeSession{}
	m, _ = send(m, signedInMsg{id: id, session: late})
	if !late.signedOut || m.account.state != accountSignedOut {
		t.Errorf("late sign-in kept: %v", m.account.state)
	}
}

func TestSignInFails(t *testing.T) {
	m, _, _ := accountModel(t)
	m, _ = send(m, signedInMsg{id: m.account.id, err: errors.New("sign-in was declined")})
	got := screen(m)
	if m.account.state != accountSignedOut || !strings.Contains(got, "declined") || !strings.Contains(got, "enter try again") {
		t.Fatalf("after failure:\n%s", got)
	}
	if m, cmd := send(m, tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil || m.account.state != accountStarting {
		t.Errorf("enter did not retry: %v", m.account.state)
	}
}

func TestNoAccountKeyWithoutAccount(t *testing.T) {
	m, _ := playing(t)
	if strings.Contains(screen(m), "account") {
		t.Errorf("account offered without an Account:\n%s", screen(m))
	}
	if m, _ = press(m, 'a'); m.account.visible {
		t.Error("a opened the account screen")
	}
}

var testSignInURL = "https://audius.test/oauth/authorize?state=s"
