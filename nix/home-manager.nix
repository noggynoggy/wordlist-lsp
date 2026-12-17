# home-manager module: wires the ranked-wordlist completion server into
# home-manager's Helix module (programs.helix.languages).
#
# Requires home-manager's helix module to be imported and enabled
# (programs.helix.enable = true); the language-server entry below only
# exists with that option set.
{ config, lib, pkgs, ... }:
let
  cfg = config.programs.wordaid-lsp;

  wordlist = pkgs.callPackage ./wordlist.nix { languages = cfg.languages; };
  server = pkgs.callPackage ./server.nix { };
in
{
  options.programs.wordaid-lsp = {
    enable = lib.mkEnableOption "wordaid live-completion LSP (ranked wordlist) for Helix";

    languages = lib.mkOption {
      type = lib.types.listOf (lib.types.enum [ "en" "de" ]);
      default = [ "en" "de" ];
      description = ''
        Language sources merged into the ranked wordlist. The word-frequency
        lists, SCOWL bands and generated inflections (en) and the German
        base words (de) are included independently; skipping one only leaves
        its sources out.
      '';
    };

    hideExactMatch = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = ''
        Hide the exact word being typed from the completion list. With the
        word already fully typed, its only menu entry would be the word
        itself, so the menu opens on a redundant self-completion; hiding it
        keeps the dropdown for the words you have NOT finished typing.
      '';
    };

    package = lib.mkOption {
      type = lib.types.package;
      default = pkgs.callPackage ./wrapper.nix { inherit wordlist server; };
      defaultText = lib.literalExpression "pkgs.callPackage ./wrapper.nix { inherit wordlist server; }";
      description = ''
        The wordaid-lsp wrapper derivation (adds `wordaid-lsp` to PATH).
        passthru exposes .wordlist and .server derivations for reference.
      '';
    };
  };

  config = lib.mkIf cfg.enable (lib.mkMerge [
    {
      home.packages = [ cfg.package ];

      assertions = [
        {
          assertion = cfg.languages != [ ];
          message = "programs.wordaid-lsp.languages must not be empty — pick at least one of \"en\", \"de\".";
        }
        {
          assertion = config.programs.helix.enable or false;
          message = "programs.wordaid-lsp needs home-manager's helix module: set programs.helix.enable = true and import its module, since the completion server is wired into programs.helix.languages.language-server.";
        }
      ];
    }

    # Only assigned when home-manager's helix module is actually present,
    # so the module errors via the assertion above instead of failing on
    # a nonexistent option path.
    (lib.mkIf (config.programs.helix.enable or false) {
      programs.helix.languages.language-server.wordaid = {
        command = "${pkgs.python3}/bin/python3";
        args = [ (toString server) (toString wordlist) ]
          ++ lib.optionals cfg.hideExactMatch [ "--hide-exact" ];
      };
    })
  ]);
}
