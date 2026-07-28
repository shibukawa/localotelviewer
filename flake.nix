{
  description = "Ephemeral local OpenTelemetry viewer with OTLP receiver and embedded web UI";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      # Mirrors the latest release tag. Bump together with the git tag.
      version = "0.1.0";

      systems = [
        "aarch64-darwin"
        "x86_64-darwin"
        "x86_64-linux"
        "aarch64-linux"
      ];

      forAllSystems =
        f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      overlays.default = final: _prev: {
        localotelviewer = final.callPackage ./nix/package.nix { inherit version; };
      };

      packages = forAllSystems (pkgs: rec {
        localotelviewer = pkgs.callPackage ./nix/package.nix { inherit version; };
        default = localotelviewer;
      });

      apps = forAllSystems (
        pkgs:
        let
          package = self.packages.${pkgs.stdenv.hostPlatform.system}.localotelviewer;
        in
        rec {
          localotelviewer = {
            type = "app";
            program = "${package}/bin/localotelviewer";
            inherit (package) meta;
          };
          default = localotelviewer;
        }
      );

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.go
            pkgs.gopls
            pkgs.gotools
            # The web UI is prebuilt into internal/viewer/web; these are only
            # needed when regenerating it with `go generate`.
            pkgs.nodejs
            # Matches the compression step used by the container image.
            pkgs.upx
          ];
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
