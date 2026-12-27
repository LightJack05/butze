---
icon: lucide/file-code
---

An *image* describes what is installed on your machines and how they are configured. This page covers how to add images to Butze and build them.

## Adding an image

Every directory in `~/.config/butze/images/` that contains a `flake.nix` is an image. The name of the directory is the name of the image:

```
~/.config/butze/images
├── minimal
│   ├── flake.nix
│   └── packages.nix
└── golang
    └── flake.nix
```

The easiest way to get started is to copy one of the [samples](https://github.com/LightJack05/butze/tree/main/samples). To create your own, see [Writing an image](30-image-definition.md).

Image names may contain letters, digits, `.`, `_` and `-`, and have to start with a letter or digit.

## Listing images

```sh
butze image list
```

If an image is missing from the list, look for a warning in the output. Butze ignores entries that have an invalid name, are not a directory, or do not contain a `flake.nix`.

> [!NOTE]
> An image has to be a real directory, not a symlink to one. The files inside of it may be symlinks, for example if you manage them with home-manager.

## Building an image

```sh
butze image build minimal
```

Every successful build creates a new [generation](20-generations.md). Existing generations and machines are not changed. If a build fails or you cancel it, the incomplete generation is removed.

You can build multiple images at once by passing multiple names. They are built in parallel:

```sh
butze image build minimal golang
```

### Using the result in a script

`butze image build` prints the name of the new generation to stdout, and everything else to stderr:

```sh
generation=$(butze --quiet image build minimal)
butze create my-machine --image minimal --generation "$generation"
```

## Updating an image

To update the software in an image, build it again. Which versions you get depends on whether the image contains a `flake.lock` file:

- **Without** a `flake.lock`, Nix looks up the current version of all flake inputs. Building the image again is enough to update it.
- **With** a `flake.lock`, the versions stay the same on every build. To update them, run `nix flake update` inside the image directory before building.

Butze never creates or changes the `flake.lock` itself.

To move an existing machine to the new generation, [rebase it](../30-machines/20-lifecycle.md#rebasing-a-machine).
