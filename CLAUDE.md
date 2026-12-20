Thinking of a TUI based media player that allows playing free music from Jamendo using the Jamendo API (Pixabay has no music API).  

UI would have cover art on the left, title track name, artist and a wave/audio visualizer based on the music stream. Should be able to search for genre, artist and title.  Future will add playlists and liking (assuming login).  Default track to start with for now is https://www.jamendo.com/track/1826705. 

Use go, lipgloss, and bubbletea.  Eventually like to support themes for UI but don't need to start there.

v1 targets Linux, with cover art drawn by Bubble Tea (`tea.Image`): real images where the terminal supports them, half-blocks elsewhere.

Jamendo API terms: non-commercial use only, no disk caching of audio, and every track must show its artist, a Jamendo credit and a link to its Jamendo page. The client ID comes from `JAMENDO_CLIENT_ID` or `~/.config/meowmux/config.toml`; never commit or print it.

`go test ./...` runs offline. `MEOWMUX_LIVE=1 go test ./internal/player` also checks a real Jamendo stream.

Milestones, future work and past decisions are in `ROADMAP.md`. Keep it current when finishing a milestone or changing a decision.
