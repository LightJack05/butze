package machine

import (
	"fmt"
	"regexp"
)

// validMachineName matches names that are safe in libvirt, file paths and the
// domain XML.
var validMachineName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidateMachineName reports whether name is a valid machine name.
func ValidateMachineName(name string) error {
	if !validMachineName.MatchString(name) {
		return fmt.Errorf("machine name must match regex %s.", validMachineName)
	}
	return nil
}
