Thinking of a TUI based media player that allows playing free music from Jamendo using the Jamendo API (Pixabay has no music API).  

UI would have cover art on the left, title track name, artist and a wave/audio visualizer based on the music stream. Should be able to search for genre, artist and title.  Future will add playlists and liking (assuming login).  Default track to start with for now is https://www.jamendo.com/track/1826705. 

Use go, lipgloss, and bubbletea.  Eventually like to support themes for UI but don't need to start there.

v1 targets Linux, with cover art drawn by Bubble Tea (`tea.Image`): real images where the terminal supports them, half-blocks elsewhere.

Jamendo API terms: non-commercial use only, no disk caching of audio, and every track must show its artist, a Jamendo credit and a link to its Jamendo page. The client ID comes from `JAMENDO_CLIENT_ID` or `~/.config/meowmux/config.toml`; never commit or print it.

Audius (`-source audius`) is the second source. Its terms allow caching only within a session, and tracks show artist, copyright, license and their Audius page. The optional API key comes from `AUDIUS_API_KEY` or `audius_api_key` in the config file; don't print it either, and never use Audius's bearer token in meowmux.

Keys are defined in `internal/ui/keys.go` (player), `search.go` and `account.go`. The README's Controls section lists every key on every screen: update it in the same change whenever a key is added, changed or removed, as with likes and playlists.

`CHANGELOG.md` is for people trying meowmux: add each user-facing change under "Unreleased" in the same change, in plain words. Leave out internal changes such as refactors and tests.

`go test ./...` runs offline. `MEOWMUX_LIVE=1 go test ./internal/player` also checks real Jamendo and Audius streams.

Milestones, future work and past decisions are in `ROADMAP.md`. Keep it current when finishing a milestone or changing a decision.
