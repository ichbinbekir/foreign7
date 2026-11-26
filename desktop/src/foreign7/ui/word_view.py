"""The word card: definitions, levels, examples, pronunciation, Turkish (hidden)."""

from __future__ import annotations

import hashlib
import shutil
import subprocess
from html import escape
from pathlib import Path

import requests
from PySide6.QtCore import QObject, Qt, QThreadPool, QUrl, Signal
from PySide6.QtGui import QDesktopServices, QFont, QIcon, QPalette
from PySide6.QtWidgets import (
  QFrame,
  QHBoxLayout,
  QLabel,
  QScrollArea,
  QSizePolicy,
  QToolButton,
  QVBoxLayout,
  QWidget,
)

from ..cambridge import USER_AGENT, Entry, Result, Sense, base_form
from ..db import SavedWord

AUDIO_CACHE = Path.home() / ".cache" / "foreign7" / "audio"

LEVEL_COLORS = {
  "A1": "#2e7d32",
  "A2": "#558b2f",
  "B1": "#1976d2",
  "B2": "#283593",
  "C1": "#e65100",
  "C2": "#c62828",
}
LEVEL_HELP = {
  "A1": "Beginner",
  "A2": "Elementary",
  "B1": "Intermediate",
  "B2": "Upper intermediate",
  "C1": "Advanced",
  "C2": "Proficiency",
}


# ---------------------------------------------------------------- audio


class AudioPlayer(QObject):
  failed = Signal(str)

  def play(self, url: str) -> None:
    QThreadPool.globalInstance().start(lambda: self._play(url))

  def _play(self, url: str) -> None:
    AUDIO_CACHE.mkdir(parents=True, exist_ok=True)
    path = AUDIO_CACHE / (hashlib.sha1(url.encode()).hexdigest() + ".mp3")
    if not path.exists():
      try:
        r = requests.get(url, headers={"User-Agent": USER_AGENT}, timeout=10)
        r.raise_for_status()
        path.write_bytes(r.content)
      except requests.RequestException as e:
        self.failed.emit(f"Could not download audio: {e}")
        return
    for cmd in (
      ["ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet"],
      ["mpv", "--no-video", "--really-quiet"],
      ["pw-play"],
    ):
      if shutil.which(cmd[0]):
        subprocess.Popen([*cmd, str(path)], stdin=subprocess.DEVNULL)
        return
    self.failed.emit("Playing audio needs ffplay, mpv or pw-play.")


# ---------------------------------------------------------------- helpers


def _label(html: str = "", *, wrap: bool = True, selectable: bool = True) -> QLabel:
  lab = QLabel(html)
  lab.setTextFormat(Qt.TextFormat.RichText)
  lab.setWordWrap(wrap)
  if selectable:
    lab.setTextInteractionFlags(
      Qt.TextInteractionFlag.TextSelectableByMouse | Qt.TextInteractionFlag.LinksAccessibleByMouse
    )
  return lab


def level_badge(level: str) -> QLabel:
  lab = QLabel(level)
  color = LEVEL_COLORS.get(level, "#666")
  lab.setStyleSheet(
    f"QLabel {{ background: {color}; color: white; border-radius: 4px;"
    f" padding: 1px 6px; font-weight: bold; font-size: 8.5pt; }}"
  )
  lab.setToolTip(f"CEFR {level} — {LEVEL_HELP.get(level, '')}")
  lab.setSizePolicy(QSizePolicy.Policy.Fixed, QSizePolicy.Policy.Fixed)
  return lab


def _hline() -> QFrame:
  f = QFrame()
  f.setFrameShape(QFrame.Shape.HLine)
  f.setFrameShadow(QFrame.Shadow.Plain)
  f.setStyleSheet("color: palette(mid);")
  return f


# ---------------------------------------------------------------- view


class WordView(QScrollArea):
  """Scrollable card showing one word. Rebuilt on every show_* call."""

  lookupRequested = Signal(str)
  message = Signal(str)

  def __init__(self, parent: QWidget | None = None):
    super().__init__(parent)
    self.setWidgetResizable(True)
    self.setFrameShape(QFrame.Shape.NoFrame)
    self.audio = AudioPlayer(self)
    self.audio.failed.connect(self.message)
    self._turkish_panel: QFrame | None = None
    self._eye: QToolButton | None = None
    self.show_empty()

  # ------------------------------------------------------------ colors

  def _muted(self) -> str:
    return self.palette().color(QPalette.ColorRole.PlaceholderText).name()

  def _accent(self) -> str:
    return self.palette().color(QPalette.ColorRole.Link).name()

  # ------------------------------------------------------------ states

  def _fresh(self) -> QVBoxLayout:
    host = QWidget()
    lay = QVBoxLayout(host)
    lay.setContentsMargins(24, 20, 24, 24)
    lay.setSpacing(10)
    self.setWidget(host)  # deletes the previous widget
    self._turkish_panel = None
    self._eye = None
    return lay

  def _centered(self, html: str) -> None:
    lay = self._fresh()
    lay.addStretch()
    lab = _label(html)
    lab.setAlignment(Qt.AlignmentFlag.AlignCenter)
    lab.setOpenExternalLinks(False)
    lab.linkActivated.connect(self._on_link)
    lay.addWidget(lab)
    lay.addStretch()

  def show_empty(self) -> None:
    m = self._muted()
    self._centered(
      f"<p style='font-size:15pt'>Foreign7</p>"
      f"<p style='color:{m}'>Select a word anywhere and press <b>Meta+S</b>,<br>"
      f"or type it in the box above and press <b>Enter</b>.</p>"
    )

  def show_loading(self, word: str) -> None:
    self._centered(
      f"<p style='font-size:18pt'><b>{escape(word)}</b></p>"
      f"<p style='color:{self._muted()}'>Searching Cambridge…</p>"
    )

  def show_error(self, word: str, error: str) -> None:
    self._centered(
      f"<p style='font-size:18pt'><b>{escape(word)}</b></p>"
      f"<p>{escape(error)}</p>"
      f"<p><a href='lookup:{escape(word)}'>Try again</a></p>"
    )

  def show_not_found(self, result: Result) -> None:
    html = (
      f"<p style='font-size:18pt'><b>{escape(result.query)}</b></p>"
      f"<p style='color:{self._muted()}'>Not found in Cambridge.</p>"
    )
    if result.suggestions:
      links = " &nbsp;·&nbsp; ".join(
        f"<a href='lookup:{escape(s)}'>{escape(s)}</a>" for s in result.suggestions
      )
      html += f"<p>Did you mean:</p><p style='font-size:11pt'>{links}</p>"
    self._centered(html)

  def show_result(self, result: Result, saved: SavedWord | None = None) -> None:
    lay = self._fresh()
    lay.addLayout(self._header(result))

    self._turkish_panel = self._turkish(result)
    self._turkish_panel.setVisible(False)
    lay.addWidget(self._turkish_panel)

    base = base_form(result)
    if base and base != result.headword:
      lab = _label(f"Base form: <a href='lookup:{escape(base)}'><b>{escape(base)}</b></a> →")
      lab.linkActivated.connect(self._on_link)
      lay.addWidget(lab)

    for entry in result.entries:
      lay.addWidget(_hline())
      lay.addWidget(self._entry(entry, result.headword))

    lay.addWidget(_hline())
    lay.addWidget(self._footer(result, saved))
    lay.addStretch()

  # ------------------------------------------------------------ pieces

  def _header(self, result: Result) -> QHBoxLayout:
    row = QHBoxLayout()
    row.setSpacing(8)
    title = QLabel(result.headword)
    f = QFont(self.font())
    f.setPointSizeF(f.pointSizeF() * 2.1)
    f.setBold(True)
    title.setFont(f)
    title.setTextInteractionFlags(Qt.TextInteractionFlag.TextSelectableByMouse)
    row.addWidget(title)
    for lvl in result.levels:
      row.addWidget(level_badge(lvl), 0, Qt.AlignmentFlag.AlignVCenter)
    row.addStretch()

    eye = QToolButton()
    eye.setCheckable(True)
    eye.setAutoRaise(True)
    eye.setToolTip("Show Turkish translation (T)")
    eye.setShortcut("T")
    self._set_eye_icon(eye, False)
    eye.toggled.connect(self._toggle_turkish)
    self._eye = eye
    row.addWidget(eye)
    return row

  def _set_eye_icon(self, eye: QToolButton, shown: bool) -> None:
    name = "view-visible" if shown else "view-hidden"
    icon = QIcon.fromTheme(name)
    if icon.isNull():
      eye.setText("🙈 TR" if shown else "👁 TR")
    else:
      eye.setIcon(icon)
      eye.setText("TR")
      eye.setToolButtonStyle(Qt.ToolButtonStyle.ToolButtonTextBesideIcon)

  def _toggle_turkish(self, shown: bool) -> None:
    if self._turkish_panel is not None:
      self._turkish_panel.setVisible(shown)
    if self._eye is not None:
      self._set_eye_icon(self._eye, shown)
      self._eye.setToolTip(("Hide Turkish" if shown else "Show Turkish translation") + " (T)")

  def _turkish(self, result: Result) -> QFrame:
    panel = QFrame()
    panel.setObjectName("turkish")
    panel.setStyleSheet(
      "QFrame#turkish { background: palette(alternate-base);"
      " border: 1px solid palette(mid); border-radius: 6px; }"
    )
    lay = QVBoxLayout(panel)
    lay.setContentsMargins(14, 10, 14, 10)
    m = self._muted()
    if not result.turkish:
      lay.addWidget(
        _label(
          f"<span style='color:{m}'>No entry in the Cambridge English–Turkish dictionary.</span>"
        )
      )
      return panel
    for t in result.turkish:
      pos = f"<span style='color:{self._accent()}'><i>{escape(t.pos)}</i></span> " if t.pos else ""
      lay.addWidget(
        _label(
          f"{pos}<b>{escape(t.turkish)}</b><br>"
          f"<span style='color:{m}; font-size:9pt'>{escape(t.definition)}</span>"
        )
      )
    return panel

  def _entry(self, entry: Entry, main_headword: str) -> QWidget:
    box = QWidget()
    lay = QVBoxLayout(box)
    lay.setContentsMargins(0, 4, 0, 4)
    lay.setSpacing(8)

    head = QHBoxLayout()
    head.setSpacing(6)
    parts = []
    if entry.headword and entry.headword != main_headword:
      parts.append(f"<b>{escape(entry.headword)}</b>")
    if entry.pos:
      parts.append(f"<span style='color:{self._accent()}'><i>{escape(entry.pos)}</i></span>")
    if entry.grammar:
      parts.append(f"<span style='color:{self._muted()}'>{escape(entry.grammar)}</span>")
    head.addWidget(_label(" ".join(parts), wrap=False))
    head.addSpacing(12)
    for region, ipa, url in (
      ("UK", entry.uk_ipa, entry.uk_audio),
      ("US", entry.us_ipa, entry.us_audio),
    ):
      if not ipa and not url:
        continue
      head.addWidget(
        _label(f"<span style='color:{self._muted()}'>{region}</span> /{escape(ipa)}/", wrap=False)
      )
      if url:
        head.addWidget(self._audio_button(region, url))
      head.addSpacing(8)
    head.addStretch()
    lay.addLayout(head)

    for i, sense in enumerate(entry.senses, 1):
      lay.addWidget(self._sense(i, sense))
    return box

  def _audio_button(self, region: str, url: str) -> QToolButton:
    b = QToolButton()
    b.setAutoRaise(True)
    icon = QIcon.fromTheme("audio-volume-high")
    if icon.isNull():
      b.setText("🔊")
    else:
      b.setIcon(icon)
    b.setToolTip(f"Play {region} pronunciation")
    b.clicked.connect(lambda: self.audio.play(url))
    return b

  def _sense(self, index: int, sense: Sense) -> QWidget:
    w = QWidget()
    lay = QVBoxLayout(w)
    lay.setContentsMargins(0, 2, 0, 6)
    lay.setSpacing(3)
    m = self._muted()

    top = QHBoxLayout()
    top.setSpacing(6)
    top.addWidget(_label(f"<span style='color:{m}'>{index}.</span>", wrap=False, selectable=False))
    if sense.level:
      top.addWidget(level_badge(sense.level))
    meta = []
    if sense.guideword:
      meta.append(
        f"<span style='color:{self._accent()}; font-size:8.5pt; letter-spacing:1px'>"
        f"{escape(sense.guideword.upper())}</span>"
      )
    if sense.grammar:
      meta.append(f"<span style='color:{m}'>{escape(sense.grammar)}</span>")
    for lab in sense.labels:
      meta.append(f"<span style='color:{m}'><i>{escape(lab)}</i></span>")
    if sense.phrase:
      meta.append(f"<b>{escape(sense.phrase)}</b>")
    top.addWidget(_label(" &nbsp;".join(meta)), 1)
    lay.addLayout(top)

    d = _label(f"<span style='font-size:11.5pt'>{escape(sense.definition)}</span>")
    d.setContentsMargins(18, 0, 0, 0)
    lay.addWidget(d)
    if sense.examples:
      items = "".join(
        f"<div style='margin-top:2px'>•&nbsp; <i>{escape(e)}</i></div>" for e in sense.examples
      )
      ex = _label(f"<div style='color:{m}'>{items}</div>")
      ex.setContentsMargins(26, 0, 0, 0)
      lay.addWidget(ex)
    return w

  def _footer(self, result: Result, saved: SavedWord | None) -> QWidget:
    bits = []
    if saved:
      date = saved.created_at.replace("T", " ")[:16]
      bits.append(f"Saved: {date}")
      if saved.lookups > 1:
        bits.append(f"looked up {saved.lookups} times")
    if result.url:
      bits.append(f"<a href='{escape(result.url)}'>Open in Cambridge</a>")
    lab = _label(
      f"<span style='color:{self._muted()}; font-size:9pt'>{' &nbsp;·&nbsp; '.join(bits)}</span>"
    )
    lab.linkActivated.connect(self._on_link)
    return lab

  # ------------------------------------------------------------ links

  def _on_link(self, link: str) -> None:
    if link.startswith("lookup:"):
      self.lookupRequested.emit(link.removeprefix("lookup:"))
    else:
      QDesktopServices.openUrl(QUrl(link))


__all__ = ["WordView", "level_badge"]
