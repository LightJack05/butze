---
icon: lucide/refresh-cw
---

This page follows a machine through its life: starting, stopping, updating and deleting it.

All commands that change machines accept multiple names, for example `butze start machine-1 machine-2`.

## Listing machines

```sh
butze list
```

```
NAME        POWER STATE  IP(s)            IMAGE    GENERATION
my-machine  running      192.168.122.158  minimal  0000000001798249005
```

Butze only shows and manages machines it has created itself. Your other libvirt VMs are left alone.

Use `--image`, `--generation` and `--power-state` (`on` or `off`) to filter the list. For scripts, `--names-only` prints just the names:

```sh
butze list --power-state on --names-only
```

## Starting a machine

```sh
butze start my-machine --wait
```

Without `--wait`, the command returns immediately, while the machine is still booting. With it, the command returns once the machine has an IP address.

> [!NOTE]
> `--wait` has no time limit. If a machine never gets an IP address, cancel the command with ++ctrl+c++, and use the [serial console](30-connecting.md#serial-console) to find out why.

## Stopping a machine

```sh
butze stop my-machine
```

This asks the machine to shut down and returns immediately. The machine may need a few more seconds until `butze list` shows it as `shut off`.

If a machine does not respond, turn it off forcefully:

```sh
butze stop my-machine --force
```

> [!WARNING]
> `--force` is like pulling the power plug. Unsaved data may be lost.

## Rebasing a machine

A rebase moves a machine to a different generation. Use it to update a machine after you have built a new generation of its image, or to reset it to a clean state.

> [!CAUTION]
> A rebase permanently deletes everything on the machine, except for `/data`. This includes the home directories. Mounted host directories are not affected.

To update a machine to the latest generation of its image:

1. Build a new generation:

    ```sh
    butze image build minimal
    ```

2. Stop the machine, and wait until `butze list` shows it as `shut off`:

    ```sh
    butze stop my-machine
    ```

3. Rebase the machine, and confirm the question with `y`:

    ```sh
    butze rebase my-machine
    ```

4. Start it again:

    ```sh
    butze start my-machine --wait
    ```

The machine keeps its name, its resources, its mounts and its data disk. If it has an [init script](10-basics.md#running-a-script-on-first-boot), the script runs again on the next boot.

You can also choose a specific generation, or a different image:

```sh
butze rebase my-machine --generation 0000000001798033840
butze rebase my-machine --image golang
```

To go back to an older generation, rebase onto it in the same way. Add `--no-confirm` to skip the question in scripts.

## Deleting a machine

```sh
butze delete my-machine
```

The machine has to be shut off. To turn it off forcefully and delete it in one step, add `--force`.

> [!CAUTION]
> This deletes the machine and **all of its disks, including `/data`**. Butze does not ask for confirmation.

The generation the machine was based on is kept. See [Deleting generations](../20-images_and_generations/20-generations.md#deleting-generations) to free up its space.
