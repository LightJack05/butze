package machine

const (
	DomainTypeKVM  = "kvm"
	DomainTypeHVF  = "hvf"
	DomainTypeQEMU = "qemu"
)

const (
	MountProviderVirtiofs = "virtiofs"
	MountProvider9p       = "9p"
)

type DomainType string
type MountProvider string

type MachineConfig struct {
	DomainType        DomainType
	MemoryMB          int64
	CPUCores          int64
	NestedVirtEnabled bool
	BackingDiskPath   string
	OverlayDiskPath   string
	DataDiskPath      string
	GuestAgentEnabled bool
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
