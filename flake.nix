{
    description = "Dev Shell, Packages and NixOS modules for butze";
    inputs = {
        nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
        goShell.url = "git+https://github.com/LightJack05/nix-library?dir=shells/go";
        generalLib.url = "git+https://github.com/LightJack05/nix-library?dir=lib/general";
        goLicenseCollectorLib.url = "git+https://github.com/LightJack05/nix-library?dir=lib/go-license-collector";
    };
    outputs =
        {
            self,
            nixpkgs,
            goShell,
            generalLib,
            goLicenseCollectorLib,
            ...
        }@inputs:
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
                    optionalPackages = goLicenseCollectorLib.packages.${system};
                in
                {
                    default = pkgs.mkShell {
                        name = "go-dev-shell";
                        packages =
                            goShell.shellConfig.${system}.packages
                            ++ generalLib.packages.${system}
                            ++ optionalPackages;
                        shellHook = goShell.shellConfig.${system}.shellHook + generalLib.shellHook;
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
