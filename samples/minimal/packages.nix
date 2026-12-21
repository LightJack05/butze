{ config, pkgs, ... }:
{
    ### Packages — becomes the sw/ buildEnv, lands on PATH ###
    environment.systemPackages = with pkgs; [
        vim
        git
    ];
}
