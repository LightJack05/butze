package cli

import (
	"errors"
	"fmt"
	"sync"

	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

// Run starts the machine and, with --wait, waits until it reports an IP.
func (c *MachineStartCmd) Run() error {
	names := util.UniqStringSlice(c.Names)
	var wg sync.WaitGroup
	errsChan := make(chan error, len(names))
	for _, name := range names {
		wg.Go(func() {
			errsChan <- startMachine(name, c)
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

func startMachine(name string, c *MachineStartCmd) error {
	if err := machine.Start(name); err != nil {
		return fmt.Errorf("unable to start machine %q: %w", name, err)
	}

	if c.Wait {
		if err := machine.Wait(name); err != nil {
			return fmt.Errorf("failed to wait for machine %q: %w", name, err)
		}
	}

	return nil
}
