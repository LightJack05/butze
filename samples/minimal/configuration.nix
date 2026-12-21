{ config, pkgs, ... }:

{
    ### Boot ###
    boot.loader.systemd-boot.enable = true;
    boot.loader.efi.canTouchEfiVariables = true;
    boot.growPartition = false;
    boot.loader.timeout = 0;
    boot.kernelParams = [ "console=ttyS0,115200" ];

    nix.settings.experimental-features = [
        "nix-command"
        "flakes"
    ];

    systemd.services."serial-getty@ttyS0" = {
        enable = true;
        wantedBy = [ "getty.target" ];
        serviceConfig = {
            Restart = "always";
        };
    };

    networking.hostName = "nixos";
    networking.dhcpcd.extraConfig = "noarp";
    time.timeZone = "Europe/Berlin";

    system.stateVersion = "26.05";

    services.qemuGuest.enable = true;

    boot.initrd.includeDefaultModules = false;
    boot.initrd.availableKernelModules = [
        "virtio_net"
        "virtio_pci"
        "virtio_mmio"
        "virtio_blk"
        "virtio_scsi"
        "9p"
        "9pnet_virtio"
        "virtiofs"
    ];
    boot.initrd.kernelModules = [
        "virtio_balloon"
        "virtio_console"
        "virtio_rng"
        "virtio_gpu"
    ];
}
