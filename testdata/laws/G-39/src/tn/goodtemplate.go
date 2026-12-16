package tn

import "text/template" //tops:ack G-39 generated plain text output never rendered as HTML

func Text() string {
	return template.New("x").Name()
}
