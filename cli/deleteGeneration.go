package cli

import (
	"errors"
	"fmt"

	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/util"
)

func (c *DeleteImageGenerationCmd) Validate() error {
	switch {
	case c.All && c.Generation != "":
		return errors.New("--all cannot be combined with a generation name.")
	case !c.All && c.Generation == "":
		return errors.New("--all or generation name is required.")
	}
	return nil
}

func (c *DeleteImageGenerationCmd) Run() error {
	if c.All {
		if err := deleteAllGenerations(c); err != nil {
			return fmt.Errorf("failed to delete generations: %w", err)
		}
		return nil
	}
	if !c.NoConfirm {
		if !util.IsUserYesNo("Are you sure you want to delete generation %q for image %q? [Y/n] ", c.Generation, c.Image) {
			fmt.Println("Aborted.")
			return nil
		}
	}

	if err := images.DeleteGeneration(c.Image, c.Generation); err != nil {
		return fmt.Errorf("failed to delete generation: %w", err)
	}

	return nil
}

func deleteAllGenerations(c *DeleteImageGenerationCmd) error {
	if !c.NoConfirm {
		if !util.IsUserYesNo("Are you sure you want to delete ALL generations for image %q? [Y/n] ", c.Image) {
			fmt.Println("Aborted.")
			return nil
		}
	}
	if err := images.DeleteAllGenerations(c.Image); err != nil {
		return fmt.Errorf("failed to delete all generations for image %q: %w", c.Image, err)
	}
	return nil
}
