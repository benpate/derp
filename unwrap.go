package derp

import "errors"

// Unwrap returns the error at the bottom of the chain: the original cause.  Unlike errors.Unwrap,
// it removes every layer, and it returns the error itself when there is nothing to unwrap.
func Unwrap(err error) error {

	// If this error can be "unwrapped" to a not-Nil result, then keep digging
	if next := errors.Unwrap(err); NotNil(next) {
		return Unwrap(next)
	}

	// Fall through means that there is nothing left to unwrap.  Return the current error
	return err
}
