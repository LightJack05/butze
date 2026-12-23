# Nix package for butze.
#
# The runtime tools (virsh, qemu-img, qemu-bridge-helper, virtiofsd, ssh, and
# nix/podman/docker for image builds) are deliberately NOT wrapped into PATH.
# They must come from the host: qemu-bridge-helper has to be setuid, and
# libvirt's session daemon has to match the host's libvirt/qemu setup, neither
# of which a Nix store path can provide.
{
    lib,
    buildGoModule,
    version ? "0.0.0-unstable",
}:
buildGoModule {
    pname = "butze";
    inherit version;

    src = lib.fileset.toSource {
        root = ../..;
        fileset = lib.fileset.unions [
            ../../go.mod
            ../../go.sum
            ../../LICENSE
            ../../LICENSES
            (lib.fileset.fileFilter (file: file.hasExt "go" || file.hasExt "gotmpl") ../..)
        ];
    };

    vendorHash = "sha256-wh8O+YXQYCHbbo6Ui/ooVEjYgBphC3awmb4Z5tnQqO8=";

    env.CGO_ENABLED = 0;
    ldflags = [
        "-s"
        "-w"
    ];

    postInstall = ''
        install -Dm644 LICENSE -t $out/share/licenses/butze
        cp -r LICENSES $out/share/licenses/butze/third-party
    '';

    meta = {
        description = "On-demand development VMs built from NixOS flakes, run under libvirt";
        homepage = "https://github.com/LightJack05/butze";
        license = lib.licenses.mit;
        mainProgram = "butze";
        platforms = lib.platforms.linux ++ lib.platforms.darwin;
    };
}
