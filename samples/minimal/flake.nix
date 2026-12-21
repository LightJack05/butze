{
    inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

    outputs = { self, nixpkgs }: {
        nixosConfigurations.butze = nixpkgs.lib.nixosSystem {
            system = "x86_64-linux";
            modules = [
                ./configuration.nix
                ./fs.nix
                ./packages.nix
                ./user.nix
                ./ssh.nix
            ];
        };
    };
}
