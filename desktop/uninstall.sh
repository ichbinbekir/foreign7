#!/usr/bin/env bash
# Undo ./install.sh. With --purge also delete saved words, audio cache and settings.
#
# The system package PySide6 is left alone (other apps may use it). Remove it with:
#   sudo pacman -Rns pyside6
set -euo pipefail

DESKTOP="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PURGE=0
[ "${1:-}" = "--purge" ] && PURGE=1

# Stop the running instance.
if [ -x "$DESKTOP/.venv/bin/foreign7" ]; then
  "$DESKTOP/.venv/bin/foreign7" --quit 2>/dev/null || true
fi

# Forget the global shortcut (removes the [foreign7] group from kglobalshortcutsrc).
if command -v qdbus6 >/dev/null; then
  qdbus6 org.kde.kglobalaccel /kglobalaccel org.kde.KGlobalAccel.unregister \
    foreign7 lookup-selection >/dev/null 2>&1 || true
fi

rm -f ~/.local/bin/foreign7 \
  ~/.local/share/applications/foreign7.desktop \
  ~/.local/share/icons/hicolor/scalable/apps/foreign7.svg \
  ~/.config/autostart/foreign7.desktop
command -v update-desktop-database >/dev/null && update-desktop-database ~/.local/share/applications || true

rm -rf "$DESKTOP/.venv" "$DESKTOP/.ruff_cache" "$DESKTOP"/src/*.egg-info
find "$DESKTOP/src" -name __pycache__ -type d -prune -exec rm -rf {} +

if [ "$PURGE" = 1 ]; then
  rm -rf ~/.local/share/foreign7 ~/.config/foreign7
  # ~/.cache/foreign7 is shared with the old Go app (old/), which keeps its word lists there:
  # delete only our audio cache, and the directory itself only if nothing else is left.
  rm -rf ~/.cache/foreign7/audio
  rmdir ~/.cache/foreign7 2>/dev/null || true
  echo "Foreign7 removed, including saved words and settings."
else
  echo "Foreign7 removed. Saved words kept in ~/.local/share/foreign7 (use --purge to delete)."
fi
