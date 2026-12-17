package tp

//tops:ack G-27 two words
import "unsafe" // want "package imports unsafe"

//tops:ack G-32 three valid words
var _ = unsafe.Sizeof(2)
