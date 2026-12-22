package config

import "runtime"

type BuilderMode string

const (
	// Build images in podman
	BuilderModePodman = "podman"
	// Build images in docker
	BuilderModeDocker = "docker"
	// Build images on the host Nix
	BuilderModeHost = "host"
)

type DomainType string

// Hypervisor / libvirt domain types.
const (
	DomainTypeKVM  DomainType = "kvm"
	DomainTypeHVF  DomainType = "hvf"
	DomainTypeQEMU DomainType = "qemu"
)

type MountProvider string

// Mount providers for shared directories.
const (
	MountProviderVirtiofs MountProvider = "virtiofs"
	MountProvider9p       MountProvider = "9p"
)

var (
	osDefaultDomainType = map[string]DomainType{
		"linux":  DomainTypeKVM,
		"darwin": DomainTypeHVF,
	}
	osDefaultMountProvider = map[string]MountProvider{
		"linux":  MountProviderVirtiofs,
		"darwin": MountProvider9p,
	}
)

type Config struct {
	// Defines what tool to build images in.
	BuilderMode BuilderMode `yaml:"builder_mode"`
	// OCI image used to run the build when builder_mode is 'podman' or 'docker'.
	BuilderImage string `yaml:"builder_image"`
	// Default values used when creating new VMs. CLI flags take precedence.
	VMDefaults VMDefaults `yaml:"vm_defaults"`
}

type VMDefaults struct {
	// Image to create machines from.
	Image string `yaml:"image"`
	// Hypervisor / libvirt domain type: 'kvm', 'hvf' or 'qemu'.
	DomainType DomainType `yaml:"domain_type"`
	// Mount provider for shared directories: 'virtiofs' or '9p'.
	MountProvider     MountProvider `yaml:"mount_provider"`
	CPUCores          int64         `yaml:"cpu_cores"`
	MemoryMB          int64         `yaml:"memory_mb"`
	DataDiskSizeGB    int64         `yaml:"data_disk_size_gb"`
	NestedVirtEnabled bool          `yaml:"nested_virt_enabled"`
	DirMounts         []string      `yaml:"dir_mounts"`
	// Guest UID/GID that owns directory mounts (virtiofs only).
	MountUID int64 `yaml:"mount_uid"`
	MountGID int64 `yaml:"mount_gid"`
	// Host bridge the VM's network interface is attached to via
	// qemu-bridge-helper. It must be allowed in the helper's bridge.conf.
	NetworkBridge string `yaml:"network_bridge"`
}

func NewConfig() *Config {
	return &Config{
		BuilderMode:  BuilderModeHost,
		BuilderImage: "docker.io/nixos/nix:latest",
		VMDefaults: VMDefaults{
			Image:             "default",
			DomainType:        osDefaultDomainType[runtime.GOOS],
			MountProvider:     osDefaultMountProvider[runtime.GOOS],
			CPUCores:          2,
			MemoryMB:          2048,
			DataDiskSizeGB:    10,
			NestedVirtEnabled: false,
			DirMounts:         nil,
			MountUID:          1000,
			MountGID:          1000,
			NetworkBridge:     "virbr0",
		},
	}
}
