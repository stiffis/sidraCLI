# sidraCLI

![Linux](https://img.shields.io/badge/Linux-2D353B?logo=linux&logoColor=white)
![Go 1.25 or later](https://img.shields.io/badge/Go-1.25%2B-007D9C?logo=go&logoColor=white)
![Bubble Tea](https://img.shields.io/badge/Bubble%20Tea-865785)
![castLabs Electron](https://img.shields.io/badge/Electron-castLabs-355D73?logo=electron&logoColor=white)
![Node-API](https://img.shields.io/badge/Node--API-52763B?logo=nodedotjs&logoColor=white)
![MusicKit](https://img.shields.io/badge/MusicKit-B53E53?logo=applemusic&logoColor=white)
![MPRIS](https://img.shields.io/badge/MPRIS-36695D)
[![GNU GPL v3](https://img.shields.io/badge/License-GPLv3-2D353B)](LICENSE)

**Apple Music in your Linux terminal.** Browse your library, rearrange the queue, and follow synced lyrics with Vim keybindings. sidraCLI combines lazycider’s terminal interface with Sidra’s MusicKit integration in one application.

![Chicago Essentials in sidraCLI, with the library on the left, tracks in the center, and cover art and the queue on the right](assets/sidraCLI/main.png)

## Quick start

You need a graphical Linux session on x86_64 or arm64, an internet connection, and the [build dependencies](#building-and-testing). Full playback requires an Apple Music account with access to the service.

```sh
git clone https://github.com/stiffis/sidraCLI.git
cd sidraCLI
make build
./sidraCLI --check
./sidraCLI --login
```

The first build downloads the playback runtime. The `--check` command searches your regional catalog for “Bach” and prints one result without playing audio.

With `--login`, sign in through the Apple Music window and return to the terminal. You can close the sign-in window and keep listening. sidraCLI saves your session in its own profile. On subsequent launches, run `./sidraCLI`.

To launch from any directory, run `./install.sh`. The installer builds the app and links `~/.local/bin/sidraCLI` to the launcher in this checkout.

## Keyboard shortcuts

Press the keys in a sequence one at a time. For example, `gl` means press `g`, then `l`.

| Keys | Action |
| --- | --- |
| `g/` | Search the catalog for songs, artists, albums, and playlists. Type at least two characters for suggestions, use Tab to cycle through them, and press Enter to search. |
| `j` / `k`, then Enter | Move down or up and play the selected song. |
| Space, `>` / `<` | Pause or resume, skip forward, or go back. |
| `Ctrl+w` then `h` / `l` | Focus the pane to the left or right. |
| `ga` | Open actions for the selected song. |
| `gq` | Toggle Up Next. With the queue focused, press `gt` to switch between Queue and History. |
| `/`, then `n` | Search the queue by title or artist and jump to the next match. |
| `a` / `A` | Add the selection next or at the end of the queue. |
| `[E` | Move the selected queue entry to play next. |
| `]e` / `[e`, `x` | Move a queue entry down or up, or remove it. |
| `:queue clear`, `u` / `Ctrl+r` | Clear upcoming songs, undo, or redo a queue edit. |
| `gl`, `gs`, `g?` | Open lyrics, settings, or help. |
| `Ctrl+c` | Quit sidraCLI and stop the playback engine. |

See the [full keyboard reference](docs/keybindings.md) for commands by pane.

## Lyrics and karaoke

Press `gl` to open Lyrics. From the center pane, press `Ctrl+w` then `l` to focus it. Toggle translation with `t` and pronunciation in Latin script with `p`. When Apple Music provides both, you can display them together below each original line.

| Korean lyrics with English translation | Japanese lyrics with pronunciation |
| :---: | :---: |
| <img src="assets/sidraCLI/lyrics.png" alt="Spring Day with the active Korean line and its English translation highlighted" width="320"> | <img src="assets/sidraCLI/karaoke.png" alt="Solanin with the active Japanese line and its pronunciation in Latin script" width="320"> |

All three screenshots show sidraCLI running in Kitty with the Everforest theme, Apple Music data, and a simulated playback position.

Use `j` or `k` to select a synced line and press Enter to jump to it. While paused, you can choose where playback will resume. Press `gc` to follow the current line again.

### Language preferences

The interface follows your system locale by default. To use the English interface and request English translations for one session, run

```sh
SIDRACLI_LANG=en SIDRACLI_LYRICS_LANGUAGE=en ./sidraCLI
```

The translation language defaults to Spanish. To save another language, open `gs` and select **Lyrics → Translation language**. Press `cc`, enter a language tag such as `en`, `fr`, or `pt-BR`, and press Enter. You can also use `:set lyricslanguage=en`. The change applies to the open song. If the translation is unavailable, the pane shows the requested language. The environment variable takes precedence for the current session.

## Library and playback

Home brings together pins, recently played music, recommendations, and regional charts. From the center pane, press `Ctrl+w` then `h` to focus the sidebar. Select a playlist with `j` or `k` and press Enter. Press `R` to refresh after signing in or saving a playlist on another device.

Library includes Songs, Albums, Artists, and Recently Added. Long lists load another page as you approach the end. Opening an artist shows their albums. Playing from the artist header starts the first available album. Editorial pages are still in development.

Select a song in search results, your library, or the queue and press `ga` to mark it as a favorite, save it to your library, or add it to a playlist. To create a playlist, enter its name and press Enter to save it with the selected song.

### Desktop controls

The built-in player exposes playback position, volume, repeat, shuffle, and recent history. It registers as `org.mpris.MediaPlayer2.sidraCLI` on the Linux session bus. With a song loaded, try these commands in another terminal.

```sh
playerctl --player=sidraCLI metadata xesam:title
playerctl --player=sidraCLI play-pause
playerctl --player=sidraCLI next
```

Settings also lets you select an external Cider, MPD, or MPRIS backend. Configuration and state live under `$XDG_CONFIG_HOME/sidraCLI`. External lyrics providers receive song metadata when enabled.

## Building and testing

Install Go 1.25 or later, a C compiler, the Node-API headers, GNU Make, curl, unzip, sha256sum, and flock. Running the player also requires Electron’s desktop libraries.

`make build` downloads [castLabs Electron 45.2.1+wvcus](https://github.com/castlabs/electron-releases/releases/tag/v45.2.1%2Bwvcus), verifies the SHA-256 checksum for your architecture, and builds the native module in `build/`. To specify a different header directory, run `make NODE_INCLUDE=/path/to/node build`.

The top-level `sidraCLI` file is the tracked shell launcher. To compile just the Go executable, use `go build -o build/sidraCLI ./cmd/sidraCLI` so the launcher stays intact. Git ignores the output directories `build/`, `bin/`, `dist/`, and `out/`, along with compiled native modules.

```sh
make test
```

Tests also require Node.js and Python 3. The suite runs Go tests, checks the MusicKit adapter, and drives the native terminal interface through a pseudoterminal with a simulated music session. With `dbus-run-session` and `playerctl` installed, it also tests media controls on a private bus.

### How it works

Electron loads the Go terminal interface as a native library through Node-API. Sidra’s MusicKit controller runs in the isolated renderer that hosts Apple Music. The components communicate through in-memory calls and private Chromium channels. Neither Cider nor a separate Sidra process needs to be running.

## Branches and versions

| Reference | Purpose |
| --- | --- |
| [`main`](https://github.com/stiffis/sidraCLI/tree/main) | Default branch for development and contributions. It preserves the lazycider history, sidraCLI changes, and original screenshots in `assets/`. |
| [`release`](https://github.com/stiffis/sidraCLI/tree/release) | Source snapshots with an independent history, license notices, and current screenshots under `assets/sidraCLI/`. |
| [`v0.1.0`](https://github.com/stiffis/sidraCLI/tree/v0.1.0) | First tagged source snapshot. Run `git switch --detach v0.1.0` before `make build` to build that version. |

GitHub visibility applies to the entire repository. Both branches share the same access settings.

See the [dependency policy](docs/dependencies.md) before updating Go modules. The [security audit](docs/security-audit.md) and [rendering benchmarks](docs/render-performance.md) cover the original lazycider v2 codebase.

## License and credits

sidraCLI is an independent project distributed under the [GNU GPL version 3](LICENSE) (`GPL-3.0-only`). On December 11–12, 2026, the terminal interface from [lazycider](https://github.com/stiffis/lazycider) at `d647be2` was adapted to use the MusicKit controller from [Sidra 1.3.3](https://github.com/wimpysworld/sidra/tree/1ac2692ec35e086b2e705915e9eac5d0d596478c). The controller retains its [Blue Oak license](engine/upstream/LICENSE).

The integrated controller exposes the queue to the adapter in the same document, reports MusicKit errors, and distinguishes repeated appearances of a song during queue edits. Apple Music maintains your [recently played tracks](https://developer.apple.com/documentation/applemusicapi/get-v1-me-recent-played-tracks). See the [distribution guide](docs/distribution.md) for component licenses, third-party content, and packaging considerations.
