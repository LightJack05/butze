package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/LightJack05/butze/machine"
)

func (c *MachineListCmd) Run() error {
	vms, err := machine.List()
	if err != nil {
		return fmt.Errorf("unable to list VMs: %w", err)
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(writer, "NAME\n")
	for _, vm := range vms {
		fmt.Fprintf(writer, "%s\n", vm)
	}

	if err := writer.Flush(); err != nil {
		panic(err)
	}

	return nil
}
