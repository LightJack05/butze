package config

import "github.com/LightJack05/butze/machine"

type BuilderMode string

const (
	// Build images in podman
	BuilderModePodman = "podman"
	// Build images in docker
	BuilderModeDocker = "docker"
	// Build images on the host Nix
	BuilderModeHost = "host"
)

type Config struct {
	// Defines what tool to build images in.
	BuilderMode     BuilderMode `yaml:"builder_mode"`
	DefaultVMConfig VMDefaults  `yaml:"vm_defaults"`
}

type VMDefaults struct {
	DomainType        machine.DomainType `yaml:"domain_type"`
	CPUCores          int64              `yaml:"cpu_cores"`
	MemoryMB          int64              `yaml:"memory_mb"`
	NestedVirtEnabled bool               `yaml:"nested_virt_enabled"`
	GuestAgentEnabled bool               `yaml:"guest_agent_enabled"`
	DirMounts         []string           `yaml:"dir_mounts"`
	BindMounts        []string           `yaml:"bind_mounts"`
}

func NewConfig() *Config {
	return &Config{
		BuilderMode: BuilderModeHost,
		DefaultVMConfig: VMDefaults{
			CPUCores:          4,
			MemoryMB:          4096,
			NestedVirtEnabled: false,
			GuestAgentEnabled: true,
			DirMounts:         nil,
			BindMounts:        nil,
		},
	}
}
