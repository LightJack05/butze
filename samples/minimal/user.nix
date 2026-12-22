{ config, pkgs, ... }:
{
    security.sudo.wheelNeedsPassword = false;

    # uid/gid are pinned to match butze's vm_defaults.mount_uid/mount_gid (default 1000),
    # so directory mounts are owned by this user.
    users.groups.dev.gid = 1000;

    users.users.dev = {
        isNormalUser = true;
        uid = 1000;
        group = "dev";
        extraGroups = [
            "wheel"
        ];
        initialPassword = "dev";
    };
}
