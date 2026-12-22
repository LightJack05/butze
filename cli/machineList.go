package cli

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/LightJack05/butze/machine"
)

// Run prints all machines with their state, IPs, image and generation.
func (c *MachineListCmd) Run() error {
	vms, err := machine.List()
	if err != nil {
		return fmt.Errorf("unable to list VMs: %w", err)
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(writer, "NAME\tPOWER STATE\tIP(s)\tIMAGE\tGENERATION\n")
	for _, vm := range vms {
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", vm.Name, vm.PowerState, strings.Join(vm.IPs, ","), vm.Metadata.Image, vm.Metadata.Generation)
	}

	if err := writer.Flush(); err != nil {
		panic(err)
	}

	return nil
}
