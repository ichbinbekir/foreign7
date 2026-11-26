"""Read the currently highlighted text (Wayland primary selection).

Just selecting text puts it in the primary selection, so no Ctrl+C is
needed. Qt can't read it while unfocused on Wayland, but wl-paste can
(KWin supports the data-control protocol).
"""

from __future__ import annotations

import re
import shutil
import subprocess

MAX_WORDS = 5
MAX_CHARS = 60

_EDGE = "\"'“”‘’«»()[]{}<>.,;:!?…*_-–—/\\|`~"


def read_primary() -> str:
  for cmd in (["wl-paste", "--primary", "--no-newline"], ["xclip", "-o", "-sel", "primary"]):
    if shutil.which(cmd[0]) is None:
      continue
    try:
      out = subprocess.run(cmd, capture_output=True, timeout=2, text=True)
    except (subprocess.TimeoutExpired, OSError):
      continue
    if out.returncode == 0:
      return out.stdout
  return ""


def normalize(text: str) -> str:
  """Turn a raw selection into a lookup query, or '' if it isn't a word/phrase."""
  t = text.replace("­", "")  # soft hyphen
  t = t.replace("’", "'").replace("‘", "'")
  t = re.sub(r"\s+", " ", t).strip().strip(_EDGE).strip()
  if not t or len(t) > MAX_CHARS or len(t.split()) > MAX_WORDS:
    return ""
  if not re.search(r"[A-Za-z]", t):
    return ""
  return t.lower()
