package tn_test

import (
	"testing"

	"tn"
)

func FuzzParseExt(f *testing.F) {
	tn.ParseExt()
}
