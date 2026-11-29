package images

import (
	"fmt"
	"regexp"
)

// Image names end up in container mount specs (where ':' is a separator) and
// nix flake references (where '#' and '?' are special), so only allow a
// conservative character set.
var validImageName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidateImageName reports whether name is safe to use as an image name:
// letters, digits, '.', '_' and '-', starting with a letter or digit.
func ValidateImageName(name string) error {
	if !validImageName.MatchString(name) {
		return fmt.Errorf("image name must match regex %s.", validImageName)
	}
	return nil
}
