package machine

import "github.com/LightJack05/butze/virsh"

const (
	DomainTypeKVM  = "kvm"
	DomainTypeHVF  = "hvf"
	DomainTypeQEMU = "qemu"
)

const (
	MountProviderVirtiofs = "virtiofs"
	MountProvider9p       = "9p"
)

const (
	CPUArchitectureARM = "arm64"
	CPUArchitectureX86 = "x86_64"
)

type DomainType string
type MountProvider string
type CPUArchitecture string

type MachineDefinition struct {
	Config   MachineConfig
	Metadata virsh.MachineMetadata
}

type MachineConfig struct {
	Name              string
	CPUArchitecture   CPUArchitecture
	DomainType        DomainType
	MemoryMB          int64
	CPUCores          int64
	BackingDiskPath   string
	OverlayDiskPath   string
	DataDiskPath      string
	DataDiskSizeGB    int64
	GuestAgentEnabled bool
	Init              string
	MountProvider     MountProvider
	DirMounts         []VMDirectoryMount
	BindMounts        []VMBindMount
}

type VMDirectoryMount struct {
	SourcePath      string
	DestinationPath string
	ReadOnly        bool
}

type VMBindMount struct {
	SourceDir       string
	Filename        string
	DestinationPath string
	ReadOnly        string
}
