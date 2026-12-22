// Package images finds image configurations (Nix flakes) and builds them into
// generations.
package images

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/LightJack05/butze/config"
)

// List returns the valid images: directories in ImagesDir with a valid name and
// a flake.nix. Other entries are skipped with a warning.
func List() ([]string, error) {
	var validImages []string
	dirEntries, err := os.ReadDir(config.ImagesDir)
	if err != nil {
		return []string{}, fmt.Errorf("failed to list images: %w", err)
	}

	for _, dirEntry := range dirEntries {
		valid, err := isValidImage(dirEntry)
		if err != nil {
			return []string{}, fmt.Errorf("failed to list images: %w", err)
		}
		if valid {
			validImages = append(validImages, dirEntry.Name())
		}
	}

	return validImages, nil
}

// Exists reports whether name is a valid image.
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

// isValidImage reports whether the entry is a valid image, warning if it isn't.
func isValidImage(dirEntry os.DirEntry) (bool, error) {
	if err := ValidateImageName(dirEntry.Name()); err != nil {
		// %q so a hostile name can't inject terminal escape sequences.
		fmt.Fprintf(os.Stderr, "WARNING: %q in %s is not a valid image name: %s - ignoring\n", dirEntry.Name(), config.ImagesDir, err)
		return false, nil
	}
	if !dirEntry.IsDir() {
		fmt.Fprintf(os.Stderr, "WARNING: %q in %s is not a directory - ignoring\n", dirEntry.Name(), config.ImagesDir)
		return false, nil
	}
	imageDir := filepath.Join(config.ImagesDir, dirEntry.Name())
	dirEntries, err := os.ReadDir(imageDir)
	if err != nil {
		return false, fmt.Errorf("failed to read directory %q: %w", imageDir, err)
	}
	for _, entry := range dirEntries {
		if entry.Name() == "flake.nix" {
			return true, nil
		}
	}

	fmt.Fprintf(os.Stderr, "WARNING: %q in %s does not contain a flake.nix file - ignoring\n", dirEntry.Name(), config.ImagesDir)
	return false, nil
}
