// Package source defines where music comes from, independent of any provider.
package source

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when a requested track does not exist.
var ErrNotFound = errors.New("track not found")

type Track struct {
	ID         string
	Title      string
	Artist     string
	Album      string
	Genres     []string
	Duration   time.Duration
	StreamURL  string // MP3
	ArtworkURL string
	PageURL    string // the track's page at the provider, shown as attribution
	LicenseURL string
	Provider   string
}

// Query describes a search. Fields that are set are combined with AND.
type Query struct {
	Text   string // matches title, artist, album and tags
	Title  string
	Artist string
	Genre  string
	Limit  int // zero means the provider's default
}

type Source interface {
	Search(ctx context.Context, q Query) ([]Track, error)
	Track(ctx context.Context, id string) (Track, error)
}
