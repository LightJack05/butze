---
icon: lucide/layers
---

A *generation* is the result of building an image: a disk image that machines are based on. This page covers how to list generations and how to remove the ones you no longer need.

## Listing generations

```sh
butze generation list minimal
```

```
GENERATION           BUILT ON
0000000001798033840  2026-12-23 14:50:40
0000000001798249005  2026-12-26 02:36:45
```

The name of a generation is the time it was built at, as a Unix timestamp padded with zeros. When you have to specify a generation, use the full name, including the zeros.

If you have never built the image, this command fails, as there is nothing to list yet.

## How generations are used

When you create or rebase a machine, Butze uses the latest generation, unless you select another one with `--generation`.

A machine never writes to its generation. All changes are stored in the machine's own root overlay, so any number of machines can share one generation.

To see which generation each machine uses, run `butze list`.

## Deleting generations

Generations remain on your disk until you delete them, and each one takes up several gigabytes for a typical image. To delete all generations of an image that no machine uses, run:

```sh
butze generation delete minimal --unused
```

> [!NOTE]
> This also deletes the latest generation, if no machine uses it. You then have to build the image again before you can create a new machine from it.

You can also delete a single generation, or all generations of an image:

```sh
butze generation delete minimal 0000000001798033840
butze generation delete minimal --all
```

Butze refuses to delete generations that are used by a machine. With `--all`, nothing is deleted if any generation of the image is in use.

All of these commands ask for confirmation first. Add `--no-confirm` to skip the question, for example in scripts.

> [!CAUTION]
> Do not delete generations by hand. Machines based on a deleted generation can no longer boot.
