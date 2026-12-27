# butze

butze manages on-demand development VMs. You describe a VM image as a NixOS flake, butze builds it into a disk image, and you create, start, rebase and throw away machines based on it with a single command. Machines run under libvirt as your own user, without root.

> [!NOTE]
> butze is in early development. It is used on Linux; macOS support is planned but untested, as I am missing the hardware. (and it will probably explode on MacOS immediately.)

## Detailed docs

If you want to run butze, check out the [full documentation](https://lightjack05.github.io/butze/).

## How it works

butze works with three kinds of things:

- **Images** are NixOS flakes, one directory per image in butze's images directory.
- **Generations** are built disk images of an image. Every `butze image build` creates a new generation, named after the Unix time it was built at.
- **Machines** are libvirt VMs. Each machine boots from an overlay disk on top of a generation, so the generation itself is never modified, plus a persistent data disk of its own.

Rebasing a machine replaces its overlay with a fresh one on top of another generation. Everything outside the data disk is reset, so you can update a machine to a new image build without losing the data you keep on the data disk.

## Requirements

- libvirt with QEMU/KVM, including `virsh` and `qemu-img`.
- A host bridge the VMs can attach to through `qemu-bridge-helper`. By default that is `virbr0`, libvirt's default network. The bridge must be allowed in the helper's `bridge.conf`.
- `virtiofsd` for directory mounts with virtiofs (the default on Linux).
- Nix with flakes enabled to build images on the host, or podman or docker to build them in a container.

## Usage

Build an image into a new generation:

```sh
butze image list
butze image build minimal
butze generation list minimal
```

Create a machine from the latest generation, mount a project into it and start it:

```sh
butze machine create dev --image minimal -m ~/src/project:/home/dev/project:rw
butze machine start dev --wait
butze machine list
```

`--wait` returns once the guest agent reports an IP address, which `machine list` then shows.

Update the machine to a newer generation:

```sh
butze image build minimal
butze machine stop dev
butze machine rebase dev
```

Every command has `--help`. The global flags `-q`/`--quiet` and `-v`/`--verbose` hide progress output or add debug output.

## Files

butze keeps its files in the user's config and data directories:

| Path (Linux) | Contents |
|---|---|
| `~/.config/butze/config.yaml` | Configuration, optional |
| `~/.config/butze/images/<image>/` | Image flakes |
| `~/.local/share/butze/imageGenerations/<image>/<generation>/` | Built generations |
| `~/.local/share/butze/disks/<machine>/` | Machine disks |

`XDG_CONFIG_HOME` and `XDG_DATA_HOME` are respected. On macOS, both live in `~/Library/Application Support/butze/`.

The configuration file sets defaults for new machines (CPU, memory, disk size, mounts, network bridge, …) and how images are built. Command line flags take precedence. Full documentation of the configuration will follow.

## Samples

The [`samples`](samples) directory contains example images to start your own from.

## License

butze is licensed under the [MIT License](LICENSE).
