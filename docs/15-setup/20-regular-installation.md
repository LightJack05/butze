---
icon: lucide/download
---

This page sets up Butze on Linux distributions other than NixOS.
It first installs the software Butze depends on, then sets up the network, and finally installs Butze itself.

The commands are given for Arch Linux. On other distributions, install the equivalent packages; the steps that follow the package installation explain what each part has to provide.

> [!NOTE]
> Butze is developed and used on Linux. macOS support is planned, but untested.

## What Butze needs

| Software | Used for |
|---|---|
| libvirt, including `virsh` | Managing the machines |
| QEMU with KVM, including `qemu-img` | Running the machines and creating their disks |
| UEFI firmware for QEMU (OVMF / edk2) | Booting the machines |
| `qemu-bridge-helper` | Connecting machines to the network without root |
| dnsmasq and iptables | Libvirt's default network |
| `virtiofsd` | Mounting host directories into machines |
| Nix, podman or docker | Building images |
| OpenSSH client | `butze ssh` |

Directory mounts need libvirt 10.0 or newer, and read-only directory mounts need libvirt 11.0 or newer. Check your version with `virsh --version`.

## Install libvirt and QEMU

=== "Arch Linux"

    ```sh
    sudo pacman -S --needed libvirt qemu-base virtiofsd dnsmasq iptables openssh
    ```

=== "Other distributions"

    Install the packages that provide the software listed above, using your distribution's package manager.

Then start libvirt, and enable it on boot:

```sh
sudo systemctl enable --now libvirtd.service
```

> [!NOTE]
> This system-wide libvirt service only provides the network. Your machines run in a separate libvirt instance that belongs to your user and is started automatically. Because of that, you neither need root nor membership in the `libvirt` group to use Butze.

## Set up the network

By default, machines connect to the bridge `virbr0`, which belongs to libvirt's `default` network. It gives machines an IP address and access to the internet.

### Start the default network

Start the network, and have it start on every boot:

```sh
sudo virsh net-autostart default
sudo virsh net-start default
```

If libvirt reports that the network is already active, that is fine.

### Allow machines to use the bridge

QEMU connects your machines to the bridge using a small program called `qemu-bridge-helper`. Two things are required for this to work.

First, the bridge must be allowed in `/etc/qemu/bridge.conf`. The file has to contain this line, so add it if it is missing:

```title="/etc/qemu/bridge.conf"
allow virbr0
```

Second, the helper must run with root permissions, meaning it needs the *setuid* bit. Check its permissions:

```sh
ls -l /usr/lib/qemu/qemu-bridge-helper
```

The output has to start with `-rws`. If there is an `x` in place of the `s`, set the bit:

```sh
sudo chmod u+s /usr/lib/qemu/qemu-bridge-helper
```

On Arch Linux, both are already set up by the QEMU packages. On other distributions, the helper may be located in a different directory.

## Install a build tool

Butze needs one of the following to build images:

- **Nix** (default): Install it using your package manager or the [official instructions](https://nixos.org/download/). Then enable flakes by adding this line to `~/.config/nix/nix.conf`:

    ```title="~/.config/nix/nix.conf"
    experimental-features = nix-command flakes
    ```

- **Podman or docker**: Builds run inside a container, so you do not need Nix on your host. You have to [select the tool in the configuration](30-configuration.md#building-images) before building your first image.

## Install Butze

=== "Arch Linux"

    Build and install the package from the Butze repository:

    ```sh
    git clone https://github.com/LightJack05/butze.git
    cd butze/packaging/arch
    makepkg -si
    ```

=== "Nix"

    Install Butze into your Nix profile:

    ```sh
    nix profile add github:LightJack05/butze
    ```

    This only installs Butze itself. Libvirt, QEMU and the other tools still have to come from your distribution.

=== "Go"

    Build and install Butze with Go:

    ```sh
    go install github.com/LightJack05/butze@latest
    ```

    The binary is placed in `~/go/bin` by default. Make sure that this directory is in your `PATH`.

## Set up shell completions

Butze comes with completions for bash and zsh. They complete commands and flags, as well as the names of your machines, images and generations.

=== "Arch Linux"

    The package installs the completions for both shells.

    For bash, they are loaded by the `bash-completion` package, so install it if you do not have it yet:

    ```sh
    sudo pacman -S --needed bash-completion
    ```

=== "Nix"

    The package installs the completions into your Nix profile.

    For bash, they are loaded by `bash-completion`, which you have to install using your distribution's package manager.

    For zsh, add the profile's completions to your `~/.zshrc`, **before** the line that runs `compinit`:

    ```sh title="~/.zshrc"
    fpath=(~/.nix-profile/share/zsh/site-functions $fpath)
    ```

=== "Go"

    `go install` only installs the binary, so download the completions yourself.

    For bash, version 4 or newer and the `bash-completion` package are required:

    ```sh
    mkdir -p ~/.local/share/bash-completion/completions
    curl -fL -o ~/.local/share/bash-completion/completions/butze \
        https://raw.githubusercontent.com/LightJack05/butze/main/completions/butze.bash
    ```

    For zsh:

    ```sh
    mkdir -p ~/.local/share/zsh/site-functions
    curl -fL -o ~/.local/share/zsh/site-functions/_butze \
        https://raw.githubusercontent.com/LightJack05/butze/main/completions/_butze
    ```

    Then add the directory to your `~/.zshrc`, **before** the line that runs `compinit`:

    ```sh title="~/.zshrc"
    fpath=(~/.local/share/zsh/site-functions $fpath)
    ```

    Repeat the download when you update Butze, so that the completions match the installed version.

Zsh only loads completions if its completion system is enabled. Many zsh configurations and frameworks already do this. If yours does not, add this to your `~/.zshrc`:

```sh title="~/.zshrc"
autoload -Uz compinit
compinit
```

Open a new shell, type `butze ` and press ++tab++ to try it out.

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

You can now continue with the [configuration](30-configuration.md), or go straight to the [quick start](../10-introduction/20-quick-start.md#getting-your-first-image).

## Troubleshooting

`virsh uri` does not print `qemu:///session`
:   Butze uses whichever libvirt instance `virsh` connects to by default. Do not run Butze as root, and check whether the environment variable `LIBVIRT_DEFAULT_URI` or the option `uri_default` in `~/.config/libvirt/libvirt.conf` selects a different instance.

A machine does not start, and the error mentions the bridge
:   Check that the `default` network is active, that the bridge is allowed in `/etc/qemu/bridge.conf`, and that `qemu-bridge-helper` has the setuid bit.

A machine with directory mounts does not start
:   Check that `virtiofsd` is installed, and that your libvirt version is recent enough.

Pressing tab does not complete anything after `butze`
:   Open a new shell first. For bash, check that `bash-completion` is installed and loaded by your `~/.bashrc`. For zsh, check that `compinit` runs after any change to `fpath`. If it still does not work, delete zsh's completion cache with `rm ~/.zcompdump*` and open another shell.

Completion works for commands, but not for machines, images or generations
:   The completions get these names from Butze and hide any errors. Run `butze list` or `butze image list` to see what is wrong.

An image build fails because of an experimental feature
:   Enable flakes as described in [Install a build tool](#install-a-build-tool).

To see which commands Butze runs in the background, add `--verbose` to any command.
