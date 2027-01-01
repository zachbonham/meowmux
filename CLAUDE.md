meowmux is a terminal music player for free music. Audius is the main source and the default; Jamendo is optional and offered only when a client ID is set.

The player shows cover art on the left, with the title, artist and a live audio visualizer beside it. Search covers genre, artist and title. Likes and playlists come next, through Audius sign-in. With no search, meowmux plays Audius's trending tracks; started with Jamendo, it plays https://www.jamendo.com/track/1826705.

Use go, lipgloss, and bubbletea.

v1 targets Linux and Windows, with cover art drawn by Bubble Tea (`tea.Image`): real images where the terminal supports them, half-blocks elsewhere.

Audius API terms: they allow caching only within a session, and tracks show artist, copyright, license and their Audius page. The optional API key comes from `AUDIUS_API_KEY` or `audius_api_key` in `~/.config/meowmux/config.toml`; never commit or print it, and never use Audius's bearer token in meowmux.

Jamendo (`-source jamendo`) API terms: non-commercial use only, no disk caching of audio, and every track must show its artist, a Jamendo credit and a link to its Jamendo page. The client ID comes from `JAMENDO_CLIENT_ID` or `jamendo_client_id` in the same file; never commit or print it either.

Keys are defined in `internal/ui/keys.go` (player), `search.go` and `account.go`. The README's Controls section lists every key on every screen: update it in the same change whenever a key is added, changed or removed, as with likes and playlists.

`CHANGELOG.md` is for people trying meowmux: add each user-facing change under "Unreleased" in the same change, in plain words. Leave out internal changes such as refactors and tests.

`go test ./...` runs offline. `MEOWMUX_LIVE=1 go test ./internal/player` also checks real Audius and Jamendo streams.

Milestones, future work and past decisions are in `ROADMAP.md`. Keep it current when finishing a milestone or changing a decision.
