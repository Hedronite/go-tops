package tp

import "unsafe" //tops:ack G-27 race detector unavailable on this target

var _ = unsafe.Sizeof(1)
