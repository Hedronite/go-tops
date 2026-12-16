package tp

import "regexp"

func PanicValue() {
	panic("boom") // want "panic outside init"
}

func PanicPrecedingNoAck() {
	// two words
	panic("x") // want "panic outside init"
}

func MustCompileCall() {
	_ = regexp.MustCompile("x") // want "Must.* outside init"
}

func MustWithShortAck() {
	//tops:ack G-13 two words
	panic("short") // want "panic outside init"
}

func MustWithWrongLaw() {
	//tops:ack G-12 three valid words
	_ = regexp.MustCompile("y") // want "Must.* outside init"
}

type builder struct{}

func (builder) MustBuild() {}

func (b builder) BadMethod() {
	b.MustBuild() // want "Must.* outside init"
}
