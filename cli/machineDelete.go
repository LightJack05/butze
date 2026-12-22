package cli

import (
	"fmt"

	"github.com/LightJack05/butze/machine"
)

// Run deletes the machine, force-stopping it first if --force is set.
func (c *MachineDeleteCmd) Run() error {
	if c.Force {
		state, err := machine.Stat(c.Name)
		if err != nil {
			return fmt.Errorf("cannot stat machine %q: %w", c.Name, err)
		}
		if state.PowerState != machine.MachinePowerStateOff {
			if err := machine.ForceStop(c.Name); err != nil {
				return fmt.Errorf("could not force-stop machine: %w", err)
			}
		}
	}
	if err := machine.Delete(c.Name); err != nil {
		return fmt.Errorf("unable to delete machine: %w", err)
	}
	return nil
}
