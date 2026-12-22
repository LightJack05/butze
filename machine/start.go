package machine

import (
	"fmt"

	"github.com/LightJack05/butze/virsh"
)

// Start starts a shut off machine.
func Start(name string) error {
	state, err := Stat(name)
	if err != nil {
		return fmt.Errorf("failed to stat machine: %w", err)
	}
	if state.PowerState != MachinePowerStateOff {
		return fmt.Errorf("machine is not powered off.")
	}
	err = virsh.ExecDirect(true, "start", name)
	if err != nil {
		return fmt.Errorf("virsh failed (see output above for details): %w", err)
	}
	return nil
}
