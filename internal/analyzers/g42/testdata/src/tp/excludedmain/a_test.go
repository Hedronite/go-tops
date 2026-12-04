package excludedmain

import (
	"testing"
)

func TestStart(t *testing.T) {
	done := make(chan struct{})
	Start(done)
	<-done
}
