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
}
