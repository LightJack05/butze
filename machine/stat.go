package machine

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"

	"github.com/LightJack05/butze/virsh"
)

const (
	MachinePowerStateRunning MachinePowerState = "running"
	MachinePowerStateOff     MachinePowerState = "shut off"
)

var ipRegEx = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)

type MachinePowerState string

type MachineState struct {
	Name       string
	PowerState MachinePowerState
	IPs        []string
	Metadata   virsh.MachineMetadata
}

func Stat(name string) (*MachineState, error) {
	exists, err := Exists(name)
	if err != nil {
		return nil, fmt.Errorf("cannot ensure machine exists: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("machine does not exist.")
	}

	state := &MachineState{
		Name: name,
	}
	powerState, err := virsh.ExecDirectOutput(true, "domstate", name)
	if err != nil {
		return nil, fmt.Errorf("unable to check domain power state: virsh dominfo failed (see output above for details): %w", err)
	}
	state.PowerState = MachinePowerState(strings.TrimSpace(string(powerState)))
	ips, err := getVmIPs(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get VM IPs: %w", err)
	}
	state.IPs = ips
	metadata, err := getVmMetadata(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get machine metadata: %w", err)
	}
	state.Metadata = *metadata
	return state, nil
}

func getVmIPs(name string) ([]string, error) {
	out, err := virsh.ExecDirectOutput(false, "domifaddr", "--source", "agent", name)
	if err != nil {
		return nil, nil
	}
	lines := strings.Split(string(out), "\n")
	ips := []string{}
	for _, line := range lines {
		if strings.Contains(line, "ipv4") && !strings.Contains(line, "lo") {
			match := ipRegEx.FindString(line)
			if match != "" {
				ips = append(ips, match)
			}
		}
	}
	return ips, nil
}

func getVmMetadata(name string) (*virsh.MachineMetadata, error) {
	out, err := virsh.ExecDirectOutput(true, "metadata", name, virsh.MetadataNamespace)
	if err != nil {
		return nil, fmt.Errorf("virsh failed: %w", err)
	}

	metadata := &virsh.MachineMetadata{}
	err = xml.Unmarshal(out, metadata)
	if err != nil {
		return nil, fmt.Errorf("error parsing VM metadata: %w", err)
	}

	return metadata, nil
}
