package cli

import (
	"fmt"

	"github.com/LightJack05/butze/machine"
)

func (c *MachineStartCmd) Run() error {
	if err := machine.Start(c.Name); err != nil {
		return fmt.Errorf("unable to start machine: %w", err)
	}
	return nil
}
