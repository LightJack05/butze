package cli

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/util"
	"github.com/LightJack05/butze/virsh"
)

// Run validates the request and creates all machines concurrently.
func (c *MachineCreateCmd) Run() error {
	if err := fillRequestDefaults(c); err != nil {
		return fmt.Errorf("error while filling in default values: %w", err)
	}
	if err := validateRequest(c); err != nil {
		return fmt.Errorf("request is invalid: %w", err)
	}
	dirMounts, err := machine.ParseDirMounts(c.DirMounts)
	if err != nil {
		return fmt.Errorf("request is invalid: %w", err)
	}

	// Drop repeated names so two goroutines never create the same machine.
	// Order doesn't matter, the machines are created concurrently anyway.
	names := util.UniqStringSlice(c.Names)
	var wg sync.WaitGroup
	createErrors := make(chan error, len(names))
	for _, name := range names {
		wg.Go(func() {
			createErrors <- createMachine(name, c, dirMounts)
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

// createMachine assembles the definition of one machine and creates it.
func createMachine(name string, c *MachineCreateCmd, dirMounts []machine.VMDirectoryMount) error {
	machineDefinition := &machine.MachineDefinition{
		Metadata: virsh.MachineMetadata{
			Image:          c.Image,
			Generation:     c.Generation,
			RootDiskSizeGB: c.RootDiskSizeGB,
		},
		Config: machine.MachineConfig{
			DomainType:      config.DomainType(c.Hypervisor),
			CPUArchitecture: config.CurrentConfig.VMDefaults.CPUArchitecture,
			MachineType:     config.CurrentConfig.VMDefaults.MachineType,
			Name:            name,
			MemoryMB:        int64(c.MemoryMB),
			CPUCores:        int64(c.Cores),
			BackingDiskPath: images.GetMachineBackingPath(c.Image, c.Generation),
			OverlayDiskPath: machine.GetMachineOverlayPath(name),
			DataDiskPath:    machine.GetMachineDataDiskPath(name),
			DataDiskSizeGB:  int64(c.DataDiskSizeGB),
			RootDiskSizeGB:  int64(c.RootDiskSizeGB),
			Init:            base64.StdEncoding.EncodeToString([]byte(c.Init)),
			MountProvider:   config.MountProvider(c.MountProvider),
			DirMounts:       dirMounts,
			MountUID:        uint32(config.CurrentConfig.VMDefaults.MountUID),
			MountGID:        uint32(config.CurrentConfig.VMDefaults.MountGID),
			NetworkBridge:   c.Bridge,
		},
	}

	generateMachineTemplateData(machineDefinition)

	if err := machine.Create(machineDefinition); err != nil {
		return fmt.Errorf("creating machine %q failed: %w", name, err)
	}
	return nil
}

// generateMachineTemplateData fills in the derived template inputs: the fstab
// entries for directory mounts and, for virtiofs, the ID mapping.
func generateMachineTemplateData(c *machine.MachineDefinition) {
	fstabEntries := make([]string, 0, len(c.Config.DirMounts))
	for _, dirMount := range c.Config.DirMounts {
		fstabEntries = append(fstabEntries, assembleDirectoryFstabEntry(c.Config.MountProvider, &dirMount))
	}
	fstabExtra := strings.Join(fstabEntries, "\n")
	c.TemplateInputs.FstabExtra = base64.StdEncoding.EncodeToString([]byte(fstabExtra))

	// virtiofsd runs in a user namespace; map the host user to the configured
	// guest owner so mounted files belong to that user instead of root.
	if len(c.Config.DirMounts) > 0 && c.Config.MountProvider == config.MountProviderVirtiofs {
		c.TemplateInputs.MountIDMap = machine.BuildMountIDMap(c.Config.MountUID, c.Config.MountGID)
	}
}

// assembleDirectoryFstabEntry returns the guest fstab line for a directory mount.
func assembleDirectoryFstabEntry(provider config.MountProvider, mount *machine.VMDirectoryMount) string {
	label := mount.GetLabel()
	var opts string
	switch provider {
	case config.MountProviderVirtiofs:
		opts = "nofail"
	case config.MountProvider9p:
		opts = "nofail,trans=virtio,version=9p2000.L,msize=1048576"
	default:
		panic(fmt.Sprintf("expected mount provider to be one of 'virtiofs', '9p'; got: %q", provider))
	}
	if mount.ReadOnly {
		opts += ",ro"
	} else {
		opts += ",rw"
	}

	return fmt.Sprintf("%s %s %s %s 0 0", label, fstabEscaper.Replace(mount.DestinationPath), provider, opts)
}

// fstabEscaper escapes characters that would otherwise split an fstab field.
var fstabEscaper = strings.NewReplacer(`\`, `\134`, " ", `\040`, "\t", `\011`)

// fillRequestDefaults replaces unset flags with the config's vm_defaults and the
// image's latest generation.
func fillRequestDefaults(c *MachineCreateCmd) error {
	defaults := config.CurrentConfig.VMDefaults

	if c.Image == "" {
		c.Image = defaults.Image
	}

	if c.Generation == "" {
		latest, err := generation.Latest(c.Image)
		if err != nil {
			return fmt.Errorf("unable to determine latest generation for image: %w", err)
		}
		c.Generation = latest
	}

	if c.DataDiskSizeGB == 0 {
		c.DataDiskSizeGB = int(defaults.DataDiskSizeGB)
	}
	if c.RootDiskSizeGB == 0 {
		c.RootDiskSizeGB = int(defaults.RootDiskSizeGB)
	}
	if c.Cores == 0 {
		c.Cores = int(defaults.CPUCores)
	}
	if c.MemoryMB == 0 {
		c.MemoryMB = int(defaults.MemoryMB)
	}
	if c.MountProvider == "" {
		c.MountProvider = string(defaults.MountProvider)
	}
	if c.Hypervisor == "" {
		c.Hypervisor = string(defaults.DomainType)
	}
	if len(c.DirMounts) == 0 {
		c.DirMounts = defaults.DirMounts
	}
	if c.Bridge == "" {
		c.Bridge = defaults.NetworkBridge
	}
	return nil
}

// validateRequest checks the flags and that the requested image generation exists.
func validateRequest(c *MachineCreateCmd) error {
	for _, name := range c.Names {
		if err := machine.ValidateMachineName(name); err != nil {
			return fmt.Errorf("invalid machine name: %q: %w", name, err)
		}
	}

	if err := config.ValidateDomainType(config.DomainType(c.Hypervisor)); err != nil {
		return fmt.Errorf("invalid value for --hypervisor: %w", err)
	}
	if err := config.ValidateMountProvider(config.MountProvider(c.MountProvider)); err != nil {
		return fmt.Errorf("invalid value for --mount-provider: %w", err)
	}
	if err := config.ValidatePositive(int64(c.Cores)); err != nil {
		return fmt.Errorf("invalid value for --cores: %w", err)
	}
	if err := config.ValidatePositive(int64(c.MemoryMB)); err != nil {
		return fmt.Errorf("invalid value for --memory-mb: %w", err)
	}
	if err := config.ValidatePositive(int64(c.DataDiskSizeGB)); err != nil {
		return fmt.Errorf("invalid value for --data-disk-size-gb: %w", err)
	}
	if c.RootDiskSizeGB < 20 {
		return fmt.Errorf("invalid value for --root-disk-size-gb: cannot be less than 20.")
	}
	if err := config.ValidateNetworkBridge(c.Bridge); err != nil {
		return fmt.Errorf("invalid value for --bridge: %w", err)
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
