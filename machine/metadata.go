package machine

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/LightJack05/butze/virsh"
)

// machineMetadataTemplate renders the butze metadata stored in the domain XML.
const machineMetadataTemplate = `
    <vm>
		<image>{{ .Image }}</image>
		<generation>{{ .Generation }}</generation>
		<rootDiskSizeGB>{{ .RootDiskSizeGB }}</rootDiskSizeGB>
	</vm>
`

// BuildMetadata renders the metadata XML for a machine.
func BuildMetadata(metadata *virsh.MachineMetadata) (string, error) {
	tmpl, err := template.New("metadata").Parse(machineMetadataTemplate)
	if err != nil {
		panic(err)
	}

	sb := &strings.Builder{}
	err = tmpl.Execute(sb, *metadata)
	if err != nil {
		return "", fmt.Errorf("unable to render template: %w", err)
	}
	return sb.String(), nil
}

// SetMetadataFromString stores the metadata XML in the machine's persistent
// definition.
func SetMetadataFromString(machineName, metadata string) error {
	err := virsh.ExecDirect(true, "metadata", machineName, virsh.MetadataNamespace, "--key", "butze", "--config", "--set", metadata)
	if err != nil {
		return fmt.Errorf("virsh failed (see output above): %w", err)
	}
	return nil
}

// SetMetadataFromStruct renders the metadata and stores it in the machine's
// persistent definition.
func SetMetadataFromStruct(machineName string, metadata *virsh.MachineMetadata) error {
	metdataString, err := BuildMetadata(metadata)
	if err != nil {
		return fmt.Errorf("unable to create metadata: %w", err)
	}
	err = SetMetadataFromString(machineName, metdataString)
	if err != nil {
		return fmt.Errorf("unable to apply metadata: %w", err)
	}
	return nil
}
