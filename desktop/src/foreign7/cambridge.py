"""Cambridge Dictionary scraper.

Fetches English (learner's) definitions and English–Turkish translations
from dictionary.cambridge.org. Cambridge has no public API, so this parses
the HTML; if the site layout changes, this is the file to fix.
"""

from __future__ import annotations

import re
from dataclasses import asdict, dataclass, field
from urllib.parse import quote, urljoin

import requests
from bs4 import BeautifulSoup, Tag

BASE = "https://dictionary.cambridge.org"
USER_AGENT = "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0"
MAX_EXAMPLES = 3
# Preferred English dictionaries, in order: Advanced Learner's, Academic (US), Business.
EN_DICT_ORDER = ("cald4", "cacd", "cbed")

try:
  import lxml  # noqa: F401

  _PARSER = "lxml"
except ImportError:  # html.parser is slower but always available
  _PARSER = "html.parser"


class LookupError_(Exception):
  """Network or parsing failure (not 'word not found')."""


@dataclass
class Sense:
  definition: str
  level: str = ""  # CEFR: A1..C2
  guideword: str = ""  # e.g. FORCE, FEELING
  grammar: str = ""  # e.g. [T], [C], [U]
  labels: list[str] = field(default_factory=list)  # formal, informal, ...
  phrase: str = ""  # set when the sense belongs to a phrase ("be overwhelmed")
  examples: list[str] = field(default_factory=list)


@dataclass
class Entry:
  headword: str
  pos: str = ""  # part of speech: verb, noun, phrasal verb, ...
  grammar: str = ""
  uk_ipa: str = ""
  us_ipa: str = ""
  uk_audio: str = ""
  us_audio: str = ""
  senses: list[Sense] = field(default_factory=list)


@dataclass
class Translation:
  definition: str  # short English definition from the bilingual dictionary
  turkish: str
  pos: str = ""


@dataclass
class Result:
  query: str
  found: bool
  url: str = ""
  headword: str = ""
  entries: list[Entry] = field(default_factory=list)
  suggestions: list[str] = field(default_factory=list)
  turkish: list[Translation] = field(default_factory=list)

  @property
  def levels(self) -> list[str]:
    found = {s.level for e in self.entries for s in e.senses if s.level}
    return sorted(found)

  def to_dict(self) -> dict:
    return asdict(self)

  @classmethod
  def from_dict(cls, d: dict) -> Result:
    entries = [
      Entry(**{**e, "senses": [Sense(**s) for s in e.get("senses", [])]})
      for e in d.get("entries", [])
    ]
    turkish = [Translation(**t) for t in d.get("turkish", [])]
    return cls(**{**d, "entries": entries, "turkish": turkish})


# ---------------------------------------------------------------- helpers


def _text(node: Tag | None, sep: str = " ") -> str:
  if node is None:
    return ""
  return re.sub(r"\s+", " ", node.get_text(sep)).strip()


def _inline(node: Tag | None) -> str:
  """Text of a run of inline markup (definitions, examples): no extra spaces."""
  return _clean_def(_text(node, ""))


def _clean_def(s: str) -> str:
  s = re.sub(r"\s+([,.;:!?)])", r"\1", s)
  s = re.sub(r"\(\s+", "(", s)
  return s.rstrip(" :").strip()


def _clean_gram(s: str) -> str:
  s = re.sub(r"\s+", " ", s or "").strip()
  return re.sub(r"\[\s*", "[", re.sub(r"\s*\]", "]", s))


def _audio(node: Tag | None) -> str:
  if node is None:
    return ""
  src = node.select_one('source[type="audio/mpeg"]')
  return urljoin(BASE, src["src"]) if src and src.get("src") else ""


def _session() -> requests.Session:
  s = requests.Session()
  s.headers.update({"User-Agent": USER_AGENT, "Accept-Language": "en"})
  return s


def _fetch(session: requests.Session, dataset: str, word: str) -> tuple[str, str]:
  url = f"{BASE}/search/direct/?datasetsearch={dataset}&q={quote(word)}"
  try:
    r = session.get(url, timeout=12)
    r.raise_for_status()
  except requests.RequestException as e:
    raise LookupError_(f"Could not reach Cambridge: {e}") from e
  return r.url, r.text


# ---------------------------------------------------------------- English


def _parse_entry(el: Tag) -> Entry | None:
  hw = el.select_one(".di-title .headword, .di-title .hw, .di-title")
  entry = Entry(headword=_text(hw))

  header = el.select_one(".pos-header, .dpos-h")
  scope = header if header is not None else el
  entry.pos = _text(scope.select_one(".dpos"))
  entry.grammar = _clean_gram(_text(scope.select_one(".posgram .gram, .dgram")))
  uk = scope.select_one(".uk.dpron-i")
  us = scope.select_one(".us.dpron-i")
  entry.uk_ipa = _text(uk.select_one(".ipa")) if uk else ""
  entry.us_ipa = _text(us.select_one(".ipa")) if us else ""
  entry.uk_audio = _audio(uk)
  entry.us_audio = _audio(us)

  for block in el.select(".def-block"):
    head = block.select_one(".ddef_h")
    sense = Sense(definition=_inline(block.select_one(".def")))
    if not sense.definition:
      continue
    if head is not None:
      lvl = head.select_one(".epp-xref")
      sense.level = _text(lvl)
      sense.grammar = _clean_gram(_text(head.select_one(".gram")))
      labels = (_text(x) for x in head.select(".lab, .usage, .region, .var"))
      sense.labels = [x for x in dict.fromkeys(labels) if x and x not in sense.definition]
    dsense = block.find_parent(class_="dsense")
    if dsense is not None:
      gw = dsense.select_one(".dsense_gw span, .guideword span")
      sense.guideword = _text(gw)
      if not sense.level:
        sense.level = _text(dsense.select_one(".dsense_h .epp-xref"))
    phrase_block = block.find_parent(class_="phrase-block")
    if phrase_block is not None:
      sense.phrase = _text(phrase_block.select_one(".phrase-title"))
    body = block.select_one(".def-body")
    if body is not None:
      for eg in body.select(".examp .eg"):
        t = _inline(eg)
        if t:
          sense.examples.append(t)
        if len(sense.examples) >= MAX_EXAMPLES:
          break
    entry.senses.append(sense)

  return entry if entry.senses else None


def parse_english(html: str, query: str, url: str) -> Result:
  soup = BeautifulSoup(html, _PARSER)
  result = Result(query=query, found=False, url=url)

  if "/spellcheck/" in url:
    result.suggestions = [_text(a) for a in soup.select("ul.hul-u li.lbt a")][:12]
    return result

  dicts = {d.get("data-id"): d for d in soup.select(".pr.dictionary")}
  dictionary = next((dicts[k] for k in EN_DICT_ORDER if k in dicts), None)
  if dictionary is None:
    return result

  for el in dictionary.select(".entry-body__el"):
    entry = _parse_entry(el)
    if entry:
      result.entries.append(entry)

  result.found = bool(result.entries)
  if result.found:
    result.headword = result.entries[0].headword or query
  return result


# ---------------------------------------------------------------- Turkish


def parse_turkish(html: str, url: str) -> list[Translation]:
  if "/spellcheck/" in url:
    return []
  soup = BeautifulSoup(html, _PARSER)
  dictionary = soup.select_one('.pr.dictionary[data-id="cldtr"]') or soup.select_one(
    ".pr.dictionary"
  )
  if dictionary is None:
    return []
  out: list[Translation] = []
  for el in dictionary.select(".entry-body__el"):
    pos = _text(el.select_one(".dpos"))
    for block in el.select(".def-block"):
      body = block.select_one(".def-body")
      trans = body.find(class_="trans", recursive=False) if body else None
      if trans is None:
        continue
      out.append(
        Translation(
          definition=_inline(block.select_one(".def")),
          turkish=_text(trans),
          pos=pos,
        )
      )
  return out


# ---------------------------------------------------------------- public API


def lookup(word: str) -> Result:
  """Look a word up in both dictionaries. Raises LookupError_ on network errors."""
  from concurrent.futures import ThreadPoolExecutor

  session = _session()
  with ThreadPoolExecutor(max_workers=2) as pool:
    en_future = pool.submit(_fetch, session, "english", word)
    tr_future = pool.submit(_fetch, session, "english-turkish", word)
    en_url, en_html = en_future.result()
    result = parse_english(en_html, word, en_url)
    try:
      tr_url, tr_html = tr_future.result()
      result.turkish = parse_turkish(tr_html, tr_url)
    except LookupError_:
      result.turkish = []
  return result


INFLECTION_RE = re.compile(
  r"^(?:the\s+)?(?:past simple|past participle|past simple and past participle|"
  r"present participle|plural|comparative|superlative|third person singular)"
  r"(?:\s+\w+)*\s+of\s+([a-z][a-z' -]*)$",
  re.I,
)


def base_form(result: Result) -> str | None:
  """'past simple of run' -> 'run' so the UI can offer a jump to the base word."""
  for e in result.entries:
    for s in e.senses:
      m = INFLECTION_RE.match(s.definition)
      if m:
        return m.group(1).strip()
  return None
