---
icon: simple/nixos
---

This page sets up Butze and everything it needs on a NixOS host that is configured with a flake.
For any other distribution, follow the [generic installation guide](20-regular-installation.md).

## Add the flake input

Add Butze to the inputs of your system flake, and pass it on to your modules:

```nix title="flake.nix"
{
    inputs = {
        nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
        butze.url = "github:LightJack05/butze";
    };

    outputs =
        { nixpkgs, butze, ... }:
        {
            nixosConfigurations.my-host = nixpkgs.lib.nixosSystem {
                system = "x86_64-linux";
                specialArgs = { inherit butze; };
                modules = [
                    ./configuration.nix
                    ./butze-host.nix
                ];
            };
        };
}
```

> [!WARNING]
> Do not import `butze.nixosModules` on your host. These modules configure the *inside* of a Butze machine, including its disks and a `dev` user with a known password. They are meant for [images](../20-images_and_generations/30-image-definition.md) only.

## Configure the host

Create the module that enables libvirt and installs Butze:

```nix title="butze-host.nix"
{ pkgs, butze, ... }:
{
    virtualisation.libvirtd = {
        enable = true;
        # Needed for directory mounts.
        qemu.vhostUserPackages = [ pkgs.virtiofsd ];
    };

    # Needed to build images on the host.
    nix.settings.experimental-features = [ "nix-command" "flakes" ];

    environment.systemPackages = [
        butze.packages.${pkgs.stdenv.hostPlatform.system}.default
    ];
}
```

The libvirt module takes care of a few more things Butze relies on:

- It installs `virsh` and `qemu-img`.
- It sets up `qemu-bridge-helper`, which connects machines to the network without root.
- It allows machines to use the bridge `virbr0`. If you want to use a different bridge, add it to `virtualisation.libvirtd.allowedBridges`.

Apply the configuration:

```sh
sudo nixos-rebuild switch --flake .#my-host
```

## Shell completions

The package includes completions for bash and zsh, which also complete the names of your machines, images and generations.

For bash, they work out of the box. For zsh, enable the shell in your configuration, which also sets up its completion system:

```nix title="butze-host.nix"
programs.zsh.enable = true;
```

Open a new shell after applying the configuration, type `butze ` and press ++tab++ to try it out.

## Enable the network

By default, machines connect to the bridge `virbr0`, which belongs to libvirt's `default` network. Start this network, and have it start on every boot:

```sh
sudo virsh net-autostart default
sudo virsh net-start default
```

You only need to do this once. If libvirt reports that the network is already active, that is fine.

## Verify the installation

Check that the network is active:

```sh
sudo virsh net-list
```

Then check that Butze can talk to libvirt. Run this as your normal user, **without** `sudo`:

```sh
virsh uri
butze list
```

`virsh uri` should print `qemu:///session`, and `butze list` should print a table without any machines.

If something does not work, see [troubleshooting](20-regular-installation.md#troubleshooting). Otherwise, continue with the [configuration](30-configuration.md), or go straight to the [quick start](../10-introduction/20-quick-start.md#getting-your-first-image).
