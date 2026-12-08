package machine

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/LightJack05/butze/config"
)

func Create() error {
	machine := &MachineConfig{
		DomainType:        DomainTypeKVM,
		Name:              "butze2",
		MemoryMB:          512,
		CPUCores:          8,
		NestedVirtEnabled: true,
		BackingDiskPath:   "/home/LightJack05/.local/share/butze/imageGenerations/minimal/0000000001796759282/nixos.qcow2",
		OverlayDiskPath:   "/tmp/overlay2.qcow2",
		DataDiskPath:      "/tmp/data2.qcow2",
		GuestAgentEnabled: true,
		MountProvider:     MountProviderVirtiofs,
		DirMounts:         []VMDirectoryMount{},
		BindMounts:        []VMBindMount{},
	}

	tmpl, err := template.New("vmlibvirt").Parse(config.MachineTemplate)
	if err != nil {
		return fmt.Errorf("unable to parse template: %w", err)
	}

	sb := &strings.Builder{}
	err = tmpl.Execute(sb, machine)
	fmt.Println(sb.String())

	return nil
}
