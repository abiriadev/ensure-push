{
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = (
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        ensure-push = pkgs.buildGoModule rec {
          pname = "ensure-push";
          version = "0.1.0";
          src = ./.;
          # No runtime dependencies.
          # Recompute after changing dependencies.
          vendorHash = "sha256-wTYEVaDJaWcXSiGtxZ7rFZoPgWJFCA3ButxzMweMCqI=";
          ldflags = [
            "-s"
            "-w"
            "-X"
            "github.com/abiriadev/ensure-push/internal/ensurepush.version=${version}"
          ];
          meta = {
            description = "Find git repositories that are unpushed or have no remote";
            mainProgram = "ensure-push";
          };
        };
      in
      {
        packages.default = ensure-push;
        packages.ensure-push = ensure-push;

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            gopls
            gotools
            gofumpt
            golangci-lint
          ];
        };
      }
    )
  );
}
