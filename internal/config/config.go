// Package config loads meowmux settings from the environment and config file.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// EnvClientID overrides the client ID in the config file.
const EnvClientID = "JAMENDO_CLIENT_ID"

type Config struct {
	JamendoClientID string `toml:"jamendo_client_id"`
	Theme           string `toml:"theme"` // empty means the default
}

// Path returns the config file location, normally ~/.config/meowmux/config.toml.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "meowmux", "config.toml"), nil
}

// Load reads the config file, if there is one, then applies the environment.
func Load() (Config, error) {
	var cfg Config
	path, err := Path()
	if err != nil {
		return cfg, err
	}
	if _, err := toml.DecodeFile(path, &cfg); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return cfg, fmt.Errorf("read %s: %w", path, err)
	}
	if id := os.Getenv(EnvClientID); id != "" {
		cfg.JamendoClientID = id
	}
	cfg.JamendoClientID = strings.TrimSpace(cfg.JamendoClientID)
	cfg.Theme = strings.TrimSpace(cfg.Theme)
	if cfg.JamendoClientID == "" {
		return cfg, fmt.Errorf("no Jamendo client ID: set %s or add jamendo_client_id to %s", EnvClientID, path)
	}
	return cfg, nil
}
