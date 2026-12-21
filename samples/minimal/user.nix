{ config, pkgs, ... }:
{
    security.sudo.wheelNeedsPassword = false;

    users.users.dev = {
        isNormalUser = true;
        extraGroups = [
            "wheel"
        ];
        initialPassword = "dev";
    };
}
