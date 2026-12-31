package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// loadConfig applies config.yaml on top of the defaults, validates the result
// and sets CurrentConfig. It returns an error on an invalid config.
func loadConfig() error {
	// Start from the defaults so keys missing from the file (or a missing file) keep their default values.
	config := NewConfig()
	data, err := os.ReadFile(configFilePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("unable to read config file %q: %w", configFilePath, err)
	}
	if err == nil {
		if err := yaml.Unmarshal(data, config); err != nil {
			return fmt.Errorf("Invalid config file: %w", err)
		}
	}
	if err := validateConfig(config); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	CurrentConfig = config
	return nil
}

// validateConfig returns an error if the config is invalid.
func validateConfig(config *Config) error {
	switch config.BuilderMode {
	case BuilderModePodman, BuilderModeDocker, BuilderModeHost:
	default:
		return fmt.Errorf("invalid config value for 'builder_mode': '%s': must be one of: 'podman', 'docker', 'host' (default)", config.BuilderMode)
	}
	if config.BuilderImage == "" {
		return fmt.Errorf("invalid config value for 'builder_image': must not be empty")
	}
	// The image is passed as a positional argument to 'docker/podman run'; a leading '-' would be parsed as a flag.
	if strings.HasPrefix(config.BuilderImage, "-") {
		return fmt.Errorf("invalid config value for 'builder_image': '%s': must not start with '-'", config.BuilderImage)
	}
	return validateVMDefaults(&config.VMDefaults)
}

// maxID is the largest valid UID/GID; 2^32-1 is reserved as invalid.
const maxID = 1<<32 - 2

// validateVMDefaults returns an error if the VM defaults are invalid.
func validateVMDefaults(d *VMDefaults) error {
	if d.Image == "" {
		return fmt.Errorf("invalid config value for 'vm_defaults.image': must not be empty")
	}
	if err := ValidateDomainType(d.DomainType); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.domain_type': %w", err)
	}
	if err := ValidateMountProvider(d.MountProvider); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.mount_provider': %w", err)
	}
	if err := ValidateCPUArchitecture(d.CPUArchitecture); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.cpu_architecture': %w", err)
	}
	if err := ValidateMachineType(d.MachineType); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.machine_type': %w", err)
	}
	if d.MountUID < 0 || d.MountUID > maxID {
		return fmt.Errorf("invalid config value for 'vm_defaults.mount_uid': %d: must be between 0 and %d", d.MountUID, maxID)
	}
	if d.MountGID < 0 || d.MountGID > maxID {
		return fmt.Errorf("invalid config value for 'vm_defaults.mount_gid': %d: must be between 0 and %d", d.MountGID, maxID)
	}
	if err := ValidatePositive(d.CPUCores); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.cpu_cores': %w", err)
	}
	if err := ValidatePositive(d.MemoryMB); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.memory_mb': %w", err)
	}
	if err := ValidatePositive(d.DataDiskSizeGB); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.data_disk_size_gb': %w", err)
	}
	if d.RootDiskSizeGB < 20 {
		return fmt.Errorf("root_disk_size_gb may not be less than 20, as it may be too small to hold the build closure.")
	}
	if err := ValidateNetworkBridge(d.NetworkBridge); err != nil {
		return fmt.Errorf("invalid config value for 'vm_defaults.network_bridge': %w", err)
	}
	return nil
}

// The validators below are shared by the config file and the CLI flags that
// override it.

// ValidateDomainType reports whether t is a supported libvirt domain type.
func ValidateDomainType(t DomainType) error {
	switch t {
	case DomainTypeKVM, DomainTypeHVF, DomainTypeQEMU:
		return nil
	}
	return fmt.Errorf("'%s': must be one of: 'kvm', 'hvf', 'qemu'", t)
}

// ValidateMountProvider reports whether p is a supported mount provider.
func ValidateMountProvider(p MountProvider) error {
	switch p {
	case MountProviderVirtiofs, MountProvider9p:
		return nil
	}
	return fmt.Errorf("'%s': must be one of: 'virtiofs', '9p'", p)
}

// ValidateCPUArchitecture reports whether a is a supported guest architecture.
func ValidateCPUArchitecture(a CPUArchitecture) error {
	switch a {
	case CPUArchitectureX86, CPUArchitectureARM:
		return nil
	}
	return fmt.Errorf("'%s': must be one of: 'x86_64', 'aarch64'", a)
}

// validMachineType covers libvirt machine types such as 'q35', 'virt' or
// 'pc-q35-9.2', and keeps the value safe to put into the domain XML unescaped.
var validMachineType = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidateMachineType reports whether t is usable as a libvirt machine type.
func ValidateMachineType(t string) error {
	if !validMachineType.MatchString(t) {
		return fmt.Errorf("'%s': must match regex %s", t, validMachineType)
	}
	return nil
}

// validNetworkBridge is a conservative subset of Linux interface names, which
// are at most 15 bytes long. It also keeps the name safe to put into the
// domain XML unescaped.
var validNetworkBridge = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,15}$`)

// ValidateNetworkBridge reports whether name is usable as a bridge name.
func ValidateNetworkBridge(name string) error {
	if !validNetworkBridge.MatchString(name) {
		return fmt.Errorf("'%s': must match regex %s", name, validNetworkBridge)
	}
	return nil
}

// ValidatePositive reports whether n is greater than 0, as required for
// CPU cores, memory and disk sizes.
func ValidatePositive(n int64) error {
	if n <= 0 {
		return fmt.Errorf("%d: must be greater than 0", n)
	}
	return nil
}
