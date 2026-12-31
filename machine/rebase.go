package machine

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/qemuimg"
	"github.com/LightJack05/butze/util"
	"github.com/LightJack05/butze/virsh"
)

// Rebase replaces the machine's overlay with a fresh one on top of the given
// image generation, discarding everything outside of /data.
func Rebase(machineName, imageName, generationName string) error {
	state, err := Stat(machineName)
	if err != nil {
		return fmt.Errorf("unable to check whether machine exists: %w", err)
	}
	if state.PowerState != MachinePowerStateOff {
		return fmt.Errorf("%q: machine cannot be rebased while running. Stop it first.", machineName)
	}
	exists, err := images.Exists(imageName)
	if err != nil {
		return fmt.Errorf("unable to check whether image exists: %w", err)
	}
	if !exists {
		return fmt.Errorf("%q: image does not exist.", imageName)
	}
	exists, err = generation.Exists(imageName, generationName)
	if err != nil {
		return fmt.Errorf("unable to check whether generation exists: %w", err)
	}
	if !exists {
		return fmt.Errorf("%q/%q: generation does not exist for image.", imageName, generationName)
	}

	err = doRebase(machineName, imageName, generationName, state.Metadata.RootDiskSizeGB)
	if err != nil {
		return fmt.Errorf("unable to perform rebase: %w", err)
	}

	err = SetMetadataFromStruct(machineName, &virsh.MachineMetadata{Image: imageName, Generation: generationName, RootDiskSizeGB: state.Metadata.RootDiskSizeGB})
	if err != nil {
		return fmt.Errorf("unable to update machine metadata (list may report incorrect generations or images): %w", err)
	}

	util.ProgressErr("Successfully rebased machine %q onto image %q with generation %q.", machineName, imageName, generationName)

	return nil
}

// doRebase replaces the machine's overlay with a new one on top of the given
// generation.
func doRebase(machineName, imageName, generationName string, rootOverlaySize int) error {
	overlayPath := GetMachineOverlayPath(machineName)
	// Create the new overlay next to the old one and rename it over it, so a
	// failure at any point leaves the machine with its old, working overlay.
	newOverlayPath := overlayPath + ".new"
	err := qemuimg.CreateOverlayDisk(newOverlayPath, images.GetMachineBackingPath(imageName, generationName), qemuimg.QemuImageFormatQCOW2, qemuimg.QemuImageFormatQCOW2, rootOverlaySize)
	if err != nil {
		if rmErr := os.Remove(newOverlayPath); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
			err = fmt.Errorf("%w (additionally, failed to remove %s: %w)", err, newOverlayPath, rmErr)
		}
		return fmt.Errorf("unable to create new overlay disk: %w", err)
	}

	if err := os.Rename(newOverlayPath, overlayPath); err != nil {
		if rmErr := os.Remove(newOverlayPath); rmErr != nil {
			err = fmt.Errorf("%w (additionally, failed to remove %s: %w)", err, newOverlayPath, rmErr)
		}
		return fmt.Errorf("unable to replace old overlay disk: %w", err)
	}
	return nil
}
