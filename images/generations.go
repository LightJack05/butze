package images

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/config"
)

func ListGenerations(image string) ([]string, error) {
	if err := ValidateImageName(image); err != nil {
		return nil, fmt.Errorf("invalid image name: %q: %w", image, err)
	}
	imageGenerationsDirPath := filepath.Join(config.ImageGenerationsDir, image)
	imageGenerationsDirEntries, err := os.ReadDir(imageGenerationsDirPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read image generations dir: %w", err)
	}

	generations := make([]string, 0)

	for _, dirEntry := range imageGenerationsDirEntries {
		if dirEntry.IsDir() {
			generationPath := filepath.Join(imageGenerationsDirPath, dirEntry.Name())
			ok, err := isValidGeneration(generationPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "WARNING: Ignoring image generation %s/%s due to error: %v.\n", image, dirEntry.Name(), err)
				continue
			}
			if !ok {
				fmt.Fprintf(os.Stderr, "WARNING: Ignoring image generation %s/%s because it appears invalid (does it have a nixos.qcow2?).\n", image, dirEntry.Name())
				continue
			}
			generations = append(generations, dirEntry.Name())
		}
	}
	return generations, nil
}

func isValidGeneration(path string) (bool, error) {
	imageDirEntries, err := os.ReadDir(path)
	if err != nil {
		return false, fmt.Errorf("reading directory failed: %w", err)
	}
	for _, dirEntry := range imageDirEntries {
		if dirEntry.Name() == config.DiskBaseFileName {
			return true, nil
		}
	}
	return false, nil
}

func DeleteGeneration(image, generation string) error {
	if err := ValidateImageName(image); err != nil {
		return fmt.Errorf("invalid image name: %q: %w", image, err)
	}
	if err := ValidateGenerationName(generation); err != nil {
		return fmt.Errorf("invalid generation name: %q: %w", generation, err)
	}
	imageGenerationDirPath := filepath.Join(config.ImageGenerationsDir, image, generation)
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

func DeleteAllGenerations(image string) error {
	if err := ValidateImageName(image); err != nil {
		return fmt.Errorf("invalid image name: %q: %w", image, err)
	}
	generations, err := ListGenerations(image)
	if err != nil {
		return fmt.Errorf("cannot list generations: %w", err)
	}
	for _, generation := range generations {
		if err := DeleteGeneration(image, generation); err != nil {
			return fmt.Errorf("could not delete generation %q for image %q: %w", generation, image, err)
		} else {
			fmt.Fprintf(os.Stderr, "Deleted generation %q for image %q.\n", generation, image)
		}
	}
	return nil
}
