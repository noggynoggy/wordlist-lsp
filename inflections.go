// inflections: generate word forms from a hunspell .aff/.dic pair.
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type affixRule struct {
	strip string
	add   string
	cond  string         // raw .aff condition pattern
	cre   *regexp.Regexp // compiled cond (PFX: ^-anchored, SFX: $-anchored)
}

type flagRules struct {
	xprod bool // cross-product allowed (header field 3 = Y)
	rules []affixRule
}

func parseAffText(text string) (map[string]*flagRules, map[string]*flagRules) {
	pfx := map[string]*flagRules{}
	sfx := map[string]*flagRules{}
	for _, line := range strings.Split(text, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		p := strings.Fields(line)
		if len(p) == 0 || (p[0] != "PFX" && p[0] != "SFX") {
			continue
		}
		store := pfx
		if p[0] == "SFX" {
			store = sfx
		}
		if len(p) == 4 && (p[2] == "Y" || p[2] == "N" || p[2] == "y" || p[2] == "n") {
			if _, ok := store[p[1]]; !ok {
				store[p[1]] = &flagRules{xprod: strings.ToUpper(p[2]) == "Y"}
			}
		} else if len(p) >= 5 {
			if fr, ok := store[p[1]]; ok {
				fr.rules = append(fr.rules, affixRule{strip: p[2], add: p[3], cond: p[4]})
			}
		}
	}
	return pfx, sfx
}

func condRegex(cond string) string {
	runes := []rune(cond)
	var out strings.Builder
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == '[' {
			j := i + 1
			neg := ""
			if j < len(runes) && runes[j] == '^' {
				neg = "^"
				j++
			}
			var chars strings.Builder
			for j < len(runes) && runes[j] != ']' {
				if runes[j] == '\\' && j+1 < len(runes) {
					chars.WriteString(quoteClassMember(runes[j+1]))
					j += 2
					continue
				}
				chars.WriteString(quoteClassMember(runes[j]))
				j++
			}
			out.WriteString("[" + neg + chars.String() + "]")
			i = j // i++ then lands just past the ']'
			continue
		}
		if c == '.' {
			out.WriteString(".")
		} else {
			out.WriteString(quoteLiteralRune(c))
		}
	}
	return out.String()
}

func quoteLiteralRune(c rune) string {
	switch c {
	case '\\', '.', '+', '*', '?', '(', ')', '|', '[', ']', '{', '}', '^', '$':
		return "\\" + string(c)
	}
	return string(c)
}

func quoteClassMember(c rune) string {
	switch c {
	case '\\', ']', '^', '[', '-':
		return "\\" + string(c)
	}
	return string(c)
}

func hasPrefixRunes(word, prefix []rune) bool {
	if len(word) < len(prefix) {
		return false
	}
	for i := range prefix {
		if word[i] != prefix[i] {
			return false
		}
	}
	return true
}

func hasSuffixRunes(word, suffix []rune) bool {
	if len(word) < len(suffix) {
		return false
	}
	off := len(word) - len(suffix)
	for i := range suffix {
		if word[off+i] != suffix[i] {
			return false
		}
	}
	return true
}

func applyRule(word []rune, strip, add string, cre *regexp.Regexp, prefix bool) ([]rune, bool) {
	s := string(word)
	if prefix {
		if !cre.MatchString(s) {
			return nil, false
		}
		var stem []rune
		if strip != "0" {
			sr := []rune(strip)
			if len(word) <= len(sr) || !hasPrefixRunes(word, sr) {
				return nil, false
			}
			stem = word[len(sr):]
		} else {
			stem = word
		}
		if add != "0" {
			return append([]rune(add), stem...), true
		}
		return stem, true
	}
	if !cre.MatchString(s) {
		return nil, false
	}
	var stem []rune
	if strip != "0" {
		sr := []rune(strip)
		if len(word) <= len(sr) || !hasSuffixRunes(word, sr) {
			return nil, false
		}
		stem = word[:len(word)-len(sr)]
	} else {
		stem = word
	}
	if add != "0" {
		return append(append([]rune{}, stem...), []rune(add)...), true
	}
	return stem, true
}

func compileRules(rules []affixRule, prefix bool) []affixRule {
	out := make([]affixRule, 0, len(rules))
	for _, r := range rules {
		pat := condRegex(r.cond)
		if prefix {
			pat = "^(?:" + pat + ")"
		} else {
			pat = "(?:" + pat + ")$"
		}
		out = append(out, affixRule{strip: r.strip, add: r.add, cond: r.cond, cre: regexp.MustCompile(pat)})
	}
	return out
}

func inflections(args []string) int {
	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: wordlist-lsp inflections <aff> <dic>")
		return 2
	}
	affPath, dicPath := args[0], args[1]

	affData, err := os.ReadFile(affPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "aff:", err)
		return 1
	}
	affText := decodeFileBytes(affData, affPath)
	pfx, sfx := parseAffText(affText)

	dicText, err := readDecoded(dicPath, affPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dic:", err)
		return 1
	}
	dicLines := strings.Split(dicText, "\n")

	pc := map[string][]affixRule{}
	scRules := map[string][]affixRule{}
	pxp := map[string]bool{}
	sxp := map[string]bool{}
	for flag, fr := range pfx {
		pc[flag] = compileRules(fr.rules, true)
		pxp[flag] = fr.xprod
	}
	for flag, fr := range sfx {
		scRules[flag] = compileRules(fr.rules, false)
		sxp[flag] = fr.xprod
	}

	seen := map[string]bool{}
	out := bufio.NewWriter(os.Stdout)
	for i, raw := range dicLines {
		if i == 0 {
			continue // the .dic's first line is the entry count
		}
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		word, flags, _ := strings.Cut(line, "/")
		if word == "" {
			continue
		}
		wordR := []rune(word)
		var forms []string
		// Drop the base word, possessives ('), and flag/morph-tag leaks (/).
		keep := func(s string) bool {
			return s != word && !strings.Contains(s, "'") && !strings.Contains(s, "/")
		}
		for _, flagR := range flags {
			flag := string(flagR)
			for _, r := range scRules[flag] {
				if nw, ok := applyRule(wordR, r.strip, r.add, r.cre, false); ok {
					if s := string(nw); keep(s) {
						forms = append(forms, s)
					}
				}
			}
			for _, r := range pc[flag] {
				if nw, ok := applyRule(wordR, r.strip, r.add, r.cre, true); ok {
					if s := string(nw); keep(s) {
						forms = append(forms, s)
					}
				}
			}
			if pxp[flag] && sxp[flag] {
				for _, pr := range pc[flag] {
					for _, sr := range scRules[flag] {
						stemmed, ok := applyRule(wordR, sr.strip, sr.add, sr.cre, false)
						if !ok {
							continue
						}
						if string(stemmed) == word {
							continue
						}
						if nw, ok := applyRule(stemmed, pr.strip, pr.add, pr.cre, true); ok {
							if s := string(nw); keep(s) {
								forms = append(forms, s)
							}
						}
					}
				}
			}
		}
		for _, nw := range forms {
			if !seen[nw] {
				seen[nw] = true
				fmt.Fprintln(out, nw)
			}
		}
	}
	out.Flush()
	return 0
}
