#!/usr/bin/env bash
# Install Foreign7 (desktop) for the current user. Everything it creates is listed
# here and removed again by ./uninstall.sh:
#
#   desktop/.venv/                                         project venv (inside the repo)
#   ~/.local/bin/foreign7                                  symlink to the venv's launcher
#   ~/.local/share/applications/foreign7.desktop           app menu / KRunner entry
#   ~/.local/share/icons/hicolor/scalable/apps/foreign7.svg
#   ~/.config/autostart/foreign7.desktop                   start hidden at login (Meta+S needs it running)
#
# At runtime the app also writes (removed by ./uninstall.sh --purge):
#   ~/.local/share/foreign7/   saved words (SQLite)
#   ~/.cache/foreign7/audio/   pronunciation audio cache
#   ~/.config/foreign7/        window geometry
#   [foreign7] in ~/.config/kglobalshortcutsrc   the Meta+S shortcut (KDE)
#
# Usage: ./install.sh [--dev] [--no-autostart]
set -euo pipefail

DESKTOP="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VENV="$DESKTOP/.venv"
SYSTEM_PYTHON=/usr/bin/python3
DEV=0
AUTOSTART=1
for arg in "$@"; do
  case "$arg" in
    --dev) DEV=1 ;;
    --no-autostart) AUTOSTART=0 ;;
    *) echo "unknown option: $arg" >&2; exit 2 ;;
  esac
done

if ! "$SYSTEM_PYTHON" -c "import PySide6" 2>/dev/null; then
  echo "PySide6 is missing from the system Python. Install it with:" >&2
  echo "    sudo pacman -S pyside6" >&2
  echo "(remove later with: sudo pacman -Rns pyside6)" >&2
  exit 1
fi
command -v wl-paste >/dev/null || echo "warning: wl-paste not found (pacman -S wl-clipboard); Meta+S can't read the selection." >&2

# Project venv that also sees the system PySide6. No pip cache, so nothing is left in ~/.cache/pip.
[ -x "$VENV/bin/python" ] || "$SYSTEM_PYTHON" -m venv --system-site-packages "$VENV"
export PIP_NO_CACHE_DIR=1 PIP_DISABLE_PIP_VERSION_CHECK=1
if [ "$DEV" = 1 ]; then
  "$VENV/bin/pip" install -q -e "$DESKTOP[dev]"
else
  "$VENV/bin/pip" install -q -e "$DESKTOP"
fi

mkdir -p ~/.local/bin ~/.local/share/applications ~/.local/share/icons/hicolor/scalable/apps
ln -sfn "$VENV/bin/foreign7" ~/.local/bin/foreign7
cp "$DESKTOP/src/foreign7/data/foreign7.svg" ~/.local/share/icons/hicolor/scalable/apps/foreign7.svg

desktop_entry() {
  cat <<EOF
[Desktop Entry]
Type=Application
Name=Foreign7
GenericName=Dictionary
Comment=Look up the selected word in Cambridge Dictionary
Exec=$HOME/.local/bin/foreign7 $1
Icon=foreign7
Terminal=false
Categories=Education;Languages;Dictionary;
Keywords=dictionary;cambridge;english;vocabulary;
EOF
}
desktop_entry "%U" > ~/.local/share/applications/foreign7.desktop
if [ "$AUTOSTART" = 1 ]; then
  mkdir -p ~/.config/autostart
  desktop_entry "--background" > ~/.config/autostart/foreign7.desktop
fi
command -v update-desktop-database >/dev/null && update-desktop-database ~/.local/share/applications || true

echo "Foreign7 installed. Start it with 'foreign7' or from KRunner."
