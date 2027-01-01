# Changelog

What changed in meowmux, newest first. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

meowmux has no releases yet. Until it does, changes are grouped by the day they reached `main`, and new ones collect under "Unreleased". Releases will follow [semantic versioning](https://semver.org), starting at 1.0.0; see "Releases" in [ROADMAP.md](ROADMAP.md).

## Unreleased

### Added

- **Windows support**, in Windows Terminal.
- `meowmux -version` prints the version. Builds that aren't releases say `dev`, followed by the commit they were built from when Go recorded it. Please include it when reporting a problem.

### Changed

- Requests to music services now include the version, as `meowmux/<version>`.

### Fixed

- Signing in to Audius on Windows now opens the browser.

## 2026-12-22

### Added

- **Audius**, a second music source and now the default. With no search it plays this week's trending tracks. Each track shows its artist, copyright, license and Audius page. An Audius API key is optional.
- **Switching services:** `ctrl+s` on the search screen switches between Audius and Jamendo and searches again, when both are set up.
- **Audius sign-in:** `a` opens the account screen, which signs in through the browser. Over SSH, `ctrl+l` copies the sign-in link for another device. You stay signed in only while meowmux runs.
- **Themes:** `charm` (the default), `catppuccin` and `ember`, chosen with `-theme`, `theme` in the config file, or `t` while playing.
- A **Controls** section in the README that lists every key.
- The MIT license.

### Changed

- Jamendo is optional: it's offered only when a Jamendo client ID is set up, and `-source jamendo` starts with it.
- The cover, text and visualizer grow with the window, instead of staying a fixed size in the middle of it.
- Every request meowmux makes, for music, audio or covers, identifies itself as `meowmux`.

### Fixed

- The cover art sat to the left of its frame, with a gap on the right; it's now centered.

## 2026-12-20

### Added

- The first meowmux: a terminal player for free music from Jamendo.
- Search by title, artist or genre, and play the results as a queue, with next, previous and auto-advance.
- The player screen: title, artist, progress, pause, volume, mute, and seeking with `←` and `→`.
- A live visualizer that moves with the music.
- Cover art, as a sharp image in terminals that support one and colored blocks elsewhere.
- Clear error messages, and a layout that fits small windows.
