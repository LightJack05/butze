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

func ExecDirect(argv ...string) error {
	return Exec(NewVirshCmd(argv...))
}
