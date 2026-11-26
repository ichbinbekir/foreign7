"""Main window: search box, saved-word list, word card."""

from __future__ import annotations

from datetime import date, datetime

from PySide6.QtCore import QSettings, Qt, Signal
from PySide6.QtGui import QAction, QCloseEvent, QIcon, QKeySequence, QShortcut
from PySide6.QtWidgets import (
  QAbstractItemView,
  QHeaderView,
  QLineEdit,
  QMainWindow,
  QMenu,
  QMessageBox,
  QSplitter,
  QTreeWidget,
  QTreeWidgetItem,
  QVBoxLayout,
  QWidget,
)

from ..db import SavedWord
from .word_view import WordView

WORD_ROLE = Qt.ItemDataRole.UserRole


def _friendly_date(iso: str) -> str:
  try:
    d = datetime.fromisoformat(iso).date()
  except ValueError:
    return ""
  delta = (date.today() - d).days
  if delta == 0:
    return "today"
  if delta == 1:
    return "yesterday"
  if delta < 7:
    return f"{delta} days ago"
  return d.strftime("%d.%m.%Y")


class MainWindow(QMainWindow):
  lookupRequested = Signal(str)  # user typed / clicked a word
  openRequested = Signal(str)  # user picked a saved word in the list
  deleteRequested = Signal(str)
  refreshRequested = Signal(str)  # re-fetch a saved word from Cambridge
  filterChanged = Signal(str)
  quitRequested = Signal()

  def __init__(self, shortcut_text: str = "Meta+S"):
    super().__init__()
    self.setWindowTitle("Foreign7")
    self._shortcut_text = shortcut_text

    central = QWidget()
    lay = QVBoxLayout(central)
    lay.setContentsMargins(8, 8, 8, 0)
    lay.setSpacing(6)

    self.search = QLineEdit()
    self.search.setPlaceholderText("Type a word and press Enter  —  or filter saved words")
    self.search.setClearButtonEnabled(True)
    icon = QIcon.fromTheme("search")
    if not icon.isNull():
      self.search.addAction(icon, QLineEdit.ActionPosition.LeadingPosition)
    self.search.returnPressed.connect(self._on_return)
    self.search.textChanged.connect(self.filterChanged)
    lay.addWidget(self.search)

    self.list = QTreeWidget()
    self.list.setHeaderLabels(["Word", "Level", "Added"])
    self.list.setRootIsDecorated(False)
    self.list.setUniformRowHeights(True)
    self.list.setAlternatingRowColors(True)
    self.list.setSelectionMode(QAbstractItemView.SelectionMode.SingleSelection)
    hdr = self.list.header()
    hdr.setStretchLastSection(False)
    hdr.setSectionResizeMode(0, QHeaderView.ResizeMode.Stretch)
    hdr.setSectionResizeMode(1, QHeaderView.ResizeMode.ResizeToContents)
    hdr.setSectionResizeMode(2, QHeaderView.ResizeMode.ResizeToContents)
    self.list.currentItemChanged.connect(self._on_current)
    self.list.setContextMenuPolicy(Qt.ContextMenuPolicy.CustomContextMenu)
    self.list.customContextMenuRequested.connect(self._context_menu)

    self.view = WordView()
    self.view.lookupRequested.connect(self.lookupRequested)
    self.view.message.connect(lambda m: self.statusBar().showMessage(m, 5000))

    self.splitter = QSplitter()
    self.splitter.addWidget(self.list)
    self.splitter.addWidget(self.view)
    self.splitter.setStretchFactor(1, 1)
    self.splitter.setSizes([280, 620])
    lay.addWidget(self.splitter, 1)
    self.setCentralWidget(central)

    self._count_label_text = ""
    self.show_hint()

    QShortcut(QKeySequence("Ctrl+L"), self, self.focus_search)
    QShortcut(QKeySequence.StandardKey.Find, self, self.focus_search)
    QShortcut(QKeySequence("Escape"), self, self._escape)
    QShortcut(QKeySequence.StandardKey.Delete, self.list, self._delete_current)
    quit_action = QAction("Quit", self)
    quit_action.setShortcut(QKeySequence("Ctrl+Q"))
    quit_action.triggered.connect(self.quitRequested)
    self.addAction(quit_action)

    self._settings = QSettings("foreign7", "foreign7")
    geo = self._settings.value("geometry")
    if geo is not None:
      self.restoreGeometry(geo)
    else:
      self.resize(980, 700)
    split = self._settings.value("splitter")
    if split is not None:
      self.splitter.restoreState(split)

  # ------------------------------------------------------------ list

  def set_words(self, words: list[SavedWord], select: str | None = None) -> None:
    current = select or self.current_word()
    self.list.blockSignals(True)
    self.list.clear()
    target = None
    for w in words:
      item = QTreeWidgetItem(
        [w.headword if w.headword == w.word else w.word, w.levels, _friendly_date(w.created_at)]
      )
      item.setData(0, WORD_ROLE, w.word)
      item.setToolTip(0, f"{w.word} — looked up {w.lookups} times" if w.lookups > 1 else w.word)
      self.list.addTopLevelItem(item)
      if w.word == current:
        target = item
    if target is not None:
      self.list.setCurrentItem(target)
      self.list.scrollToItem(target)
    self.list.blockSignals(False)
    self._count_label_text = f"{len(words)} words"
    self.show_hint()

  def current_word(self) -> str | None:
    item = self.list.currentItem()
    return item.data(0, WORD_ROLE) if item else None

  def _on_current(self, item: QTreeWidgetItem | None, _prev) -> None:
    if item is not None:
      self.openRequested.emit(item.data(0, WORD_ROLE))

  def _context_menu(self, pos) -> None:
    item = self.list.itemAt(pos)
    if item is None:
      return
    menu = QMenu(self)
    refresh = menu.addAction(QIcon.fromTheme("view-refresh"), "Refresh from Cambridge")
    delete = menu.addAction(QIcon.fromTheme("edit-delete"), "Delete")
    chosen = menu.exec(self.list.viewport().mapToGlobal(pos))
    word = item.data(0, WORD_ROLE)
    if chosen is delete:
      self._confirm_delete(word)
    elif chosen is refresh:
      self.refreshRequested.emit(word)

  def _delete_current(self) -> None:
    word = self.current_word()
    if word:
      self._confirm_delete(word)

  def _confirm_delete(self, word: str) -> None:
    if (
      QMessageBox.question(self, "Foreign7", f"Delete “{word}”?") == QMessageBox.StandardButton.Yes
    ):
      self.deleteRequested.emit(word)

  # ------------------------------------------------------------ misc

  def show_hint(self) -> None:
    tail = f"  ·  {self._count_label_text}" if self._count_label_text else ""
    self.statusBar().showMessage(
      f"{self._shortcut_text}: look up selection  ·  "
      f"Closing keeps it running in the background, Ctrl+Q quits{tail}"
    )

  def focus_search(self) -> None:
    self.search.setFocus()
    self.search.selectAll()

  def _on_return(self) -> None:
    text = self.search.text().strip()
    if text:
      self.lookupRequested.emit(text)

  def _escape(self) -> None:
    if self.search.hasFocus() and self.search.text():
      self.search.clear()
    else:
      self.close()

  def bring_to_front(self) -> None:
    if self.isVisible() and self.isActiveWindow():
      return
    # On Wayland an already-mapped window can't steal focus; remapping it can.
    if self.isVisible():
      self.hide()
    self.show()
    self.raise_()
    self.activateWindow()

  def closeEvent(self, event: QCloseEvent) -> None:
    self._settings.setValue("geometry", self.saveGeometry())
    self._settings.setValue("splitter", self.splitter.saveState())
    event.ignore()
    self.hide()
