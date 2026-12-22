package machine

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"text/template"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/qemuimg"
	"github.com/LightJack05/butze/util"
	"github.com/LightJack05/butze/virsh"
)

func Create(machine *MachineDefinition) (err error) {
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
	// Registered only after createMachineDirs succeeded, so it only ever
	// removes a directory this call created.
	defer func() {
		if err == nil {
			return
		}
		machineDir := path.Dir(machine.Config.OverlayDiskPath)
		if rmErr := os.RemoveAll(machineDir); rmErr != nil {
			err = fmt.Errorf("%w (additionally, failed to clean up machine directory %s: %w)", err, machineDir, rmErr)
		}
	}()
	if err := createMachineDisks(&machine.Config); err != nil {
		return fmt.Errorf("unable to create machine disks: %w", err)
	}

	err = defineVM(machine)
	if err != nil {
		return fmt.Errorf("failed to define VM: %w", err)
	}

	util.Progress("Created new VM %q.", machine.Config.Name)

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
	if err := util.EnsureDir(path.Dir(machineDisksDir)); err != nil {
		return fmt.Errorf("failed to create disks directory: %w", err)
	}
	// Must not exist yet: it would belong to a concurrent create of the same
	// machine, or be left over from an earlier run.
	if err := os.Mkdir(machineDisksDir, 0o750); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("machine disks directory %s already exists (left over from an earlier run, or another create in progress?): %w", machineDisksDir, err)
		}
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
