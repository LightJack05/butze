package machine

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/virsh"
)

const (
	CPUArchitectureARM = "arm64"
	CPUArchitectureX86 = "x86_64"
)

type CPUArchitecture string

type MachineDefinition struct {
	Config         MachineConfig
	Metadata       virsh.MachineMetadata
	TemplateInputs MachineTemplateInputs
}

type MachineTemplateInputs struct {
	FstabExtra string
	// ID mapping for virtiofs mounts, nil when not needed.
	MountIDMap *IDMap
}

type MachineConfig struct {
	Name            string
	CPUArchitecture CPUArchitecture
	DomainType      config.DomainType
	MemoryMB        int64
	CPUCores        int64
	BackingDiskPath string
	OverlayDiskPath string
	DataDiskPath    string
	DataDiskSizeGB  int64
	Init            string
	MountProvider   config.MountProvider
	DirMounts       []VMDirectoryMount
	// Guest UID/GID that owns the directory mounts.
	MountUID uint32
	MountGID uint32
	// Host bridge the network interface is attached to.
	NetworkBridge string
}

type VMDirectoryMount struct {
	SourcePath      string
	DestinationPath string
	ReadOnly        bool
}

// mountLabelHashBytes is the number of hash bytes used in a mount label. The
// resulting label ("butze-" + 24 hex chars = 30 chars) has to fit both the
// virtiofs tag limit (36 bytes) and the 9p mount tag limit of older guest
// kernels (31 chars).
const mountLabelHashBytes = 12

// GetLabel returns a deterministic tag identifying this mount, used as the
// virtiofs/9p mount tag and the fstab source.
func (m *VMDirectoryMount) GetLabel() string {
	// NUL can't occur in paths, so it unambiguously separates the fields.
	sum := sha256.Sum256([]byte(m.SourcePath + "\x00" + m.DestinationPath + "\x00" + strconv.FormatBool(m.ReadOnly)))
	return "butze-" + hex.EncodeToString(sum[:mountLabelHashBytes])
}
