#!/usr/bin/env python3
"""Generate English inflected/derived forms from a hunspell .aff/.dic pair.

Reads the affix file and dictionary, applies each entry's affix flags to
generate new word forms: single prefixes and single suffixes per base word,
plus prefix+suffix cross products where both rules allow it (header field 3
= Y). Condition patterns are matched forward (as written in the .aff)
against the word start (PFX) or end (SFX), including the characters the
rule strips. Compound rules and REP lines are ignored; only single-character
ASCII flags are supported (en_US-large has no FLAG long).

Usage: gen-inflections.py <aff-file> <dic-file>   → words on stdout
"""
import re
import sys


def parse_aff(path):
    """Return (pfx, sfx): flag → [xprod_allowed, [(strip, add, cond), ...]]."""
    pfx, sfx = {}, {}
    with open(path, encoding="utf-8") as f:
        for line in f:
            line = line.split("#", 1)[0].strip()
            if not line:
                continue
            p = line.split()
            if p[0] not in ("PFX", "SFX"):
                continue
            store = pfx if p[0] == "PFX" else sfx
            if len(p) == 4 and p[2] in ("Y", "N", "y", "n"):
                # header: TYPE flag cross-product count
                store.setdefault(p[1], [p[2].upper() == "Y", []])
            elif len(p) >= 5:
                # rule: TYPE flag strip add condition [morph...]
                flag, strip, add, cond = p[1], p[2], p[3], p[4]
                if flag in store:
                    store[flag][1].append((strip, add, cond))
    return pfx, sfx


def cond_regex(cond):
    """Translate an .aff condition pattern to a regex.

    `.` matches anything; `[...]` becomes a character class (with optional
    leading ^ negation); everything else is literal. en_US has no ranges
    inside classes, so members are treated as literals.
    """
    out, i, n = [], 0, len(cond)
    while i < n:
        c = cond[i]
        if c == "[":
            j = i + 1
            neg = ""
            if j < n and cond[j] == "^":
                neg = "^"
                j += 1
            chars = ""
            while j < n and cond[j] != "]":
                if cond[j] == "\\" and j + 1 < n:
                    chars += re.escape(cond[j + 1])
                    j += 2
                    continue
                chars += re.escape(cond[j])
                j += 1
            out.append("[" + neg + chars + "]")
            i = j + 1
            continue  # class already consumed; do not double-increment
        else:
            out.append("." if c == "." else re.escape(c))
        i += 1
    return "".join(out)


def apply_rule(word, strip, add, cre, *, prefix):
    """Apply one affix rule; return the new word or None if it does not match.

    `cre` is a precompiled pattern: for PFX it is anchored at the word start
    (use .match); for SFX the end anchor (\\Z) is baked in (use .search).
    """
    if prefix:
        if not cre.match(word):
            return None
        if strip != "0":
            if len(word) <= len(strip) or not word.startswith(strip):
                return None
            stem = word[len(strip):]
        else:
            stem = word
        return add + stem if add != "0" else stem
    else:
        # condition is anchored at the end of the word, including strip chars
        if not cre.search(word):
            return None
        if strip != "0":
            if len(word) <= len(strip) or not word.endswith(strip):
                return None
            stem = word[:-len(strip)]
        else:
            stem = word
        return stem + add if add != "0" else stem


def main():
    if len(sys.argv) != 3:
        sys.exit("usage: gen-inflections.py <aff> <dic>")
    aff_path, dic_path = sys.argv[1], sys.argv[2]
    pfx, sfx = parse_aff(aff_path)

    # precompile conditions; SFX patterns carry the end anchor (\Z)
    pc = {f: [(s, a, re.compile(cond_regex(c))) for (s, a, c) in rules]
          for f, (xp, rules) in pfx.items()}
    sc = {f: [(s, a, re.compile(cond_regex(c) + r"\Z")) for (s, a, c) in rules]
          for f, (xp, rules) in sfx.items()}
    pxp = {f: xp for f, (xp, _) in pfx.items()}
    sxp = {f: xp for f, (xp, _) in sfx.items()}

    seen = set()
    out = sys.stdout
    with open(dic_path, encoding="utf-8", errors="replace") as f:
        f.readline()  # entry count
        for line in f:
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            word, _, flags = line.partition("/")
            if not word:
                continue
            for flag in flags:
                if len(flag) != 1:
                    continue  # FLAG long unsupported; en_US has none
                forms = []
                for strip, add, cre in sc.get(flag, ()):
                    nw = apply_rule(word, strip, add, cre, prefix=False)
                    if nw and nw != word:
                        forms.append(nw)
                for strip, add, cre in pc.get(flag, ()):
                    nw = apply_rule(word, strip, add, cre, prefix=True)
                    if nw and nw != word:
                        forms.append(nw)
                # cross product: prefix + suffix on the same base
                if pxp.get(flag) and sxp.get(flag):
                    for ps, pa, pcre in pc.get(flag, ()):
                        for ss, sa, sre in sc.get(flag, ()):
                            stemmed = apply_rule(word, ss, sa, sre, prefix=False)
                            if not stemmed or stemmed == word:
                                continue
                            nw = apply_rule(stemmed, ps, pa, pcre, prefix=True)
                            if nw and nw != word:
                                forms.append(nw)
                for nw in forms:
                    if nw not in seen:
                        seen.add(nw)
                        out.write(nw + "\n")


if __name__ == "__main__":
    main()
