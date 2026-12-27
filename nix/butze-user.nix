# Butze user configuration
{ ... }:
{
    ### User
    # Allow sudo without password (the VM usually is a throwaway environment anyway)
    security.sudo.wheelNeedsPassword = false;

    # CAUTION: If you configure your own user, ensure it uses gid/uid 1000! The UID mapping depends on it, and other UID/GIDs will not be properly mapped.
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

    # The data disk's filesystem is created owned by root. Hand its top level to the user on boot,
    # so persistent data can be stored without sudo. Not recursive, existing contents keep their owner.
    systemd.tmpfiles.rules = [ "z /data 0755 dev dev -" ];
}
