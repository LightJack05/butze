package generation

import "errors"

// noGenerationsError is returned by Latest for an image without generations.
var noGenerationsError = errors.New("image has no generations.")

// IsNoGenerationsError reports whether err means the image has no generations.
func IsNoGenerationsError(err error) bool {
	return errors.Is(err, noGenerationsError)
}
