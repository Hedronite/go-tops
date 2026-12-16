package tp

func init() {
	//tops:ack G-23 two words
	work() // want "non-registration call in init"
	//tops:ack G-22 wrong law three words
	work() // want "non-registration call in init"
}
