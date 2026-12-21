{ config, pkgs, ... }:
{
    virtualisation.diskSize = 20480;

    ### Filesystems — this is what stage 1 + fstab get generated from ###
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
}
