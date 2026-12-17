#!/usr/bin/env python3
"""Minimal stdlib-only LSP server: ranked wordlist completion for wordaid.

Reads a TSV built by merge-wordlist.py (`lower<TAB>word<TAB>rank`, sorted by
`lower`) and answers textDocument/completion with the best-ranked words
having the typed prefix. No spell checking, no network — prefix bisect only.

The wordlist (~0.5M rows) loads in a background thread so the client's
initialize request never blocks; completions arrive empty until it is ready.

Positions follow the LSP spec: (line, character) in UTF-16 code units.
The wordlist is assumed immutable for the server's lifetime.
"""
import bisect
import json
import re
import sys
import threading

MAX_ITEMS = 10       # completions advertised per request
# Prefix hits are scanned in alphabetical order, so a low cap starves
# late-alphabet words (`why` sits past 300 hits under `wh`). 10k covers
# every realistic 2-letter prefix (largest: "de" ~8.8k) in ~7ms; 1-letter
# prefixes hit the cap but still rank-sort their first 10k.
SCAN_LIMIT = 10000
MIN_PREFIX = 1

WORD_RE = re.compile(r"[\w'-]+")  # Python \w covers German umlauts etc.


def utf16_len(text):
  """UTF-16 code-unit length of a Python string."""
  return len(text) + sum(1 for ch in text if ord(ch) > 0xFFFF)


def to_utf16_col(line, char):
  """Convert a UTF-16 column to a Python index (position *after* char units)."""
  if char <= 0:
    return 0
  units = 0
  for i, ch in enumerate(line):
    units += 1 if ord(ch) <= 0xFFFF else 2
    if units >= char:
      return i + 1
  return len(line)


class Document:
  """Per-URI line buffer with incremental didChange support."""

  def __init__(self, text):
    self.lines = text.split("\n")

  def line(self, n):
    if 0 <= n < len(self.lines):
      return self.lines[n]
    return ""

  def apply_change(self, change):
    rng = change["range"]
    start_line, end_line = rng["start"]["line"], rng["end"]["line"]
    if start_line >= len(self.lines) or end_line > len(self.lines) + 1:
      return  # out of range: ignore rather than corrupt the buffer
    text = change.get("text")
    if text is None:
      text = ""  # delete (some clients send rangeLength instead of text)
    new_lines = text.split("\n")
    s_col = to_utf16_col(self.lines[start_line], rng["start"]["character"])
    e_col = to_utf16_col(self.lines[end_line], rng["end"]["character"])
    prefix = self.lines[start_line][:s_col]
    suffix = self.lines[end_line][e_col:]
    if len(new_lines) == 1:
      self.lines[start_line:end_line + 1] = [prefix + new_lines[0] + suffix]
    else:
      head = prefix + new_lines[0]
      tail = new_lines[-1] + suffix
      self.lines[start_line:end_line + 1] = [head] + new_lines[1:-1] + [tail]

  def word_at(self, line_no, char):
    line = self.line(line_no)
    col = to_utf16_col(line, char)
    matches = list(WORD_RE.finditer(line[:col]))
    if not matches:
      return ""
    m = matches[-1]
    if m.end() == col or line[m.end():m.end() + 1] in ("", " "):
      return m.group(0)
    return ""


class Server:

  def __init__(self, wordlist_path, hide_exact):
    self.docs = {}
    self.lock = threading.Lock()
    self.ready = threading.Event()
    self.hide_exact = hide_exact
    self.low = []   # parallel arrays, both sorted by lowercase form
    self.word = []
    self.rank = []
    threading.Thread(target=self._load, args=(wordlist_path,),
                     daemon=True).start()

  def _load(self, path):
    try:
      with open(path, encoding="utf-8") as f:
        low, word, rank = [], [], []
        for line in f:
          parts = line.rstrip("\n").split("\t", 2)
          if len(parts) != 3:
            continue
          low.append(parts[0])
          word.append(parts[1])
          rank.append(int(parts[2]))
      with self.lock:
        self.low, self.word, self.rank = low, word, rank
      self.ready.set()
    except Exception:
      pass  # stay not-ready; completions just return nothing

  def completions(self, uri, line_no, char):
    if not self.ready.is_set():
      return []
    with self.lock:
      doc = self.docs.get(uri)
      if doc is None:
        return []
      prefix = doc.word_at(line_no, char).lower()
      if len(prefix) < MIN_PREFIX:
        return []
      lo = self.low
      i = bisect.bisect_left(lo, prefix)
      hits = []
      n = 0
      while i < len(lo) and n < SCAN_LIMIT and lo[i].startswith(prefix):
        # Exact matches: normally included on purpose (selecting the word you
        # typed is a no-op completion). With --hide-exact (wordaid's
        # lsp.hideExactMatch, default) they're dropped instead — a fully
        # typed word never appears in the dropdown.
        if not (self.hide_exact and self.word[i].lower() == prefix):
          hits.append((self.rank[i], self.word[i]))
        i += 1
        n += 1
    hits.sort()
    items = []
    for r, w in hits[:MAX_ITEMS]:
      items.append({
        "label": w,
        "kind": 1,  # Text
        "sortText": f"{r:09d}",
        "filterText": w.lower(),
      })
    return items

  def handle(self, msg):
    method = msg.get("method")
    params = msg.get("params", {})
    if method == "initialize":
      return {"capabilities": {
        # Required: helix drops every textDocument/didChange when the server
        # omits textDocumentSync (helix-lsp/src/client.rs early-returns).
        # FULL sync sends whole-document text — cheap for our tiny buffers
        # and avoids incremental-range encoding pitfalls.
        "textDocumentSync": 1,
        "completionProvider": {
          # Letters only — never whitespace: a space trigger would pop the
          # menu on every word boundary. Auto-trigger (word chars, both
          # cases) covers the rest.
          "triggerChars": list("abcdefghijklmnopqrstuvwxyzäöüß"),
          "resolveProvider": False,
        },
      }}
    if method == "initialized":
      return None
    if method == "shutdown":
      return None
    if method == "exit":
      sys.exit(0)
    if method == "textDocument/didOpen":
      d = params["textDocument"]
      with self.lock:
        self.docs[d["uri"]] = Document(d["text"])
      return None
    if method == "textDocument/didChange":
      with self.lock:
        doc = self.docs.get(params["textDocument"]["uri"])
        if doc is not None:
          for change in params.get("contentChanges", []):
            if change.get("range") is None:
              # FULL sync: whole-document replacement
              doc.lines = change.get("text", "").split("\n")
            else:
              doc.apply_change(change)
      return None
    if method == "textDocument/didClose":
      with self.lock:
        self.docs.pop(params["textDocument"]["uri"], None)
      return None
    if method == "textDocument/completion":
      # isIncomplete: True is load-bearing for helix: while the menu is open
      # it only re-requests from providers that advertise incomplete lists
      # (request_incomplete_completion_list skips the rest) and drops any
      # response arriving while a menu is already open. With False the menu
      # stays frozen on the first keystroke's items until fuzzy filtering
      # kills them all — stale suggestions like `their` while typing `thi`.
      return {"isIncomplete": True,
              "items": self.completions(params["textDocument"]["uri"],
                                        params["position"]["line"],
                                        params["position"]["character"])}
    if method.startswith("textDocument/") or method == "workspace/didChangeConfiguration":
      return None
    return None


def main():
  args = [a for a in sys.argv[1:] if not a.startswith("--")]
  hide_exact = "--hide-exact" in sys.argv[1:]
  if len(args) != 1:
    sys.exit("usage: server.py <wordlist.tsv> [--hide-exact]")
  server = Server(args[0], hide_exact)
  stdin = sys.stdin.buffer
  stdout = sys.stdout.buffer
  while True:
    header = b""
    while True:
      byte = stdin.read(1)
      if not byte:
        return
      header += byte
      if header.endswith(b"\r\n\r\n") or header.endswith(b"\n\n"):
        break
    length = 0
    for part in header.split(b"\r\n"):
      if part.lower().startswith(b"content-length:"):
        length = int(part.split(b":", 1)[1].strip())
        break
    body = stdin.read(length)
    try:
      msg = json.loads(body.decode("utf-8"))
    except (ValueError, UnicodeDecodeError):
      continue
    result = server.handle(msg)
    if result is not None or msg.get("id") is not None:
      payload = json.dumps({
        "jsonrpc": "2.0",
        "id": msg.get("id"),
        "result": result,
      }).encode("utf-8")
      stdout.write(b"Content-Length: " + str(len(payload)).encode()
                   + b"\r\n\r\n" + payload)
      stdout.flush()


if __name__ == "__main__":
  main()
