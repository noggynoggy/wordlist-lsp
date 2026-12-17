# Convenience wrapper: `wordaid-lsp <wordlist.tsv> [--hide-exact]` is baked
# into `wordaid-lsp [--hide-exact]` for standalone/manual LSP use (e.g.
# editors other than Helix, or debugging with a raw LSP client).
# The home-manager module wires python3 + args directly instead of
# shelling out through this wrapper.
{ pkgs, wordlist, server }:
pkgs.writeShellApplication {
  name = "wordaid-lsp";

  runtimeInputs = [ pkgs.python3 ];

  text = ''
    exec python3 ${server} ${wordlist} "$@"
  '';

  passthru = {
    inherit wordlist server;
    description = "Ranked wordlist completion LSP server (wordaid)";
    mainProgram = "wordaid-lsp";
  };
}
