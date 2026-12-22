package generation

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/LightJack05/butze/images"
)

// Exists reports whether the generation exists and contains a base disk.
func Exists(image, name string) (bool, error) {
	if err := images.ValidateImageName(image); err != nil {
		return false, fmt.Errorf("invalid image name: %q: %w", image, err)
	}
	if err := images.ValidateGenerationName(name); err != nil {
		return false, fmt.Errorf("invalid generation name: %q: %w", name, err)
	}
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
