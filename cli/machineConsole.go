package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

func (c *MachineConsoleCmd) Run() error {
	statResult, err := machine.Stat(c.Name)
	if err != nil {
		return fmt.Errorf("unable to stat machine: %w", err)
	}
	if statResult.PowerState != machine.MachinePowerStateRunning {
		return errors.New("cannot open console: machine is not running.")
	}
	virsh, err := exec.LookPath("virsh")
	if err != nil {
		return fmt.Errorf("could not locate virsh: %w", err)
	}
	util.Progress("Connecting to serial terminal on VM. If you do not see a prompt, try pressing enter. To exit, press Ctrl + ].")
	return syscall.Exec(virsh, []string{virsh, "console", c.Name}, os.Environ())
}
