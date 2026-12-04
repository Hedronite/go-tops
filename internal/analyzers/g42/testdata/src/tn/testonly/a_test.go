package testonly

import (
	"testing"
)

func TestN(t *testing.T) {
	done := make(chan int)
	go func() { done <- N }()
	<-done
}
