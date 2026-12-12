package virsh

import (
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

func ExecDirect(argv ...string) error {
	return Exec(NewVirshCmd(argv...))
}

func ExecDirectOutput(argv ...string) ([]byte, error) {
	return ExecOutput(NewVirshCmd(argv...))
}
