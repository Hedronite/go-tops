package tp

import (
	"html/template"
	"strings"
)

func Bad(x string) {
	_ = template.HTML(x)                    // want "non-constant conversion to template.HTML"
	_ = template.HTMLAttr(x)                // want "non-constant conversion to template.HTMLAttr"
	_ = template.CSS(x)                     // want "non-constant conversion to template.CSS"
	_ = template.JS(x)                      // want "non-constant conversion to template.JS"
	_ = template.JSStr(x)                   // want "non-constant conversion to template.JSStr"
	_ = template.URL(x)                     // want "non-constant conversion to template.URL"
	_ = template.Srcset(x)                  // want "non-constant conversion to template.Srcset"
	_ = template.HTML(strings.TrimSpace(x)) // want "non-constant conversion to template.HTML"
}

func ShortAck(x string) {
	//tops:ack G-39 two words
	_ = template.HTML(x) // want "non-constant conversion to template.HTML"
}

func WrongLaw(x string) {
	//tops:ack G-38 three valid words
	_ = template.HTML(x) // want "non-constant conversion to template.HTML"
}
