---
icon: lucide/rocket
---

This page takes you from a fresh installation to a shell inside your first machine.

## Installation

If you have not already, install Butze by following the [NixOS installation guide](../15-setup/10-nixos-installation.md) or the [generic installation guide](../15-setup/20-regular-installation.md).

## Getting your first image

There is a sample minimal image available in the Butze repository under [samples](https://github.com/LightJack05/butze/tree/main/samples/minimal).
Place the entire `minimal` directory into your home directory under `~/.config/butze/images/`:

```sh
git clone https://github.com/LightJack05/butze.git
mkdir -p ~/.config/butze/images
cp -r butze/samples/minimal ~/.config/butze/images/
```

The end result should look like this:

```
~/.config/butze
├── config.yaml # optional
└── images
    └── minimal
        ├── flake.nix
        └── packages.nix
```

Validate that Butze picked up your image:

```sh
butze image list
```

The image `minimal` should now be in the list.

## Building your first generation

By default, Butze builds images with the Nix installation on your host. If you would like to use podman or docker instead, see the [configuration documentation](../15-setup/30-configuration.md#building-images).

Execute the build command:

```sh
butze image build minimal
```

Butze will now build a new generation. This may take some time, as it downloads all required packages and possibly compiles some of them.

## Creating your first machine

Now that your generation is built, create a new machine from it:

```sh
butze create my-machine --image minimal
```

## Starting the machine and connecting

Start the machine:

```sh
butze start my-machine --wait
```

> [!NOTE]
> `--wait` waits for the machine to receive an IP address, which you need to connect via SSH.

Then, connect to the machine via SSH:

```sh
butze ssh --user dev my-machine
```

The initial credentials, as specified by the image `minimal`, are username `dev` and password `dev`.

## Cleaning up

Once you are done, shut the machine down:

```sh
butze stop my-machine
```

You can start it again at any time. To remove the machine **and all of its data** instead, run:

```sh
butze delete my-machine --force
```

## Where to go next

- [Configuration](../15-setup/30-configuration.md) sets your own defaults, such as the SSH user, CPU cores and memory.
- [Writing an image](../20-images_and_generations/30-image-definition.md) explains how to add your own tools and users.
- [Machine basics](../30-machines/10-basics.md) shows how to give a machine access to your project directories.
