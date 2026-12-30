{
    description = "Dev Shell, Packages and NixOS modules for butze";
    inputs = {
        nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
        go-license-collector = {
            url = "github:LightJack05/go-license-collector";
            inputs.nixpkgs.follows = "nixpkgs";
        };
    };
    outputs =
        {
            self,
            nixpkgs,
            go-license-collector,
            ...
        }:
        let
            systems = [
                "x86_64-linux"
                "aarch64-linux"
                "x86_64-darwin"
                "aarch64-darwin"
            ];
            forAllSystems = nixpkgs.lib.genAttrs systems;
            butzeVersion = "0.0.0-${self.shortRev or self.dirtyShortRev or "unknown"}";
        in
        {
            devShells = forAllSystems (
                system:
                let
                    pkgs = nixpkgs.legacyPackages.${system};
                in
                {
                    default = pkgs.mkShell {
                        name = "go-dev-shell";
                        packages = with pkgs; [
                            go
                            gopls
                            gotools
                            # Runs the ginkgo version pinned in go.mod, as the CLI has to match the library.
                            (writeShellScriptBin "ginkgo" ''exec go run github.com/onsi/ginkgo/v2/ginkgo "$@"'')
                            delve
                            curl
                            gnumake
                            jq
                            git
                            go-license-collector.packages.${system}.go-license-collector
                            zensical
                        ];
                        shellHook = ''
                            echo "Go development shell"
                            go version
                        '';
                    };
                }
            );
            packages = forAllSystems (
                system:
                let
                    pkgs = nixpkgs.legacyPackages.${system};
                in
                {
                    butze = pkgs.callPackage ./packaging/nix/package.nix { version = butzeVersion; };
                    default = self.packages.${system}.butze;
                }
            );

            overlays.default = final: prev: {
                butze = final.callPackage ./packaging/nix/package.nix { version = butzeVersion; };
            };

            nixosModules = {
                default = self.nixosModules.butze;
                butze = ./nix/butze.nix;
                butze-user = ./nix/butze-user.nix;
            };

        };
}
