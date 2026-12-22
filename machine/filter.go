package machine

import (
	"fmt"
)

// MachineFilterCriteria selects machines. Nil fields match everything.
type MachineFilterCriteria struct {
	Image      *string
	Generation *string
	PowerState *MachinePowerState
}

// Filter returns the machines matching all set criteria.
func Filter(filter *MachineFilterCriteria) ([]*MachineState, error) {
	machines, err := List()
	if err != nil {
		return nil, fmt.Errorf("unable to list machines: %w", err)
	}
	usingMachines := []*MachineState{}
	for _, machine := range machines {
		if IsMatch(machine, filter) {
			usingMachines = append(usingMachines, machine)
		}
	}
	return usingMachines, nil
}

// IsMatch reports whether the machine matches all set criteria.
func IsMatch(machine *MachineState, filter *MachineFilterCriteria) bool {
	if filter.Image != nil && machine.Metadata.Image != *filter.Image {
		return false
	}
	if filter.Generation != nil && machine.Metadata.Generation != *filter.Generation {
		return false
	}
	if filter.PowerState != nil && machine.PowerState != *filter.PowerState {
		return false
	}
	return true
}
