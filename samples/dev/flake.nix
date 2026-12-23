{
    inputs = {
        nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
        butze.url = "git+file:///home/LightJack05/source/github.com/LightJack05/butze";
    };

    outputs =
        {
            self,
            nixpkgs,
            butze,
        }:
        {
            nixosConfigurations.butze = nixpkgs.lib.nixosSystem {
                system = "x86_64-linux";
                modules = [
                    butze.nixosModules.butze
                    butze.nixosModules.butze-user
                    ./extra.nix
                ];
            };
        };
}
