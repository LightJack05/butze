package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/LightJack05/butze/images"
)

func (c *ListImagesCmd) Run() error {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "IMAGE")
	images, err := images.List()
	if err != nil {
		return fmt.Errorf("unable to list images: %w", err)
	}
	for _, image := range images {
		fmt.Fprintln(writer, image)
	}

	writer.Flush()
	return nil
}
