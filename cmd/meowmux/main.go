// Command meowmux is a terminal music player for Jamendo.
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
	"github.com/zachbonham/meowmux/internal/source/jamendo"
	"github.com/zachbonham/meowmux/internal/ui"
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
	list := flag.Bool("list", false, "list results without playing")
	volume := flag.Int("volume", 80, "volume from 0 to 100")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: meowmux [flags] [search text]\n\nWith no search, plays the default track.")
		flag.PrintDefaults()
	}
	flag.Parse()
	q.Text = strings.Join(flag.Args(), " ")
	if *volume < 0 || *volume > 100 {
		return errors.New("volume must be from 0 to 100")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	src := jamendo.New(cfg.JamendoClientID)
	if *list {
		tracks, err := find(context.Background(), src, q)
		if err != nil {
			return err
		}
		for _, t := range tracks {
			fmt.Printf("%s  %s - %s  [%s]\n", clock(t.Duration), t.Artist, t.Title, strings.Join(t.Genres, ", "))
		}
		return nil
	}
	load := func(ctx context.Context) (source.Track, error) {
		tracks, err := find(ctx, src, q)
		if err != nil {
			return source.Track{}, err
		}
		return tracks[0], nil
	}
	return play(load, float64(*volume)/100)
}

// find returns at least one track, or an error.
func find(ctx context.Context, src source.Source, q source.Query) ([]source.Track, error) {
	if q == (source.Query{}) {
		t, err := src.Track(ctx, jamendo.DefaultTrackID)
		return []source.Track{t}, err
	}
	tracks, err := src.Search(ctx, q)
	if err == nil && len(tracks) == 0 {
		err = errors.New("no tracks found")
	}
	return tracks, err
}

func play(load ui.Loader, volume float64) error {
	p, err := player.New(volume)
	if err != nil {
		return fmt.Errorf("open audio: %w", err)
	}
	defer p.Close()
	_, err = tea.NewProgram(ui.New(ui.FromPlayer(p), load, artwork.Fetch)).Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}

func clock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
