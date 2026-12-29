package pages

import (
	"github.com/poteto0/skellig"
	. "github.com/poteto0/skellig/h"
)

func Layout(title string, body ...Node) Node {
	return HTML(Lang("ja"),
		Head(
			Meta(Charset("utf-8")),
			Title(Text(title)),
			Link(Rel("stylesheet"), Href("/style.css")),
			skellig.Loader(),
			skellig.Script("menu"),
		),
		Body(
			Header(Class("site-header"),
				Button(Type("button"), Class("menu-button"), Attr("aria-expanded", "false"), Attr("aria-controls", "menu"), Text("Menu")),
				Nav(ID("menu"), Ul(Li(A(Href("/"), Text("Home"))))),
			),
			Main(body...),
		),
	)
}
