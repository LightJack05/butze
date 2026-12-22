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

func Rebase(machineName, imageName, generationName string, noconfirm bool) error {
	// Skip wrapping errors, it wouldn't add anything useful
	if noconfirm {
		return rebaseMachine(machineName, imageName, generationName)
	}
	ok := util.IsUserYesNoDefaultNo("CAUTION: Rebasing the machine will IRREVOCABLY delete contents of / outside of /data. Continue? [y/N] ")
	if !ok {
		fmt.Println("Aborted.")
		os.Exit(1)
	}
	return rebaseMachine(machineName, imageName, generationName)
}

func rebaseMachine(machineName, imageName, generationName string) error {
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

	err = doRebase(machineName, imageName, generationName)
	if err != nil {
		return fmt.Errorf("unable to perform rebase: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Successfully rebased machine %q onto image %q with generation %q.\n", machineName, imageName, generationName)

	err = SetMetadataFromStruct(machineName, &virsh.MachineMetadata{Image: imageName, Generation: generationName})
	if err != nil {
		return fmt.Errorf("unable to update machine metadata (list may report incorrect generations or images): %w", err)
	}

	return nil
}

func doRebase(machineName, imageName, generationName string) error {
	overlayPath := GetMachineOverlayPath(machineName)
	// Create the new overlay next to the old one and rename it over it, so a
	// failure at any point leaves the machine with its old, working overlay.
	newOverlayPath := overlayPath + ".new"
	err := qemuimg.CreateOverlayDisk(newOverlayPath, images.GetMachineBackingPath(imageName, generationName), qemuimg.QemuImageFormatQCOW2, qemuimg.QemuImageFormatQCOW2)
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
