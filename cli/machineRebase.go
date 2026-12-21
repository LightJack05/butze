package cli

import (
	"fmt"

	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/machine"
)

func (c *MachineRebaseCmd) Run() error {
	imageTarget, generationTarget, err := getDefaultValuesForRebaseOp(c)
	if err != nil {
		return fmt.Errorf("could not determine implicit defaults for rebase: %w", err)
	}
	return machine.Rebase(c.Name, imageTarget, generationTarget, c.NoConfirm)
}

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
