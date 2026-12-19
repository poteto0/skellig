// Package h builds HTML from Go functions. It does not use html/template, so
// the Wasm build for Workers stays small.
package h

import (
	"html"
	"io"
	"strings"
)

// Node is a piece of HTML. An attribute is a Node too, so that elements take
// attributes and children in one argument list.
type Node interface {
	Render(w io.Writer) error
}

type attr struct {
	name  string
	value string
	bare  bool
}

func (a attr) Render(w io.Writer) error {
	if a.bare {
		_, err := io.WriteString(w, " "+a.name)
		return err
	}
	_, err := io.WriteString(w, " "+a.name+`="`+html.EscapeString(a.value)+`"`)
	return err
}

// Attr is an attribute. With no value it is a boolean attribute such as
// `disabled`.
func Attr(name string, value ...string) Node {
	if len(value) == 0 {
		return attr{name: name, bare: true}
	}
	return attr{name: name, value: strings.Join(value, " ")}
}

type text string

func (t text) Render(w io.Writer) error {
	_, err := io.WriteString(w, html.EscapeString(string(t)))
	return err
}

// Text is escaped text.
func Text(s string) Node { return text(s) }

type raw string

func (r raw) Render(w io.Writer) error {
	_, err := io.WriteString(w, string(r))
	return err
}

// Raw is written as it is, with no escaping.
func Raw(s string) Node { return raw(s) }

// Group renders its nodes one after another, with no element around them.
type Group []Node

func (g Group) Render(w io.Writer) error {
	for _, n := range g {
		if n == nil {
			continue
		}
		if err := n.Render(w); err != nil {
			return err
		}
	}
	return nil
}

// If is n when cond holds and nothing otherwise.
func If(cond bool, n Node) Node {
	if cond {
		return n
	}
	return nil
}

// Map renders f of each item.
func Map[T any](items []T, f func(T) Node) Group {
	g := make(Group, 0, len(items))
	for _, it := range items {
		g = append(g, f(it))
	}
	return g
}

type element struct {
	tag      string
	void     bool
	children []Node
}

func (e element) Render(w io.Writer) error {
	if _, err := io.WriteString(w, "<"+e.tag); err != nil {
		return err
	}
	for _, c := range e.children {
		if a, ok := c.(attr); ok {
			if err := a.Render(w); err != nil {
				return err
			}
		}
	}
	if _, err := io.WriteString(w, ">"); err != nil {
		return err
	}
	if e.void {
		return nil
	}
	for _, c := range e.children {
		if _, ok := c.(attr); ok || c == nil {
			continue
		}
		if err := c.Render(w); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "</"+e.tag+">")
	return err
}

// El is an element with a closing tag. Attributes may come anywhere among the
// children.
func El(tag string, children ...Node) Node {
	return element{tag: tag, children: children}
}

// Void is an element with no closing tag, such as <img>. Only its attributes
// are rendered.
func Void(tag string, attrs ...Node) Node {
	return element{tag: tag, void: true, children: attrs}
}
