package generation

import (
	"errors"
	"fmt"
	"io/fs"
)

func Exists(image, name string) (bool, error) {
	path := GetGenerationPath(image, name)
	valid, err := isValidGeneration(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("unable to validate generation %q for image %q: %w", name, image, err)
	}
	if !valid {
		return false, nil
	}
	return true, nil
}
