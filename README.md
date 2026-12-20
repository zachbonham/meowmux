# meowmux

A terminal music player for free music from [Jamendo](https://www.jamendo.com), with cover art and a live visualizer.

```
╭────────────────────────╮   Inside the Nebula (Rm 2021)
│                        │   PeerGynt Lobogris · Winter Solstice
│                        │   spacerock, rock, hardrock
│                        │
│                        │                  ▁▁ ▁▁    ▇▇ ▆▆ ▁▁ ▂▂
│       cover art        │                  ██ ██ ▃▃ ██ ██ ██ ██ ▅▅ ▄▄ ▂▂ ▅▅
│                        │            ▂▂ ▅▅ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██ ▆▆ ▃▃
│                        │   ▁▁ ▃▃ ▇▇ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██ ██
│                        │   1:12 ━━━━━━━━━━━━━━━━━────────────────────────────── 4:00
│                        │   ▶ Playing   Volume 80%   Track 3 of 50
│                        │
│                        │   Music from Jamendo · CC BY-NC-ND 3.0
╰────────────────────────╯   https://www.jamendo.com/track/1826705
```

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
```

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
