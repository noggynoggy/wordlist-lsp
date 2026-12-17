#!/usr/bin/env python3
"""Build the ranked wordlist TSV for the wordaid prediction server.

Sources, in rank order (most frequent first):
  0. Word-frequency lists (hermitdave/FrequencyWords, OpenSubtitles-based):
     English en_50k then German de_50k, each already sorted by descending
     frequency. Real per-word ranking lives here — SCOWL bands alone are
     only frequency *tiers* with alphabetical order inside each tier, which
     put `wheel` above `why`.
  1. SCOWL frequency bands english-words.<band> not covered by (0),
     concatenated low-band-first.
  2. Generated English inflections (gen-inflections.py output), minus
     apostrophe forms: M-flag possessives ("word's") are noise for
     prediction and SCOWL already covers the common contractions/possessives.
  3. German base words from de_DE.dic (flags stripped, alphabetic, >= 2
     chars) not covered by (0).

Dedup is case-insensitive, keeping the first (highest-ranked) spelling.
Output: TSV `lower<TAB>word<TAB>rank`, sorted by `lower` for bisect lookups.
Rank is the 0-based first-seen index; the server orders prefix results by it.

Usage: merge-wordlist.py <scowl-dir> <inflections.txt> <de_DE.dic> <en-freq.txt> <de-freq.txt> [--languages=en,de] > wordlist.tsv

--languages picks which language sources to include (wired from the
wordaid.languages nix option); both are included by default. The arguments
for a skipped language are still required (paths stay valid), only the
sources are left out.
"""
import re
import sys

BANDS = (10, 20, 35, 40, 50, 55, 60, 70, 80, 95)

# Frequency-list entries may contain digits/punctuation noise; keep only
# letter-ish tokens (incl. umlauts, ß, apostrophes, hyphens).
FREQ_WORD_RE = re.compile(r"[\wäöüßÄÖÜẞ'’-]+\Z")


def main():
    positional = [a for a in sys.argv[1:] if not a.startswith("--languages=")]
    flags = [a[len("--languages="):] for a in sys.argv[1:] if a.startswith("--languages=")]
    languages = set(flags[0].split(",")) if flags else {"en", "de"}
    if len(positional) != 5:
        sys.exit("usage: merge-wordlist.py <scowl-dir> <inflections> <de-dic> "
                 "<en-freq> <de-freq> [--languages=en,de]")
    scowl_dir, inflect_path, de_dic, en_freq, de_freq = positional

    seen = set()
    rows = []

    def add(word):
        word = word.strip()
        if not word:
            return
        lower = word.lower()
        if not lower or lower in seen:
            return
        seen.add(lower)
        rows.append((lower, word, len(seen) - 1))

    def add_freq(path):
        # Lines are `word frequency`, pre-sorted by descending frequency.
        with open(path, encoding="utf-8") as f:
            for line in f:
                word = line.rsplit(" ", 1)[0]
                if word and FREQ_WORD_RE.match(word):
                    add(word)

    # 0. real word frequencies: English first, then German
    if "en" in languages:
        add_freq(en_freq)
    if "de" in languages:
        add_freq(de_freq)

    if "en" in languages:
        # 1. SCOWL bands (ISO-8859-1), frequency-ranked
        for band in BANDS:
            with open(f"{scowl_dir}/english-words.{band}", encoding="iso-8859-1") as f:
                for line in f:
                    add(line)

        # 2. generated English inflections (UTF-8); skip apostrophe forms
        with open(inflect_path, encoding="utf-8") as f:
            for line in f:
                word = line.strip()
                if word and "'" not in word:
                    add(word)

    if "de" in languages:
        # 3. German base words (ISO-8859-1): strip flags, alphabetic only, >= 2 chars
        with open(de_dic, encoding="iso-8859-1", errors="replace") as f:
            f.readline()  # entry count
            for line in f:
                word = line.partition("/")[0].strip()
                if len(word) >= 2 and word.isalpha():
                    add(word)

    rows.sort(key=lambda r: r[0])
    write = sys.stdout.write
    for lower, word, rank in rows:
        write(f"{lower}\t{word}\t{rank}\n")


if __name__ == "__main__":
    main()
