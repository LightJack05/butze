package cli

import (
	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/util"
)

// Run builds a new generation of the image.
func (c *ImageBuildCmd) Run() error {
	util.ProgressErr("Deriving image %s into new generation...", c.Image)
	timestamp, err := images.Build(c.Image)
	if err != nil {
		return err
	}
	util.ProgressErr("Derived image %s into generation timestamp %s.", c.Image, timestamp)
	return nil
}
