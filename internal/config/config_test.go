package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name, file, env, audiusEnv string
		want                       Config
		wantErr, wantCheckErr      bool
	}{
		{name: "file", file: `jamendo_client_id = "from-file"`, want: Config{Source: "audius", JamendoClientID: "from-file"}},
		{name: "theme", file: "jamendo_client_id = \"from-file\"\ntheme = \" ember \"", want: Config{Source: "audius", JamendoClientID: "from-file", Theme: "ember"}},
		{name: "env without file", env: "from-env", want: Config{Source: "audius", JamendoClientID: "from-env"}},
		{name: "env wins", file: `jamendo_client_id = "from-file"`, env: "from-env", want: Config{Source: "audius", JamendoClientID: "from-env"}},
		{name: "nothing set up", want: Config{Source: "audius"}},
		{name: "jamendo chosen", file: "source = \"jamendo\"\njamendo_client_id = \"id\"", want: Config{Source: "jamendo", JamendoClientID: "id"}},
		{name: "jamendo chosen without ID", file: `source = "jamendo"`, wantCheckErr: true},
		{name: "audius needs no key", file: `source = " Audius "`, want: Config{Source: "audius"}},
		{name: "audius key", file: "source = \"audius\"\naudius_api_key = \"k1\"", audiusEnv: "k2", want: Config{Source: "audius", AudiusAPIKey: "k2"}},
		{name: "unknown source", file: `source = "spotify"`, env: "x", wantCheckErr: true},
		{name: "malformed", file: `jamendo_client_id = oops`, env: "from-env", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", dir)
			t.Setenv("AppData", dir) // the same on Windows
			t.Setenv(EnvClientID, tt.env)
			t.Setenv(EnvAudius, tt.audiusEnv)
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
				t.Fatalf("Load err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			err = cfg.Check()
			if (err != nil) != tt.wantCheckErr {
				t.Fatalf("Check err = %v, wantCheckErr %v", err, tt.wantCheckErr)
			}
			if tt.wantCheckErr {
				return
			}
			cfg.path = ""
			if cfg != tt.want {
				t.Errorf("got %+v, want %+v", cfg, tt.want)
			}
		})
	}
}
