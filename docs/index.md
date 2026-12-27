---
icon: lucide/houses
---

# Butze - isolated dev environments, ready in seconds

Butze is a tool to manage on-demand dev VMs that are ready to use in seconds.
It's built as a tool to isolate your development workloads, both from each other and from your host machine.
It can help you manage toolchains for different projects, keep your data safe from supply chain attacks, or simply provide an isolated test environment for your software.

Want to check it out? Take a look at the [quick start guide](10-introduction/20-quick-start.md)!

## Architecture

Butze uses libvirt to manage its VMs. For advanced users, the domain XML can be customized with a custom template.
When a new environment is requested, instead of building an entirely new VM from scratch, Butze simply overlays the existing image generation with an overlay disk. This means that the new machine behaves just like you would expect, while being both deduplicated to save storage, and easily updated.

## Images

An image in Butze is simply a NixOS configuration, provided as a Nix flake output.
Nix is a fully declarative language, meaning you tell it what you want, and the image build produces a matching image.
Every build creates a new generation, which can then be used to create a new machine.

## Reading this documentation

The pages build on each other, so you can read them from top to bottom:

1. **Introduction** explains the [concepts](10-introduction/10-concepts.md) behind Butze, and gets your first machine running.
2. **Setup** covers the installation on [NixOS](15-setup/10-nixos-installation.md) and [other distributions](15-setup/20-regular-installation.md), as well as the [configuration](15-setup/30-configuration.md).
3. **Images and generations** shows how to [build](20-images_and_generations/10-images.md) and [write](20-images_and_generations/30-image-definition.md) images.
4. **Machines** describes how to [create](30-machines/10-basics.md), [manage](30-machines/20-lifecycle.md) and [connect to](30-machines/30-connecting.md) machines.
