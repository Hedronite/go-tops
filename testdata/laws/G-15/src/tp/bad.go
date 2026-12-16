package tp

import "context"

type CtxAlias = context.Context

type holder struct{}

func LateParam(name string, ctx context.Context) {} // want "must be the first parameter"

func (h *holder) MethodLate(name string, ctx context.Context) {} // want "must be the first parameter"

func MultiString(a, b string, ctx context.Context) {} // want "must be the first parameter"

func AliasLate(name string, ctx CtxAlias) {} // want "must be the first parameter"

func UnnamedLate(string, context.Context) {} // want "must be the first parameter"

func Literal() {
	f := func(name string, ctx context.Context) {} // want "must be the first parameter"
	_ = f
}

type Holder struct {
	ctx context.Context // want "must not be stored"
}

type Embedded struct {
	context.Context // want "must not be stored"
}

func Anonymous() {
	_ = struct {
		ctx context.Context // want "must not be stored"
	}{}
}
