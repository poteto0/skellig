package md

import (
	"bytes"
	"io"
	"regexp"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/poteto0/skellig/h"
)

// Code is a code block.
//
//	```go:pages/posts.go    Lang "go", Title "pages/posts.go"
type Code struct {
	Lang   string
	Title  string
	Source string
}

// Callout is a quote whose first line is "[!kind] title".
//
//	> [!note] Read this    Kind "note", Title "Read this"
//	> Body.
//
// Title is Kind when the line has no title.
type Callout struct {
	Kind  string
	Title string
	// Body is the rest of the quote, rendered as Markdown.
	Body h.Node
}

// Option changes how Markdown is rendered.
type Option func(*hooks)

// WithCode renders every code block with f, such as to highlight it.
func WithCode(f func(Code) h.Node) Option { return func(k *hooks) { k.code = f } }

// WithCallout renders every callout with f.
func WithCallout(f func(Callout) h.Node) Option { return func(k *hooks) { k.callout = f } }

// DefaultCode is how a code block renders without WithCode:
//
//	<div class="code-title">pages/posts.go</div>
//	<pre><code class="language-go">…</code></pre>
func DefaultCode(c Code) h.Node {
	return h.Group{
		h.If(c.Title != "", h.Div(h.Class("code-title"), h.Text(c.Title))),
		h.El("pre", h.El("code", h.If(c.Lang != "", h.Class("language-"+c.Lang)), h.Text(c.Source))),
	}
}

// DefaultCallout is how a callout renders without WithCallout:
//
//	<div class="callout callout-note"><div class="callout-title">Read this</div>…</div>
func DefaultCallout(c Callout) h.Node {
	return h.Div(h.Class("callout", "callout-"+c.Kind),
		h.Div(h.Class("callout-title"), h.Text(c.Title)),
		c.Body,
	)
}

// hooks is a goldmark extension that hands code blocks and callouts to Go
// functions that return h.Node.
type hooks struct {
	code    func(Code) h.Node
	callout func(Callout) h.Node
	md      goldmark.Markdown
}

func newHooks(opts []Option) *hooks {
	k := &hooks{code: DefaultCode, callout: DefaultCallout}
	for _, o := range opts {
		o(k)
	}
	return k
}

func (k *hooks) Extend(m goldmark.Markdown) {
	k.md = m
	m.Parser().AddOptions(parser.WithASTTransformers(util.Prioritized(k, 100)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(k, 100)))
}

var kindHook = ast.NewNodeKind("Hook")

// hookNode is a leaf that renders node.
type hookNode struct {
	ast.BaseBlock
	node h.Node
}

func (*hookNode) Kind() ast.NodeKind { return kindHook }

func (n *hookNode) Dump(src []byte, level int) { ast.DumpHelper(n, src, level, nil, nil) }

func (k *hooks) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(kindHook, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if err := n.(*hookNode).node.Render(w); err != nil {
			return ast.WalkStop, err
		}
		_, err := w.WriteString("\n")
		return ast.WalkSkipChildren, err
	})
}

// Transform replaces the code blocks and callouts, innermost first, so that a
// callout's body holds the hooks of what it contains.
func (k *hooks) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var visit func(ast.Node)
	visit = func(n ast.Node) {
		for c := n.FirstChild(); c != nil; {
			next := c.NextSibling()
			visit(c)
			if hook := k.hook(c, src); hook != nil {
				n.ReplaceChild(n, c, &hookNode{node: hook})
			}
			c = next
		}
	}
	visit(doc)
}

func (k *hooks) hook(n ast.Node, src []byte) h.Node {
	switch n := n.(type) {
	case *ast.FencedCodeBlock:
		c := Code{Source: lines(n, src)}
		if n.Info != nil {
			c.Lang, c.Title, _ = bytesCut(n.Language(src), ':')
		}
		return k.code(c)
	case *ast.CodeBlock:
		return k.code(Code{Source: lines(n, src)})
	case *ast.Blockquote:
		c, ok := k.toCallout(n, src)
		if !ok {
			return nil
		}
		return k.callout(c)
	}
	return nil
}

func bytesCut(b []byte, sep byte) (before, after string, found bool) {
	x, y, found := bytes.Cut(b, []byte{sep})
	return string(x), string(y), found
}

func lines(n ast.Node, src []byte) string {
	var b bytes.Buffer
	for i := range n.Lines().Len() {
		seg := n.Lines().At(i)
		b.Write(seg.Value(src))
	}
	return b.String()
}

var calloutLine = regexp.MustCompile(`^\[!([A-Za-z0-9_-]+)\][ \t]*(.*?)[ \t]*$`)

// toCallout reads q as a callout when its first line is "[!kind] title". The
// rest of q moves into a document of its own, the body.
func (k *hooks) toCallout(q *ast.Blockquote, src []byte) (Callout, bool) {
	p, ok := q.FirstChild().(*ast.Paragraph)
	if !ok || p.Lines().Len() == 0 {
		return Callout{}, false
	}
	first := p.Lines().At(0)
	m := calloutLine.FindSubmatch(bytes.TrimRight(first.Value(src), "\r\n"))
	if m == nil {
		return Callout{}, false
	}
	// the inlines of the first line go; the rest of the paragraph stays
	for c := p.FirstChild(); c != nil && start(c) < first.Stop; {
		next := c.NextSibling()
		p.RemoveChild(p, c)
		c = next
	}
	if !p.HasChildren() {
		q.RemoveChild(q, p)
	}
	body := ast.NewDocument()
	for c := q.FirstChild(); c != nil; {
		next := c.NextSibling()
		body.AppendChild(body, c)
		c = next
	}
	co := Callout{Kind: string(m[1]), Title: string(m[2]), Body: subtree{k.md.Renderer(), src, body}}
	if co.Title == "" {
		co.Title = co.Kind
	}
	return co, true
}

// start is where the source of an inline begins.
func start(n ast.Node) int {
	for ; n != nil; n = n.FirstChild() {
		if t, ok := n.(*ast.Text); ok {
			return t.Segment.Start
		}
	}
	return -1
}

// subtree renders a part of a document taken out of it.
type subtree struct {
	r   renderer.Renderer
	src []byte
	doc *ast.Document
}

func (s subtree) Render(w io.Writer) error { return s.r.Render(w, s.src, s.doc) }
