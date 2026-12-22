package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name, file, env, want, theme string
		wantErr               bool
	}{
		{name: "file", file: `jamendo_client_id = "from-file"`, want: "from-file"},
		{name: "theme", file: "jamendo_client_id = \"from-file\"\ntheme = \" ember \"", want: "from-file", theme: "ember"},
		{name: "env without file", env: "from-env", want: "from-env"},
		{name: "env wins", file: `jamendo_client_id = "from-file"`, env: "from-env", want: "from-env"},
		{name: "missing", wantErr: true},
		{name: "malformed", file: `jamendo_client_id = oops`, env: "from-env", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", dir)
			t.Setenv(EnvClientID, tt.env)
			if tt.file != "" {
				if err := os.Mkdir(filepath.Join(dir, "meowmux"), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "meowmux", "config.toml"), []byte(tt.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && cfg.JamendoClientID != tt.want {
				t.Errorf("got %q, want %q", cfg.JamendoClientID, tt.want)
			}
			if !tt.wantErr && cfg.Theme != tt.theme {
				t.Errorf("theme = %q, want %q", cfg.Theme, tt.theme)
			}
		})
	}
}
