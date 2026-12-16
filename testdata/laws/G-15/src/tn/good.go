package tn

import "context"

func First(ctx context.Context, name string) {}

type Alias = context.Context

func AliasFirst(ctx Alias, name string) {}

type S struct {
	name string
	fn   func(context.Context, int)
}

func (s *S) Method(ctx context.Context, n int) {}

func Literal() {
	f := func(ctx context.Context) {}
	_ = f
}

type Iface interface {
	Do(ctx context.Context) error
}

type NotStored struct {
	ctx  *context.Context
	name string
}
