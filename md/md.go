// Package md renders Markdown files as pages: the YAML front matter becomes a
// Go value and the body becomes an h.Node. It is meant for content embedded in
// the app with embed.FS, which the app's author writes, so raw HTML in the
// Markdown is kept as it is.
package md

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	"go.yaml.in/yaml/v3"

	"github.com/poteto0/skellig/h"
)

// Doc is a Markdown file. M is the type its front matter decodes into.
type Doc[M any] struct {
	// Slug is the path of the file in the FS given to Load, without ".md",
	// such as "2026-12-12/fuzzing". Parse leaves it empty.
	Slug string
	Meta M
	// Body is the Markdown after the front matter. It is converted to HTML
	// when it is rendered, so a page that lists docs pays only for their
	// front matter.
	Body h.Node
}

func newConverter(opts []Option) goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM, newHooks(opts)),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
}

type body struct {
	src []byte
	md  goldmark.Markdown
}

func (b body) Render(w io.Writer) error { return b.md.Convert(b.src, w) }

// Parse splits src into its front matter, between "---" lines at the top, and
// its body. A file without front matter leaves Meta as the zero value. opts
// apply when the body renders.
func Parse[M any](src []byte, opts ...Option) (Doc[M], error) {
	return parse[M](src, newConverter(opts))
}

func parse[M any](src []byte, conv goldmark.Markdown) (Doc[M], error) {
	var d Doc[M]
	front, rest, ok := splitFrontMatter(src)
	if ok {
		if err := yaml.Unmarshal(front, &d.Meta); err != nil {
			return d, fmt.Errorf("front matter: %w", err)
		}
	}
	d.Body = body{rest, conv}
	return d, nil
}

func splitFrontMatter(src []byte) (front, rest []byte, ok bool) {
	first, after, found := cutLine(src)
	if !found || string(first) != "---" {
		return nil, src, false
	}
	for off := 0; off < len(after); {
		line, next, _ := cutLine(after[off:])
		if string(line) == "---" {
			return after[:off], next, true
		}
		off = len(after) - len(next)
	}
	return nil, src, false
}

// cutLine cuts the first line of b, without its "\n" or "\r\n".
func cutLine(b []byte) (line, rest []byte, found bool) {
	line, rest, found = bytes.Cut(b, []byte("\n"))
	return bytes.TrimSuffix(line, []byte("\r")), rest, found
}

// Load parses every .md file in fsys, in lexical order of their paths. Pass
// the subtree of one collection, such as fs.Sub(content, "content/dev").
func Load[M any](fsys fs.FS, opts ...Option) ([]Doc[M], error) {
	conv := newConverter(opts)
	var docs []Doc[M]
	err := fs.WalkDir(fsys, ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || path.Ext(p) != ".md" {
			return err
		}
		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		d, err := parse[M](src, conv)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		d.Slug = strings.TrimSuffix(p, ".md")
		docs = append(docs, d)
		return nil
	})
	return docs, err
}
