package config

import "runtime"

// BuilderMode selects where images are built.
type BuilderMode string

const (
	// Build images in podman
	BuilderModePodman = "podman"
	// Build images in docker
	BuilderModeDocker = "docker"
	// Build images on the host Nix
	BuilderModeHost = "host"
)

// DomainType is a libvirt domain type, i.e. the hypervisor.
type DomainType string

// Hypervisor / libvirt domain types.
const (
	DomainTypeKVM  DomainType = "kvm"
	DomainTypeHVF  DomainType = "hvf"
	DomainTypeQEMU DomainType = "qemu"
)

// MountProvider selects how host directories are shared with a machine.
type MountProvider string

// Mount providers for shared directories.
const (
	MountProviderVirtiofs MountProvider = "virtiofs"
	MountProvider9p       MountProvider = "9p"
)

// CPUArchitecture is a guest CPU architecture, as named by libvirt.
type CPUArchitecture string

// Guest CPU architectures, as named by libvirt.
const (
	CPUArchitectureARM CPUArchitecture = "aarch64"
	CPUArchitectureX86 CPUArchitecture = "x86_64"
)

var (
	// Keyed by runtime.GOARCH, so guests match the host by default.
	archDefaultCPUArchitecture = map[string]CPUArchitecture{
		"amd64": CPUArchitectureX86,
		"arm64": CPUArchitectureARM,
	}
	// q35 only exists for x86; ARM uses the generic virt machine.
	archDefaultMachineType = map[string]string{
		"amd64": "q35",
		"arm64": "virt",
	}
	// Keyed by runtime.GOOS.
	osDefaultDomainType = map[string]DomainType{
		"linux":  DomainTypeKVM,
		"darwin": DomainTypeHVF,
	}
	// Keyed by runtime.GOOS.
	osDefaultMountProvider = map[string]MountProvider{
		"linux":  MountProviderVirtiofs,
		"darwin": MountProvider9p,
	}
)

// Config is the content of config.yaml.
type Config struct {
	// Defines what tool to build images in.
	BuilderMode BuilderMode `yaml:"builder_mode"`
	// OCI image used to run the build when builder_mode is 'podman' or 'docker'.
	BuilderImage string `yaml:"builder_image"`
	// Default values used when creating new VMs. CLI flags take precedence.
	VMDefaults VMDefaults `yaml:"vm_defaults"`
	// Default user for connecting to a machine via SSH
	SSHUser string `yaml:"ssh_user"`
	// SSH Key to use when connecting to VMs. Passed to `ssh -i <ssh_key_file>`
	SSHKeyFile             string                 `yaml:"ssh_key_file"`
	IKnowWhatImDoingConfig IKnowWhatImDoingConfig `yaml:"i_know_what_im_doing_config"`
}

// IKnowWhatImDoingConfig contains config options that touch core parts of butze and may cause it to operate in unexpected ways.
type IKnowWhatImDoingConfig struct {
	// LibvirtDomainXmlTemplateOverride overrides the template used for rendering the domain XML.
	LibvirtDomainXmlTemplateOverride string `yaml:"libvirt_domain_xml_template_override"`
	// SSHOptsOverride overrides the options passed to the ssh command for 'butze machine ssh <host>', injected before the user@host part.
	SSHOptsOverride []string `yaml:"ssh_opts_override"`
}

// VMDefaults holds the defaults for new machines.
type VMDefaults struct {
	// Image to create machines from.
	Image string `yaml:"image"`
	// Hypervisor / libvirt domain type: 'kvm', 'hvf' or 'qemu'.
	DomainType DomainType `yaml:"domain_type"`
	// Guest CPU architecture: 'x86_64' or 'aarch64' (default: the host's).
	CPUArchitecture CPUArchitecture `yaml:"cpu_architecture"`
	// libvirt machine type, e.g. 'q35' (x86_64) or 'virt' (aarch64).
	MachineType string `yaml:"machine_type"`
	// Mount provider for shared directories: 'virtiofs' or '9p'.
	MountProvider  MountProvider `yaml:"mount_provider"`
	CPUCores       int64         `yaml:"cpu_cores"`
	MemoryMB       int64         `yaml:"memory_mb"`
	DataDiskSizeGB int64         `yaml:"data_disk_size_gb"`
	RootDiskSizeGB int64         `yaml:"root_disk_size_gb"`
	DirMounts      []string      `yaml:"dir_mounts"`
	// Guest UID/GID that owns directory mounts (virtiofs only).
	MountUID int64 `yaml:"mount_uid"`
	MountGID int64 `yaml:"mount_gid"`
	// Host bridge the VM's network interface is attached to via
	// qemu-bridge-helper. It must be allowed in the helper's bridge.conf.
	NetworkBridge string `yaml:"network_bridge"`
}

// NewConfig returns the default config, which config.yaml is applied on top of.
func NewConfig() *Config {
	return &Config{
		BuilderMode:  BuilderModeHost,
		BuilderImage: "docker.io/nixos/nix:latest",
		SSHUser:      "",
		SSHKeyFile:   "",
		VMDefaults: VMDefaults{
			Image:           "default",
			DomainType:      osDefaultDomainType[runtime.GOOS],
			CPUArchitecture: archDefaultCPUArchitecture[runtime.GOARCH],
			MachineType:     archDefaultMachineType[runtime.GOARCH],
			MountProvider:   osDefaultMountProvider[runtime.GOOS],
			CPUCores:        2,
			MemoryMB:        2048,
			DataDiskSizeGB:  10,
			RootDiskSizeGB:  40,
			DirMounts:       nil,
			MountUID:        1000,
			MountGID:        1000,
			NetworkBridge:   "virbr0",
		},
		IKnowWhatImDoingConfig: IKnowWhatImDoingConfig{
			LibvirtDomainXmlTemplateOverride: "",
			SSHOptsOverride:                  nil,
		},
	}
}
