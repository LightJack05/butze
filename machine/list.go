package machine

import (
	"fmt"
	"os"
	"strings"

	"github.com/LightJack05/butze/virsh"
)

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

func ListNames() ([]string, error) {
	all, err := allVMs()
	if err != nil {
		return nil, fmt.Errorf("failed to list all VMs: %w", err)
	}
	ourVMs := filterVMsByMetadata(all)
	return ourVMs, nil
}

func allVMs() ([]string, error) {
	out, err := virsh.ExecDirectOutput(true, "list", "--all", "--name")
	if err != nil {
		return nil, fmt.Errorf("virsh failed (see output above for details): %w", err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

func filterVMsByMetadata(names []string) []string {
	ourVMs := []string{}
	for _, name := range names {
		owned, err := IsVMOwned(name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: ignoring VM %q due to error: %s\n", name, err)
			continue
		}
		if owned {
			ourVMs = append(ourVMs, name)
		}
	}
	return ourVMs
}
