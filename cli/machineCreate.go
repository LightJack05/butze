package cli

import (
	"errors"
	"fmt"
	"path"
	"runtime"
	"sync"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/virsh"
)

const (
	defaultImage = "default"
)

var (
	osDefaultMountProvider = map[string]machine.MountProvider{
		"linux":  machine.MountProviderVirtiofs,
		"darwin": machine.MountProvider9p,
	}
	osDefaultHypervisor = map[string]machine.DomainType{
		"linux":  machine.DomainTypeKVM,
		"darwin": machine.DomainTypeHVF,
	}
)

func (c *MachineCreateCmd) Run() error {
	if err := fillRequestDefaults(c); err != nil {
		return fmt.Errorf("error while filling in default values: %w", err)
	}
	if err := validateRequest(c); err != nil {
		return fmt.Errorf("request is invalid: %w", err)
	}

	var wg sync.WaitGroup
	createErrors := make(chan error, len(c.Names))
	for _, name := range c.Names {
		wg.Go(func() {
			createErrors <- createMachine(name, c)
		})
	}
	wg.Wait()

	close(createErrors)
	var errs []error
	for err := range createErrors {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func createMachine(name string, c *MachineCreateCmd) error {
	machineDefinition := &machine.MachineDefinition{
		Metadata: virsh.MachineMetadata{
			Image:      c.Image,
			Generation: c.Generation,
		},
		Config: machine.MachineConfig{
			DomainType:        machine.DomainType(c.Hypervisor),
			Name:              name,
			MemoryMB:          int64(c.MemoryMB),
			CPUCores:          int64(c.Cores),
			BackingDiskPath:   getMachineBackingPath(c.Image, c.Generation),
			OverlayDiskPath:   getMachineOverlayPath(name),
			DataDiskPath:      getMachineDataDiskPath(name),
			DataDiskSizeGB:    int64(c.DataDiskSizeGB),
			GuestAgentEnabled: !c.NoGuestAgent,
			MountProvider:     machine.MountProvider(c.MountProvider),
			DirMounts:         []machine.VMDirectoryMount{},
			BindMounts:        []machine.VMBindMount{},
		},
	}

	if err := machine.Create(machineDefinition); err != nil {
		return fmt.Errorf("creating machine %q failed: %w", name, err)
	}
	return nil
}

func getMachineBackingPath(image, generation string) string {
	return path.Join(config.ImageGenerationsDir, image, generation, config.DiskBaseFileName)
}

func getMachineOverlayPath(machineName string) string {
	return path.Join(config.DisksDir, machineName, config.DiskOverlayName)
}

func getMachineDataDiskPath(machineName string) string {
	return path.Join(config.DisksDir, machineName, config.DiskDataName)
}

func fillRequestDefaults(c *MachineCreateCmd) error {
	if c.Image == "" {
		c.Image = defaultImage
	}

	if c.Generation == "" {
		latest, err := generation.Latest(c.Image)
		if err != nil {
			return fmt.Errorf("unable to determine latest generation for image: %w", err)
		}
		c.Generation = latest
	}

	if c.DataDiskSizeGB == 0 {
		c.DataDiskSizeGB = 10
	}

	if c.Cores == 0 {
		c.Cores = 2
	}
	if c.MemoryMB == 0 {
		c.MemoryMB = 2048
	}
	if c.MountProvider == "" {
		provider, ok := osDefaultMountProvider[runtime.GOOS]
		if !ok {
			panic(fmt.Errorf("unsupported GOOS/platform: %q", runtime.GOOS))
		}
		c.MountProvider = string(provider)
	}
	if c.Hypervisor == "" {
		domainType, ok := osDefaultHypervisor[runtime.GOOS]
		if !ok {
			panic(fmt.Errorf("unsupported GOOS/platform: %q", runtime.GOOS))
		}
		c.Hypervisor = string(domainType)
	}
	return nil
}

func validateRequest(c *MachineCreateCmd) error {
	for _, name := range c.Names {
		if err := machine.ValidateMachineName(name); err != nil {
			return fmt.Errorf("invalid machine name: %q: %w", name, err)
		}
	}

	exists, err := generation.Exists(c.Image, c.Generation)
	if err != nil {
		return fmt.Errorf("generation check failed: %w", err)
	}
	if !exists {
		return fmt.Errorf("image generation %q for image %q does not exist or is invalid.", c.Generation, c.Image)
	}

	return nil
}
