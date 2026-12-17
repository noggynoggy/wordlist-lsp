{
  description = "Ranked wordlist completion LSP server (wordaid): offline next-word suggestions for Helix";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    systems.url = "github:nix-systems/default";
  };

  outputs =
    {
      self,
      nixpkgs,
      systems,
      ...
    }:
    let
      forAllSystems = f: nixpkgs.lib.genAttrs (import systems) (
        system: f (import nixpkgs { inherit system; })
      );
    in
    {
      packages = forAllSystems (
        pkgs: {
          default = pkgs.callPackage ./nix/wrapper.nix {
            wordlist = pkgs.callPackage ./nix/wordlist.nix { };
            server = pkgs.callPackage ./nix/server.nix { };
          };
          wordlist = pkgs.callPackage ./nix/wordlist.nix { };
          lsp = pkgs.callPackage ./nix/wrapper.nix {
            wordlist = pkgs.callPackage ./nix/wordlist.nix { };
            server = pkgs.callPackage ./nix/server.nix { };
          };
        }
      );

      homeManagerModules.default = import ./nix/home-manager.nix;

      formatter = forAllSystems (pkgs: pkgs.nixfmt-tree);
    };
}
