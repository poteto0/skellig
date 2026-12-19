package md_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/poteto0/skellig/h"
	"github.com/poteto0/skellig/md"
)

// highlight stands in for a highlighter such as chroma.
func highlight(c md.Code) h.Node {
	return h.El("pre", h.Attr("data-lang", c.Lang), h.Attr("data-title", c.Title),
		h.Span(h.Class("hl"), h.Text(strings.ToUpper(c.Source))))
}

func aside(c md.Callout) h.Node {
	return h.El("aside", h.Class(c.Kind), h.El("strong", h.Text(c.Title)), c.Body)
}

func body(t *testing.T, src string, opts ...md.Option) string {
	t.Helper()
	d, err := md.Parse[meta]([]byte(src), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return render(t, d.Body)
}

func TestHooks(t *testing.T) {
	tests := []struct {
		name string
		src  string
		opts []md.Option
		want string
	}{
		{
			name: "code hook gets the language, the title and the source",
			src:  "```go:a.go\nx < y\n```\n",
			opts: []md.Option{md.WithCode(highlight)},
			want: `<pre data-lang="go" data-title="a.go"><span class="hl">X &lt; Y` + "\n</span></pre>\n",
		},
		{
			name: "indented code goes to the code hook too",
			src:  "    x\n",
			opts: []md.Option{md.WithCode(highlight)},
			want: `<pre data-lang="" data-title=""><span class="hl">X` + "\n</span></pre>\n",
		},
		{
			name: "default indented code",
			src:  "    x\n",
			want: "<pre><code>x\n</code></pre>\n",
		},
		{
			name: "callout hook",
			src:  "> [!note] Hi\n> there\n",
			opts: []md.Option{md.WithCallout(aside)},
			want: `<aside class="note"><strong>Hi</strong><p>there</p>` + "\n</aside>\n",
		},
		{
			name: "code in a callout goes to the code hook",
			src:  "> [!note]\n>\n> ```go\n> x\n> ```\n",
			opts: []md.Option{md.WithCode(highlight), md.WithCallout(aside)},
			want: `<aside class="note"><strong>note</strong><pre data-lang="go" data-title=""><span class="hl">X` + "\n</span></pre>\n</aside>\n",
		},
		{
			name: "code in a plain quote goes to the code hook",
			src:  "> ```\n> x\n> ```\n",
			opts: []md.Option{md.WithCode(highlight)},
			want: "<blockquote>\n" + `<pre data-lang="" data-title=""><span class="hl">X` + "\n</span></pre>\n</blockquote>\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := body(t, tt.src, tt.opts...); got != tt.want {
				t.Errorf("body = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadAppliesHooks(t *testing.T) {
	fsys := fstest.MapFS{"a.md": {Data: []byte("```go\nx\n```\n")}}
	docs, err := md.Load[meta](fsys, md.WithCode(highlight))
	if err != nil {
		t.Fatal(err)
	}
	if got := render(t, docs[0].Body); !strings.Contains(got, `class="hl"`) {
		t.Errorf("body = %q, want the code hook's output", got)
	}
}

type failing struct{}

func (failing) Render(io.Writer) error { return errors.New("boom") }

func TestHookErrorFailsTheRender(t *testing.T) {
	d, err := md.Parse[meta]([]byte("```\nx\n```\n"), md.WithCode(func(md.Code) h.Node { return failing{} }))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Body.Render(io.Discard); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, want boom", err)
	}
}
