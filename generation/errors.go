package generation

import "errors"

var noGenerationsError = errors.New("image has no generations.")

func IsNoGenerationsError(err error) bool {
	return errors.Is(err, noGenerationsError)
}
