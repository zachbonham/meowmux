package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/zachbonham/meowmux/internal/source/audius"
	"github.com/zachbonham/meowmux/internal/ui"
)

// account connects the UI's account screen to Audius sign-in, and remembers
// the session so it can be signed out when meowmux quits.
type account struct {
	client  *audius.Client
	mu      sync.Mutex
	session *audius.Session
}

func (a *account) ui() *ui.Account {
	return &ui.Account{
		Service: "Audius",
		Notice: "Signing in to Audius through meowmux means agreeing to Audius's API Terms (" + audius.TermsURL +
			") and Privacy Policy (" + audius.PrivacyURL + "). meowmux keeps your sign-in only while it runs.",
		Start: func() (ui.SignIn, error) {
			s, err := a.client.StartSignIn()
			if err != nil {
				return nil, err
			}
			return signIn{s, a}, nil
		},
	}
}

func (a *account) signOut() {
	a.mu.Lock()
	s := a.session
	a.session = nil
	a.mu.Unlock()
	if s != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		s.SignOut(ctx)
	}
}

type signIn struct {
	*audius.SignIn
	account *account
}

func (s signIn) Wait(ctx context.Context) (ui.Session, error) {
	session, err := s.SignIn.Wait(ctx)
	if err != nil {
		return nil, err
	}
	s.account.mu.Lock()
	s.account.session = session
	s.account.mu.Unlock()
	return userSession{session, s.account}, nil
}

type userSession struct {
	*audius.Session
	account *account
}

func (u userSession) Name() string {
	user := u.User()
	if user.Name == "" {
		return "@" + user.Handle
	}
	return user.Name + " (@" + user.Handle + ")"
}

func (u userSession) SignOut(ctx context.Context) error {
	u.account.mu.Lock()
	if u.account.session == u.Session {
		u.account.session = nil
	}
	u.account.mu.Unlock()
	return u.Session.SignOut(ctx)
}

// openBrowser opens url with the desktop's default browser. Over SSH, or
// without a display, it does nothing, and the user opens the link shown.
func openBrowser(url string) error {
	args, err := browserCommand(runtime.GOOS, os.Getenv, url)
	if err != nil {
		return err
	}
	cmd := exec.Command(args[0], args[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func browserCommand(goos string, getenv func(string) string, url string) ([]string, error) {
	switch {
	case getenv("SSH_CONNECTION") != "":
		return nil, errNoBrowser
	case goos == "windows":
		// Not "cmd /c start", which would cut the URL at its first "&".
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}, nil
	case getenv("DISPLAY") == "" && getenv("WAYLAND_DISPLAY") == "":
		return nil, errNoBrowser
	}
	return []string{"xdg-open", url}, nil
}

var errNoBrowser = errors.New("no local browser")
