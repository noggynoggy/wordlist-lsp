// build: merge word sources into a ranked wordlist TSV.
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var bands = []int{10, 20, 35, 40, 50, 55, 60, 70, 80, 95}

var freqWordRe = regexp.MustCompile(`^[\p{L}\p{N}_'’-]+$`)

func allLetters(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

type row struct {
	lower string
	word  string
	rank  int
	lang  string
}

type entry struct {
	word string
	lang string
	rank int
}

type builder struct {
	seen map[string]*entry
}

func (b *builder) add(word, lang string, rank int) {
	// First spelling wins; later sources may only improve the rank.
	word = strings.TrimSpace(word)
	if word == "" {
		return
	}
	lower := pyLower(word)
	if lower == "" {
		return
	}
	e, ok := b.seen[lower]
	if !ok {
		b.seen[lower] = &entry{word: word, lang: lang, rank: rank}
		return
	}
	if rank < e.rank {
		e.rank = rank
	}
}

type source struct {
	lang string
	path string
}

func parseSource(s string) (source, error) {
	i := strings.IndexByte(s, ',')
	if i <= 0 || i == len(s)-1 {
		return source{}, fmt.Errorf("invalid source %q (want LANG,PATH)", s)
	}
	return source{lang: s[:i], path: s[i+1:]}, nil
}

func readDecodedLines(path, affPath string) ([]string, error) {
	text, err := readDecoded(path, affPath)
	if err != nil {
		return nil, err
	}
	return strings.Split(text, "\n"), nil
}

func (b *builder) addFreqSource(src source) (int, error) {
	lines, err := readDecodedLines(src.path, "")
	if err != nil {
		return 0, err
	}
	maxPos := 0
	for pos, line := range lines {
		word := line
		if i := strings.LastIndexByte(line, ' '); i >= 0 {
			word = line[:i]
		}
		if word != "" && freqWordRe.MatchString(word) {
			b.add(word, src.lang, pos)
		}
		if pos > maxPos {
			maxPos = pos
		}
	}
	return maxPos, nil
}

func (b *builder) addDicSource(src source, gapBase int) error {
	lines, err := readDecodedLines(src.path, siblingAff(src.path))
	if err != nil {
		return err
	}
	for pos, line := range lines {
		if pos == 0 {
			continue // entry count
		}
		word := line
		if j := strings.IndexByte(line, '/'); j >= 0 {
			word = line[:j]
		}
		word = strings.TrimSpace(word)
		if len([]rune(word)) >= 2 && allLetters(word) {
			b.add(word, src.lang, gapBase+pos)
		}
	}
	return nil
}

func (b *builder) addWordsSource(src source, gapBase int) error {
	lines, err := readDecodedLines(src.path, "")
	if err != nil {
		return err
	}
	for pos, line := range lines {
		b.add(line, src.lang, gapBase+pos)
	}
	return nil
}

func (b *builder) addScowlSource(dir string, gapBase int) error {
	pos := 0
	for _, band := range bands {
		lines, err := readDecodedLines(fmt.Sprintf("%s/english-words.%d", dir, band), "")
		if err != nil {
			return err
		}
		for _, line := range lines {
			b.add(line, "en_US", gapBase+pos)
			pos++
		}
	}
	return nil
}

func build(args []string) int {
	var freqSources, dicSources, wordsSources []source
	scowlDir := ""
	for _, a := range args {
		var err error
		switch {
		case strings.HasPrefix(a, "--freq="):
			var s source
			if s, err = parseSource(a[len("--freq="):]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 2
			}
			freqSources = append(freqSources, s)
		case strings.HasPrefix(a, "--dic="):
			var s source
			if s, err = parseSource(a[len("--dic="):]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 2
			}
			dicSources = append(dicSources, s)
		case strings.HasPrefix(a, "--words="):
			var s source
			if s, err = parseSource(a[len("--words="):]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 2
			}
			wordsSources = append(wordsSources, s)
		case strings.HasPrefix(a, "--scowl="):
			scowlDir = a[len("--scowl="):]
		default:
			fmt.Fprintf(os.Stderr, "unknown argument: %s\n", a)
			return 2
		}
	}
	if len(freqSources) == 0 && len(dicSources) == 0 && len(wordsSources) == 0 && scowlDir == "" {
		fmt.Fprintln(os.Stderr, "usage: wordlist-lsp build [--freq=LANG,PATH]... [--dic=LANG,PATH]... [--words=LANG,PATH]... [--scowl=DIR]")
		return 2
	}

	b := &builder{seen: map[string]*entry{}}

	maxFreqPos := -1
	for _, src := range freqSources {
		maxPos, err := b.addFreqSource(src)
		if err != nil {
			fmt.Fprintln(os.Stderr, src.path+":", err)
			return 1
		}
		if maxPos > maxFreqPos {
			maxFreqPos = maxPos
		}
	}
	// Gap sources (--dic/--words/--scowl) rank below every freq source.
	gapBase := maxFreqPos + 1
	if gapBase < 0 {
		gapBase = 0
	}

	for _, src := range dicSources {
		if err := b.addDicSource(src, gapBase); err != nil {
			fmt.Fprintln(os.Stderr, src.path+":", err)
			return 1
		}
	}
	for _, src := range wordsSources {
		if err := b.addWordsSource(src, gapBase); err != nil {
			fmt.Fprintln(os.Stderr, src.path+":", err)
			return 1
		}
	}
	if scowlDir != "" {
		if err := b.addScowlSource(scowlDir, gapBase); err != nil {
			fmt.Fprintln(os.Stderr, "scowl:", err)
			return 1
		}
	}

	rows := make([]row, 0, len(b.seen))
	for lower, e := range b.seen {
		rows = append(rows, row{lower: lower, word: e.word, rank: e.rank, lang: e.lang})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].lower < rows[j].lower })
	w := bufio.NewWriter(os.Stdout)
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", r.lower, r.word, r.rank, r.lang)
	}
	w.Flush()
	return 0
}
