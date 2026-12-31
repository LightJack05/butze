// Package virsh runs virsh commands and defines butze's libvirt metadata.
package virsh

import (
	"os"
	"os/exec"

	"github.com/LightJack05/butze/util"
)

// NewVirshCmd returns a virsh command with the given arguments.
func NewVirshCmd(argv ...string) *exec.Cmd {
	cmd := exec.Command("virsh", argv...)
	return cmd
}

// ExecDirect runs virsh, forwarding its output if forwardOutput is set.
func ExecDirect(forwardOutput bool, argv ...string) error {
	cmd := NewVirshCmd(argv...)
	if forwardOutput {
		cmd.Stdin = os.Stdin
	}
	return util.RunCmd(cmd, forwardOutput, forwardOutput)
}

// ExecDirectOutput runs virsh and returns its stdout, forwarding its stderr if
// forwardErrorOutput is set.
func ExecDirectOutput(forwardErrorOutput bool, argv ...string) ([]byte, error) {
	cmd := NewVirshCmd(argv...)
	if forwardErrorOutput {
		cmd.Stdin = os.Stdin
	}
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	return util.OutputCmd(cmd, forwardErrorOutput)
}
