package tn

import "html/template"

const constMarkup = "<b>ok</b>"

func Good(x string) {
	_ = template.HTML("literal")
	_ = template.HTML("<a>" + "</a>")
	_ = template.HTML(constMarkup)
	_ = template.HTMLAttr(`class="x"`)
	_ = template.CSS("color: red")
	_ = template.JS("alert(1)")
	_ = template.JSStr("ok")
	_ = template.URL("https://example.com")
	_ = template.Srcset("a.png 1x")
	_ = template.New("x")
	//tops:ack G-39 trusted sanitizer output audited at boundary
	_ = template.HTML(x)
	_ = template.HTML(x) //tops:ack G-39 trusted sanitizer output audited at boundary
}
