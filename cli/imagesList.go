package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/LightJack05/butze/images"
)

// Run prints the available images.
func (c *ImageListCmd) Run() error {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "IMAGE")
	images, err := images.List()
	if err != nil {
		return fmt.Errorf("unable to list images: %w", err)
	}
	for _, image := range images {
		fmt.Fprintln(writer, image)
	}

	if err := writer.Flush(); err != nil {
		panic(err)
	}
	return nil
}
