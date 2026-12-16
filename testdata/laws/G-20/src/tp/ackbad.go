package tp

import "io"

func ShortAck(r io.Reader) {
	//tops:ack G-20 two words
	_, _ = io.ReadAll(r) // want "unbounded io.ReadAll"
}

func WrongLaw(r io.Reader) {
	//tops:ack G-19 three valid words
	_, _ = io.ReadAll(r) // want "unbounded io.ReadAll"
}
