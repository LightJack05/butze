package virsh

import (
	"os"
	"os/exec"
)

func NewVirshCmd(argv ...string) *exec.Cmd {
	cmd := exec.Command("virsh", argv...)
	return cmd
}

func Exec(cmd *exec.Cmd) error {
	return cmd.Run()
}
func ExecOutput(cmd *exec.Cmd) ([]byte, error) {
	return cmd.Output()
}

func ExecDirect(forwardOutput bool, argv ...string) error {
	cmd := NewVirshCmd(argv...)
	if forwardOutput {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	return Exec(cmd)
}

func ExecDirectOutput(forwardErrorOutput bool, argv ...string) ([]byte, error) {
	cmd := NewVirshCmd(argv...)
	if forwardErrorOutput {
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr
	}
	return ExecOutput(cmd)
}
