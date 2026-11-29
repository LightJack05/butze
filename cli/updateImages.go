package cli

import (
	"os"

	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/util"
)

func (c *UpdateImageCmd) Run() error {
	util.PrintIfNotQuiet(c.Quiet, os.Stderr, "Deriving image %s into new generation...\n", c.Image)
	timestamp, err := images.Build(c.Image)
	if err != nil {
		return err
	}
	util.PrintIfNotQuiet(c.Quiet, os.Stderr, "Derived image %s into generation timestamp %s.\n", c.Image, timestamp)
	return nil
}
