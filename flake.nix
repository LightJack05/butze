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
                            delve
                            curl
                            gnumake
                            jq
                            git
                            go-license-collector.packages.${system}.go-license-collector
                        ];
                        shellHook = ''
                            echo "Go development shell"
                            go version
                        '';
                    };
                }
            );
            nixosModules = {
                default = self.nixosModules.butze;
                butze = ./nix/butze.nix;
                butze-user = ./nix/butze-user.nix;
            };

        };
}
