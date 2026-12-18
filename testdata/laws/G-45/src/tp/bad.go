package tp

type T struct{}

func (*T) Error() string { return "T" }

type sliceErr []int

func (sliceErr) Error() string { return "slice" }

func badCast() error {
	return (*T)(nil) // want "statically typed-nil error return"
}

func badNamedSliceCast() error {
	return (sliceErr)(nil) // want "statically typed-nil error return"
}

func badZeroLocal() error {
	var e *T
	return e // want "statically typed-nil error return"
}

func badNilAssign() error {
	var e *T
	e = nil
	return e // want "statically typed-nil error return"
}

func badVarNil() error {
	var e *T = nil
	return e // want "statically typed-nil error return"
}

func badLocalCast() error {
	e := (*T)(nil)
	return e // want "statically typed-nil error return"
}

func badIfaceVarCast() error {
	var err error = (*T)(nil)
	return err // want "statically typed-nil error return"
}

func badIfaceAssignCast() error {
	var err error
	err = (*T)(nil)
	return err // want "statically typed-nil error return"
}

func badIfaceZeroLocal() error {
	var e *T
	var err error = e
	return err // want "statically typed-nil error return"
}

func badIfaceAssignLocal() error {
	var e *T
	var err error
	err = e
	return err // want "statically typed-nil error return"
}

func badDirectIfaceConversion() error {
	return error((*T)(nil)) // want "statically typed-nil error return"
}

func badConditionalAssign(cond bool) error {
	var e *T
	if cond {
		e = &T{}
	}
	return e // want "statically typed-nil error return"
}

func badReturnSliceLocal() error {
	var e sliceErr
	return e // want "statically typed-nil error return"
}

func badIfaceWrapLocal() error {
	var e *T
	return error(e) // want "statically typed-nil error return"
}

func badLoopAssign(cond bool) error {
	var e *T
	for i := 0; i < 2; i++ {
		if cond {
			e = &T{}
		}
	}
	return e // want "statically typed-nil error return"
}

func badRangeAssign(xs []bool) error {
	var e *T
	for range xs {
		e = &T{}
	}
	return e // want "statically typed-nil error return"
}

func badSwitchNoDefault(cond bool) error {
	var e *T
	switch {
	case cond:
		e = &T{}
	}
	return e // want "statically typed-nil error return"
}

func badTypeSwitchNoDefault(v any) error {
	var e *T
	switch v.(type) {
	case int:
		e = &T{}
	}
	return e // want "statically typed-nil error return"
}

func badForPostNil() error {
	var e *T
	e = &T{}
	for i := 0; i < 1; e = nil {
		i++
	}
	return e // want "statically typed-nil error return"
}

func badAck() error {
	//tops:ack G-45 attempted skip with enough words
	return (*T)(nil) // want "statically typed-nil error return"
}

type holder struct{}

func (holder) badMethod() error {
	return (*T)(nil) // want "statically typed-nil error return"
}

func badFuncLit() func() error {
	return func() error {
		return (*T)(nil) // want "statically typed-nil error return"
	}
}
