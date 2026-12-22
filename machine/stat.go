package machine

import (
	"encoding/xml"
	"fmt"
	"net/netip"
	"strings"

	"github.com/LightJack05/butze/virsh"
)

// Power states of a machine, as reported by virsh domstate.
const (
	MachinePowerStateRunning MachinePowerState = "running"
	MachinePowerStateOff     MachinePowerState = "shut off"
)

// MachinePowerState is a machine's power state, as reported by virsh domstate.
type MachinePowerState string

// MachineState is the current state of a machine.
type MachineState struct {
	Name       string
	PowerState MachinePowerState
	IPs        []string
	Metadata   virsh.MachineMetadata
}

// Stat returns the current state of the machine, which must exist and be
// managed by butze.
func Stat(name string) (*MachineState, error) {
	exists, err := Exists(name)
	if err != nil {
		return nil, fmt.Errorf("cannot ensure machine exists: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("machine does not exist.")
	}
	return doStat(name)
}

// doStat queries the state of a machine without checking that it exists and
// is owned by butze. Only use it for names that just came from ListNames.
func doStat(name string) (*MachineState, error) {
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

// getVmIPs returns the machine's IPv4 addresses as reported by the guest agent,
// or none if the agent isn't reachable.
func getVmIPs(name string) ([]string, error) {
	out, err := virsh.ExecDirectOutput(false, "domifaddr", "--source", "agent", name)
	if err != nil {
		return nil, nil
	}
	return parseDomIfAddr(string(out)), nil
}

// parseDomIfAddr extracts the guest's non-loopback IPv4 addresses from
// 'virsh domifaddr' output, which looks like:
//
//	 Name       MAC address          Protocol     Address
//	-------------------------------------------------------------------------------
//	 lo         00:00:00:00:00:00    ipv4         127.0.0.1/8
//	 -          -                    ipv6         ::1/128
//	 enp1s0     52:54:00:12:34:56    ipv4         192.168.122.10/24
func parseDomIfAddr(out string) []string {
	ips := []string{}
	pastHeader := false
	for line := range strings.Lines(out) {
		if !pastHeader {
			pastHeader = strings.HasPrefix(strings.TrimSpace(line), "---")
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 4 || fields[2] != "ipv4" {
			continue
		}
		addr, ok := parseIfAddr(fields[3])
		if !ok || !addr.Is4() || addr.IsLoopback() {
			continue
		}
		ips = append(ips, addr.String())
	}
	return ips
}

// parseIfAddr parses an address with or without a prefix length.
func parseIfAddr(s string) (netip.Addr, bool) {
	if prefix, err := netip.ParsePrefix(s); err == nil {
		return prefix.Addr(), true
	}
	addr, err := netip.ParseAddr(s)
	return addr, err == nil
}

// getVmMetadata returns the butze metadata of the machine.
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
