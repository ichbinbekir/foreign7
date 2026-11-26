"""SQLite storage for saved words."""

from __future__ import annotations

import json
import sqlite3
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path

from .cambridge import Result

DATA_DIR = Path.home() / ".local" / "share" / "foreign7"
DB_PATH = DATA_DIR / "foreign7.db"

SCHEMA = """
CREATE TABLE IF NOT EXISTS words (
    id          INTEGER PRIMARY KEY,
    word        TEXT NOT NULL UNIQUE,   -- normalized query as looked up
    headword    TEXT NOT NULL,
    levels      TEXT NOT NULL DEFAULT '',
    data        TEXT NOT NULL,          -- cambridge.Result as JSON
    lookups     INTEGER NOT NULL DEFAULT 1,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS words_created ON words(created_at);
"""


@dataclass
class SavedWord:
  id: int
  word: str
  headword: str
  levels: str
  lookups: int
  created_at: str


def _now() -> str:
  return datetime.now().isoformat(timespec="seconds")


class Database:
  def __init__(self, path: Path = DB_PATH):
    path.parent.mkdir(parents=True, exist_ok=True)
    self.conn = sqlite3.connect(path)
    self.conn.row_factory = sqlite3.Row
    self.conn.executescript(SCHEMA)

  def save(self, result: Result) -> int:
    """Insert or refresh a word; a repeat lookup bumps `lookups`."""
    now = _now()
    data = json.dumps(result.to_dict(), ensure_ascii=False)
    levels = " ".join(result.levels)
    with self.conn:
      self.conn.execute(
        """INSERT INTO words (word, headword, levels, data, created_at, updated_at)
                   VALUES (?, ?, ?, ?, ?, ?)
                   ON CONFLICT(word) DO UPDATE SET
                       headword = excluded.headword, levels = excluded.levels,
                       data = excluded.data, lookups = lookups + 1,
                       updated_at = excluded.updated_at""",
        (result.query, result.headword, levels, data, now, now),
      )
    return self.conn.execute("SELECT id FROM words WHERE word = ?", (result.query,)).fetchone()[0]

  def get(self, word: str) -> Result | None:
    row = self.conn.execute("SELECT data FROM words WHERE word = ?", (word,)).fetchone()
    return Result.from_dict(json.loads(row["data"])) if row else None

  def info(self, word: str) -> SavedWord | None:
    row = self.conn.execute(
      "SELECT id, word, headword, levels, lookups, created_at FROM words WHERE word = ?",
      (word,),
    ).fetchone()
    return SavedWord(**dict(row)) if row else None

  def list(self, filter_text: str = "") -> list[SavedWord]:
    q = "SELECT id, word, headword, levels, lookups, created_at FROM words"
    args: tuple = ()
    if filter_text:
      q += " WHERE word LIKE ? OR headword LIKE ?"
      args = (f"%{filter_text}%",) * 2
    q += " ORDER BY created_at DESC, id DESC"
    return [SavedWord(**dict(r)) for r in self.conn.execute(q, args)]

  def delete(self, word: str) -> None:
    with self.conn:
      self.conn.execute("DELETE FROM words WHERE word = ?", (word,))
