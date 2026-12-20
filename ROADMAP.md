# Roadmap

Update this file when a milestone or decision changes.

## v1

- [x] **1. Audio path:** search Jamendo and stream a full track
- [x] **2. Player screen:** track details, progress, pause, volume
- [x] **3. Visualizer:** live frequency bars
- [x] **4. Cover art**
- [x] **5. Search and queue:** search screen, next/previous, auto-advance
- [x] **6. Polish:** seeking, clear errors, small windows, README

Still to check by eye and ear in a real terminal, as testing used an emulated one:

- [ ] Cover art is sharp in Ghostty
- [ ] Bars keep time with the music
- [ ] Seeking and skipping sound clean

## Later

Not started, and not in a decided order.

- [ ] **Themes:** every color is already in `internal/ui/styles.go`
- [ ] **Likes and playlists:** need Jamendo login (OAuth2) and write access, which Jamendo must approve for the app
- [ ] **macOS and Windows:** v1 is built and tested on Linux only
- [ ] **License file:** needed before others can reuse the code

## Decisions

| Decision | Why |
|---|---|
| Jamendo, not Pixabay | Pixabay's API has no music, and its terms prohibit scraping |
| Music sources sit behind `source.Source` | Local files or another service can be added without changing the player |
| Audio and covers stay in memory | Jamendo's terms restrict caching |
| Cover art uses Bubble Tea's `tea.Image` | It picks real images or half-blocks to suit the terminal, so we maintain neither |
| We index MP3 frames ourselves (`internal/player/frames.go`) | The MP3 library can only seek once the whole file has downloaded |
| The bars lag the decoder by 100 ms (`latency` in `internal/player/player.go`) | Audio is decoded that far ahead of being heard |
