package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveTheme(t *testing.T) {
	tests := []struct {
		name, before, want string
		wantErr            bool
	}{
		{name: "empty file", before: "", want: "theme = \"ember\"\n"},
		{name: "keeps keys and comments",
			before: "# mine\naudius_api_key = \"k\"  # secret\n\ntheme = \"charm\"  # nice\nsource = \"audius\"\n",
			want:   "# mine\naudius_api_key = \"k\"  # secret\n\ntheme = \"ember\"  # nice\nsource = \"audius\"\n"},
		{name: "added at the end", before: "source = \"audius\"\n", want: "source = \"audius\"\ntheme = \"ember\"\n"},
		{name: "no newline at the end", before: "source = \"audius\"", want: "source = \"audius\"\ntheme = \"ember\"\n"},
		{name: "commented out", before: "# theme = \"charm\"\n", want: "# theme = \"charm\"\ntheme = \"ember\"\n"},
		{name: "single quotes", before: "theme = 'charm'\n", want: "theme = \"ember\"\n"},
		{name: "Windows line endings", before: "source = \"audius\"\r\ntheme = \"charm\"\r\n", want: "source = \"audius\"\r\ntheme = \"ember\"\r\n"},
		{name: "before a table", before: "source = \"audius\"\n\n[other]\ntheme = \"x\"\n", want: "source = \"audius\"\ntheme = \"ember\"\n\n[other]\ntheme = \"x\"\n"},
		{name: "already set", before: "theme = \"ember\"", want: "theme = \"ember\""},
		{name: "malformed", before: "source = oops\n", want: "source = oops\n", wantErr: true},
		{name: "inside a long string", before: "note = \"\"\"\ntheme = \"charm\"\n\"\"\"\n", want: "note = \"\"\"\ntheme = \"charm\"\n\"\"\"\n", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(tt.before), 0o640); err != nil {
				t.Fatal(err)
			}
			if err := (Config{path: path}).SaveTheme("ember"); (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
				t.Errorf("permissions changed to %v", info.Mode().Perm())
			}
			if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 1 {
				t.Errorf("left files behind: %v", files)
			}
		})
	}
}

func TestSaveThemeCreatesTheFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	t.Setenv(EnvAudius, "env-key")
	t.Setenv(EnvClientID, "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveTheme("ember"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "meowmux", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "theme = \"ember\"\n"; string(got) != want { // and no key from the environment
		t.Errorf("got %q, want %q", got, want)
	}
	if cfg, err = Load(); err != nil || cfg.Theme != "ember" {
		t.Errorf("loaded theme %q, %v", cfg.Theme, err)
	}
}

func TestSaveThemeFollowsALink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "dotfiles.toml"), filepath.Join(dir, "config.toml")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if err := (Config{path: link}).SaveTheme("ember"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("the link was replaced by a file")
	}
	if got, _ := os.ReadFile(target); string(got) != "theme = \"ember\"\n" {
		t.Errorf("target holds %q", got)
	}
}
