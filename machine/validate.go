package machine

import (
	"fmt"
	"regexp"
)

var validMachineName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func ValidateMachineName(name string) error {
	if !validMachineName.MatchString(name) {
		return fmt.Errorf("machine name must match regex %s.", validMachineName)
	}
	return nil
}
