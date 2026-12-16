package tp

import "text/template" // want "text/template is unescaped"

func Text() string {
	return template.New("x").Name()
}
