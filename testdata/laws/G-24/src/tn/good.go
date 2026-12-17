package tn

import (
	"embed"
	"errors"
	errs "errors"
	"fmt"
	"regexp"
)

var _ interface{ String() string } = (*stringer)(nil)

type stringer struct{}

func (s *stringer) String() string { return "x" }

var ErrSentinel = errors.New("tn: sentinel")

var ErrWrapped = fmt.Errorf("tn: wrapped %w", ErrSentinel)

var ErrAlias = errs.New("tn: alias")

var ErrOne, ErrTwo = errors.New("tn: one"), errors.New("tn: two")

var re = regexp.MustCompile(`^[a-z]+$`)

var rePOSIX = regexp.MustCompilePOSIX(`^[a-z]+$`)

//go:embed testdata.txt
var embedded string

//go:embed testdata.txt
var embeddedFS embed.FS

var (
	_ = errors.New("blank")
	_ = fmt.Errorf("blank wrapped")
	_ = regexp.MustCompile(`x`)
)

//tops:ack G-24 cache populated once by startup wiring audited here
var acked = map[string]int{}

var ackedSameLine = newMap() //tops:ack G-24 registration table initialized once at startup

func newMap() map[string]int { return map[string]int{} }

const okay = 3

type okayType int
