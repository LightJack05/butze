package images

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/LightJack05/butze/config"
)

func List() ([]string, error) {
	var validImages []string
	dirEntries, err := os.ReadDir(config.ImagesDir)
	if err != nil {
		return []string{}, fmt.Errorf("failed to list images: %w", err)
	}

	for _, dirEntry := range dirEntries {
		if isValidImage(dirEntry) {
			validImages = append(validImages, dirEntry.Name())
		}
	}

	return validImages, nil
}

func Exists(name string) (bool, error) {
	images, err := List()
	if err != nil {
		return false, fmt.Errorf("unable to determine list of images: %w", err)
	}
	if !slices.Contains(images, name) {
		return false, nil
	}
	return true, nil
}

func isValidImage(dirEntry os.DirEntry) bool {
	if err := ValidateImageName(dirEntry.Name()); err != nil {
		// %q so a hostile name can't inject terminal escape sequences.
		fmt.Fprintf(os.Stderr, "WARNING: %q in %s is not a valid image name: %s - ignoring\n", dirEntry.Name(), config.ImagesDir, err)
		return false
	}
	if !dirEntry.IsDir() {
		fmt.Fprintf(os.Stderr, "WARNING: %q in %s is not a directory - ignoring\n", dirEntry.Name(), config.ImagesDir)
		return false
	}
	imageDir := filepath.Join(config.ImagesDir, dirEntry.Name())
	dirEntries, err := os.ReadDir(imageDir)
	if err != nil {
		panic(fmt.Errorf("failed to read directory %q: %w", imageDir, err))
	}
	for _, entry := range dirEntries {
		if entry.Name() == "flake.nix" {
			return true
		}
	}

	fmt.Fprintf(os.Stderr, "WARNING: %q in %s does not contain a flake.nix file - ignoring\n", dirEntry.Name(), config.ImagesDir)
	return false
}
