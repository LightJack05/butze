---
icon: lucide/diagram-flow-horizontal
---

This page explains the terms used throughout this documentation.

## Images

Images are configured in the Butze configuration directory.
An image here describes a **NixOS configuration**, not a VM disk.
Upon build, an *image* is turned into a *generation*.

## Generations

A *generation* is an instance of a NixOS configuration. A generation is created using the `butze image build` command.
Each created generation is a build of a NixOS configuration at a specific time. This time will become the name of the generation.
In the background, a generation is a qcow2 image file that is the result of the `nix build` command invoked by Butze. It is stored in your user data directory to serve as the base of machines you create.

## Machines

A *machine* describes a single VM that is based on a *generation* of an *image*.
Each machine has its own root overlay, meaning it can independently write into its own Nix store without interfering with other machines.
Additionally, each machine gets a data disk mounted at `/data`, where you can store persistent data.

## Rebasing

*Rebasing* describes the process of moving a machine from one generation of an image to another.
It is accomplished by removing the root overlay and re-creating it cleanly.

> [!CAUTION]
> The root overlay will be discarded when a machine is rebased onto a new generation. Store data in `/data` if you intend to keep it after a rebase.
