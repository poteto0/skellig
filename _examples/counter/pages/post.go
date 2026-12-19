package pages

import (
	"net/http"
	"slices"

	"github.com/poteto0/skellig"
	. "github.com/poteto0/skellig/h"
)

func Post(r *http.Request) (Node, error) {
	slug := r.PathValue("slug")
	if !slices.Contains(posts, slug) {
		return nil, skellig.ErrNotFound
	}
	return Layout(slug,
		H1(Text(slug)),
		P(A(Href("/"), Text("back"))),
	), nil
}
