package tn

import (
	"context"
	"testing"
)

type testHolder struct {
	ctx context.Context
}

func testBad(name string, ctx context.Context) {
	_ = name
	_ = ctx
}

func TestHelper(t *testing.T) {
	_ = t
	_ = testHolder{}
	testBad("x", context.Background())
}
