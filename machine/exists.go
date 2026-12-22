package machine

import (
	"fmt"
	"slices"
)

// Exists reports whether the machine exists and is owned by butze. It costs
// two virsh calls regardless of how many VMs exist: listing all names avoids
// having to tell "no such domain" apart from real errors by parsing virsh's
// (translated) error messages, and ownership is only checked for this one VM.
func Exists(name string) (bool, error) {
	if err := ValidateMachineName(name); err != nil {
		return false, fmt.Errorf("invalid machine name: %w", err)
	}
	all, err := allVMs()
	if err != nil {
		return false, fmt.Errorf("failed to determine existing VMs: %w", err)
	}
	if !slices.Contains(all, name) {
		return false, nil
	}
	owned, err := IsVMOwned(name)
	if err != nil {
		return false, fmt.Errorf("failed to check whether VM %q is managed by butze: %w", name, err)
	}
	return owned, nil
}
