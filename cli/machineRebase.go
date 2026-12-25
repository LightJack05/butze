package cli

import (
	"errors"
	"fmt"
	"sync"

	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

// Run rebases the machine after asking for confirmation.
func (c *MachineRebaseCmd) Run() error {
	if !c.NoConfirm {
		if !util.IsUserYesNoDefaultNo("CAUTION: Rebasing the machine will IRREVOCABLY delete contents of / outside of /data. Continue? [y/N] ") {
			return errors.New("aborted.")
		}
	}
	names := util.UniqStringSlice(c.Names)
	var wg sync.WaitGroup
	errsChan := make(chan error, len(names))
	for _, name := range names {
		wg.Go(func() {
			errsChan <- rebaseMachine(name, c)
		})
	}
	wg.Wait()

	close(errsChan)
	var errs []error
	for err := range errsChan {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func rebaseMachine(name string, c *MachineRebaseCmd) error {
	imageTarget, generationTarget, err := getDefaultValuesForRebaseOp(name, c)
	if err != nil {
		return fmt.Errorf("could not determine implicit defaults for rebase of machine %q: %w", name, err)
	}
	if err := machine.Rebase(name, imageTarget, generationTarget); err != nil {
		return fmt.Errorf("unable to rebase machine %q: %w", name, err)
	}
	return nil
}

// getDefaultValuesForRebaseOp fills in the target image and generation, which
// default to the machine's current image and that image's latest generation.
func getDefaultValuesForRebaseOp(name string, c *MachineRebaseCmd) (imageTarget, generationTarget string, err error) {
	imageTarget = c.Image
	generationTarget = c.Generation
	if imageTarget == "" {
		statResult, err := machine.Stat(name)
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
