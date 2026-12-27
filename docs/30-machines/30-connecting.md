---
icon: lucide/terminal
---

There are two ways to get a shell on a machine: SSH for daily use, and the serial console for when SSH does not work.

## SSH

The machine has to be running and must have an IP address:

```sh
butze ssh --user dev my-machine
```

If you leave out `--user`, Butze uses `ssh_user` from the [configuration](../15-setup/30-configuration.md#connecting-via-ssh). If that is not set either, `ssh` decides, which usually means your username on the host.

Everything after the name of the machine is passed on to `ssh`. This allows you to run a single command, or to forward a port:

```sh
butze ssh --user dev my-machine uname -a
butze ssh --user dev my-machine -L 8080:localhost:8080
```

Put flags for Butze itself, such as `--user`, before the name of the machine.

### SSH keys

To log in without a password:

1. [Add your public key to the image](../20-images_and_generations/30-image-definition.md#logging-in-with-an-ssh-key), build it, and create or rebase the machine.
2. If `ssh` does not pick up your key automatically, set its path in the configuration:

    ```yaml title="~/.config/butze/config.yaml"
    ssh_key_file: /home/me/.ssh/id_ed25519
    ```

### Host keys

Machines get a new host key whenever they are rebased or created again. `butze ssh` therefore does not check host keys, and does not save them to your `known_hosts` file. You can change this with `ssh_opts_override` in the [advanced options](../15-setup/30-configuration.md#advanced-options).

### Connecting with other tools

Machines are normal hosts on your local network bridge, so any tool that supports SSH can connect to them. Use the IP address shown by `butze list`:

```sh
scp notes.txt dev@192.168.122.158:
```

These tools do check host keys. If one of them warns that the host identification has changed after you have rebased or recreated a machine, remove the old key:

```sh
ssh-keygen -R 192.168.122.158
```

You can reach other services running on a machine in the same way, as long as its firewall allows it. NixOS blocks incoming connections by default, except for SSH. Open additional ports with [`networking.firewall.allowedTCPPorts`](https://search.nixos.org/options?query=networking.firewall.allowedTCPPorts) in your image.

## Serial console

The serial console works without a network connection, for example while a machine is booting:

```sh
butze machine console my-machine
```

If you do not see a login prompt, press ++enter++. To leave the console, press ++ctrl+bracket-right++.

You need a user with a password to log in here, as SSH keys do not work on the console.
