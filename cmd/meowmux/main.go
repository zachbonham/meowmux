// Command meowmux searches Jamendo and plays the first result.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/zachbonham/meowmux/internal/config"
	"github.com/zachbonham/meowmux/internal/player"
	"github.com/zachbonham/meowmux/internal/source"
	"github.com/zachbonham/meowmux/internal/source/jamendo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "meowmux:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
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
	tracks, err := find(ctx, jamendo.New(cfg.JamendoClientID), q)
	if err != nil {
		return err
	}
	if len(tracks) == 0 {
		return errors.New("no tracks found")
	}
	if *list {
		for _, t := range tracks {
			fmt.Printf("%s  %s - %s  [%s]\n", clock(t.Duration), t.Artist, t.Title, strings.Join(t.Genres, ", "))
		}
		return nil
	}
	return play(ctx, tracks[0], float64(*volume)/100)
}

func find(ctx context.Context, src source.Source, q source.Query) ([]source.Track, error) {
	if q == (source.Query{}) {
		t, err := src.Track(ctx, jamendo.DefaultTrackID)
		return []source.Track{t}, err
	}
	return src.Search(ctx, q)
}

func play(ctx context.Context, t source.Track, volume float64) error {
	fmt.Printf("%s\n%s · %s\n%s: %s\nLicense: %s\n", t.Title, t.Artist, t.Album, t.Provider, t.PageURL, t.LicenseURL)

	p, err := player.New(volume)
	if err != nil {
		return err
	}
	defer p.Close()
	pb, err := p.Play(ctx, t.StreamURL)
	if err != nil {
		return err
	}
	defer pb.Stop()

	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		status := "           "
		if pb.Buffering() {
			status = "  buffering"
		}
		fmt.Printf("\r%s / %s%s", clock(pb.Position()), clock(t.Duration), status)
		select {
		case <-ctx.Done():
			fmt.Println()
			return ctx.Err()
		case <-pb.Done():
			fmt.Println()
			return pb.Wait()
		case <-tick.C:
		}
	}
}

func clock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
