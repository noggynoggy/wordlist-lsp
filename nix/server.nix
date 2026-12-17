# Copies server.py into its own store path: languages.toml must reference
# a real derivation output, not a string embedding of the (possibly
# virtual) flake snapshot path, or the reference can dangle after GC.
{ pkgs }:
pkgs.runCommand "wordaid-server" { } ''
  cp ${../server.py} $out
''
