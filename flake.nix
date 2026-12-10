{
  description = "Go-TOPS: the gotops gate";

  # One input, locked. The kit's tools and its judge come from it.
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "aarch64-darwin"
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: rec {
        gotops = pkgs.callPackage ./nix/gotops.nix { };
        default = gotops;
      });

      apps = forAllSystems (pkgs: {
        gotops = {
          type = "app";
          program = nixpkgs.lib.getExe self.packages.${pkgs.stdenv.hostPlatform.system}.gotops;
          meta.description = "Gate a Go repository against the Go-TOPS protocol";
        };
        default = self.apps.${pkgs.stdenv.hostPlatform.system}.gotops;
      });

      checks = forAllSystems (pkgs: {
        inherit (self.packages.${pkgs.stdenv.hostPlatform.system}) gotops;
      });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.go
            pkgs.goreleaser
          ];
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt-tree);
    };
}
