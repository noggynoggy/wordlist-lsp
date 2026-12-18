This repository was vibecoded by Qwen4-35B-A3B UD-Q4_K_XL and overseen by Lennart J. Kurzweg.

# wordlist-lsp

Ranked wordlist completion server, primarily developed for [Helix](https://github.com/helix-editor/helix). Written in Go, stdlib only, fully offline. Suggests the word you are about to finish; the companion [autocorrect.hx](../autocorrect-hx) plugin fixes misspelled words after the fact.

## Subcommands

```
wordlist-lsp serve <wordlist.tsv> [--hide-exact] [--no-space-exact] [--no-space-complete]
wordlist-lsp build [--freq=LANG,PATH]... [--dic=LANG,PATH]... [--words=LANG,PATH]... [--scowl=DIR]
wordlist-lsp inflections <aff> <dic>
```

- `build` merges any sources into a single wordlist TSV (printed to stdout).
  - Format: `lower\tword\trank\tlang`, sorted by `lower` for bisect lookups.
    The rank decides the menu order (lower = better); the lang tag is provenance only and never shown.
  - Takes any mix of:
    - frequency lists (`--freq=LANG,PATH`): `word frequency` lines, most frequent first — these are what give words their real-world rank.
      Ready-made lists: [hermitdave/FrequencyWords](https://github.com/hermitdave/FrequencyWords).
    - hunspell `.dic` files (`--dic=LANG,PATH`): the base vocabulary of a spell-check dictionary. Most distributions package them (Debian: `hunspell-de-de`, NixOS: `hunspellDicts.de_DE`, …) — any language works.
    - plain word lists (`--words=LANG,PATH`): one word per line — custom vocabulary, generated form lists, anything.
    - SCOWL directories (`--scowl=DIR`): [SCOWL](https://wordlist.aspell.net/) (Spell Checker Oriented Word Lists), an English word list collection split into frequency bands (`english-words.10` … `english-words.95`). Packaged as `scowl` in nixpkgs and most other distros.
  - `LANG` is an arbitrary label per source (e.g. `en_US`), stored for provenance only.
  - Every word keeps its best (lowest) rank across all sources — each language's frequency list is its own ranking, so no language sits behind another. Sources without frequency data (dic/words/scowl) rank below every frequency-ranked word.

- `serve` loads the TSV file in the background (so `initialize` never blocks) and answers `textDocument/completion` with a prefix bisect, ranked.
  - Flags:
    - `--hide-exact`: keeps the fully-typed word out of the menu;
    - `--no-space-exact`: drop the space that is otherwise appended when confirming the typed word.
    - `--no-space-complete` drop the space that is otherwise appended when confirming a candidate.
  - Suggestions follow the typed word's capitalization (`thi`→wordlist casing, `Thi`→title, `THIS`→all caps).
  - No `triggerCharacters`: Helix auto-triggers on any word character, in any language.

- `inflections` generates word forms (plurals, verb forms, …) from any hunspell `.aff`/`.dic` pair — the `.aff` carries the language's affix rules, so any dictionary works, not just English. Possessives and morphological-tag artifacts are filtered out. Feed the output to `build --words=…` so completions include inflected forms.

## Encodings

`.dic` files are decoded per their sibling `.aff`'s `SET` line (UTF-8, ISO-8859-1/-2/-7/-15/-16, CP125x, KOI8-R/U), so any hunspell dictionary works.

## Example

```sh
wordlist-lsp build --freq=en_US,en_50k.txt --dic=de_DE,de_DE.dic --scowl=scowl/ > words.tsv
wordlist-lsp serve words.tsv
```

## Helix config

wordlist-lsp is an ordinary LSP server: register it in
`~/.config/helix/languages.toml` and attach it to the languages you want.

```toml
[language-server.wordlist-lsp]
command = "wordlist-lsp"
args = ["serve", "/path/to/words.tsv"]

[[language]]
name = "text"
language-servers = ["wordlist-lsp"]

[[language]]
name = "markdown"
language-servers = ["wordlist-lsp"]
```

### Nix

The binary is a plain Go module — build it with any Go toolchain (the repo's
own flake packaging is pending a rework):

```sh
nix shell nixpkgs#go -c go build    # -> ./wordlist-lsp
```

The word sources are in nixpkgs too:

```sh
nix build nixpkgs#hunspellDicts.en_US-large nixpkgs#scowl --print-out-paths
```

With home-manager, register the server directly — it generates the same
languages.toml entry as above:

```nix
programs.helix.languages.language-server.wordlist-lsp = {
  command = "/path/to/wordlist-lsp";  # e.g. a store path from your build
  args = [ "serve" "/path/to/words.tsv" ];
};
```

## License

MIT — see [LICENSE](./LICENSE).