package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

// Validate requires exactly one of --all or a generation name.
func (c *GenerationsDeleteCmd) Validate() error {
	switch {
	case c.Unused && c.Generation != "":
		return errors.New("--unused cannot be combined with a generation name.")
	case c.All && c.Generation != "":
		return errors.New("--all cannot be combined with a generation name.")
	case !c.All && !c.Unused && c.Generation == "":
		return errors.New("--all, --unused or generation name is required.")
	case c.All && c.Unused:
		return errors.New("--all and --unused cannot be used together.")
	}
	return nil
}

// isDeleteAllowed reports whether no machine uses the generation.
func isDeleteAllowed(image, generation string) (bool, error) {
	machines, err := machine.Filter(&machine.MachineFilterCriteria{Image: &image, Generation: &generation})
	if err != nil {
		return false, fmt.Errorf("unable to check whether generation is in use: %w", err)
	}
	return len(machines) < 1, nil
}

// Run deletes the requested generation(s) after checking they are unused and
// asking for confirmation.
func (c *GenerationsDeleteCmd) Run() error {
	if c.All {
		if err := deleteAllGenerations(c); err != nil {
			return fmt.Errorf("failed to delete generations: %w", err)
		}
		return nil
	}
	if c.Unused {
		if err := deleteUnusedGenerations(c); err != nil {
			return fmt.Errorf("unable to delete unused generations: %w", err)
		}
		return nil
	}
	// Check before asking, so the user isn't asked to confirm a delete that
	// would be refused anyway.
	ok, err := isDeleteAllowed(c.Image, c.Generation)
	if err != nil {
		return fmt.Errorf("failed to check whether generation can be deleted: %w", err)
	}
	if !ok {
		return fmt.Errorf("generation %q of image %q is in use, refusing to delete it.", c.Generation, c.Image)
	}

	if !c.NoConfirm {
		if !util.IsUserYesNoDefaultNo("Are you sure you want to delete generation %q for image %q? [y/N] ", c.Generation, c.Image) {
			util.Progress("Aborted.")
			return nil
		}
	}

	if err := generation.Delete(c.Image, c.Generation); err != nil {
		return fmt.Errorf("failed to delete generation: %w", err)
	}

	return nil
}

func deleteUnusedGenerations(c *GenerationsDeleteCmd) error {
	generations, err := generation.List(c.Image)
	if err != nil {
		return fmt.Errorf("unable to validate delete request: list generations: %w", err)
	}
	generationsToDelete, err := filterDeleteableGenerations(generations, c.Image)
	if err != nil {
		return fmt.Errorf("failed to filter for deletable generations: %w", err)
	}
	if len(generationsToDelete) < 1 {
		// nothing to do!
		util.Progress("No image generations for %q are unused. Nothing to do!", c.Image)
		return nil
	}
	// ask as late as possible
	if !c.NoConfirm {
		fmt.Fprintf(os.Stderr, "The following generations of image %q are unused and will be deleted:\n", c.Image)
		fmt.Fprintf(os.Stderr, "%s\n\n", strings.Join(generationsToDelete, "\n"))
		if !util.IsUserYesNoDefaultNo("Are you sure you want to continue? [y/N] ") {
			util.Progress("Aborted.")
			return nil
		}
	}

	for _, gen := range generationsToDelete {
		err := generation.Delete(c.Image, gen)
		if err != nil {
			return fmt.Errorf("unable to delete generation: %w", err)
		}
		fmt.Println(gen)
	}

	return nil
}

// filterDeleteableGenerations filters the given generations and returns only those that can be safely deleted. Note: This function exists to avoid a filter operation per gen.
func filterDeleteableGenerations(generations []string, image string) (deleteable []string, err error) {
	machines, err := machine.Filter(&machine.MachineFilterCriteria{Image: &image})
	usedGenerationSet := make(map[string]struct{})
	if err != nil {
		return nil, fmt.Errorf("unable to check whether generation is in use: %w", err)
	}
	for _, machine := range machines {
		usedGenerationSet[machine.Metadata.Generation] = struct{}{}
	}
	for _, gen := range generations {
		_, ok := usedGenerationSet[gen]
		if !ok {
			deleteable = append(deleteable, gen)
		}
	}
	return
}

// deleteAllGenerations deletes all generations of the image, if none of them is
// in use.
func deleteAllGenerations(c *GenerationsDeleteCmd) error {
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

	// Asked only after the in-use checks, so the user isn't asked to confirm
	// a delete that would be refused anyway.
	if !c.NoConfirm {
		if !util.IsUserYesNoDefaultNo("Are you sure you want to delete ALL generations for image %q? [y/N] ", c.Image) {
			util.Progress("Aborted.")
			return nil
		}
	}

	if err := generation.DeleteAll(c.Image); err != nil {
		return fmt.Errorf("failed to delete all generations for image %q: %w", c.Image, err)
	}
	return nil
}
