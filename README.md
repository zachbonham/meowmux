<p align="center"><img src="meowmux.jpg" alt="meowmux: a cat in sunglasses and headphones"></p>

# meowmux

A terminal music player for free music from [Jamendo](https://www.jamendo.com), with cover art and a live visualizer.


![meowmux demo](./demo.gif)


## Setup

You need Linux with PulseAudio or PipeWire, and Go 1.26 or later.

1. Create a free app at [devportal.jamendo.com](https://devportal.jamendo.com) to get a client ID.
2. Put it in `~/.config/meowmux/config.toml`:

   ```toml
   jamendo_client_id = "your-id-here"
   ```

   You can set the `JAMENDO_CLIENT_ID` environment variable instead, which takes priority over the file.
3. Build and run:

   ```bash
   go build ./cmd/meowmux
   ./meowmux
   ```

## Usage

With no arguments, meowmux plays a default track. Give it a search to start with a queue of results:

```bash
meowmux space rock
meowmux -genre jazz
meowmux -artist "PeerGynt Lobogris" -volume 50
meowmux -title nebula -list    # print the results without playing
meowmux -theme ember           # start with other colors
```

### Themes

| Theme | Colors |
|---|---|
| `charm` (default) | Charm's pink, purple and white, with green accents |
| `catppuccin` | Catppuccin Latte or Mocha, to suit the terminal |
| `ember` | Warm amber and rust on cream |

Press `t` to try each one. To keep one, add it to `~/.config/meowmux/config.toml`:

```toml
theme = "ember"
```

The `-theme` flag takes priority over the file. Every theme has a light and a dark version, picked to match the terminal's background.

### Player keys

| Key | Action |
|---|---|
| `/` | Search |
| `space` | Pause or resume; replay after the end |
| `n` / `p` | Next or previous track |
| `←` / `→` | Back or forward 5 seconds |
| `+` / `-`, `↑` / `↓` | Volume |
| `m` | Mute |
| `r` | Restart the track, or retry after an error |
| `t` | Next theme |
| `q`, `ctrl+c` | Quit |

### Search keys

| Key | Action |
|---|---|
| `tab` | Switch between All, Title, Artist and Genre |
| `↑` / `↓`, `pgup` / `pgdown` | Select a result |
| `enter` | Play it, and queue the other results |
| `esc` | Back to the player |

## Good to know

- **Cover art** is a sharp image in terminals that support one, such as Ghostty and Kitty, and colored blocks elsewhere. Inside tmux, sharp images need `set -g allow-passthrough on`.
- **Seeking** reaches as far as the track has downloaded, which is usually all of it within a few seconds.
- **Jamendo's API** is free for non-commercial use only, with a monthly request limit. Each track has its own Creative Commons license, shown in the player.
- **Nothing is saved to disk.** Audio and covers stay in memory, as Jamendo's terms restrict caching.

## Development

```bash
go test ./...                                  # offline
MEOWMUX_LIVE=1 go test ./internal/player       # also streams a real track
```

| Package | Purpose |
|---|---|
| `internal/source` | What a track and a music source are; `jamendo` implements it |
| `internal/player` | Streaming, decoding, seeking and audio output |
| `internal/visualizer` | Turns samples into bar levels |
| `internal/artwork` | Downloads covers |
| `internal/ui` | The Bubble Tea interface |
| `internal/config` | Config file and environment |

See [ROADMAP.md](ROADMAP.md) for what is planned and why things are built this way.

## License

MIT. See [LICENSE](LICENSE).
