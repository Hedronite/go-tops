package tn

type T struct{}

func (*T) Error() string { return "T" }

type valueErr int

func (valueErr) Error() string { return "value" }

type sliceErr []int

func (sliceErr) Error() string { return "slice" }

var errSentinel error = &T{}
var errPtrSentinel = &T{}

func makeErr() *T { return &T{} }

func goodAddr() error {
	return &T{}
}

func goodNew() error {
	return new(T)
}

func goodSentinel() error {
	return errSentinel
}

func goodPtrSentinel() error {
	return errPtrSentinel
}

func goodConstructor() error {
	return makeErr()
}

func goodValueZero() error {
	var e valueErr
	return e
}

func goodValueConversion() error {
	return valueErr(0)
}

func goodLocalAddr() error {
	var e *T = &T{}
	return e
}

func goodLocalAssigned() error {
	var e *T
	e = &T{}
	return e
}

func goodLocalNew() error {
	var e *T
	e = new(T)
	return e
}

func goodLocalConstructor() error {
	var e *T
	e = makeErr()
	return e
}

func goodNilError() error {
	return nil
}

func goodZeroInterface() error {
	var err error
	return err
}

func goodIfaceNonNil() error {
	var e = &T{}
	var err error = e
	return err
}

func goodIfaceSentinel() error {
	var err error = errSentinel
	return err
}

func goodIfaceConstructor() error {
	var err error = makeErr()
	return err
}

func goodIfaceAssignNonNil() error {
	var e *T
	e = &T{}
	var err error
	err = e
	return err
}

func goodIfBothNonNil(cond bool) error {
	var e *T
	if cond {
		e = &T{}
	} else {
		e = new(T)
	}
	return e
}

func goodSliceComposite() error {
	return sliceErr{}
}

func goodSwitchBoth(cond bool) error {
	var e *T
	switch {
	case cond:
		e = &T{}
	default:
		e = new(T)
	}
	return e
}

func goodTypeSwitchBoth(v any) error {
	var e *T
	switch v.(type) {
	case int:
		e = &T{}
	default:
		e = new(T)
	}
	return e
}

func goodSelectBoth(ch <-chan int) error {
	var e *T
	select {
	case <-ch:
		e = &T{}
	default:
		e = new(T)
	}
	return e
}

func goodMultiAssign() error {
	var e *T
	e, _ = makePair()
	return e
}

func makePair() (*T, error) { return &T{}, nil }

func goodIfaceWrapNonNil() error {
	e := &T{}
	return error(e)
}

func goodErrorNilConversion() error {
	return error(nil)
}

type namedError interface{ Error() string }

func goodNamedResult() namedError {
	return nil
}

func goodWrapValueConversion() error {
	return error(valueErr(0))
}

func goodIfInitAssign(cond bool) error {
	var e *T
	if e = (&T{}); cond {
	}
	return e
}

func goodForInitAssign() error {
	var e *T
	for e = (&T{}); false; {
	}
	return e
}

func goodSwitchInit() error {
	var e *T
	switch e = (&T{}); 1 {
	case 1:
	}
	return e
}

func goodTypeSwitchInit(v any) error {
	var e *T
	switch e = (&T{}); v.(type) {
	case int:
	}
	return e
}

func goodSelectOnlyDefault() error {
	var e *T
	select {
	default:
		e = &T{}
	}
	return e
}
