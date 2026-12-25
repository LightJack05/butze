package cli

import (
	"errors"
	"sync"

	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/util"
)

// Run builds a new generation of the image.
func (c *ImageBuildCmd) Run() error {
	names := util.UniqStringSlice(c.Images)
	var wg sync.WaitGroup
	errsChan := make(chan error, len(names))
	for _, name := range names {
		wg.Go(func() {
			errsChan <- buildImage(name)
		})
	}
	wg.Wait()

	close(errsChan)
	var errs []error
	for err := range errsChan {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func buildImage(name string) error {
	util.ProgressErr("Deriving image %s into new generation...", name)
	timestamp, err := images.Build(name)
	if err != nil {
		return err
	}
	util.ProgressErr("Derived image %s into generation timestamp %s.", name, timestamp)
	return nil
}
