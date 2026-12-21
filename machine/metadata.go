package machine

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/LightJack05/butze/virsh"
)

const machineMetadataTemplate = `
    <vm>
		<image>{{ .Image }}</image>
		<generation>{{ .Generation }}</generation>
	</vm>
`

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

func SetMetadataFromString(machineName, metadata string) error {
	err := virsh.ExecDirect(true, "metadata", machineName, virsh.MetadataNamespace, "--key", "butze", "--config", "--set", metadata)
	if err != nil {
		return fmt.Errorf("virsh failed (see output above): %w", err)
	}
	return nil
}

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
