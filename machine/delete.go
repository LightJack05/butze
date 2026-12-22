package machine

import (
	"fmt"
	"os"
	"path"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/virsh"
)

// Delete undefines a shut off machine and removes its disks.
func Delete(name string) error {
	state, err := Stat(name)
	if err != nil {
		return fmt.Errorf("unable to determine machine state: %w", err)
	}

	if state.PowerState != MachinePowerStateOff {
		return fmt.Errorf("machine is running, stop it first.")
	}

	// Undefine the machine first, so we don't create an inconsistent state...
	if err := virsh.ExecDirect(true, "undefine", "--nvram", name); err != nil {
		return fmt.Errorf("unable to undefine machine: virsh failed (see output above for details): %w", err)
	}

	// Safe, because Stat/Exists validates the name to be non-""...
	target := path.Join(config.DisksDir, name)
	// ...but let's Sanity-check, just to be sure...
	if path.Dir(target) != config.DisksDir || target == config.DisksDir {
		panic("[BUG]: BAIL-OUT: Attempt to delete disk dir, or delete outside of disks dir! (Please open an issue for this, and include the command you ran.)")
	}
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("unable to remove dir: %w", err)
	}
	return nil
}
