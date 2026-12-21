package machine

import (
	"fmt"
)

type MachineFilterCriteria struct {
	Image      *string
	Generation *string
	PowerState *MachinePowerState
}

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
