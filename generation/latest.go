package generation

import (
	"fmt"
	"slices"
)

// Latest returns the newest valid generation of the image.
func Latest(image string) (string, error) {
	generations, err := List(image)
	if err != nil {
		return "", fmt.Errorf("could not list generations for image %q: %w", image, err)
	}
	if len(generations) < 1 {
		return "", fmt.Errorf("%q: %w", image, noGenerationsError)
	}
	// Generation names are zero-padded timestamps, so lexical order is chronological.
	return slices.Max(generations), nil
}
