package tp

import "testing"

func badTestHelper(t *testing.T) error {
	_ = t
	return (*T)(nil) // want "statically typed-nil error return"
}
