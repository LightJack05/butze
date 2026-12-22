package machine

import (
	"fmt"

	"github.com/LightJack05/butze/virsh"
)

// Stop asks a running machine to shut down.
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

// ForceStop kills the domain. It deliberately skips the power state check, so
// it also works on paused or crashed machines; virsh reports the error if the
// machine is not active at all.
func ForceStop(name string) error {
	exists, err := Exists(name)
	if err != nil {
		return fmt.Errorf("cannot ensure machine exists: %w", err)
	}
	if !exists {
		return fmt.Errorf("machine does not exist.")
	}

	err = virsh.ExecDirect(true, "destroy", name)
	if err != nil {
		return fmt.Errorf("virsh failed (see output above for details): %w", err)
	}
	return nil
}

// preStopCheck ensures the machine exists and is running.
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
