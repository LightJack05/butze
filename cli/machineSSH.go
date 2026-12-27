package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"syscall"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
)

// Don't perform host-key checking (we're localhost-only) and do not save obtained keys to known_hosts
var sshOpts = []string{"-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=/dev/null", "-o", "LogLevel=ERROR"}

func (c *MachineSSHCmd) Run() error {
	statResult, err := machine.Stat(c.Name)
	if err != nil {
		return fmt.Errorf("unable to stat machine: %w", err)
	}
	if statResult.PowerState != machine.MachinePowerStateRunning {
		return errors.New("cannot connect via SSH: machine is not running.")
	}
	if len(statResult.IPs) < 1 {
		return errors.New("cannot connect via SSH: machine does not have an IP address (is it still booting?).")
	}
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return fmt.Errorf("could not locate ssh: %w", err)
	}
	// Apply the default user if no username was given
	if c.User == "" {
		c.User = config.CurrentConfig.SSHUser
	}
	// Copy so we don't edit the global default

	var connectionSSHOpts []string

	if config.CurrentConfig.IKnowWhatImDoingConfig.SSHOptsOverride == nil {
		connectionSSHOpts = slices.Clone(config.CurrentConfig.IKnowWhatImDoingConfig.SSHOptsOverride)
	} else {
		connectionSSHOpts = slices.Clone(sshOpts)
	}
	// Append the user's SSH Key if provided
	if config.CurrentConfig.SSHKeyFile != "" {
		connectionSSHOpts = append(connectionSSHOpts, "-i", config.CurrentConfig.SSHKeyFile)
	}
	// Args, builtin options and IP + argv[0]
	args := make([]string, 0, len(c.Args)+len(sshOpts)+2)
	args = append(args, "ssh")
	args = append(args, connectionSSHOpts...)
	// Use the first IP, it should not matter.
	// Merge in the user if specified, otherwise omit
	if c.User != "" {
		args = append(args, c.User+"@"+statResult.IPs[0])
	} else {
		args = append(args, statResult.IPs[0])
	}
	args = append(args, c.Args...)
	util.DebugErr("Argv for exec into ssh: %v", args)
	return syscall.Exec(ssh, args, os.Environ())
}
