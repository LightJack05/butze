# Samples

Example images for butze. Each directory is a NixOS flake that butze can build into a generation.

## Using a sample

Copy the sample into butze's images directory, then build it:

```sh
cp -r samples/<sample> ~/.config/butze/images/<sample>
butze image build <sample>
```

The directory name becomes the image name. Adjust the copy to your needs; butze builds whatever is in the images directory.

## Writing your own image

An image is a directory containing a `flake.nix`. Files in it can be symlinks, e.g. when managed by home-manager: butze builds from a temporary copy with symlinks resolved. The flake therefore can't refer to files outside its directory by relative path.

butze relies on the following:

- **Build output:** the flake defines `nixosConfigurations.butze`, and butze builds its `config.system.build.images.qemu-efi` output. The machine boots it with UEFI.
- **Data disk:** every machine gets a persistent data disk, attached as `/dev/disk/by-id/virtio-butze-data`. Mount it somewhere (the samples use `/data`) and keep anything there that should survive a rebase; everything else is reset.
- **Guest agent:** enable `services.qemuGuest.enable`. butze reads the machine's IP addresses through it, which `machine list` and `machine start --wait` need.
- **Directory mounts:** mounts are passed to the guest as additional fstab entries through a systemd credential (`fstab.extra`). The guest needs the `virtiofs` module, or `9p` and `9pnet_virtio` for 9p.
- **Mount owner:** with virtiofs, mounted files appear as owned by the uid and gid set in `vm_defaults.mount_uid` and `vm_defaults.mount_gid` (default 1000). Give your user that uid and gid.
- **Init script:** `machine create --init` passes a script that runs once on first boot, through a systemd credential (`vm.setup`).
- **Serial console:** optional, but a getty on `ttyS0` lets you log in with `virsh console`.
