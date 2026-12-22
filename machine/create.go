package machine

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"text/template"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/qemuimg"
	"github.com/LightJack05/butze/util"
	"github.com/LightJack05/butze/virsh"
)

func Create(machine *MachineDefinition) error {
	exists, err := Exists(machine.Config.Name)
	if err != nil {
		return fmt.Errorf("error while checking whether machine exists: %w", err)
	}
	if exists {
		return errors.New("machine exists.")
	}
	if err := createMachineDirs(&machine.Config); err != nil {
		return fmt.Errorf("unable to create required directories: %w", err)
	}
	if err := createMachineDisks(&machine.Config); err != nil {
		return fmt.Errorf("unable to create machine disks: %w", err)
	}

	err = defineVM(machine)
	if err != nil {
		return fmt.Errorf("failed to define VM: %w", err)
	}

	fmt.Printf("Created new VM %q.\n", machine.Config.Name)

	return nil
}

func defineVM(machine *MachineDefinition) error {
	tmpl, err := template.New("vmlibvirt").Parse(config.MachineTemplate)
	if err != nil {
		return fmt.Errorf("unable to parse template: %w", err)
	}

	sb := &strings.Builder{}
	if err := tmpl.Execute(sb, machine); err != nil {
		return fmt.Errorf("unable to render machine template: %w", err)
	}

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
	return nil
}

func createMachineDirs(machine *MachineConfig) error {
	machineDisksDir := path.Dir(machine.OverlayDiskPath)
	if err := util.EnsureDir(machineDisksDir); err != nil {
		return fmt.Errorf("failed to create machine disks directory: %w", err)
	}
	return nil
}

func createMachineDisks(machine *MachineConfig) error {
	if err := qemuimg.CreateOverlayDisk(machine.OverlayDiskPath, machine.BackingDiskPath, qemuimg.QemuImageFormatQCOW2, qemuimg.QemuImageFormatQCOW2); err != nil {
		return fmt.Errorf("unable to create overlay disk: %w", err)
	}
	if err := qemuimg.CreateDisk(machine.DataDiskPath, fmt.Sprintf("%dG", machine.DataDiskSizeGB), qemuimg.QemuImageFormatQCOW2); err != nil {
		return fmt.Errorf("unable to create data disk: %w", err)
	}
	return nil
}
