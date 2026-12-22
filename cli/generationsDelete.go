package cli

import (
	"errors"
	"fmt"

	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

func (c *GenerationsDeleteCmd) Validate() error {
	switch {
	case c.All && c.Generation != "":
		return errors.New("--all cannot be combined with a generation name.")
	case !c.All && c.Generation == "":
		return errors.New("--all or generation name is required.")
	}
	return nil
}

func isDeleteAllowed(image, generation string) (bool, error) {
	machines, err := machine.Filter(&machine.MachineFilterCriteria{Image: &image, Generation: &generation})
	if err != nil {
		return false, fmt.Errorf("unable to check whether generation is in use: %w", err)
	}
	return len(machines) < 1, nil
}

func (c *GenerationsDeleteCmd) Run() error {
	if c.All {
		if err := deleteAllGenerations(c); err != nil {
			return fmt.Errorf("failed to delete generations: %w", err)
		}
		return nil
	}
	if !c.NoConfirm {
		if !util.IsUserYesNoDefaultNo("Are you sure you want to delete generation %q for image %q? [y/N] ", c.Generation, c.Image) {
			util.Progress("Aborted.")
			return nil
		}
	}

	ok, err := isDeleteAllowed(c.Image, c.Generation)
	if err != nil {
		return fmt.Errorf("failed to check whether generation can be deleted: %w", err)
	}
	if !ok {
		return fmt.Errorf("generation %q of image %q is in use, refusing to delete it.", c.Generation, c.Image)
	}

	if err := generation.Delete(c.Image, c.Generation); err != nil {
		return fmt.Errorf("failed to delete generation: %w", err)
	}

	return nil
}

func deleteAllGenerations(c *GenerationsDeleteCmd) error {
	if !c.NoConfirm {
		if !util.IsUserYesNoDefaultNo("Are you sure you want to delete ALL generations for image %q? [y/N] ", c.Image) {
			util.Progress("Aborted.")
			return nil
		}
	}

	generations, err := generation.List(c.Image)
	if err != nil {
		return fmt.Errorf("unable to validate delete request: list generations: %w", err)
	}
	for _, gen := range generations {
		ok, err := isDeleteAllowed(c.Image, gen)
		if err != nil {
			return fmt.Errorf("failed to check whether generation can be deleted: %w", err)
		}
		if !ok {
			return fmt.Errorf("generation %q of image %q is in use, refusing to delete it.", gen, c.Image)
		}
	}

	if err := generation.DeleteAll(c.Image); err != nil {
		return fmt.Errorf("failed to delete all generations for image %q: %w", c.Image, err)
	}
	return nil
}
