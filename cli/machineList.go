package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/LightJack05/butze/machine"
)

// Run prints all machines with their state, IPs, image and generation.
func (c *MachineListCmd) Run() error {
	filter := &machine.MachineFilterCriteria{}
	if c.Image != "" {
		filter.Image = &c.Image
	}
	if c.Generation != "" {
		filter.Generation = &c.Generation
	}
	if c.PowerState != "" {
		switch c.PowerState {
		case "on":
			filter.PowerState = new(machine.MachinePowerStateRunning)
		case "off":
			filter.PowerState = new(machine.MachinePowerStateOff)
		default:
			return errors.New("invalid power state: must be one of: 'on', 'off'")
		}
	}
	vms, err := machine.Filter(filter)
	if err != nil {
		return fmt.Errorf("unable to list VMs: %w", err)
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if !c.NoHeader && !c.NamesOnly {
		fmt.Fprintf(writer, "NAME\tPOWER STATE\tIP(s)\tIMAGE\tGENERATION\n")
	}
	for _, vm := range vms {
		if !c.NamesOnly {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", vm.Name, vm.PowerState, strings.Join(vm.IPs, ","), vm.Metadata.Image, vm.Metadata.Generation)
		} else {
			fmt.Fprintf(writer, "%s\n", vm.Name)
		}
	}

	if err := writer.Flush(); err != nil {
		panic(err)
	}

	return nil
}
