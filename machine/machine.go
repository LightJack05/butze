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
}

type VMDirectoryMount struct {
	SourcePath      string
	DestinationPath string
	ReadOnly        bool
}

func (m *VMDirectoryMount) GetLabel() string {
	array := sha256.Sum256([]byte(m.SourcePath + m.DestinationPath + strconv.FormatBool(m.ReadOnly)))
	slice := array[:]
	return hex.EncodeToString(slice)
}

