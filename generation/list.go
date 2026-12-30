// Package generation manages image generations: the built disk images of an
// image, one directory per build, named after its Unix timestamp.
package generation

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/images"
)

// List returns the valid generations of an image, skipping invalid ones with a
// warning.
func List(image string) ([]string, error) {
	if err := images.ValidateImageName(image); err != nil {
		return nil, fmt.Errorf("invalid image name: %q: %w", image, err)
	}
	imageGenerationsDirPath := filepath.Join(config.ImageGenerationsDir, image)
	imageGenerationsDirEntries, err := os.ReadDir(imageGenerationsDirPath)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "WARNING: Image generations directory for image %q does not exist. (Has the image been built yet?)\n", image)
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read image generations dir: %w", err)
	}

	generations := make([]string, 0)

	for _, dirEntry := range imageGenerationsDirEntries {
		if err := images.ValidateGenerationName(dirEntry.Name()); err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: Ignoring generation %q/%q with invalid name: %v\n", image, dirEntry.Name(), err)
			continue
		}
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

// isValidGeneration reports whether the generation directory contains a base disk.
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
