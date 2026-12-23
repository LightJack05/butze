#!/usr/bin/env bash
# Builds the Arch package in CI from a local checkout instead of GitHub, so a
# PR builds its own code rather than main.
#
# Usage: ci-build.sh <repo-dir> <commit> <out-dir>
# Must run as root inside an Arch Linux container (e.g. archlinux:base-devel).
# The repo checkout needs full history (fetch-depth: 0) for pkgver().
set -euo pipefail

repo=$(realpath "${1:?usage: ci-build.sh <repo-dir> <commit> <out-dir>}")
commit=${2:?missing commit}
out=$(realpath -m "${3:?missing out-dir}")

pacman -Syu --noconfirm --needed base-devel git go

# The checkout is owned by the runner's uid, not by the build user.
git config --system --add safe.directory '*'

# makepkg refuses to run as root.
id builder &>/dev/null || useradd -m builder

work=$(mktemp -d)
cp "$repo/packaging/arch/PKGBUILD" "$work/"
sed -i "s|^source=.*|source=(\"\$_pkgname::git+file://$repo#commit=$commit\")|" "$work/PKGBUILD"
chown -R builder: "$work"

# --nodeps: the runtime deps (libvirt, qemu, ...) aren't needed to build.
(cd "$work" && sudo -u builder -H makepkg --nodeps --noconfirm)

mkdir -p "$out"
find "$work" -maxdepth 1 -name '*.pkg.tar.zst' ! -name '*-debug-*' -exec cp -t "$out" {} +
ls -l "$out"
