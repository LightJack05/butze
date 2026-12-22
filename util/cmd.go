package util

import (
	"os"
	"os/exec"
)

// RunCmd runs cmd, forwarding its stdout and stderr to ours as requested.
// --quiet turns all forwarding off. Output that isn't forwarded is discarded.
//
// Stdin is left as set by the caller.
func RunCmd(cmd *exec.Cmd, forwardStdout, forwardStderr bool) error {
	DebugErr("running: %s", cmd)
	if forwardStdout && !IsQuiet() {
		cmd.Stdout = os.Stdout
	}
	if forwardStderr && !IsQuiet() {
		cmd.Stderr = os.Stderr
	}
	return cmd.Run()
}

// OutputCmd runs cmd and returns its stdout, forwarding its stderr to ours if
// requested. --quiet turns forwarding off. Stderr that isn't forwarded is
// discarded.
//
// Stdin is left as set by the caller.
func OutputCmd(cmd *exec.Cmd, forwardStderr bool) ([]byte, error) {
	DebugErr("running: %s", cmd)
	if forwardStderr && !IsQuiet() {
		cmd.Stderr = os.Stderr
	}
	return cmd.Output()
}
