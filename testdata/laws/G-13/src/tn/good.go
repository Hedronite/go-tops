package tn

import "regexp"

var compiled = regexp.MustCompile("^a$")

func init() {
	panic("startup only")
	_ = regexp.MustCompile("x")
}

func AckSameLine() {
	panic("programmer invariant") //tops:ack G-13 programmer invariant checked by callers
	_ = regexp.MustCompile("x")   //tops:ack G-13 static pattern compiled in one place
}

func AckPreceding() {
	//tops:ack G-13 unreachable unless registration is corrupt
	panic("programmer invariant")
}

func Normal() {
	_, _ = regexp.Compile("x")
}
