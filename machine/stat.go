package machine

import (
	"fmt"
	"strings"

	"github.com/LightJack05/butze/virsh"
)

const (
	MachinePowerStateRunning MachinePowerState = "running"
	MachinePowerStateOff     MachinePowerState = "shut off"
)

type MachinePowerState string

type MachineState struct {
	Name       string
	PowerState MachinePowerState
}

func Stat(name string) (*MachineState, error) {
	exists, err := Exists(name)
	if err != nil {
		return nil, fmt.Errorf("cannot ensure machine exists: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("machine does not exist.")
	}

	state := &MachineState{
		Name: name,
	}
	powerState, err := virsh.ExecDirectOutput("domstate", name)
	if err != nil {
		return nil, fmt.Errorf("unable to check domain power state: virsh dominfo failed (see output above for details): %w", err)
	}
	state.PowerState = MachinePowerState(strings.TrimSpace(string(powerState)))
	return state, nil
}
