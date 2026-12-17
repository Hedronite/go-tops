package tp

import "unsafe" // want "package imports unsafe"

var _ = unsafe.Sizeof(0)
