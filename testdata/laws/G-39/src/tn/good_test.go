package tn

import (
	"html/template"
	"testing"
)

func TestSkip(t *testing.T) {
	_ = t
	x := "ok"
	_ = template.HTML(x)
}
