package main

// Registering the class layers of GO_TOPS.md §7 with the runner.
import (
	_ "github.com/Hedronite/go-tops/internal/layers/allocs"
	_ "github.com/Hedronite/go-tops/internal/layers/bench"
	_ "github.com/Hedronite/go-tops/internal/layers/fuzz"
	_ "github.com/Hedronite/go-tops/internal/layers/stress"
)
