package generation

import (
	"fmt"
	"sort"
)

func Latest(image string) (string, error) {
	generations, err := List(image)
	if err != nil {
		return "", fmt.Errorf("could not list generations for image %q: %w", image, err)
	}
	if len(generations) < 1 {
		return "", fmt.Errorf("%q: %w", image, noGenerationsError)
	}
	sort.Slice(generations, func(i, j int) bool {
		return i < j
	})
	return generations[len(generations)-1], nil
}
