package generation

import (
	"fmt"
	"os"
)

func Exists(image, name string) (bool, error) {
	path := GetGenerationPath(image, name)
	valid, err := isValidGeneration(path)
	if os.IsNotExist(err) || !valid {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("unable to validate generation %q for image %q: %w", name, image, err)
	}
	return true, nil
}
