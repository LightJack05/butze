package machine

import (
	"fmt"

	"github.com/LightJack05/butze/virsh"
)

func Stop(name string) error {
	if err := preStopCheck(name); err != nil {
		return fmt.Errorf("condition failed: %w", err)
	}

	err := virsh.ExecDirect(true, "shutdown", name)
	if err != nil {
		return fmt.Errorf("virsh failed (see output above for details): %w", err)
	}
	return nil
}

func ForceStop(name string) error {
	if err := preStopCheck(name); err != nil {
		return fmt.Errorf("condition failed: %w", err)
	}

	err := virsh.ExecDirect(true, "destroy", name)
	if err != nil {
		return fmt.Errorf("virsh failed (see output above for details): %w", err)
	}
	return nil
}

func preStopCheck(name string) error {
	state, err := Stat(name)
	if err != nil {
		return fmt.Errorf("failed to stat machine: %w", err)
	}
	if state.PowerState != MachinePowerStateRunning {
		return fmt.Errorf("machine is not running.")
	}
	return nil
}
