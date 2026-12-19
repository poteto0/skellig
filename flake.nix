{
  description = "develop skellig";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  };

  outputs =
    { nixpkgs, ... }:
    let
      inherit (nixpkgs) lib;

      forAllSystems = lib.genAttrs (import ./nix/systems.nix);

      # Shared so the devShell and the packaged CLI use one toolchain.
      goFor = system: nixpkgs.legacyPackages.${system}.go_1_26;
    in
    {
      formatter = forAllSystems (system: nixpkgs.legacyPackages.${system}.nixfmt-tree);

      packages = forAllSystems (
        system:
        let
          skellig = nixpkgs.legacyPackages.${system}.callPackage ./nix/package.nix {
            go = goFor system;
          };
        in
        {
          inherit skellig;
          default = skellig;
        }
      );

      devShells = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShellNoCC {
            packages = [
              (goFor system)
              pkgs.gopls
              pkgs.gotools
              pkgs.golangci-lint
              pkgs.govulncheck
              pkgs.just
              pkgs.curl
              # runs the built Worker on workerd, as `just e2e` does
              pkgs.wrangler
            ];

            shellHook = ''
              unset GOROOT GOTOOLDIR
              # to stderr, which leaves the stdout of `nix develop --command` to the command
              echo "⚡ $(go version)" >&2
            '';
          };
        }
      );
    };
}
