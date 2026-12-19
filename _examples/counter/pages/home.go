package pages

import (
	"net/http"

	"github.com/poteto0/skellig"
	. "github.com/poteto0/skellig/h"
)

var posts = []string{"hello", "islands"}

func Home(r *http.Request) (Node, error) {
	return Layout("skellig",
		H1(Text("Hello skellig")),
		P(Text("This part is static HTML. It ships no JavaScript.")),

		skellig.Island("Counter", skellig.Props{"start": 3},
			// shown until islands/Counter.ts mounts
			Button(Attr("disabled"), Text("3")),
		),

		H2(Text("Posts")),
		Ul(Map(posts, func(slug string) Node {
			return Li(A(Href("/posts/"+slug), Text(slug)))
		})),

		skellig.Island("Counter", skellig.Props{"start": 100},
			skellig.Hydrate(skellig.Visible),
			Button(Attr("disabled"), Text("100")),
		),
	), nil
}
