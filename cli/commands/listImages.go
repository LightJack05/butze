package commands

import (
	"fmt"
	"os"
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
		if dirEntry.IsDir() {
			fmt.Fprintln(writer, dirEntry.Name())
		}
	}

	writer.Flush()
	return nil
}
