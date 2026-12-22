package virsh

import (
	"os"
	"os/exec"

	"github.com/LightJack05/butze/util"
)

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
	return util.OutputCmd(cmd, forwardErrorOutput)
}
