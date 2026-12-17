package tp

import "testing"

func FuzzParseNoSeed(f *testing.F) {
	ParseNoSeed()
}
