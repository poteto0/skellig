package pages

import . "github.com/poteto0/skellig/h"

func Layout(title string, body ...Node) Node {
	return HTML(Lang("en"),
		Head(
			Meta(Charset("utf-8")),
			Title(Text(title)),
			Link(Rel("stylesheet"), Href("/style.css")),
		),
		Body(Main(body...)),
	)
}
