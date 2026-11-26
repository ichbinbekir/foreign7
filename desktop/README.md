# Foreign7 — desktop

Select a word in any application and press **Meta+S**: Foreign7 comes to the front, looks the
word up in Cambridge Dictionary and saves it to your word list.

- English definitions with CEFR levels (A1–C2), guide words, grammar and usage labels
- Up to three example sentences per meaning
- UK/US pronunciation (IPA + audio)
- Turkish translation hidden behind the eye button (or press **T**), from Cambridge's
  English–Turkish dictionary
- A link to the base form for inflected words ("ran" → "run")
- Cambridge's spelling suggestions when a word isn't found

Built for KDE Plasma 6 on Wayland. Uses the system Qt, so it follows your Plasma style,
colors, fonts and icons.

## Requirements

- KDE Plasma 6, `wl-clipboard` (for reading the selection)
- System PySide6: `sudo pacman -S pyside6`
- Optional for pronunciation audio: `ffplay` (ffmpeg), `mpv` or `pw-play`

## Install

```sh
./install.sh              # add --dev for ruff, --no-autostart to skip login autostart
foreign7                  # or search "Foreign7" in KRunner
```

`install.sh` creates a project venv in `desktop/.venv` (with `--system-site-packages` so it
sees the system PySide6) and installs the package in editable mode. Every file it writes
outside this directory is listed at the top of the script.

## Uninstall

```sh
./uninstall.sh            # removes everything install.sh added; keeps saved words
./uninstall.sh --purge    # also deletes saved words, audio cache and settings
sudo pacman -Rns pyside6  # optional, if nothing else needs it
```

## Usage

Closing the window keeps Foreign7 running in the background (the shortcut needs it).
**Ctrl+Q** quits. To change the shortcut: System Settings → Keyboard → Shortcuts → Foreign7.

| Key | Action |
|---|---|
| Meta+S (global) | Look up the selected text |
| Ctrl+L / Ctrl+F | Focus the search box |
| Enter | Look up the typed word |
| T | Show/hide Turkish |
| Delete | Delete the selected saved word |
| Esc | Hide the window |
| Ctrl+Q | Quit |

Command line:

```sh
foreign7 serendipity      # look a word up
foreign7 --selection      # same as Meta+S
foreign7 --background     # start hidden
foreign7 --quit           # stop the running instance
```

## Data

| Path | Content |
|---|---|
| `~/.local/share/foreign7/foreign7.db` | Saved words (SQLite) |
| `~/.cache/foreign7/audio/` | Pronunciation audio cache |
| `~/.config/foreign7/foreign7.conf` | Window geometry |

## Development

```sh
./install.sh --dev
.venv/bin/ruff format src && .venv/bin/ruff check src
```

Code style: 2-space indentation, 100 columns (see `ruff.toml`).

| File | Responsibility |
|---|---|
| `src/foreign7/app.py` | Wiring: single instance, shortcut handling, lookups, storage |
| `src/foreign7/cambridge.py` | Cambridge HTML scraping (fix here if the site changes) |
| `src/foreign7/shortcuts.py` | Global shortcut via KDE's KGlobalAccel (D-Bus) |
| `src/foreign7/selection.py` | Reading the selection (`wl-paste --primary`) |
| `src/foreign7/db.py` | SQLite storage |
| `src/foreign7/ui/main_window.py` | Main window: search box, word list |
| `src/foreign7/ui/word_view.py` | Word card |

## Dictionary content and license

Not affiliated with Cambridge University Press & Assessment. Dictionary entries are fetched at
runtime when you look a word up and cached locally for personal use; see
[docs/README.md](../docs/README.md#dictionary-content). The code is MIT licensed
([LICENSE](../LICENSE)).
