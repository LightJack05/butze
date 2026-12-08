{ config, pkgs, ... }:

{
  ### Boot ###
  boot.loader.systemd-boot.enable = true;
  boot.loader.efi.canTouchEfiVariables = true;
  boot.growPartition = true;
  boot.loader.timeout = 0;
  boot.kernelParams = [ "console=ttyS0,115200" ];

  nix.settings.experimental-features = [ "nix-command" "flakes" ];

  systemd.services."serial-getty@ttyS0" = {
    enable = true;
    wantedBy = [ "getty.target" ];
    serviceConfig = {
      Restart = "always";
    };
  };

  boot.initrd.availableKernelModules = [
    "virtio_pci"    # the PCI transport — needed for any virtio device
    "virtio_blk"    # block device → root shows up as /dev/vda
    "virtio_scsi"   # only if you attach via virtio-scsi instead
  ];

  networking.hostName = "nixos";
  time.timeZone = "Europe/Berlin";

  system.stateVersion = "26.05";

  services.qemuGuest.enable = true;
}
