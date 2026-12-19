package pages

import (
	"cmp"
	"io/fs"
	"net/http"
	"slices"

	"github.com/poteto0/skellig"
	. "github.com/poteto0/skellig/h"
	"github.com/poteto0/skellig/md"

	"github.com/poteto0/skellig/_examples/markdown/content"
	"github.com/poteto0/skellig/_examples/markdown/hooks"
)

// PostMeta is the front matter of a post.
type PostMeta struct {
	Title string   `yaml:"title"`
	Date  string   `yaml:"date"` // YYYY-MM-DD
	Tags  []string `yaml:"tags"`
	Draft bool     `yaml:"draft"`
}

type post = md.Doc[PostMeta]

// posts are the published posts, newest first.
var posts = loadPosts()

func loadPosts() []post {
	sub, err := fs.Sub(content.FS, "posts")
	if err != nil {
		panic(err)
	}
	docs, err := md.Load[PostMeta](sub, md.WithCallout(hooks.Callout))
	if err != nil {
		panic(err)
	}
	docs = slices.DeleteFunc(docs, func(p post) bool { return p.Meta.Draft })
	slices.SortFunc(docs, func(a, b post) int { return cmp.Compare(b.Meta.Date, a.Meta.Date) })
	return docs
}

func Index(r *http.Request) (Node, error) {
	return Layout("Posts",
		H1(Text("Posts")),
		Ul(Map(posts, func(p post) Node {
			return Li(
				El("time", Text(p.Meta.Date)),
				A(Href("/posts/"+p.Slug), Text(p.Meta.Title)),
			)
		})),
	), nil
}

func Post(r *http.Request) (Node, error) {
	i := slices.IndexFunc(posts, func(p post) bool { return p.Slug == r.PathValue("slug") })
	if i < 0 {
		return nil, skellig.ErrNotFound
	}
	p := posts[i]
	return Layout(p.Meta.Title,
		Article(
			Header(
				H1(Text(p.Meta.Title)),
				El("time", Text(p.Meta.Date)),
				Map(p.Meta.Tags, func(t string) Node { return Span(Class("tag"), Text("#"+t)) }),
			),
			Hr(),
			p.Body,
		),
		P(A(Href("/"), Text("back"))),
	), nil
}
