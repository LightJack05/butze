{ config, pkgs, ... }:
{
    users.users.dev.openssh.authorizedKeys.keys = [
        "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJfCoF/uQHXC0wOZqZ6X8y/XmM2xN1C5Ah1QQHNFUmju LightJack05@Banana-Book"
    ];

    ### Packages — becomes the sw/ buildEnv, lands on PATH ###
    environment.systemPackages = with pkgs; [
        vim
        git
    ];
}
