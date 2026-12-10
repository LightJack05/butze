package machine

import (
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/virsh"
)

func Create(machine *MachineConfig) error {
	tmpl, err := template.New("vmlibvirt").Parse(config.MachineTemplate)
	if err != nil {
		return fmt.Errorf("unable to parse template: %w", err)
	}

	sb := &strings.Builder{}
	err = tmpl.Execute(sb, machine)

	machineXML := sb.String()

	cmd := virsh.NewVirshCmd("-q", "define", "/dev/stdin")
	xmlReader := strings.NewReader(machineXML)
	cmd.Stdin = xmlReader
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to define VM with virsh: %w", err)
	}

	fmt.Printf("Created new VM %q.\n", machine.Name)

	return nil
}
