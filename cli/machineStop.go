package cli

import (
	"fmt"

	"github.com/LightJack05/butze/machine"
)

// Run shuts the machine down, or kills it with --force.
func (c *MachineStopCmd) Run() error {
	if c.Force {
		if err := machine.ForceStop(c.Name); err != nil {
			return fmt.Errorf("failed to stop machine %q: %w", c.Name, err)
		}
		return nil
	}
	if err := machine.Stop(c.Name); err != nil {
		return fmt.Errorf("failed to request machine %q shutdown: %w", c.Name, err)
	}
	return nil
}
