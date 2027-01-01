// Package config loads meowmux settings from the environment and config file.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// The environment overrides the config file.
const (
	EnvClientID = "JAMENDO_CLIENT_ID"
	EnvAudius   = "AUDIUS_API_KEY"
)

// Sources are the music services meowmux can play from. The first is the
// default, as Audius needs no setup; Jamendo needs a client ID.
var Sources = []string{"audius", "jamendo"}

type Config struct {
	Source          string `toml:"source"` // one of Sources; empty means the default
	JamendoClientID string `toml:"jamendo_client_id"`
	AudiusAPIKey    string `toml:"audius_api_key"` // optional
	Theme           string `toml:"theme"`          // empty means the default
	path            string
}

// Path returns the config file location, normally ~/.config/meowmux/config.toml,
// or %AppData%\meowmux\config.toml on Windows.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "meowmux", "config.toml"), nil
}

// Load reads the config file, if there is one, then applies the environment.
// Call Check once the source is final.
func Load() (Config, error) {
	var cfg Config
	path, err := Path()
	if err != nil {
		return cfg, err
	}
	cfg.path = path
	if _, err := toml.DecodeFile(path, &cfg); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return cfg, fmt.Errorf("read %s: %w", path, err)
	}
	if id := os.Getenv(EnvClientID); id != "" {
		cfg.JamendoClientID = id
	}
	if key := os.Getenv(EnvAudius); key != "" {
		cfg.AudiusAPIKey = key
	}
	cfg.Source = strings.ToLower(strings.TrimSpace(cfg.Source))
	cfg.JamendoClientID = strings.TrimSpace(cfg.JamendoClientID)
	cfg.AudiusAPIKey = strings.TrimSpace(cfg.AudiusAPIKey)
	cfg.Theme = strings.TrimSpace(cfg.Theme)
	return cfg, nil
}

// Check fills in the default source and reports what that source is missing.
func (cfg *Config) Check() error {
	cfg.Source = strings.ToLower(strings.TrimSpace(cfg.Source))
	if cfg.Source == "" {
		cfg.Source = Sources[0]
	}
	if !slices.Contains(Sources, cfg.Source) {
		return fmt.Errorf("unknown source %q: choose one of %s", cfg.Source, strings.Join(Sources, ", "))
	}
	if cfg.Source == "jamendo" && cfg.JamendoClientID == "" {
		return fmt.Errorf("no Jamendo client ID: set %s or add jamendo_client_id to %s, or use -source audius", EnvClientID, cfg.path)
	}
	return nil
}
