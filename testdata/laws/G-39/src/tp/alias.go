package tp

import htmltemplate "html/template"

func Aliased(x string) {
	_ = htmltemplate.HTML(x) // want "non-constant conversion to template.HTML"
}
