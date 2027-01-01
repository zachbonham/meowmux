# Changelog

What changed in meowmux, newest first. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

New changes collect under "Unreleased" until the next release. Releases follow [semantic versioning](https://semver.org), starting at 1.0.0. Changes from before the first release are grouped by the day they reached `main`, and are all part of 1.0.0.

## Unreleased

## [1.2.0] - 2027-01-01

### Added

- **Your theme is remembered.** Pick one with `t` and meowmux starts with it next time. It's saved as `theme` in the config file, and the rest of the file stays as it is. A theme given with `-theme` is for that run only.
- Pressing `t` shows the theme's name for a few seconds, and then it fades away.

## [1.1.0] - 2027-01-01

### Added

- A new theme, **`heroku`**: deep purple and lavender, after Heroku's look around 2012. Press `t` to reach it, or set `theme = "heroku"`.
- Installing and updating with [Scoop](https://scoop.sh) on Windows.

## [1.0.0] - 2027-01-01

The first release of meowmux, a terminal music player for free music from Audius and, optionally, Jamendo. It has search, a queue, cover art, a live visualizer, themes and Audius sign-in, and runs on Linux and Windows. The [README](https://github.com/zachbonham/meowmux#install) covers installing it, and the [changelog](https://github.com/zachbonham/meowmux/blob/main/CHANGELOG.md) lists everything from before this release.

Most recently:

### Added

- **Downloads** for Linux and Windows, and installing with `go install`.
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

[1.2.0]: https://github.com/zachbonham/meowmux/releases/tag/v1.2.0
[1.1.0]: https://github.com/zachbonham/meowmux/releases/tag/v1.1.0
[1.0.0]: https://github.com/zachbonham/meowmux/releases/tag/v1.0.0
