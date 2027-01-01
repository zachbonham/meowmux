# Roadmap

Update this file when a milestone or decision changes.

## v1

- [x] **1. Audio path:** search Jamendo and stream a full track
- [x] **2. Player screen:** track details, progress, pause, volume
- [x] **3. Visualizer:** live frequency bars
- [x] **4. Cover art**
- [x] **5. Search and queue:** search screen, next/previous, auto-advance
- [x] **6. Polish:** seeking, clear errors, small windows, README
- [x] **7. Themes:** charm, catppuccin and ember, and later heroku, chosen with `-theme`, `theme` in the config file, or `t` while playing

Still to check by eye and ear in a real terminal, as testing used an emulated one:

- [x] Cover art is sharp in Ghostty
- [x] Bars keep time with the music
- [x] Seeking and skipping sound clean
- [x] Each theme reads well on light and dark backgrounds

## Later

Not started, and not in a decided order.

- [ ] **Likes and playlists:** planned through Audius sign-in (milestone A4). With Jamendo they would need login plus write access that Jamendo must approve
- [ ] **Remember the theme:** a theme picked with `t` is saved as `theme` in the config file, so meowmux starts with it next time; today that line has to be added by hand. Saving must keep the rest of the file as it is, including comments and keys, and create the file if there is none. A theme given with `-theme` is for that run only, and isn't saved
- [ ] **Show the theme's name:** pressing `t` shows the new theme's name on screen for a few seconds, then it fades away. Pressing `t` again shows the next name and restarts the time
- [x] **Windows:** sound, cover art, the visualizer, resizing and sign-in were tested by hand in Windows Terminal (January 2027), and its tests run in CI
- [ ] **Dropped connections on Windows:** these are reported as "Can't reach the music service", as Windows has its own error code for them
- [ ] **macOS:** it also compiles unchanged, and hasn't been run
- [x] **License file:** MIT
- [ ] **Sharing without each user registering:** Audius should solve this, as its API key can ship in the app; see "Audius" below
- [x] **Audius as a second source:** see "Audius" below
- [x] **Releases:** versions, `go install` and Scoop; see "Releases" below
- [ ] **Focus mode (paused):** endless music made in meowmux itself; see "Focus mode" below

## Focus mode

**Paused in December 2026.** The prototype "mostly works", but even the 10-minute version with changes got boring by about its midpoint. For now meowmux only plays music from streaming services. Before picking this up again, decide whether the synth can be made interesting enough. If not, try a cloud generator instead (see the last finding below).

Music for focus is a tool, not something to listen to closely. Focus mode makes it endlessly inside meowmux: a steady groove in a key and tempo you choose, with no service, account or model needed. Later, a short phrase such as "cosmic stoner beats" picks those settings.

Planned milestones, in order:

- [ ] **F1. Synth engine:** move the prototype into `internal/synth`. It produces sound as it plays instead of rendering a file first. Offline tests check that the volume holds steady, with a loudness range under 2 LU.
- [ ] **F2. Playing a synth:** the player can play a `beep.Streamer`, not only a URL (`Play` in `internal/player/player.go`), so volume, pause and the visualizer work unchanged.
- [ ] **F3. Focus screen:** choose a key and progression (C minor is the default) and a tempo, and see what is playing. The services' credit rules don't apply to music we make ourselves.
- [ ] **F4. Change over time:** slow changes, such as moving between progressions or bringing the lead in and out, so an hour of listening doesn't wear thin. The volume still stays steady.
- [ ] **F5. Phrase to settings:** a keyword table that maps words to key, tempo, drum energy, space, lead on or off, and beat. Testing favored it over small local models (see below). The prototype's beats are groove, halftime, drive and breaks. A shuffle beat was disliked and removed. When only the drums change, the beats sound much alike, so beats alone won't keep long listening from getting repetitive; that's F4's job. Calm phrases shouldn't go below about 72 BPM, because 68 BPM sounded too slow.

**What testing found (December 2026):**

- **AI music generation on this laptop failed.** MusicGen small ran on a GTX 1650 Ti with 4 GB at 0.84× realtime and used 3 GB of video memory. Half precision gave silent (NaN) output. All four clips failed by ear: no beat, harsh guitar, too bright. Larger models don't fit in 4 GB.
- **A synth written in Go passed.** It renders a minute of audio in about 4 seconds on the CPU. The settings that worked:
  - 76 BPM
  - an 8-bar loop of i–♭VII–♭VI (Cm–B♭–A♭ was preferred, Em–D–C also works)
  - kick, snare on beats 2 and 4, quiet hi-hats
  - a warm, fuzzy, low-passed bass
  - a dark pad
  - a soft lead with a bouncing echo that sounds "almost like a flute"
- **What listening ruled out:**
  - Any change in volume. The worst result came when drums or guitar came in after a quiet intro.
  - Bright or high-pitched sound.
  - Synth guitar, which sounded mushy.
- **A keyword table beat small local models at phrase to settings.** Twelve phrases were mapped with each method:
  - **Keyword table:** gave sensible settings instantly. One rule needed fixing, because "drive" was being read as "fast".
  - **Qwen2.5 0.5B:** pushed settings to their limits, for example 96 BPM for "sunday coffee", and ignored "no melody". It took about 7 seconds per phrase on the CPU.
  - **Qwen2.5 1.5B:** followed some words, but put almost everything at 84 BPM and chose keys at random. It took about 21 seconds per phrase on the CPU and barely fit on the 4 GB GPU.
  - **Steady across phrases:** clips made from different phrases measured within 0.2 LUFS of each other, so switching phrases doesn't jump the volume either.
- **A first test of change over time (F4)** used a 10-minute C minor clip that changes one thing every 16 bars (about 50 seconds), never the same kind of change twice in a row:
  - **Progression:** it moves between i–♭VII–♭VI, i–♭VI–♭VII and i–iv.
  - **Riff:** it switches between three variants.
  - **Beat:** it changes beat.
  - **Lead:** it brings the lead in or out, fading over 4 bars.

  Leaving the lead out lowered the level by about 0.7 dB, and i–iv raised it about 0.5 dB. A slow leveler on the master (at most ±2 dB, smoothed over about 4 seconds) keeps the whole clip within about 0.9 dB. The prototype renders it about 11 times faster than it plays. Not yet judged by ear.
- **Where the prototype is:** `../main.go` (the synth) and `../phrase.py` (the keyword table and model comparison), relative to the repo root. They sit beside the repo and aren't part of it. Run the synth with `go run ../main.go -key C -evolve -seconds 600 -out x.wav`.
- **Cloud generators** such as Google's Lyria RealTime (streaming music steered by text), ElevenLabs Music and Stable Audio have APIs and sound far more like recordings. They need a key, may cost money and give up working offline. Their terms and prices haven't been checked.

## Audius

meowmux's main music source, and the default. It works without registering anything, its API key may be shipped inside the app, and users can sign in, which likes and playlists will build on. Jamendo is an optional second source; both sit behind `source.Source`. Researched December 2026 from Audius's API spec and server code on GitHub, as their docs site didn't load.

**How it works:**

- **No server of ours.** Sign-in runs directly between meowmux and Audius, and audio streams straight from Audius's storage servers to the user. We pay for no bandwidth.
- **Nothing cached.** Audio, covers and search results stay in memory.
- **Sign-in for a CLI:** meowmux listens on a fixed local address such as `http://127.0.0.1:47823/callback` and opens the browser at Audius's sign-in page with the API key and a PKCE code. After the user approves, it exchanges the returned code for tokens. No secret is involved. The redirect address must be registered in the Audius app settings and match exactly, port included, so register two or three ports in case one is busy. Over SSH, meowmux prints the sign-in link to open on another device.
- **Tokens:** access tokens last 1 hour and refresh tokens 30 days. Whether the refresh token may be kept between sessions is an open question; see "What the terms require" below.

**Limits:**

- A registered API key gets 500,000 requests a month and 10 a second, unless Audius sets it differently.
- The limit belongs to the app, not each user: requests made with a user's sign-in still count against our key.
- Streaming costs one request per track; the audio itself isn't counted. At about 30 requests per listening hour, 500K covers roughly 16,000 listening hours a month across all users.
- Requests sent with no API key are limited only by IP address, at 5 a second. Don't build on that.
- **If usage nears the limit,** ask Audius to raise it. A server of ours wouldn't help, because tokens it handed out would still count against our key.

**Planned milestones, in order:**

- [x] **A0. Terms:** read in December 2026; see "What the terms require" below.
- [x] **A1. Audius source:** `internal/source/audius`, chosen with `-source audius` or `source = "audius"` in the config file. Search, genre filters (matched to Audius's genre names), and this week's trending tracks when there's no search. Gated and unstreamable tracks are skipped. The player credits the artist, copyright, license (else the Open Music License) and the track's Audius page. The API key is optional. The live test streams a full track, and cover art loads.
- [x] **A2. Choosing a source:** `ctrl+s` on the search screen switches between Audius and Jamendo and searches again. Audius is always offered; Jamendo only with a client ID. The service meowmux started with comes first. Each track keeps its own service's credits, so a queue can mix them.
- [x] **A3. Sign-in:** `a` on the player opens the account screen, which opens Audius's sign-in in the browser and continues once you approve. The screen shows a short local link (`http://127.0.0.1:47823/`) that forwards to the full one, since terminals break long wrapped links; `ctrl+l` copies the full link for other devices, and an address box takes the page the browser ended up on when the callback can't reach meowmux, as over SSH. Read access only. Tokens stay in memory, refresh one at a time (Audius rotates refresh tokens and revokes the session if an old one is reused), and are revoked on sign-out and when meowmux quits. Needs the API key. Tested by signing in and out of a real account.
- [ ] **A4. Likes and playlists:** for signed-in users, using the `write` scope. Users approve once more, as A3 asked only for read access.
- [ ] **A5. Watching usage:** read the monthly requests remaining that Audius reports on each response, so we see the limit coming.

**What the terms require** (read December 2026):

Three documents apply: the [API Terms](https://audius.co/documents/ApiTerms.pdf), the [Open Music License](https://audius.org/open-music-license.pdf) that covers the tracks, and the [Terms of Use](https://audius.co/documents/TermsOfUse.pdf). The API Terms and the license were both last updated 2 July 2025.

- **Commercial use is allowed.** Unlike Jamendo, nothing limits meowmux to non-commercial use. The free plan has "no restrictions", and a higher limit comes from asking api@audius.co.
- **Users must be given Audius's Privacy Policy and API Terms.** meowmux needs links to both, for example on the sign-in screen and in the README.
- **Caching is limited to the session.** Anything cached must be gone when the session ends. This matches our no-caching decision.
- **Open question: keeping sign-in between runs.** The same rule covers "consumer data", and it isn't clear whether a stored refresh token counts. Until Audius answers (api@audius.co), the safe reading is to keep tokens in memory only, so users sign in each time meowmux starts.
- **Crediting tracks.** The license requires credit only for commercial use: the artist, a copyright notice, a mention of the Open Music License and a link to the track. Audius's docs also ask apps to always credit artists. meowmux should show all of it every time, as it costs nothing. A track can carry its own license in its `license` field, which then applies instead.
- **meowmux counts as a "Music Player"** under the license, which gives it the right to stream every track that's available through the API. Artists can opt out, and the API applies that for us.
- **The API key may ship; the bearer token must not.** The key is "safe to include in client-side code". The bearer token Audius also issues is for servers only, and meowmux never needs it.
- **Other rules that apply:**
  - no scraping
  - no training AI models on the music
  - no offering the API itself to others
  - protect user data, and report any breach to users and Audius
- **Audius can change the API with about 30 days' notice, or end access at any time.** Keep Jamendo working as a fallback.
- **Legal terms** for whoever registers the API key: California law, binding individual arbitration, and indemnifying Audius against misuse.

**Sources:** [OpenAPI spec](https://api.audius.co/v1/swagger.yaml), [rate limiter](https://github.com/AudiusProject/api/blob/main/api/rate_limit_middleware.go), [OAuth server](https://github.com/AudiusProject/api/blob/main/api/v1_oauth.go), [request signing](https://github.com/AudiusProject/api/blob/main/api/request_helpers.go), [SDK sign-in client](https://github.com/AudiusProject/audius-protocol/blob/main/packages/sdk/src/sdk/oauth/OAuth.ts).

## Releases

Planned December 2026. [CHANGELOG.md](CHANGELOG.md) groups changes by release, and those from before `v1.0.0` by the day they reached `main`.

**Versions follow [semantic versioning](https://semver.org), starting at `v1.0.0`**, as v1 is feature complete. Likes and playlists, and macOS, are features added later. For an app with no code others build on:

- a **minor** release (1.1.0) adds features;
- a **patch** release (1.1.1) only fixes things;
- a **major** release (2.0.0) is kept for a big moment, and would need the module path to end in `/v2` for `go install`.

Each release's date is in its changelog heading, such as `## [1.0.0] - 2026-12-23`. The version shows in `meowmux -version` and in the User-Agent, as `meowmux/1.0.0`; builds that aren't releases say `dev`.

Planned milestones, in order:

- [x] **R0. Changelog:** `CHANGELOG.md`, in the Keep a Changelog format. Each change adds its user-facing lines under "Unreleased", and a release renames that section to its version.
- [x] **R1. Versions:** `meowmux -version` prints the version, and requests send it as `meowmux/<version>`. Release builds set it with `-ldflags "-X github.com/zachbonham/meowmux/internal/version.release=1.0.0"`; `go install` at a tag reads it from Go's build info. Anything else is `dev`, and `-version` adds Go's name for the build, which holds the commit.
- [x] **R2. Release builds:** pushing a `v*` tag runs GoReleaser, which builds for Linux and Windows (amd64 and arm64) and publishes a GitHub release. Its notes are that version's section of the changelog (`scripts/release-notes.sh`), and the release fails without one. CI runs the tests on Linux and Windows, and keeps the same builds as downloads to try before a release. Each download includes the licenses of Go and the libraries built in (`scripts/licenses.sh`), collected at build time so the list can't go stale. macOS is left out until someone has tried it. Steps are under "Releasing" in the README.
- [x] **R3. First release:** `v1.0.0`, for Linux and Windows (January 2027). The README's Install section covers the release downloads and `go install github.com/zachbonham/meowmux/cmd/meowmux@latest`.
- [x] **R4. Scoop:** this repo is a Scoop bucket (January 2027). GoReleaser commits `bucket/meowmux.json` to `main` on each release, as [dvr-cli](https://github.com/zachbonham/dvr-cli) does; the one for `v1.0.0` was added by hand. Steps are under "Install" in the README. A wider Scoop listing can come later.

## Sharing and other services

Researched December 2026. Check again before building on any of it.

**Sharing meowmux.** Jamendo has no API for creating client IDs, and its terms allow one account per person and call credentials "strictly personal". Building your own client ID into shared copies may break those terms. Signing users in with Jamendo doesn't help: requests still count against the app's quota, and sign-in needs a client secret a downloaded app can't hide. Until Jamendo agrees otherwise (api@jamendo.com), each user registers their own free ID.

**Services where users sign in and play their own music:**

| Service | Fit for meowmux |
|---|---|
| Audius | Best fit, and now planned; see "Audius" above. |
| Navidrome and other Subsonic-compatible servers, Jellyfin | Good fit for people who host their own music; one Subsonic integration covers several servers. |
| Spotify | Not possible. Third-party apps can only control Spotify's own players, and since February 2026 new apps are capped at five approved Premium users. |
| SoundCloud | Registering an app needs a paid Artist Pro plan, and not every track can be streamed. |
| TIDAL | Playback goes through TIDAL's own player kit, with only previews documented for web apps. |

## Decisions

| Decision | Why |
|---|---|
| Jamendo, not Pixabay | Pixabay's API has no music, and its terms prohibit scraping |
| Release builds don't include our client ID, for now | Jamendo's terms treat client IDs as personal; ask Jamendo before shipping one |
| Music sources sit behind `source.Source` | Local files or another service can be added without changing the player |
| Audio and covers stay in memory | Both services' terms restrict caching |
| Audius is the next music source | Its API key can ship in the app, sign-in suits a CLI, and streams are MP3 |
| No server of ours for sign-in or audio | Audius sign-in needs no secret, a server wouldn't raise the limit, and serving audio would cost bandwidth |
| No caching of search results or track details, for now (December 2026) | Not wanted yet; streaming is most of the requests anyway |
| Audius tracks always show artist, copyright, license and link | The Open Music License requires them for commercial use, and showing them always is simpler |
| Audius sign-in lasts one session until Audius says otherwise | The API Terms limit storing user data to the session, and may cover refresh tokens |
| Sign-in shows a short local link, not Audius's full one | The full link is about 400 characters; wrapped, terminals open only its first line or copy it with line breaks, which Audius rejects |
| Sign-in asks for read access until A4 needs write | Ask only for what is used |
| The Audius API key is optional | Requests without one are identified by app name and limited per IP address, which suits personal use; register a key before sharing meowmux widely |
| Audius requests retry once after a server error | Audius's nodes occasionally fail a request that succeeds straight after |
| Audius is the default source (December 2026) | It needs no setup. Jamendo is offered only with a client ID, and `source = "jamendo"` starts with it |
| Charm's colors are the default theme; Catppuccin, the first colors, stays as a choice (December 2026) | Charm's pink, purple, white and green suit an app built on its tools |
| `t` changes the theme only until meowmux quits | Saving means writing to the config file, which holds the client ID; set `theme` there to keep one |
| Cover art uses Bubble Tea's `tea.Image` | It picks real images or half-blocks to suit the terminal, so we maintain neither |
| Semantic versions, starting at `v1.0.0` (December 2026) | Every tool expects them, including `go install`, GoReleaser and Scoop, and they stay short; date tags that `go install` accepts read like `v1.20261222.0`. The changelog gives each release's date |
| `CHANGELOG.md` records user-facing changes (December 2026) | Testers, and Zach, can see what changed without reading commits |
| The Scoop manifest lives in this repo (January 2027) | Scoop can use any repo as a bucket, which already works well for dvr-cli, so there is no second repo to maintain |
| MIT license (December 2026) | Lets others reuse the code freely, and suits a hobby project |
| We index MP3 frames ourselves (`internal/player/frames.go`) | The MP3 library can only seek once the whole file has downloaded |
| The bars lag the decoder by 100 ms (`latency` in `internal/player/player.go`) | Audio is decoded that far ahead of being heard |
| Focus music comes from a synth written in Go, not an AI model | Local MusicGen ran slower than realtime and failed listening tests, larger models don't fit a 4 GB GPU, and a synth keeps the beat and the volume steady by design |
| Focus music keeps a steady volume, and nothing enters later at a louder level | Changes in volume were the strongest complaint in listening tests |
| Focus mode is paused; meowmux only plays streamed music for now (December 2026) | The synth kept a good groove but got boring within 10 minutes, even with changes every 50 seconds |
