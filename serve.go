// serve: the completion LSP over stdio.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
	"unicode/utf8"
)

const (
	maxItems  = 10 // completions advertised per request
	scanLimit = 10000
	minPrefix = 1
)

var wordRe = regexp.MustCompile(`[\p{L}\p{N}_'-]+`)

func toUTF16Col(line string, char int) int {
	if char <= 0 {
		return 0
	}
	units := 0
	for i, r := range line {
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
		if units >= char {
			return i + utf8.RuneLen(r)
		}
	}
	return len(line)
}

func fromUTF16Col(line string, byteIdx int) int {
	units := 0
	for _, r := range line[:byteIdx] {
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return units
}

type Document struct {
	lines []string
}

func (d *Document) line(n int) string {
	if n >= 0 && n < len(d.lines) {
		return d.lines[n]
	}
	return ""
}

func (d *Document) applyChange(startLine, endLine, startChar, endChar int, text string) {
	if startLine < 0 || startLine >= len(d.lines) || endLine < 0 || endLine >= len(d.lines) {
		return
	}
	newLines := strings.Split(text, "\n")
	sCol := toUTF16Col(d.lines[startLine], startChar)
	eCol := toUTF16Col(d.lines[endLine], endChar)
	prefix := d.lines[startLine][:sCol]
	suffix := d.lines[endLine][eCol:]
	var repl []string
	if len(newLines) == 1 {
		repl = []string{prefix + newLines[0] + suffix}
	} else {
		head := prefix + newLines[0]
		tail := newLines[len(newLines)-1] + suffix
		repl = make([]string, 0, len(newLines))
		repl = append(repl, head)
		repl = append(repl, newLines[1:len(newLines)-1]...)
		repl = append(repl, tail)
	}
	merged := make([]string, 0, len(d.lines)-(endLine-startLine+1)+len(repl))
	merged = append(merged, d.lines[:startLine]...)
	merged = append(merged, repl...)
	merged = append(merged, d.lines[endLine+1:]...)
	d.lines = merged
}

func (d *Document) wordSpan(lineNo, char int) (start, end int, ok bool) {
	line := d.line(lineNo)
	col := toUTF16Col(line, char)
	matches := wordRe.FindAllStringIndex(line[:col], -1)
	if len(matches) == 0 {
		return 0, 0, false
	}
	m := matches[len(matches)-1]
	end = m[1]
	if end == col || end == len(line) || line[end] == ' ' {
		return m[0], end, true
	}
	return 0, 0, false
}

type wordlist struct {
	low  []string // parallel arrays, all sorted by lowercase form
	word []string
	rank []int
	lang []string // provenance tag per word
}

type hit struct {
	rank int
	word string
	lang string
}

type Server struct {
	mu              sync.Mutex
	docs            map[string]*Document
	wl              atomic.Pointer[wordlist] // nil until the wordlist finished loading
	hideExact       bool
	noSpaceExact    bool // don't append a space after an already-typed word
	noSpaceComplete bool // don't append a space after a completion candidate
}

type caseMode int

const (
	caseAsIs  caseMode = iota // "thi" → wordlist capitalization
	caseTitle                 // "Thi" → "This"
	caseUpper                 // "THIS" → all caps
)

func detectCaseMode(typed string) caseMode {
	letters, upper, first := 0, 0, rune(0)
	for _, r := range typed {
		if !unicode.IsLetter(r) {
			continue
		}
		letters++
		if first == 0 {
			first = r
		}
		if unicode.IsUpper(r) {
			upper++
		}
	}
	if letters == 0 {
		return caseAsIs
	}
	if upper == letters && letters >= 2 {
		return caseUpper
	}
	if unicode.IsUpper(first) {
		return caseTitle
	}
	return caseAsIs
}

func (s *Server) load(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // stay not-ready; completions just return nothing
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var low, word, lang []string
	var rank []int
	for sc.Scan() {
		parts := strings.Split(sc.Text(), "\t")
		if len(parts) != 3 && len(parts) != 4 {
			continue
		}
		r, err := strconv.Atoi(parts[2])
		if err != nil {
			continue
		}
		l := ""
		if len(parts) == 4 {
			l = parts[3]
		}
		low = append(low, parts[0])
		word = append(word, parts[1])
		rank = append(rank, r)
		lang = append(lang, l)
	}
	s.wl.Store(&wordlist{low: low, word: word, rank: rank, lang: lang})
}

func (s *Server) completions(uri string, lineNo, char int) []completionItem {
	// Never return nil: it marshals to "items": null, which helix rejects.
	s.mu.Lock()
	doc := s.docs[uri]
	s.mu.Unlock()
	wl := s.wl.Load()
	if wl == nil || doc == nil {
		return []completionItem{}
	}
	start, end, ok := doc.wordSpan(lineNo, char)
	if !ok {
		return []completionItem{}
	}
	line := doc.line(lineNo)
	typedWord := line[start:end] // original capitalization, as typed
	prefix := pyLower(typedWord)
	if utf8.RuneCountInString(prefix) < minPrefix {
		return []completionItem{}
	}
	mode := detectCaseMode(typedWord)
	i := sort.Search(len(wl.low), func(j int) bool { return wl.low[j] >= prefix })
	var hits []hit
	n := 0
	for i < len(wl.low) && n < scanLimit && strings.HasPrefix(wl.low[i], prefix) {
		if !(s.hideExact && pyLower(wl.word[i]) == prefix) {
			hits = append(hits, hit{rank: wl.rank[i], word: wl.word[i], lang: wl.lang[i]})
		}
		i++
		n++
	}
	sort.Slice(hits, func(a, b int) bool {
		if hits[a].rank != hits[b].rank {
			return hits[a].rank < hits[b].rank
		}
		return hits[a].word < hits[b].word
	})
	editRange := lspRange{
		Start: lspPos{Line: lineNo, Character: fromUTF16Col(line, start)},
		End:   lspPos{Line: lineNo, Character: fromUTF16Col(line, end)},
	}
	items := make([]completionItem, 0, maxItems)
	for _, h := range hits {
		if len(items) == maxItems {
			break
		}
		w := h.word
		if mode == caseUpper {
			w = pyUpper(w)
		} else if mode == caseTitle {
			w = titleCase(w)
		}
		exact := pyLower(h.word) == prefix
		space := " "
		if exact && s.noSpaceExact {
			space = ""
		}
		if !exact && s.noSpaceComplete {
			space = ""
		}
		items = append(items, completionItem{
			Label:      w,
			SortText:   fmt.Sprintf("%09d", h.rank),
			FilterText: pyLower(h.word),
			TextEdit:   lspTextEdit{Range: editRange, NewText: w + space},
		})
	}
	return items
}

type lspPos struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type lspRange struct {
	Start lspPos `json:"start"`
	End   lspPos `json:"end"`
}

type lspTextEdit struct {
	Range   lspRange `json:"range"`
	NewText string   `json:"newText"`
}

type completionItem struct {
	Label      string      `json:"label"`
	SortText   string      `json:"sortText"`
	FilterText string      `json:"filterText"`
	TextEdit   lspTextEdit `json:"textEdit"`
}

type rpcMessage struct {
	Method string          `json:"method"`
	ID     json.RawMessage `json:"id"`
	Params json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result"`
}

func readMessage(r *bufio.Reader) ([]byte, bool) {
	var length = -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, false
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if len(line) >= 15 && strings.EqualFold(line[:15], "content-length:") {
			length, err = strconv.Atoi(strings.TrimSpace(line[15:]))
			if err != nil {
				return nil, false
			}
		}
	}
	if length < 0 {
		return nil, false
	}
	body := make([]byte, length)
	if _, err := readFull(r, body); err != nil {
		return nil, false
	}
	return body, true
}

func readFull(r *bufio.Reader, b []byte) (int, error) {
	got := 0
	for got < len(b) {
		n, err := r.Read(b[got:])
		got += n
		if err != nil {
			return got, err
		}
	}
	return got, nil
}

func writeMessage(w *bufio.Writer, resp rpcResponse) {
	body, err := json.Marshal(resp)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(body))
	w.Write(body)
	w.Flush()
}

func (s *Server) handle(msg *rpcMessage) any {
	switch msg.Method {
	case "initialize":
		return map[string]any{"capabilities": map[string]any{
			// Full sync; helix drops didChange without it.
			"textDocumentSync": 1,
			// No triggerCharacters: helix auto-triggers on any word char.
			"completionProvider": map[string]any{
				"resolveProvider": false,
			},
		}}
	case "shutdown":
		return nil
	case "exit":
		os.Exit(0)
		return nil
	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.mu.Lock()
		s.docs[p.TextDocument.URI] = &Document{lines: strings.Split(p.TextDocument.Text, "\n")}
		s.mu.Unlock()
		return nil
	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Range *lspRange `json:"range"`
				Text  *string   `json:"text"`
			} `json:"contentChanges"`
		}
		json.Unmarshal(msg.Params, &p)
		s.mu.Lock()
		doc := s.docs[p.TextDocument.URI]
		if doc != nil {
			for _, c := range p.ContentChanges {
				if c.Range == nil {
					text := ""
					if c.Text != nil {
						text = *c.Text
					}
					doc.lines = strings.Split(text, "\n")
				} else {
					text := ""
					if c.Text != nil {
						text = *c.Text
					}
					doc.applyChange(c.Range.Start.Line, c.Range.End.Line,
						c.Range.Start.Character, c.Range.End.Character, text)
				}
			}
		}
		s.mu.Unlock()
		return nil
	case "textDocument/didClose":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.mu.Lock()
		delete(s.docs, p.TextDocument.URI)
		s.mu.Unlock()
		return nil
	case "textDocument/completion":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position lspPos `json:"position"`
		}
		json.Unmarshal(msg.Params, &p)
		return map[string]any{
			"isIncomplete": true,
			"items":        s.completions(p.TextDocument.URI, p.Position.Line, p.Position.Character),
		}
	default:
		return nil
	}
}

func serve(args []string) int {
	var positional []string
	hideExact, noSpaceExact, noSpaceComplete := false, false, false
	for _, a := range args {
		switch a {
		case "--hide-exact":
			hideExact = true
		case "--no-space-exact":
			noSpaceExact = true
		case "--no-space-complete":
			noSpaceComplete = true
		default:
			positional = append(positional, a)
		}
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, `usage: wordlist-lsp serve <wordlist.tsv> [flags]
  --hide-exact        keep a fully-typed word out of the completion menu
  --no-space-exact    no trailing space when confirming the already-typed word
  --no-space-complete no trailing space when confirming a completion candidate
(default: a space is appended in both cases)`)
		return 2
	}
	s := &Server{docs: map[string]*Document{}, hideExact: hideExact,
		noSpaceExact: noSpaceExact, noSpaceComplete: noSpaceComplete}
	go s.load(positional[0])

	stdin := bufio.NewReader(os.Stdin)
	stdout := bufio.NewWriter(os.Stdout)
	for {
		body, ok := readMessage(stdin)
		if !ok {
			return 0 // client went away
		}
		var msg rpcMessage
		if err := json.Unmarshal(body, &msg); err != nil {
			continue
		}
		result := s.handle(&msg)
		if msg.ID != nil {
			writeMessage(stdout, rpcResponse{JSONRPC: "2.0", ID: msg.ID, Result: result})
		}
	}
}
