# wordlist-lsp

Ranked wordlist completion server for [Helix](https://github.com/helix-editor/helix)
— the live-completion side of the [wordaid](https://codeberg.org/mattwparas/steelix)
writing aids. A minimal, stdlib-only LSP server (no dependencies beyond
Python 3 and a wordlist TSV) that offers best-ranked prefix completions
while you type. Fully offline.

Companion repo: [autocorrect.hx](../autocorrect.hx) fixes already-typed
misspelled words (hunspell candidate cycling); this server suggests the
word you are about to finish.

## How it works

- `merge-wordlist.py` builds a ranked TSV (`lower<TAB>word<TAB>rank`,
  sorted for bisect) from, in rank order: OpenSubtitles word-frequency
  lists (en_50k + de_50k), SCOWL frequency bands, generated English
  inflections (en_US-large .aff/.dic → `gen-inflections.py`), and German
  base words (de_DE.dic). Dedup is case-insensitive, keeping the
  highest-ranked spelling. ~0.5M rows.
- `server.py` loads the TSV in a background thread (so `initialize` never
  blocks), then answers `textDocument/completion` with a prefix bisect
  over the sorted list, ranked by first-seen frequency rank.
  `isIncomplete: true` is advertised so Helix's menu keeps refreshing on
  every keystroke instead of freezing on stale items.
- `--hide-exact` hides the exact word being typed from the results: when
  the word is already fully typed, its only menu entry would be a
  redundant self-completion.

## Usage

```
server.py <wordlist.tsv> [--hide-exact]
```

Speaks LSP over stdio. Point any LSP client at it, or use the wrapper:

```
nix run github:<owner>/wordlist-lsp -- --hide-exact
```

## Installation

### home-manager

```nix
# flake.nix
inputs.wordaid-lsp.url = "git+https://github.com/<owner>/wordlist-lsp";

# home configuration
modules = [ inputs.wordaid-lsp.homeManagerModules.default ];

programs.helix = {
  enable = true;
  # ... your usual Helix settings ...
};

programs.wordaid-lsp = {
  enable = true;
  languages = [ "en" "de" ];    # wordlist sources; both by default
  hideExactMatch = true;        # drop the redundant self-completion entry
};
```

The module wires the server into
`programs.helix.languages.language-server.wordaid` and installs a
`wordaid-lsp` wrapper on `PATH`. It asserts that home-manager's helix
module is enabled — the language server lives there.

### Manual

```sh
nix build github:<owner>/wordlist-lsp#wordlist   # -> result (TSV)
python3 server.py result --hide-exact            # run the server
```

Or with a local checkout:

```sh
nix build .#wordlist
python3 server.py "$(readlink -f result)" --hide-exact
```

## Configuration options (home-manager)

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `programs.wordaid-lsp.enable` | bool | `false` | Enable the server + wiring |
| `programs.wordaid-lsp.languages` | list of `"en"` / `"de"` | `[ "en" "de" ]` | Language sources merged into the wordlist |
| `programs.wordaid-lsp.hideExactMatch` | bool | `true` | Hide the exact typed word from completions |
| `programs.wordaid-lsp.package` | package | wrapper | The `wordaid-lsp` wrapper derivation |

## Notes

- Build inputs are pinned: the frequency lists are `fetchurl` with fixed
  hashes, SCOWL/inflections come from nixpkgs at eval time; everything
  downstream of the build is offline.
- The wordlist is assumed immutable for the server's lifetime; restart
  the server after a config change.
- Word frequency ranking is OpenSubtitles-derived; German ranks below
  English when both are merged (English frequency list is read first).

## License

MIT — see [LICENSE](./LICENSE).
