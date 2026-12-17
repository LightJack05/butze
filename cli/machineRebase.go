package cli

import "github.com/LightJack05/butze/machine"

func (c *MachineRebaseCmd) Run() error {
	return machine.Rebase(c.Name, c.Image, c.Generation, c.NoConfirm)
}
