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
    installShellFiles,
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
            ../../completions
            (lib.fileset.fileFilter (file: file.hasExt "go" || file.hasExt "gotmpl") ../..)
        ];
    };

    vendorHash = "sha256-dk6OiaREUYWgs6z/taQZ0TtnewAsv6AKB0Y4sL+fiFE=";

    env.CGO_ENABLED = 0;
    ldflags = [
        "-s"
        "-w"
    ];

    nativeBuildInputs = [ installShellFiles ];

    postInstall = ''
        installShellCompletion --cmd butze \
            --bash completions/butze.bash \
            --zsh completions/_butze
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
