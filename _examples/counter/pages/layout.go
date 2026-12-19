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
		),
		Body(Main(body...)),
	)
}
