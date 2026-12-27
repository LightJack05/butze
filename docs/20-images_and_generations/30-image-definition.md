---
icon: lucide/pencil-ruler
---

This page explains how to write your own image. It assumes you know the basics of [NixOS configurations](https://nixos.org/manual/nixos/stable/#sec-configuration-syntax).

## Starting point

An image is a Nix flake that defines a NixOS configuration named `butze`. Create the directory `~/.config/butze/images/my-image` with these two files:

```nix title="flake.nix"
{
    inputs = {
        nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
        butze.url = "github:LightJack05/butze";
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
                    ./packages.nix
                ];
            };
        };
}
```

```nix title="packages.nix"
{ config, pkgs, ... }:
{
    environment.systemPackages = with pkgs; [
        vim
        git
    ];
}
```

This is the same as the `minimal` sample. The configuration has to be named `butze`, regardless of the name of the image.

Then build it:

```sh
butze image build my-image
```

## The Butze modules

Butze provides two NixOS modules, so you can focus on your own configuration:

`butze.nixosModules.butze`
:   Everything a machine needs to work with Butze: booting, the root disk (20 GB), the data disk at `/data`, support for directory mounts, the QEMU guest agent, the serial console, and an SSH server. Always include this module, unless you want to [set all of this up yourself](#without-the-butze-module).

`butze.nixosModules.butze-user`
:   A user `dev` with the password `dev`, who can use `sudo` without a password and owns `/data`. Leave it out if you want to define your own user.

## Common changes

You can use any NixOS option in your image. Here are a few that are useful for development machines.

### Adding packages

Add packages to `environment.systemPackages` in `packages.nix`. You can search for them on [search.nixos.org](https://search.nixos.org/packages).

### Logging in with an SSH key

Add your public key to the user:

```nix
users.users.dev.openssh.authorizedKeys.keys = [
    "ssh-ed25519 AAAA... me@my-host"
];
```

### Defining your own user

Remove `butze.nixosModules.butze-user` from the list of modules, and define your own user instead:

```nix
users.groups.alice.gid = 1000;

users.users.alice = {
    isNormalUser = true;
    uid = 1000;
    group = "alice";
    extraGroups = [ "wheel" ];
    initialPassword = "changeme";
};

# Let the user write to the data disk.
systemd.tmpfiles.rules = [ "z /data 0755 alice alice -" ];
```

The last line makes the user the owner of `/data`. Keep the type `z`, which only changes `/data` if it exists. Other types, such as `d`, would create a missing `/data` on the root overlay, where its contents are lost on a rebase.

> [!IMPORTANT]
> Set both the user ID and the group ID to 1000. Otherwise, the user cannot create files in [mounted directories](../30-machines/10-basics.md#mounting-directories). If you need different IDs, change `mount_uid` and `mount_gid` in the [configuration](../15-setup/30-configuration.md#defaults-for-new-machines) to match.

To connect as this user by default, set `ssh_user` in the configuration.

### Changing the size of the root disk

The size is set in megabytes:

```nix
{ lib, ... }:
{
    virtualisation.diskSize = lib.mkForce 40960;
}
```

## Things to keep in mind

- An image can only use files inside its own directory. Butze copies the directory before it builds the image, so relative paths such as `../shared.nix` do not work.
- When building with podman or docker, the same applies to flake inputs that point to a local path on your host.
- If you do not set a hostname, a machine uses its Butze name as hostname.

## Without the Butze module

This section is only relevant if you do not want to use `butze.nixosModules.butze`. In that case, your configuration has to provide the following:

| Requirement | Details |
|---|---|
| UEFI boot | Butze builds `config.system.build.images.qemu-efi` and boots the result with UEFI. Secure Boot is disabled. |
| Virtio drivers | The disks and the network interface are virtio devices, so the initrd needs `virtio_pci` and `virtio_blk`. |
| Guest agent | Enable `services.qemuGuest.enable`. Without it, Butze cannot determine the machine's IP address, so `butze ssh` and `butze start --wait` do not work. |
| Data disk | It is attached as `/dev/disk/by-id/virtio-butze-data`, and is empty at first. Format it on first boot, and mount it at `/data`. |
| Directory mounts | The kernel module `virtiofs`, or `9p` and `9pnet_virtio` if you use `9p`. |
| SSH server | Needed for `butze ssh`. |
| Serial console | A login prompt on `ttyS0`, needed for `butze machine console`. |

The [source of the module](https://github.com/LightJack05/butze/blob/main/nix/butze.nix) is a good reference for each of them.
