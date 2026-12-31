---
icon: lucide/monitor
---

A *machine* is a virtual machine based on a generation of an image. This page covers how to create machines and choose what they have access to.

> [!TIP]
> All commands on this page are shortcuts. `butze create` is the same as `butze machine create`, for example. The only machine command without a shortcut is `butze machine console`.

## Creating a machine

You need at least one [generation](../20-images_and_generations/20-generations.md) of an image to create a machine:

```sh
butze create my-machine --image minimal
```

This creates the machine, but does not start it yet. If you leave out `--image`, Butze uses the default image from your [configuration](../15-setup/30-configuration.md#defaults-for-new-machines).

You can create multiple machines at once. All of them get the same settings:

```sh
butze create machine-1 machine-2 --image minimal
```

Machine names may contain letters, digits, `.`, `_` and `-`, and have to start with a letter or digit.

## Choosing resources

Use flags to change the resources of a machine:

```sh
butze create my-machine --image minimal --cores 4 --memory-mb 8192 --data-disk-size-gb 50
```

The data disk only takes up as much space on your host as the machine has written to it.

The most common flags are:

| Flag | Description |
|---|---|
| `--image` | Image to use |
| `--generation` | Generation to use, instead of the latest one |
| `--cores` | Number of CPU cores |
| `--memory-mb` | Memory in MiB |
| `--data-disk-size-gb` | Maximum size of the data disk in GiB |
| `-m`, `--dir-mounts` | Host directory to mount |
| `--init` | Script to run on first boot |

Run `butze create --help` for all of them.

> [!NOTE]
> Butze has no command to change these settings later. To change them, delete the machine and create it again.

## Mounting directories

By default, a machine cannot access any files on your host. Use `-m` to share a directory with it:

```sh
butze create my-machine --image minimal -m ~/src/project:/home/dev/project:rw
```

The format is `<host-path>:<vm-path>[:ro|rw]`:

- The host path must be an existing directory. It can be relative to your current directory.
- The path inside the machine must be absolute.
- Mounts are **read-only**, unless you add `:rw`.

To mount multiple directories, repeat the flag:

```sh
butze create my-machine --image minimal -m ~/src/project:/home/dev/project:rw -m ~/reference:/home/dev/reference
```

> [!CAUTION]
> A machine can change and delete everything in a directory mounted with `:rw`. Only share what the machine really needs.

### File ownership

Butze translates the owner of mounted files between your host and the machine:

- Files that belong to you on the host belong to the user with the ID 1000 inside the machine. In the sample images, this is the user `dev`.
- Files created by that user or by root inside the machine belong to you on the host.
- Other users inside the machine cannot create files, and get the error `Invalid argument`. This also happens if the user has the right user ID, but a different primary group.

The IDs can be changed with `mount_uid` and `mount_gid` in the [configuration](../15-setup/30-configuration.md#defaults-for-new-machines). This translation only applies to the default mount provider, `virtiofs`.

## Running a script on first boot

> [!CAUTION]
> The contents of the script are included in the commandline, and therefore may be read by other users on the system. Ensure you do not put credentials inline!

Use `--init` to pass a script that sets up the machine. The flag takes the script itself, so use `cat` to pass a file:

```sh
butze create my-machine --image minimal --init "$(cat setup.sh)"
```

The script is executed by `sh` as root, once the network is online. It does not run again on later boots, but it does run again after a [rebase](20-lifecycle.md#rebasing-a-machine), as this resets the machine.

> [!NOTE]
> `butze start --wait` does not wait for the script to finish.

If something goes wrong, take a look at the log inside the machine:

```sh
sudo journalctl -u vm-setup
```

## Where to store data

A machine has two disks, which behave differently:

| Location | Kept when stopped | Kept after a rebase |
|---|---|---|
| `/data` (data disk) | Yes | Yes |
| Everything else, including `/home` (root overlay) | Yes | **No** |

In the sample images, `/data` belongs to the user `dev`, so you can store files there right away. If your image defines its own user, see [Defining your own user](../20-images_and_generations/30-image-definition.md#defining-your-own-user).

Mounted host directories are stored on your host, and are not affected by a rebase either.
