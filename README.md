<p align="center"><img src="meowmux-equalizer.jpg" alt="meowmux: a cat in sunglasses and headphones"></p>

# meowmux

A terminal music player for free music from [Audius](https://audius.co), with cover art and a live visualizer. It can also play from [Jamendo](https://www.jamendo.com).

![meowmux screenshot](./screenshot.jpg)

This gif shows real interactions with meowmux controls - the cover art doesn't render correctly in the gif.  The actual experience should mirror the screenshot.


![meowmux demo](./demo.gif)


## Install

meowmux runs on Linux and Windows. macOS hasn't been tried.

### Linux

Sound needs PulseAudio or PipeWire, which most desktops already have.

Download the `linux_amd64` file, or `linux_arm64` for ARM, from the [latest release](https://github.com/zachbonham/meowmux/releases/latest). Then, in the folder you saved it to:

```bash
tar -xzf meowmux_*_linux_*.tar.gz meowmux
install -D meowmux ~/.local/bin/meowmux
```

If your shell can't find `meowmux` afterwards, add `~/.local/bin` to your `PATH`.

### Windows

Use [Windows Terminal](https://aka.ms/terminal). To install with [Scoop](https://scoop.sh):

```powershell
scoop bucket add meowmux https://github.com/zachbonham/meowmux
scoop install meowmux
```

To upgrade, quit meowmux, then:

```powershell
scoop update            # refreshes the list of versions
scoop update meowmux
```

`meowmux -version` shows which version you have. Upgrading keeps your config file. To remove meowmux, run `scoop uninstall meowmux`.

Without Scoop, download the `windows_amd64` zip, or `windows_arm64` for ARM, from the [latest release](https://github.com/zachbonham/meowmux/releases/latest), extract it, and run `.\meowmux.exe` from that folder. meowmux isn't signed, so Windows may warn you the first time.

### With Go

With Go 1.26 or later, on either system:

```bash
go install github.com/zachbonham/meowmux/cmd/meowmux@latest
```

This puts `meowmux` in the `go/bin` folder in your home folder, unless you've set `GOBIN` or `GOPATH`.

## Setup

meowmux plays music from Audius with no setup: just run `meowmux`. To sign in, use Jamendo or change the defaults:

1. Pick a music service.
   - **Audius** (the default) works without registering. An API key from [api.audius.co/plans](https://api.audius.co/plans) is optional, but needed to sign in; without one, Audius limits requests by IP address.
   - **Jamendo** (optional) needs a client ID. Create a free app at [devportal.jamendo.com](https://devportal.jamendo.com) to get one. Without a client ID, meowmux doesn't offer Jamendo.
2. Put any choices in the config file, `~/.config/meowmux/config.toml` on Linux or `%AppData%\meowmux\config.toml` on Windows:

   ```toml
   audius_api_key = "your-key-here"    # only needed to sign in
   jamendo_client_id = "your-id-here"  # only needed for Jamendo
   source = "audius"                   # the default; "jamendo" starts there instead
   ```

   The `AUDIUS_API_KEY` and `JAMENDO_CLIENT_ID` environment variables take priority over the file, and so does the `-source` flag. `source` only picks where meowmux starts: with a Jamendo client ID, you can search either service from the search screen. Audius also gives you a bearer token: meowmux never needs it, so keep it out of the config.

## Usage

With no arguments, meowmux plays this week's trending tracks from Audius, or a default track when it starts with Jamendo. Give it a search to start with a queue of results:

```bash
meowmux space rock
meowmux -genre lofi
meowmux -artist "Siding Spring" -volume 50
meowmux -source jamendo -genre jazz    # needs a Jamendo client ID
meowmux -title nebula -list    # print the results without playing
meowmux -theme ember           # start with other colors
meowmux -version               # print the version, for reporting problems
```

### Themes

| Theme | Colors |
|---|---|
| `charm` (default) | Charm's pink, purple and white, with green accents |
| `catppuccin` | Catppuccin Latte or Mocha, to suit the terminal |
| `ember` | Warm amber and rust on cream |
| `heroku` | Deep purple and lavender, after Heroku around 2012 |

Press `t` to try each one; its name shows for a few seconds. meowmux remembers the one you settle on, by saving it in the config file:

```toml
theme = "ember"
```

Nothing else in the file changes. The `-theme` flag takes priority over the file, for that run only. Every theme has a light and a dark version, picked to match the terminal's background.

## Controls

Each screen lists its main keys along its bottom edge. This is the full list.

### Player

| Key | Action |
|---|---|
| `/` | Open search |
| `space` | Pause or resume; replay after the end |
| `n` / `p` | Next or previous track |
| `←` / `→` | Back or forward 5 seconds |
| `+` / `-`, `↑` / `↓` | Volume up or down (`=` and `_` work too) |
| `m` | Mute or unmute |
| `r` | Restart the track, or retry after an error |
| `t` | Next theme; it's remembered for next time |
| `a` | Open the Audius account screen; needs an Audius API key |
| `q`, `ctrl+c` | Quit |

### Search

Typing goes into the search box, so letter keys don't control the player here.

| Key | Action |
|---|---|
| `tab` | Search by All, Title, Artist or Genre |
| `ctrl+s` | Switch between Audius and Jamendo, when both are set up |
| `↑` / `↓` | Select a result |
| `pgup` / `pgdown` | Move a page of results |
| `enter` | Play the selected result, and queue the rest |
| `esc` | Back to the player |
| `ctrl+c` | Quit |

### Audius account

Pressing `a` in the player opens this screen and starts signing in.

| Key | Action |
|---|---|
| `ctrl+l` | Copy the full sign-in link, to open on another device |
| `enter` | While waiting: use the address pasted in. After a failure: try again |
| `x` | Sign out, when signed in |
| `esc` | Back to the player; cancels a sign-in in progress |
| `ctrl+c` | Quit |

## Good to know

- **Cover art** is a sharp image in terminals that support one, such as Ghostty and Kitty, and colored blocks elsewhere. Inside tmux, sharp images need `set -g allow-passthrough on`.
- **Seeking** reaches as far as the track has downloaded, which is usually all of it within a few seconds.
- **Audius's API** is free, and its tracks are covered by the [Open Music License](https://audius.org/open-music-license.pdf) unless they name their own. The player shows each track's artist, copyright, license and Audius page. Using Audius through meowmux means agreeing to its [API Terms](https://audius.co/documents/ApiTerms.pdf) and [Privacy Policy](https://audius.co/legal/privacy-policy).
- **Signing in to Audius** opens Audius's sign-in page in your browser, which then returns to meowmux at `http://127.0.0.1:47823/callback` (or port 47824 or 47825 if that one is busy). If your Audius app lists redirect URIs in its settings, add those three. Over SSH, press `ctrl+l` on the account screen to copy the link, sign in on any device, then paste the address the browser ends up on. You stay signed in only while meowmux runs.
- **Jamendo's API** is free for non-commercial use only, with a monthly request limit. Each track has its own Creative Commons license, shown in the player.
- **No music is saved to disk.** Audio and covers stay in memory, as both services' terms restrict caching.

## Development

```bash
go build ./cmd/meowmux                         # makes ./meowmux, or meowmux.exe on Windows
go test ./...                                  # offline
MEOWMUX_LIVE=1 go test ./internal/player       # also streams real tracks from both services
```

| Package | Purpose |
|---|---|
| `internal/source` | What a track and a music source are; `audius` and `jamendo` implement it |
| `internal/player` | Streaming, decoding, seeking and audio output |
| `internal/visualizer` | Turns samples into bar levels |
| `internal/artwork` | Downloads covers |
| `internal/ui` | The Bubble Tea interface |
| `internal/config` | Config file and environment |
| `internal/version` | The version, and the User-Agent sent with requests |

### Releasing

1. In `CHANGELOG.md`, add a heading such as `## [1.0.0] - 2027-01-31` under "Unreleased", so the changes below it belong to that version. Merge that to `main`.
2. Tag that commit and push the tag: `git tag v1.0.0`, then `git push origin v1.0.0`.

The release workflow then tests, builds for Linux and Windows with [GoReleaser](https://goreleaser.com), publishes a GitHub release with that section as its notes, and commits the new version to the Scoop manifest, `bucket/meowmux.json`, on `main`. Every pull request makes the same builds without publishing them; download them from its CI run, under "Artifacts".

See [ROADMAP.md](ROADMAP.md) for what is planned and why things are built this way.

## License

MIT. See [LICENSE](LICENSE). Release downloads also include `THIRD_PARTY_LICENSES.txt`, with the licenses of the libraries built into them.
