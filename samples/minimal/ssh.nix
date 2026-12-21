{ config, pkgs, ... }:
{
    #services.cloud-init = {
    #  enable = true;
    #};

    #systemd.services.cloud-init-local = {
    #  after = [ "var-lib-cloud-seed-nocloud.mount" ];
    #  requires = [ "var-lib-cloud-seed-nocloud.mount" ];
    #};

    #fileSystems."/var/lib/cloud/seed/nocloud" = {
    #  device = "cloudinit"; # == <target dir='myshare'/>
    #  fsType = "virtiofs";
    #  options = [ "ro" ];
    #};

    services.openssh = {
        enable = true;
        generateHostKeys = true;
        settings = {
            PasswordAuthentication = false;
            KbdInteractiveAuthentication = false;
            PermitRootLogin = "no";
        };
    };
}
