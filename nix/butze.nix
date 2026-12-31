# Baseline configuration for a NixOS system that can boot in butze.
# Be careful when overriding defaults in here, since it may cause Butze to not correctly interact with your VM.
# Some options in here also minimize the nixos installation to make it boot faster.
{ lib, ... }:
{
    ### Core System
    # Boot
    boot.loader.systemd-boot.enable = true;
    boot.loader.efi.canTouchEfiVariables = true;
    boot.loader.timeout = 0;

    # Size of the root disk in the VM.
    # Automatically determined by closure size. Override with mkForce if needed.
    virtualisation.diskSize = "auto";
    boot.growPartition = true;

    # Filesystems of a typical Butze VM
    fileSystems."/" = {
        device = "/dev/disk/by-label/nixos";
        fsType = "ext4";
        autoResize = true;
    };
    fileSystems."/boot" = {
        device = "/dev/disk/by-label/ESP";
        fsType = "vfat";
    };
    ### Persistent data disk — survives rebases ###
    # The host attaches data.qcow2 with <serial>butze-data</serial>.
    # autoFormat runs mkfs.ext4 on first boot only (skipped if a filesystem exists).
    fileSystems."/data" = {
        device = "/dev/disk/by-id/virtio-butze-data";
        fsType = "ext4";
        autoFormat = true;
        autoResize = true;
        options = [ "discard" "x-systemd.device-timeout=10s" ];
    };

    # Minimize the initrd, we only boot on virtio devices
    boot.initrd.includeDefaultModules = false;
    # REQUIRED: Ensure virtio works on bootup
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

    ### System configuration
    # Leave the static hostname unset so NixOS doesn't write /etc/hostname.
    # systemd then picks up the hostname from the system.hostname credential passed by butze.
    networking.hostName = lib.mkDefault "";
    # Disable the arp probe for dhcpcd, it's useless in libvirt bridge networks, and takes some time
    networking.dhcpcd.extraConfig = "noarp";

    ### Services
    # REQUIRED: Enable the guest agent, so butze can use it to determine the guest IPs
    services.qemuGuest.enable = true;

    # Serial console for `butze machine console ...` / `virsh console ...`
    boot.kernelParams = [ "console=ttyS0,115200" ];
    systemd.services."serial-getty@ttyS0" = {
        enable = true;
        wantedBy = [ "getty.target" ];
        serviceConfig = {
            Restart = "always";
        };
    };

    # OpenSSH server for SSH into the machine
    services.openssh = {
        enable = true;
        generateHostKeys = true;
        settings = {
            PasswordAuthentication = true;
            KbdInteractiveAuthentication = true;
            PermitRootLogin = "no";
        };
    };

}
