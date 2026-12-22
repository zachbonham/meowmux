package ui

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Account lets the user sign in to a music service.
type Account struct {
	Service string // such as "Audius"
	// Notice is shown before signing in, such as the terms that apply.
	Notice string
	// Start begins a sign-in. It must not block on the user.
	Start func() (SignIn, error)
}

// SignIn is a sign-in in progress.
type SignIn interface {
	URL() string // for the user to open in a browser
	// LocalURL is a short link to URL that works in a browser on this machine.
	LocalURL() string
	// Paste completes sign-in from the address the browser ended up on.
	Paste(address string) error
	// Wait blocks until the user approves or declines.
	Wait(ctx context.Context) (Session, error)
	Close()
}

// Session is a signed-in account.
type Session interface {
	Name() string // shown to the user, such as "Cat (@cat)"
	SignOut(ctx context.Context) error
}

// signOutTimeout bounds waiting for the service to revoke a session.
const signOutTimeout = 5 * time.Second

type accountState int

const (
	accountSignedOut accountState = iota
	accountStarting
	accountWaiting // for the user to approve in the browser
	accountSignedIn
	accountSigningOut
)

// accountBox is the account screen.
type accountBox struct {
	account *Account // nil when no service offers sign-in
	open    func(url string) error
	ctx     context.Context

	visible bool
	state   accountState
	id      int // identifies the current sign-in; older messages are stale
	signIn  SignIn
	cancel  context.CancelFunc
	session Session
	opened  bool // whether the browser was opened
	copied  bool // whether the full link was copied
	input   textinput.Model
	err     error
}

type (
	signInStartedMsg struct {
		id     int
		signIn SignIn
		err    error
	}
	signedInMsg struct {
		id      int
		session Session
		err     error
	}
	signedOutMsg struct{ err error }
)

func newAccountBox(ctx context.Context, account *Account, open func(string) error) accountBox {
	in := textinput.New()
	in.Prompt = "Address: "
	in.Placeholder = "paste it here if the browser can't reach meowmux"
	in.CharLimit = 4096
	return accountBox{account: account, open: open, ctx: ctx, input: in}
}

func (a *accountBox) setStyles(st styles) {
	state := textinput.StyleState{Text: st.text, Placeholder: st.muted, Suggestion: st.muted, Prompt: st.title}
	ts := a.input.Styles()
	ts.Focused, ts.Blurred, ts.Cursor.Color = state, state, st.progress
	a.input.SetStyles(ts)
}

// show opens the screen and starts signing in if signed out.
func (a *accountBox) show() tea.Cmd {
	a.visible = true
	if a.state == accountSignedOut {
		return a.start()
	}
	return nil
}

func (a *accountBox) hide() {
	a.visible = false
	if a.state == accountStarting || a.state == accountWaiting {
		a.stop()
		a.state = accountSignedOut
	}
}

// stop abandons the sign-in in progress.
func (a *accountBox) stop() {
	a.id++
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	if a.signIn != nil {
		a.signIn.Close()
		a.signIn = nil
	}
	a.input.Blur()
}

func (a *accountBox) start() tea.Cmd {
	a.stop()
	a.state, a.err, a.opened, a.copied = accountStarting, nil, false, false
	a.input.SetValue("")
	id, start := a.id, a.account.Start
	return func() tea.Msg {
		s, err := start()
		return signInStartedMsg{id, s, err}
	}
}

func (a *accountBox) signOut() tea.Cmd {
	session := a.session
	a.session, a.state, a.err = nil, accountSigningOut, nil
	ctx := a.ctx
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), signOutTimeout)
		defer cancel()
		return signedOutMsg{session.SignOut(ctx)}
	}
}

func (a *accountBox) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case signInStartedMsg:
		if msg.id != a.id {
			if msg.signIn != nil {
				msg.signIn.Close()
			}
			return nil
		}
		if msg.err != nil {
			a.state, a.err = accountSignedOut, msg.err
			return nil
		}
		a.signIn, a.state = msg.signIn, accountWaiting
		if a.open != nil {
			a.opened = a.open(msg.signIn.URL()) == nil
		}
		ctx, cancel := context.WithCancel(a.ctx)
		a.cancel = cancel
		id, s := a.id, msg.signIn
		return tea.Batch(a.input.Focus(), func() tea.Msg {
			session, err := s.Wait(ctx)
			return signedInMsg{id, session, err}
		})
	case signedInMsg:
		if msg.id != a.id {
			if msg.session != nil {
				msg.session.SignOut(context.Background())
			}
			return nil
		}
		a.cancel()
		a.cancel, a.signIn = nil, nil
		a.input.Blur()
		if msg.err != nil {
			a.state, a.err = accountSignedOut, msg.err
			return nil
		}
		a.session, a.state = msg.session, accountSignedIn
		return nil
	case signedOutMsg:
		a.state, a.err = accountSignedOut, msg.err
		return nil
	}
	if a.state != accountWaiting {
		return nil
	}
	var cmd tea.Cmd
	a.input, cmd = a.input.Update(msg)
	return cmd
}

type accountKeyMap struct {
	Paste   key.Binding
	Copy    key.Binding
	Retry   key.Binding
	SignOut key.Binding
	Back    key.Binding
	Quit    key.Binding
}

func defaultAccountKeys() accountKeyMap {
	return accountKeyMap{
		Paste:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "use address")),
		Copy:    key.NewBinding(key.WithKeys("ctrl+l"), key.WithHelp("ctrl+l", "copy full link")),
		Retry:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "try again")),
		SignOut: key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "sign out")),
		Back:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Quit:    key.NewBinding(key.WithKeys("ctrl+c")),
	}
}

// accountHelp shows the keys that apply in the screen's state.
type accountHelp struct {
	keys  accountKeyMap
	state accountState
}

func (h accountHelp) ShortHelp() []key.Binding {
	switch h.state {
	case accountWaiting:
		return []key.Binding{h.keys.Paste, h.keys.Copy, h.keys.Back}
	case accountSignedOut:
		return []key.Binding{h.keys.Retry, h.keys.Back}
	case accountSignedIn:
		return []key.Binding{h.keys.SignOut, h.keys.Back}
	}
	return []key.Binding{h.keys.Back}
}

func (h accountHelp) FullHelp() [][]key.Binding { return [][]key.Binding{h.ShortHelp()} }

var _ help.KeyMap = accountHelp{}

func (m Model) handleAccountKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	a := &m.account
	k := m.accountKeys
	switch {
	case key.Matches(msg, k.Quit):
		return m.quit()
	case key.Matches(msg, k.Back):
		a.hide()
	case a.state == accountWaiting && key.Matches(msg, k.Copy):
		a.copied = true
		return m, tea.SetClipboard(a.signIn.URL())
	case a.state == accountWaiting && key.Matches(msg, k.Paste):
		if a.input.Value() != "" {
			if err := a.signIn.Paste(a.input.Value()); err != nil {
				a.err = err
			} else {
				a.err = nil
			}
		}
	case a.state == accountSignedOut && key.Matches(msg, k.Retry):
		return m, a.start()
	case a.state == accountSignedIn && key.Matches(msg, k.SignOut):
		return m, a.signOut()
	default:
		cmd := a.update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) renderAccount() string {
	width := max(min(m.width-2, maxSearchWidth), 1)
	a := m.account
	name := a.account.Service
	wrap := func(st lipgloss.Style, text string) []string {
		return strings.Split(st.Render(ansi.Wrap(text, width, "")), "\n")
	}
	lines := []string{m.styles.title.Render(ansi.Truncate(name+" account", width, "…")), ""}

	switch a.state {
	case accountStarting:
		lines = append(lines, m.styles.muted.Render("Starting sign-in…"))
	case accountWaiting:
		intro := "Open this link to sign in to " + name + ":"
		if a.opened {
			intro = "Sign in to " + name + " in your browser. If it didn't open, use this link:"
		}
		lines = append(lines, wrap(m.styles.text, intro)...)
		// The full link is too long for one line, and terminals break wrapped
		// links, so show the short local one that leads to it.
		local := a.signIn.LocalURL()
		lines = append(lines, m.styles.artist.Hyperlink(local).Render(ansi.Truncate(local, width, "")))
		lines = append(lines, "")
		other := "On another device, as over SSH, press ctrl+l to copy the full link instead."
		if a.copied {
			other = "Copied the full link, if your terminal allows it. Open it on any device."
		}
		lines = append(lines, wrap(m.styles.muted, other)...)
		lines = append(lines, wrap(m.styles.muted, "Once you approve, meowmux continues by itself. If the browser shows an error page instead, copy the address from its address bar and paste it below.")...)
		a.input.SetWidth(max(width-lipgloss.Width(a.input.Prompt)-1, 1))
		lines = append(lines, "", a.input.View())
	case accountSignedIn:
		lines = append(lines, wrap(m.styles.text, "Signed in as "+a.session.Name()+".")...)
		lines = append(lines, wrap(m.styles.muted, "You'll be signed out when meowmux quits.")...)
	case accountSigningOut:
		lines = append(lines, m.styles.muted.Render("Signing out…"))
	case accountSignedOut:
		lines = append(lines, m.styles.muted.Render("Not signed in."))
	}
	if a.err != nil {
		lines = append(lines, "")
		lines = append(lines, wrap(m.styles.err, describe(a.err))...)
	}
	if a.state != accountSignedIn && a.account.Notice != "" {
		lines = append(lines, "")
		lines = append(lines, wrap(m.styles.muted, a.account.Notice)...)
	}

	rows := max(m.height-1, 1)
	for len(lines) < rows {
		lines = append(lines, "")
	}
	lines = lines[:rows]
	m.help.SetWidth(width)
	lines = append(lines, m.help.View(accountHelp{m.accountKeys, a.state}))
	x := (m.width - width) / 2
	return lipgloss.NewStyle().PaddingLeft(x).Render(strings.Join(lines, "\n"))
}
