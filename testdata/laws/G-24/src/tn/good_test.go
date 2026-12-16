package tn

import "testing"

var mutableInTest = map[string]int{}

func TestSkip(t *testing.T) {
	_ = mutableInTest
	_ = t
}
