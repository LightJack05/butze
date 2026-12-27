package machine

import (
	"fmt"
	"strings"

	"github.com/LightJack05/butze/virsh"
)

// List returns the state of all machines managed by butze.
func List() ([]*MachineState, error) {
	machines, err := ListNames()
	if err != nil {
		return nil, err
	}
	states := make([]*MachineState, 0, len(machines))
	for _, machine := range machines {
		// The names come straight from ListNames, so the existence check
		// Stat does (another ListNames per machine) would be redundant.
		state, err := doStat(machine)
		if err != nil {
			return nil, fmt.Errorf("failed to state machine %q: %w", machine, err)
		}
		states = append(states, state)
	}
	return states, nil
}

// ListNames returns the names of all VMs managed by butze.
func ListNames() ([]string, error) {
	all, err := allVMs()
	if err != nil {
		return nil, fmt.Errorf("failed to list all VMs: %w", err)
	}
	ourVMs, err := filterVMsByMetadata(all)
	if err != nil {
		return nil, fmt.Errorf("unable to filter VMs: %w", err)
	}
	return ourVMs, nil
}

// allVMs returns the names of all VMs in libvirt, managed by butze or not.
func allVMs() ([]string, error) {
	out, err := virsh.ExecDirectOutput(true, "list", "--all", "--name")
	if err != nil {
		return nil, fmt.Errorf("virsh failed (see output above for details): %w", err)
	}
	output := strings.Split(strings.TrimSpace(string(out)), "\n")
	// If there is one empty string, there are no VMs. Ensure we don't pass "" to the metadata check.
	if len(output) == 1 && output[0] == "" {
		output = []string{}
	}
	return output, nil
}

// filterVMsByMetadata returns the VMs managed by butze, skipping VMs that can't
// be checked with a warning.
func filterVMsByMetadata(names []string) ([]string, error) {
	ourVMs := []string{}
	for _, name := range names {
		owned, err := IsVMOwned(name)
		if err != nil {
			return nil, fmt.Errorf("failed to check if VM %q is owned by butze: %w", name, err)
		}
		if owned {
			ourVMs = append(ourVMs, name)
		}
	}
	return ourVMs, nil
}
