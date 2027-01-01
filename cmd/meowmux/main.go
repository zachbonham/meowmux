// Command meowmux is a terminal music player for Audius and Jamendo.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zachbonham/meowmux/internal/artwork"
	"github.com/zachbonham/meowmux/internal/config"
	"github.com/zachbonham/meowmux/internal/player"
	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/source/audius"
	"github.com/zachbonham/meowmux/internal/source/jamendo"
	"github.com/zachbonham/meowmux/internal/ui"
	"github.com/zachbonham/meowmux/internal/version"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "meowmux:", err)
		os.Exit(1)
	}
}

func run() error {
	var q source.Query
	flag.StringVar(&q.Title, "title", "", "search by title")
	flag.StringVar(&q.Artist, "artist", "", "search by artist")
	flag.StringVar(&q.Genre, "genre", "", "search by genre")
	srcName := flag.String("source", "", "music service: "+strings.Join(config.Sources, ", ")+" (default from config, else "+config.Sources[0]+")")
	list := flag.Bool("list", false, "list results without playing")
	volume := flag.Int("volume", 80, "volume from 0 to 100")
	theme := flag.String("theme", "", "colors: "+strings.Join(ui.ThemeNames(), ", ")+" (default from config, else "+ui.DefaultTheme+")")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		fmt.Fprintln(out, "usage: meowmux [flags] [search text]\n\nWith no search, plays this week's trending tracks from Audius, or a default track from Jamendo.\n\nflags:")
		flag.PrintDefaults()
		fmt.Fprintf(out, "\nAudius's API Terms: %s\nAudius's Privacy Policy: %s\n", audius.TermsURL, audius.PrivacyURL)
	}
	flag.Parse()
	if *showVersion {
		fmt.Println(version.String())
		return nil
	}
	q.Text = strings.Join(flag.Args(), " ")
	if *volume < 0 || *volume > 100 {
		return errors.New("volume must be from 0 to 100")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if *theme != "" {
		cfg.Theme = *theme
	}
	if *srcName != "" {
		cfg.Source = *srcName
	}
	if err := cfg.Check(); err != nil {
		return err
	}
	if cfg.Theme != "" && !ui.HasTheme(cfg.Theme) {
		return fmt.Errorf("unknown theme %q: choose one of %s", cfg.Theme, strings.Join(ui.ThemeNames(), ", "))
	}
	src, start := open(cfg)
	if *list {
		tracks, err := find(context.Background(), src, start, q)
		if err != nil {
			return err
		}
		for _, t := range tracks {
			fmt.Printf("%s  %s - %s  [%s]\n", clock(t.Duration), t.Artist, t.Title, strings.Join(t.Genres, ", "))
		}
		return nil
	}
	opts := ui.Options{
		Load:      func(ctx context.Context) ([]source.Track, error) { return find(ctx, src, start, q) },
		Services:  services(cfg),
		Cover:     artwork.Fetch,
		Theme:     cfg.Theme,
		SaveTheme: cfg.SaveTheme,
		OpenURL:   openBrowser,
	}
	var acct *account
	if cfg.AudiusAPIKey != "" {
		acct = &account{client: audius.New(cfg.AudiusAPIKey)}
		opts.Account = acct.ui()
	}
	err = play(opts, float64(*volume)/100)
	if acct != nil {
		acct.signOut() // sessions last only as long as meowmux runs
	}
	return err
}

// starter loads what to play when there is no search.
type starter func(context.Context) ([]source.Track, error)

// open returns the configured source and what it plays with no search.
func open(cfg config.Config) (source.Source, starter) {
	if cfg.Source == "audius" {
		a := audius.New(cfg.AudiusAPIKey)
		return a, func(ctx context.Context) ([]source.Track, error) { return a.Trending(ctx, "") }
	}
	j := jamendo.New(cfg.JamendoClientID)
	return j, func(ctx context.Context) ([]source.Track, error) {
		t, err := j.Track(ctx, jamendo.DefaultTrackID)
		return []source.Track{t}, err
	}
}

// services lists every source that is set up, starting with the chosen one.
// Audius needs no setup; Jamendo needs a client ID.
func services(cfg config.Config) []ui.Service {
	all := map[string]ui.Service{"audius": {Name: "Audius", Search: audius.New(cfg.AudiusAPIKey).Search}}
	if cfg.JamendoClientID != "" {
		all["jamendo"] = ui.Service{Name: "Jamendo", Search: jamendo.New(cfg.JamendoClientID).Search}
	}
	list := []ui.Service{all[cfg.Source]}
	for _, name := range config.Sources {
		if svc, ok := all[name]; ok && name != cfg.Source {
			list = append(list, svc)
		}
	}
	return list
}

// find returns at least one track, or an error.
func find(ctx context.Context, src source.Source, start starter, q source.Query) ([]source.Track, error) {
	var tracks []source.Track
	var err error
	if q == (source.Query{}) {
		tracks, err = start(ctx)
	} else {
		tracks, err = src.Search(ctx, q)
	}
	if err == nil && len(tracks) == 0 {
		err = errors.New("no tracks found")
	}
	return tracks, err
}

func play(opts ui.Options, volume float64) error {
	p, err := player.New(volume)
	if err != nil {
		return fmt.Errorf("open audio: %w", err)
	}
	defer p.Close()
	opts.Audio = ui.FromPlayer(p)
	_, err = tea.NewProgram(ui.New(opts)).Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}

func clock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
