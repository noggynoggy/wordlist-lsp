# wordlist-lsp

Ranked wordlist completion server for [Helix](https://github.com/helix-editor/helix) —
one Go binary, stdlib only, fully offline. Suggests the word you are about to
finish; the companion [autocorrect.hx](../autocorrect.hx) plugin fixes
misspelled words after the fact.

## Subcommands

```
wordlist-lsp serve <wordlist.tsv> [--hide-exact] [--no-space-exact] [--no-space-complete]
wordlist-lsp build [--freq=LANG,PATH]... [--dic=LANG,PATH]... [--words=LANG,PATH]... [--scowl=DIR]
wordlist-lsp inflections <aff> <dic>
```

`build` merges any sources into a TSV (`lower\tword\trank\tlang`, sorted by
`lower` for bisect): frequency lists (`word freq` lines), hunspell `.dic`
files, plain word lists, SCOWL directories. Every word keeps its best (lowest)
rank across all sources — each language's frequency list is its own ranking,
so no language sits behind another.

`serve` loads the TSV in the background (so `initialize` never blocks) and
answers `textDocument/completion` with a prefix bisect, ranked. Suggestions
follow the typed word's capitalization (`thi`→wordlist casing, `Thi`→title,
`THIS`→all caps). No `triggerCharacters`: Helix auto-triggers on any word
character, in any language.

`inflections` generates word forms from any hunspell `.aff`/`.dic` pair —
language-agnostic; possessive and flag/morph-tag leaks are dropped.

## Encodings

`.dic` files are decoded per their sibling `.aff`'s `SET` line (UTF-8,
ISO-8859-1/-2/-7/-15/-16, CP125x, KOI8-R/U), so any hunspell dictionary works.

## Example

```sh
wordlist-lsp build --freq=en_US,en_50k.txt --dic=de_DE,de_DE.dic --scowl=scowl/ > words.tsv
wordlist-lsp serve words.tsv
```

## License

MIT — see [LICENSE](./LICENSE).