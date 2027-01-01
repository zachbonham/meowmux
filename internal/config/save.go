package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

var (
	// themeLine splits a theme setting into what is before its value, the value,
	// and what is after it, such as a comment.
	themeLine = regexp.MustCompile(`^(\s*theme\s*=\s*)("(?:[^"\\]|\\.)*"|'[^']*')(\s*(?:#.*)?)$`)
	tableLine = regexp.MustCompile(`^\s*\[`)
)

// SaveTheme sets the theme in the config file, creating the file if there is
// none. Everything else in the file stays as it is. It doesn't change cfg.
func (cfg Config) SaveTheme(name string) error {
	path := cfg.path
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real // replace the file a link points to, not the link
	}
	mode := fs.FileMode(0o600) // the file may come to hold keys
	old, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		mode = info.Mode().Perm()
	}

	edited := setTheme(string(old), name)
	if edited == string(old) {
		return nil
	}
	if err := onlyThemeChanged(string(old), edited, name); err != nil {
		return fmt.Errorf("save the theme in %s: %w", path, err)
	}
	return replaceFile(path, edited, mode)
}

// setTheme returns the config text with its theme line changed or added.
func setTheme(text, name string) string {
	newline := "\n"
	if strings.Contains(text, "\r\n") {
		newline = "\r\n"
	}
	lines := strings.Split(text, newline)
	end := len(lines) // where the settings outside any table end
	for i, line := range lines {
		if tableLine.MatchString(line) {
			end = i
			break
		}
		if m := themeLine.FindStringSubmatch(line); m != nil {
			lines[i] = m[1] + strconv.Quote(name) + m[3]
			return strings.Join(lines, newline)
		}
	}
	for end > 0 && strings.TrimSpace(lines[end-1]) == "" {
		end-- // add it straight after the last setting
	}
	added := "theme = " + strconv.Quote(name)
	rest := lines[end:]
	if len(rest) == 0 {
		rest = []string{""} // end the file with a newline
	}
	return strings.Join(append(append(lines[:end:end], added), rest...), newline)
}

// onlyThemeChanged guards against an edit that would damage the file, such as
// one inside a string that spans lines.
func onlyThemeChanged(before, after, name string) error {
	var old, edited map[string]any
	if _, err := toml.Decode(before, &old); err != nil {
		return err
	}
	if _, err := toml.Decode(after, &edited); err != nil {
		return err
	}
	if edited["theme"] != name {
		return errors.New("could not find where to set it")
	}
	delete(old, "theme")
	delete(edited, "theme")
	if len(old)+len(edited) > 0 && !reflect.DeepEqual(old, edited) {
		return errors.New("it would change other settings")
	}
	return nil
}

// replaceFile writes a new file and moves it into place, so that a failure
// part of the way through leaves the old one whole.
func replaceFile(path, text string, mode fs.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".config-*.toml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // does nothing once it has been moved
	_, err = f.WriteString(text)
	err = errors.Join(err, f.Chmod(mode), f.Sync(), f.Close())
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
