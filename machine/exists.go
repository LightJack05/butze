package machine

import (
	"fmt"
	"slices"
)

func Exists(name string) (bool, error) {
	// Check whether the machine exists and is owned by us
	if err := ValidateMachineName(name); err != nil {
		return false, fmt.Errorf("invalid machine name: %w", err)
	}
	ourVMs, err := ListNames()
	if err != nil {
		return false, fmt.Errorf("failed to determine existing VMs: %w", err)
	}
	if slices.Contains(ourVMs, name) {
		return true, nil
	}
	return false, nil
}
