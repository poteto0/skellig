package h

import "io"

type document struct{ html Node }

func (d document) Render(w io.Writer) error {
	if _, err := io.WriteString(w, "<!doctype html>"); err != nil {
		return err
	}
	return d.html.Render(w)
}

// HTML is the <html> element with the doctype before it.
func HTML(children ...Node) Node { return document{El("html", children...)} }

func Head(children ...Node) Node    { return El("head", children...) }
func Body(children ...Node) Node    { return El("body", children...) }
func Title(children ...Node) Node   { return El("title", children...) }
func Style(children ...Node) Node   { return El("style", children...) }
func Script(children ...Node) Node  { return El("script", children...) }
func Main(children ...Node) Node    { return El("main", children...) }
func Header(children ...Node) Node  { return El("header", children...) }
func Footer(children ...Node) Node  { return El("footer", children...) }
func Nav(children ...Node) Node     { return El("nav", children...) }
func Section(children ...Node) Node { return El("section", children...) }
func Article(children ...Node) Node { return El("article", children...) }
func Div(children ...Node) Node     { return El("div", children...) }
func Span(children ...Node) Node    { return El("span", children...) }
func P(children ...Node) Node       { return El("p", children...) }
func A(children ...Node) Node       { return El("a", children...) }
func H1(children ...Node) Node      { return El("h1", children...) }
func H2(children ...Node) Node      { return El("h2", children...) }
func H3(children ...Node) Node      { return El("h3", children...) }
func Ul(children ...Node) Node      { return El("ul", children...) }
func Ol(children ...Node) Node      { return El("ol", children...) }
func Li(children ...Node) Node      { return El("li", children...) }
func Button(children ...Node) Node  { return El("button", children...) }
func Form(children ...Node) Node    { return El("form", children...) }
func Label(children ...Node) Node   { return El("label", children...) }
func Textarea(children ...Node) Node {
	return El("textarea", children...)
}

func Select(children ...Node) Node { return El("select", children...) }
func Option(children ...Node) Node { return El("option", children...) }

func Strong(children ...Node) Node { return El("strong", children...) }
func Em(children ...Node) Node     { return El("em", children...) }
func Small(children ...Node) Node  { return El("small", children...) }

func Pre(children ...Node) Node        { return El("pre", children...) }
func Blockquote(children ...Node) Node { return El("blockquote", children...) }

func Table(children ...Node) Node { return El("table", children...) }
func Tr(children ...Node) Node    { return El("tr", children...) }
func Th(children ...Node) Node    { return El("th", children...) }
func Td(children ...Node) Node    { return El("td", children...) }

func Figure(children ...Node) Node     { return El("figure", children...) }
func Figcaption(children ...Node) Node { return El("figcaption", children...) }
func Iframe(children ...Node) Node     { return El("iframe", children...) }

func Meta(attrs ...Node) Node  { return Void("meta", attrs...) }
func Link(attrs ...Node) Node  { return Void("link", attrs...) }
func Img(attrs ...Node) Node   { return Void("img", attrs...) }
func Input(attrs ...Node) Node { return Void("input", attrs...) }
func Br() Node                 { return Void("br") }
func Hr(attrs ...Node) Node    { return Void("hr", attrs...) }

func Class(v ...string) Node { return Attr("class", v...) }
func ID(v string) Node       { return Attr("id", v) }
func Href(v string) Node     { return Attr("href", v) }
func Src(v string) Node      { return Attr("src", v) }
func Alt(v string) Node      { return Attr("alt", v) }
func Type(v string) Node     { return Attr("type", v) }
func Name(v string) Node     { return Attr("name", v) }
func Value(v string) Node    { return Attr("value", v) }
func Rel(v string) Node      { return Attr("rel", v) }
func Lang(v string) Node     { return Attr("lang", v) }
func Charset(v string) Node  { return Attr("charset", v) }
func Content(v string) Node  { return Attr("content", v) }
