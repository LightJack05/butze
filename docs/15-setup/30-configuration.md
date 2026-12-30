---
icon: lucide/settings
---

Butze works without any configuration. To change its defaults, create the file `~/.config/butze/config.yaml`.

You only need to add the options you want to change. All others keep their default value.

## Example

This configuration sets a default image, gives machines more resources, and connects via SSH as the user `dev`:

```yaml title="~/.config/butze/config.yaml"
ssh_user: dev

vm_defaults:
  image: minimal
  cpu_cores: 4
  memory_mb: 8192
```

With it, `butze create my-machine` and `butze ssh my-machine` work without any further flags.

> [!NOTE]
> Butze refuses to run if an option has an invalid value, and attempts to provide information on what is invalid. If the config does not parse, butze may not provide detailed information. Options with a misspelled name are silently ignored.

## Building images

| Option | Default | Description |
|---|---|---|
| `builder_mode` | `host` | Tool to build images with: `host`, `podman` or `docker` |
| `builder_image` | `docker.io/nixos/nix:latest` | Container image to build in. Not used in `host` mode |

- `host` uses the Nix installation on your host, which must have flakes enabled.
- `podman` and `docker` run Nix inside a container. The container is removed after every build, so each build downloads all required packages again. Your user needs to be able to run containers with access to `/dev/kvm`.

## Defaults for new machines

These options are part of the `vm_defaults` section. They are applied when a machine is **created**, so changing them does not affect existing machines. Most of them can be overridden with a flag of `butze create`.

| Option | Default | Flag | Description |
|---|---|---|---|
| `image` | `default` | `--image` | Image to create machines from |
| `cpu_cores` | `2` | `--cores` | Number of CPU cores |
| `memory_mb` | `2048` | `--memory-mb` | Memory in MiB |
| `data_disk_size_gb` | `10` | `--data-disk-size-gb` | Maximum size of the data disk in GiB |
| `dir_mounts` | none | `-m`, `--dir-mounts` | List of host directories to mount |
| `mount_provider` | `virtiofs` | `--mount-provider` | How directories are mounted: `virtiofs` or `9p` |
| `mount_uid` | `1000` | | User ID that owns mounted files inside the machine (`virtiofs` only) |
| `mount_gid` | `1000` | | Group ID that owns mounted files inside the machine (`virtiofs` only) |
| `network_bridge` | `virbr0` | `--bridge` | Host bridge to connect machines to |
| `domain_type` | `kvm` | `--hypervisor` | Hypervisor: `kvm`, `qemu` (slow, no hardware acceleration) or `hvf` (macOS) |
| `cpu_architecture` | same as host | | `x86_64` or `aarch64` |
| `machine_type` | `q35` on x86_64, `virt` on aarch64 | | Machine type, as named by libvirt |

`mount_provider` and `domain_type` default to `9p` and `hvf` on macOS.

Directory mounts use the same format as on the command line, which is described in [Mounting directories](../30-machines/10-basics.md#mounting-directories). Use absolute paths, as `~` is not expanded here:

```yaml
vm_defaults:
  dir_mounts:
    - /home/me/src:/home/dev/src:rw
    - /home/me/reference:/home/dev/reference
```

If you pass `-m` to `butze create`, it **replaces** this list instead of adding to it.

If you use a bridge other than `virbr0`, it has to be allowed in `/etc/qemu/bridge.conf`, as explained in the [installation guide](20-regular-installation.md#allow-machines-to-use-the-bridge).

## Connecting via SSH

| Option | Default | Description |
|---|---|---|
| `ssh_user` | none | User to connect as. If unset, `ssh` decides, which usually means your username on the host |
| `ssh_key_file` | none | Path of the private key to use, passed to `ssh -i` |

## Advanced options

The options in the `i_know_what_im_doing_config` section change core parts of Butze. A wrong value can break Butze in unexpected ways.

`libvirt_domain_xml_template_override`
:   Replaces the template Butze creates the libvirt domain XML of new machines from. The value is the template itself, not a path. It uses the Go [text/template](https://pkg.go.dev/text/template) syntax. Start from the [built-in template](https://github.com/LightJack05/butze/blob/main/config/libvirt-linux.xml.gotmpl), and keep its `<metadata>` section: Butze uses it to recognize its own machines.

`ssh_opts_override`
:   Replaces the options `butze ssh` passes to `ssh` by default, which turn off [host key checking](../30-machines/30-connecting.md#host-keys). The value is a list with one entry per argument. `ssh_key_file` still applies.

    ```yaml
    i_know_what_im_doing_config:
      ssh_opts_override: ["-o", "StrictHostKeyChecking=accept-new"]
    ```

## Where Butze stores its files

| Path | Contents |
|---|---|
| `~/.config/butze/config.yaml` | Configuration |
| `~/.config/butze/images/<image>/` | Images |
| `~/.local/share/butze/imageGenerations/<image>/<generation>/` | Generations |
| `~/.local/share/butze/disks/<machine>/` | Root overlay and data disk of a machine |

If `XDG_CONFIG_HOME` or `XDG_DATA_HOME` is set, Butze uses it instead of `~/.config` or `~/.local/share`. On macOS, everything is stored in `~/Library/Application Support/butze/`.
