package tn

import (
	"os"
	"testing"
)

func init() {
	_, _ = os.Open("ignored-in-test")
}

func TestSkip(t *testing.T) {
	_ = t
}
