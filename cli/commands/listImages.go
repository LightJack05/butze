package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/LightJack05/butze/config"
)

func ListImages() error {
	dirEntries, err := os.ReadDir(config.ImagesDir)
	if err != nil {
		return fmt.Errorf("failed to list images: %w", err)
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "IMAGE")
	for _, dirEntry := range dirEntries {
		if isValidImage(dirEntry) {
			fmt.Fprintln(writer, dirEntry.Name())
		}
	}

	writer.Flush()
	return nil
}

func isValidImage(dirEntry os.DirEntry) bool {
	if !dirEntry.IsDir() {
		fmt.Fprintf(os.Stderr, "WARNING: %s in %s is not a directory - ignoring\n", dirEntry.Name(), config.ImagesDir)
		return false
	}
	imageDir := filepath.Join(config.ImagesDir, dirEntry.Name())
	dirEntries, err := os.ReadDir(imageDir)
	if err != nil {
		panic(fmt.Errorf("failed to read directory %s: %w", imageDir, err))
	}
	for _, entry := range dirEntries {
		if entry.Name() == "flake.nix" {
			return true
		}
	}

	fmt.Fprintf(os.Stderr, "WARNING: %s in %s does not contain a flake.nix file - ignoring\n", dirEntry.Name(), config.ImagesDir)
	return false
}
