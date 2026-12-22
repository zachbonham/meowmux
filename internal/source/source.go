// Package source defines where music comes from, independent of any provider.
package source

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound is returned when a requested track does not exist.
	ErrNotFound = errors.New("track not found")
	// ErrRateLimited is returned when the provider wants fewer requests.
	ErrRateLimited = errors.New("request limit reached")
	// ErrUnauthorized is returned when the provider rejects the app's credentials.
	ErrUnauthorized = errors.New("credentials rejected")
)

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
	Copyright  string // a copyright notice, if the provider requires one
	License    string // the license's short name, such as "CC BY-NC 3.0"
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
