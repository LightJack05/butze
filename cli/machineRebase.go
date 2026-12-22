package cli

import (
	"errors"
	"fmt"

	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

// Run rebases the machine after asking for confirmation.
func (c *MachineRebaseCmd) Run() error {
	imageTarget, generationTarget, err := getDefaultValuesForRebaseOp(c)
	if err != nil {
		return fmt.Errorf("could not determine implicit defaults for rebase: %w", err)
	}
	if !c.NoConfirm {
		if !util.IsUserYesNoDefaultNo("CAUTION: Rebasing the machine will IRREVOCABLY delete contents of / outside of /data. Continue? [y/N] ") {
			return errors.New("aborted.")
		}
	}
	return machine.Rebase(c.Name, imageTarget, generationTarget)
}

// getDefaultValuesForRebaseOp fills in the target image and generation, which
// default to the machine's current image and that image's latest generation.
func getDefaultValuesForRebaseOp(c *MachineRebaseCmd) (imageTarget, generationTarget string, err error) {
	imageTarget = c.Image
	generationTarget = c.Generation
	if imageTarget == "" {
		statResult, err := machine.Stat(c.Name)
		if err != nil {
			return "", "", fmt.Errorf("unable to determine machine state: %w", err)
		}
		imageTarget = statResult.Metadata.Image
	}
	if generationTarget == "" {
		generationTarget, err = generation.Latest(imageTarget)
		if err != nil {
			return "", "", fmt.Errorf("unable to determine latest generation for image: %w", err)
		}
	}
	return
}
