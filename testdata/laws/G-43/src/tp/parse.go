package tp

func ParseNoCaller() {} // want "matches layers.fuzz.calls but no Fuzz"

func ParseNoSeed() {} // want "no seed under testdata/fuzz/FuzzParseNoSeed/"

func Other() {}
