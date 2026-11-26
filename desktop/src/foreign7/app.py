"""Application wiring: single instance, global shortcut, lookups, storage."""

from __future__ import annotations

import argparse
import os
import sys
from pathlib import Path

from PySide6.QtCore import QObject, QThreadPool, Signal
from PySide6.QtGui import QIcon
from PySide6.QtNetwork import QLocalServer, QLocalSocket
from PySide6.QtWidgets import QApplication

from . import cambridge
from .db import Database
from .selection import normalize, read_primary
from .shortcuts import GlobalShortcuts
from .ui.main_window import MainWindow

SERVER_NAME = f"foreign7-{os.getuid()}"
ACTION_LOOKUP = "lookup-selection"
# Installed into the icon theme by install.sh; the packaged copy is the fallback.
ICON_FILE = Path(__file__).resolve().parent / "data" / "foreign7.svg"


class _Bridge(QObject):
  """Carries lookup results from worker threads back to the GUI thread."""

  done = Signal(str, object)  # query, cambridge.Result
  failed = Signal(str, str)  # query, error message


class Foreign7(QObject):
  def __init__(self, app: QApplication):
    super().__init__()
    self.app = app
    self.db = Database()
    self.bridge = _Bridge()
    self.bridge.done.connect(self._on_done)
    self.bridge.failed.connect(self._on_failed)
    self._pending: str | None = None

    self.shortcuts: GlobalShortcuts | None = None
    shortcut_text = "Meta+S"
    try:
      self.shortcuts = GlobalShortcuts(self)
      shortcut_text = self.shortcuts.register(ACTION_LOOKUP, "Look up selected word", "Meta+S")
      self.shortcuts.activated.connect(self._on_shortcut)
      self.shortcuts.start()
    except Exception as e:  # no KDE / no D-Bus: app still works, just no hotkey
      print(f"foreign7: global shortcut unavailable: {e}", file=sys.stderr)

    self.win = MainWindow(shortcut_text)
    self.win.lookupRequested.connect(self.lookup)
    self.win.refreshRequested.connect(lambda w: self.lookup(w, force=True))
    self.win.openRequested.connect(self.open_saved)
    self.win.deleteRequested.connect(self.delete)
    self.win.filterChanged.connect(self.refresh_list)
    self.win.quitRequested.connect(app.quit)
    self.refresh_list()

  # ------------------------------------------------------------ actions

  def _on_shortcut(self, action: str) -> None:
    if action != ACTION_LOOKUP:
      return
    word = normalize(read_primary())
    self.win.bring_to_front()
    if word:
      self.lookup(word)
    else:
      self.win.focus_search()
      self.win.statusBar().showMessage("Nothing selected — type a word here.", 4000)

  def lookup(self, raw: str, force: bool = False) -> None:
    word = normalize(raw)
    if not word:
      self.win.statusBar().showMessage("That doesn't look like a word (max. 5-word phrase).", 4000)
      return
    self._pending = word
    if not force:
      cached = self.db.get(word)
      if cached is not None:
        self.db.save(cached)  # counts as another lookup
        self._show_saved(word, cached)
        return
    self.win.view.show_loading(word)
    QThreadPool.globalInstance().start(lambda: self._work(word))

  def _work(self, word: str) -> None:
    try:
      self.bridge.done.emit(word, cambridge.lookup(word))
    except cambridge.LookupError_ as e:
      self.bridge.failed.emit(word, str(e))
    except Exception as e:  # parsing bug etc. — show it instead of dying silently
      self.bridge.failed.emit(word, f"Beklenmeyen hata: {e!r}")

  def _on_done(self, word: str, result: cambridge.Result) -> None:
    if word != self._pending:
      return  # user already moved on to another word
    if not result.found:
      self.win.view.show_not_found(result)
      return
    self.db.save(result)
    self._show_saved(word, result)

  def _on_failed(self, word: str, error: str) -> None:
    if word == self._pending:
      self.win.view.show_error(word, error)

  def _show_saved(self, word: str, result: cambridge.Result) -> None:
    if self.win.search.text():
      self.win.search.clear()  # also refreshes the list via filterChanged
    self.refresh_list(select=word)
    self.win.view.show_result(result, self.db.info(word))

  def open_saved(self, word: str) -> None:
    result = self.db.get(word)
    if result is not None:
      self._pending = word
      self.win.view.show_result(result, self.db.info(word))

  def delete(self, word: str) -> None:
    self.db.delete(word)
    self.refresh_list()
    self.win.view.show_empty()

  def refresh_list(self, filter_text: str = "", select: str | None = None) -> None:
    if not isinstance(filter_text, str):
      filter_text = ""
    self.win.set_words(self.db.list(filter_text.strip().lower()), select=select)

  # ------------------------------------------------------------ IPC

  def handle_command(self, cmd: str) -> None:
    if cmd == "show":
      self.win.bring_to_front()
    elif cmd.startswith("lookup "):
      self.win.bring_to_front()
      self.lookup(cmd.removeprefix("lookup "))
    elif cmd == "selection":
      self._on_shortcut(ACTION_LOOKUP)
    elif cmd == "quit":
      self.app.quit()


def _send_to_running(cmd: str) -> bool:
  sock = QLocalSocket()
  sock.connectToServer(SERVER_NAME)
  if not sock.waitForConnected(300):
    return False
  sock.write(cmd.encode())
  sock.flush()
  sock.waitForBytesWritten(500)
  sock.disconnectFromServer()
  return True


def main(argv: list[str] | None = None) -> int:
  parser = argparse.ArgumentParser(prog="foreign7")
  parser.add_argument("word", nargs="*", help="look this word up")
  parser.add_argument("--background", action="store_true", help="start hidden (for autostart)")
  parser.add_argument("--selection", action="store_true", help="look up the current selection")
  parser.add_argument("--quit", action="store_true", help="stop the running instance")
  args = parser.parse_args(argv)

  if args.quit:
    cmd = "quit"
  elif args.word:
    cmd = "lookup " + " ".join(args.word)
  elif args.selection:
    cmd = "selection"
  else:
    cmd = "" if args.background else "show"

  app = QApplication(sys.argv[:1])
  app.setApplicationName("foreign7")
  app.setApplicationDisplayName("Foreign7")
  app.setDesktopFileName("foreign7")
  app.setQuitOnLastWindowClosed(False)

  if _send_to_running(cmd or "noop") or cmd == "quit":
    return 0

  app.setWindowIcon(QIcon.fromTheme("foreign7", QIcon(str(ICON_FILE))))

  f7 = Foreign7(app)

  QLocalServer.removeServer(SERVER_NAME)
  server = QLocalServer()
  server.listen(SERVER_NAME)

  def on_connection() -> None:
    sock = server.nextPendingConnection()

    def read() -> None:
      f7.handle_command(bytes(sock.readAll()).decode(errors="replace").strip())

    sock.readyRead.connect(read)
    sock.disconnected.connect(sock.deleteLater)

  server.newConnection.connect(on_connection)

  if cmd:
    f7.handle_command(cmd)
  return app.exec()
