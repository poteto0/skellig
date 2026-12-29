package h_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	. "github.com/poteto0/skellig/h"
)

func render(t *testing.T, n Node) string {
	t.Helper()
	var b strings.Builder
	if err := n.Render(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		node Node
		want string
	}{
		{"document", HTML(Lang("ja"), Body()), `<!doctype html><html lang="ja"><body></body></html>`},
		{"attributes go in the start tag wherever they are", Div(Text("a"), Class("x", "y"), Span()), `<div class="x y">a<span></span></div>`},
		{"boolean attribute", Button(Attr("disabled"), Text("b")), `<button disabled>b</button>`},
		{"void element", Img(Src("/a.png"), Alt("a")), `<img src="/a.png" alt="a">`},
		{"text is escaped", P(Text(`<b>&"`)), `<p>&lt;b&gt;&amp;&#34;</p>`},
		{"attribute values are escaped", A(Href(`/?a="1"&b`)), `<a href="/?a=&#34;1&#34;&amp;b"></a>`},
		{"raw is not escaped", P(Raw("<b>x</b>")), `<p><b>x</b></p>`},
		{"nil children are skipped", Div(nil, If(false, Text("no")), If(true, Text("yes"))), `<div>yes</div>`},
		{"map", Ul(Map([]string{"a", "b"}, func(s string) Node { return Li(Text(s)) })), `<ul><li>a</li><li>b</li></ul>`},
		{"group has no element", Group{Text("a"), Br(), Text("b")}, `a<br>b`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.node); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

type failing struct{}

func (failing) Render(io.Writer) error { return errors.New("boom") }

func TestRenderErrorStops(t *testing.T) {
	var b strings.Builder
	err := Div(P(Text("a")), failing{}, P(Text("never"))).Render(&b)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("err = %v, want boom", err)
	}
	if strings.Contains(b.String(), "never") {
		t.Errorf("rendered past the error: %s", b.String())
	}
}

// errWriter fails the n-th write, to prove each write's error is returned.
type errWriter struct{ n int }

func (w *errWriter) Write(p []byte) (int, error) {
	w.n--
	if w.n < 0 {
		return 0, errors.New("write failed")
	}
	return len(p), nil
}

func TestWriteErrorsPropagate(t *testing.T) {
	doc := HTML(Head(Meta(Charset("utf-8"))), Body(Div(Class("c"), Text("t"), Raw("r"), Attr("hidden"))))
	var ok errWriter
	ok.n = 1 << 30
	if err := doc.Render(&ok); err != nil {
		t.Fatal(err)
	}
	writes := 1<<30 - ok.n
	for i := range writes {
		if err := doc.Render(&errWriter{n: i}); err == nil {
			t.Errorf("write %d failed but Render returned nil", i)
		}
	}
}

// TestElements checks each helper writes its own tag and attribute name.
func TestElements(t *testing.T) {
	containers := map[string]func(...Node) Node{
		"head": Head, "body": Body, "title": Title, "style": Style, "script": Script,
		"main": Main, "header": Header, "footer": Footer, "nav": Nav, "section": Section,
		"article": Article, "div": Div, "span": Span, "p": P, "a": A, "h1": H1, "h2": H2,
		"h3": H3, "ul": Ul, "ol": Ol, "li": Li, "button": Button, "form": Form,
		"label": Label, "textarea": Textarea,
		"select": Select, "option": Option, "strong": Strong, "em": Em, "small": Small,
		"pre": Pre, "blockquote": Blockquote, "table": Table, "tr": Tr, "th": Th, "td": Td,
		"figure": Figure, "figcaption": Figcaption, "iframe": Iframe,
	}
	for tag, el := range containers {
		if got, want := render(t, el(Text("x"))), "<"+tag+">x</"+tag+">"; got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
	voids := map[string]func(...Node) Node{"meta": Meta, "link": Link, "img": Img, "input": Input, "hr": Hr}
	for tag, el := range voids {
		if got, want := render(t, el(Text("dropped"))), "<"+tag+">"; got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
	attrs := map[string]func(string) Node{
		"id": ID, "href": Href, "src": Src, "alt": Alt, "type": Type, "name": Name,
		"value": Value, "rel": Rel, "lang": Lang, "charset": Charset, "content": Content,
	}
	for name, a := range attrs {
		if got, want := render(t, Span(a("v"))), `<span `+name+`="v"></span>`; got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}
