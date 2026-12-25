package cli

import (
	"errors"
	"fmt"
	"sync"

	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

// Run shuts the machine down, or kills it with --force.
func (c *MachineStopCmd) Run() error {
	names := util.UniqStringSlice(c.Names)
	var wg sync.WaitGroup
	errsChan := make(chan error, len(names))
	for _, name := range names {
		wg.Go(func() {
			errsChan <- stopMachine(name, c)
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

func stopMachine(name string, c *MachineStopCmd) error {
	if c.Force {
		if err := machine.ForceStop(name); err != nil {
			return fmt.Errorf("failed to stop machine %q: %w", name, err)
		}
		return nil
	}
	if err := machine.Stop(name); err != nil {
		return fmt.Errorf("failed to request machine %q shutdown: %w", name, err)
	}
	return nil
}
