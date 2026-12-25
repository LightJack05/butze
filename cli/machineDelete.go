package cli

import (
	"errors"
	"fmt"
	"sync"

	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

// Run deletes the machine(s), force-stopping it first if --force is set.
func (c *MachineDeleteCmd) Run() error {
	names := util.UniqStringSlice(c.Names)
	var wg sync.WaitGroup
	errsChan := make(chan error, len(names))
	for _, name := range names {
		wg.Go(func() {
			errsChan <- deleteMachine(name, c)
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

func deleteMachine(name string, c *MachineDeleteCmd) error {
	if c.Force {
		state, err := machine.Stat(name)
		if err != nil {
			return fmt.Errorf("cannot stat machine %q: %w", name, err)
		}
		if state.PowerState != machine.MachinePowerStateOff {
			if err := machine.ForceStop(name); err != nil {
				return fmt.Errorf("could not force-stop machine %q: %w", name, err)
			}
		}
	}
	if err := machine.Delete(name); err != nil {
		return fmt.Errorf("unable to delete machine %q: %w", name, err)
	}
	return nil
}
