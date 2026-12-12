package machine

import (
	"fmt"
	"os"
	"strings"

	"github.com/LightJack05/butze/virsh"
)

func List() ([]string, error) {
	all, err := allVMs()
	if err != nil {
		return nil, fmt.Errorf("failed to list all VMs: %w", err)
	}
	ourVMs := filterVMsByMetadata(all)
	return ourVMs, nil
}

func allVMs() ([]string, error) {
	out, err := virsh.ExecDirectOutput("list", "--all", "--name")
	if err != nil {
		return nil, fmt.Errorf("virsh failed (see output above for details): %w", err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

func filterVMsByMetadata(names []string) []string {
	ourVMs := []string{}
	for _, name := range names {
		out, err := virsh.ExecDirectOutput("metadata", name, virsh.ConfigNamespace)
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: ignoring VM %q due to error: %s\n", name, err)
		}
		if strings.Contains(string(out), "<vm") {
			ourVMs = append(ourVMs, name)
		}
	}
	return ourVMs
}
