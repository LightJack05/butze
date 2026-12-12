package machine

import (
	"errors"
	"fmt"
	"strings"

	"github.com/LightJack05/butze/virsh"
)

var ErrorNotFound = errors.New("machine not found.")

func IsVMOwned(name string) (bool, error) {
	out, err := virsh.ExecDirectOutput("metadata", name, virsh.ConfigNamespace)
	if err != nil {
		return false, fmt.Errorf("virsh failed: %w", err)
	}
	return strings.Contains(string(out), "<vm"), nil
}
