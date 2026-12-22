package config

import (
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

func loadConfig() {
	// Start from the defaults so keys missing from the file (or a missing file) keep their default values.
	config := NewConfig()
	data, err := os.ReadFile(configFilePath)
	if err != nil && !os.IsNotExist(err) {
		panic(fmt.Errorf("unable to read config file %q: %w", configFilePath, err))
	}
	if err == nil {
		if err := yaml.Unmarshal(data, config); err != nil {
			panic(fmt.Errorf("Invalid config file: %w", err))
		}
	}
	validateConfig(config)
	CurrentConfig = config
}

func validateConfig(config *Config) {
	switch config.BuilderMode {
	case BuilderModePodman, BuilderModeDocker, BuilderModeHost:
	default:
		panic(fmt.Errorf("invalid config value for 'builder_mode': '%s': must be one of: 'podman', 'docker', 'host' (default)", config.BuilderMode))
	}
	if config.BuilderImage == "" {
		panic(fmt.Errorf("invalid config value for 'builder_image': must not be empty"))
	}
	// The image is passed as a positional argument to 'docker/podman run'; a leading '-' would be parsed as a flag.
	if strings.HasPrefix(config.BuilderImage, "-") {
		panic(fmt.Errorf("invalid config value for 'builder_image': '%s': must not start with '-'", config.BuilderImage))
	}
	validateVMDefaults(&config.VMDefaults)
}

// maxID is the largest valid UID/GID; 2^32-1 is reserved as invalid.
const maxID = 1<<32 - 2

func validateVMDefaults(d *VMDefaults) {
	if d.Image == "" {
		panic(fmt.Errorf("invalid config value for 'vm_defaults.image': must not be empty"))
	}
	switch d.DomainType {
	case DomainTypeKVM, DomainTypeHVF, DomainTypeQEMU:
	default:
		panic(fmt.Errorf("invalid config value for 'vm_defaults.domain_type': '%s': must be one of: 'kvm', 'hvf', 'qemu'", d.DomainType))
	}
	switch d.MountProvider {
	case MountProviderVirtiofs, MountProvider9p:
	default:
		panic(fmt.Errorf("invalid config value for 'vm_defaults.mount_provider': '%s': must be one of: 'virtiofs', '9p'", d.MountProvider))
	}
	if d.MountUID < 0 || d.MountUID > maxID {
		panic(fmt.Errorf("invalid config value for 'vm_defaults.mount_uid': %d: must be between 0 and %d", d.MountUID, maxID))
	}
	if d.MountGID < 0 || d.MountGID > maxID {
		panic(fmt.Errorf("invalid config value for 'vm_defaults.mount_gid': %d: must be between 0 and %d", d.MountGID, maxID))
	}
	if d.CPUCores <= 0 {
		panic(fmt.Errorf("invalid config value for 'vm_defaults.cpu_cores': %d: must be greater than 0", d.CPUCores))
	}
	if d.MemoryMB <= 0 {
		panic(fmt.Errorf("invalid config value for 'vm_defaults.memory_mb': %d: must be greater than 0", d.MemoryMB))
	}
	if d.DataDiskSizeGB <= 0 {
		panic(fmt.Errorf("invalid config value for 'vm_defaults.data_disk_size_gb': %d: must be greater than 0", d.DataDiskSizeGB))
	}
}
