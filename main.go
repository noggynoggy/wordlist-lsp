// wordlist-lsp: ranked wordlist completion LSP for Helix. Stdlib only.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "serve":
		os.Exit(serve(os.Args[2:]))
	case "build":
		os.Exit(build(os.Args[2:]))
	case "inflections":
		os.Exit(inflections(os.Args[2:]))
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  wordlist-lsp serve <wordlist.tsv> [flags]
      run the completion LSP over stdio
  wordlist-lsp build [--freq=LANG,PATH]... [--dic=LANG,PATH]... [--words=LANG,PATH]... [--scowl=DIR]
      merge the word sources into a ranked TSV (lower\tword\trank\tlang,
      sorted by lower); every word gets its best rank from any source
  wordlist-lsp inflections <aff> <dic>
      generate inflected/derived forms, one per line`)
	os.Exit(2)
}
