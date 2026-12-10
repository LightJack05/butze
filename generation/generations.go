package generation

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/images"
)

func Latest(image string) (string, error) {
	generations, err := List(image)
	if err != nil {
		return "", fmt.Errorf("could not list generations for image %q: %w", image, err)
	}
	if len(generations) < 1 {
		return "", fmt.Errorf("%q: %w", image, noGenerationsError)
	}
	sort.Slice(generations, func(i, j int) bool {
		return i < j
	})
	return generations[len(generations)-1], nil
}

func List(image string) ([]string, error) {
	if err := images.ValidateImageName(image); err != nil {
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

func GetGenerationPath(image, generation string) string {
	return filepath.Join(config.ImageGenerationsDir, image, generation)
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
			fmt.Fprintf(os.Stderr, "Deleted generation %q for image %q.\n", generation, image)
		}
	}
	return nil
}

func Exists(image, name string) (bool, error) {
	path := GetGenerationPath(image, name)
	valid, err := isValidGeneration(path)
	if os.IsNotExist(err) || !valid {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("unable to validate generation %q for image %q: %w", name, image, err)
	}
	return true, nil
}
