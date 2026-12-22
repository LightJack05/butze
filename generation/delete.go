package generation

import (
	"fmt"
	"os"

	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/util"
)

func Delete(image, generation string) error {
	if err := images.ValidateImageName(image); err != nil {
		return fmt.Errorf("invalid image name: %q: %w", image, err)
	}
	if err := images.ValidateGenerationName(generation); err != nil {
		return fmt.Errorf("invalid generation name: %q: %w", generation, err)
	}
	imageGenerationDirPath := GetGenerationPath(image, generation)
	imageDir, err := os.Stat(imageGenerationDirPath)
	if err != nil {
		return fmt.Errorf("cannot stat generation: %w", err)
	}
	if !imageDir.IsDir() {
		return fmt.Errorf("image generation %q is not a directory.", imageGenerationDirPath)
	}
	if err := os.RemoveAll(imageGenerationDirPath); err != nil {
		return fmt.Errorf("cannot delete generation: %w", err)
	}

	return nil
}

func DeleteAll(image string) error {
	if err := images.ValidateImageName(image); err != nil {
		return fmt.Errorf("invalid image name: %q: %w", image, err)
	}
	generations, err := List(image)
	if err != nil {
		return fmt.Errorf("cannot list generations: %w", err)
	}
	for _, generation := range generations {
		if err := Delete(image, generation); err != nil {
			return fmt.Errorf("could not delete generation %q for image %q: %w", generation, image, err)
		} else {
			util.ProgressErr("Deleted generation %q for image %q.", generation, image)
		}
	}
	return nil
}
