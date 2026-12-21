package util

import (
	"os"
	"os/exec"
)

func MatchFd012OnCmd(cmd *exec.Cmd) {
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
}
