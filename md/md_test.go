package md_test

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/poteto0/skellig/h"
	"github.com/poteto0/skellig/md"
)

type meta struct {
	Title string   `yaml:"title"`
	Date  string   `yaml:"date"`
	Tags  []string `yaml:"tags"`
	Draft bool     `yaml:"draft"`
}

func render(t *testing.T, n h.Node) string {
	t.Helper()
	var b strings.Builder
	if err := n.Render(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantMeta meta
		wantBody string
	}{
		{
			name:     "front matter",
			src:      "---\ntitle: \"goのfuzzingテスト\"\ndate: \"2026-12-12\"\ntags: [\"Go\", \"Fuzz\"]\ndraft: true\n---\n\n# Fuzz\n",
			wantMeta: meta{Title: "goのfuzzingテスト", Date: "2026-12-12", Tags: []string{"Go", "Fuzz"}, Draft: true},
			wantBody: "<h1>Fuzz</h1>\n",
		},
		{
			name:     "CRLF line endings",
			src:      "---\r\ntitle: a\r\n---\r\nb\r\n",
			wantMeta: meta{Title: "a"},
			wantBody: "<p>b</p>\n",
		},
		{
			name:     "closing --- at the end of the file",
			src:      "---\ntitle: a\n---",
			wantMeta: meta{Title: "a"},
			wantBody: "",
		},
		{
			name:     "no front matter",
			src:      "# a\n\n---\n",
			wantBody: "<h1>a</h1>\n<hr>\n",
		},
		{
			name:     "unclosed front matter is body",
			src:      "---\ntitle: a\n",
			wantBody: "<hr>\n<p>title: a</p>\n",
		},
		{
			name:     "GFM",
			src:      "| a |\n| - |\n| ~~b~~ |\n\n- [x] done\n",
			wantBody: "<table>\n<thead>\n<tr>\n<th>a</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td><del>b</del></td>\n</tr>\n</tbody>\n</table>\n<ul>\n<li><input checked=\"\" disabled=\"\" type=\"checkbox\"> done</li>\n</ul>\n",
		},
		{
			name:     "raw HTML is kept",
			src:      "<div class=\"x\">a</div>\n",
			wantBody: "<div class=\"x\">a</div>\n",
		},
		{
			name:     "code keeps its language",
			src:      "```go\nx := 1 < 2\n```\n",
			wantBody: "<pre><code class=\"language-go\">x := 1 &lt; 2\n</code></pre>\n",
		},
		{
			name:     "code title",
			src:      "```go:net/fetch.go\nx\n```\n",
			wantBody: "<div class=\"code-title\">net/fetch.go</div><pre><code class=\"language-go\">x\n</code></pre>\n",
		},
		{
			name:     "code title is escaped",
			src:      "```go:<b>.go\nx\n```\n",
			wantBody: "<div class=\"code-title\">&lt;b&gt;.go</div><pre><code class=\"language-go\">x\n</code></pre>\n",
		},
		{
			name:     "empty code title",
			src:      "```go:\nx\n```\n",
			wantBody: "<pre><code class=\"language-go\">x\n</code></pre>\n",
		},
		{
			name:     "code title without a language",
			src:      "```:a.txt\nx\n```\n",
			wantBody: "<div class=\"code-title\">a.txt</div><pre><code>x\n</code></pre>\n",
		},
		{
			name:     "callout with a title",
			src:      "> [!quote] Samford University\n>\n> - a\n",
			wantBody: "<div class=\"callout callout-quote\"><div class=\"callout-title\">Samford University</div><ul>\n<li>a</li>\n</ul>\n</div>\n",
		},
		{
			name:     "callout title defaults to its kind, and the body keeps its inlines",
			src:      "> [!note]\n> text **bold**\n",
			wantBody: "<div class=\"callout callout-note\"><div class=\"callout-title\">note</div><p>text <strong>bold</strong></p>\n</div>\n",
		},
		{
			name:     "callout title with inline markup is kept as written",
			src:      "> [!warning] **hot** <i>\n",
			wantBody: "<div class=\"callout callout-warning\"><div class=\"callout-title\">**hot** &lt;i&gt;</div></div>\n",
		},
		{
			name:     "nested callout",
			src:      "> [!note] a\n>\n> > [!danger] b\n",
			wantBody: "<div class=\"callout callout-note\"><div class=\"callout-title\">a</div><div class=\"callout callout-danger\"><div class=\"callout-title\">b</div></div>\n</div>\n",
		},
		{
			name:     "plain quote",
			src:      "> [not] a callout\n",
			wantBody: "<blockquote>\n<p>[not] a callout</p>\n</blockquote>\n",
		},
		{
			name:     "quote starting with a list",
			src:      "> - a\n",
			wantBody: "<blockquote>\n<ul>\n<li>a</li>\n</ul>\n</blockquote>\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := md.Parse[meta]([]byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(d.Meta, tt.wantMeta) {
				t.Errorf("meta = %+v, want %+v", d.Meta, tt.wantMeta)
			}
			if got := render(t, d.Body); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}

func TestParseBadFrontMatter(t *testing.T) {
	if _, err := md.Parse[meta]([]byte("---\ntags: x: y\n---\n")); err == nil {
		t.Fatal("want an error")
	}
}

func TestLoad(t *testing.T) {
	fsys := fstest.MapFS{
		"2026-12-12/fuzzing.md": {Data: []byte("---\ntitle: fuzz\n---\n# Fuzz\n")},
		"2026-12-02/opacity.md": {Data: []byte("---\ntitle: opacity\n---\nhi\n")},
		"2026-12-02/image.png":  {Data: []byte("not markdown")},
	}
	docs, err := md.Load[meta](fsys)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range docs {
		got = append(got, d.Slug+"="+d.Meta.Title+"="+render(t, d.Body))
	}
	want := []string{"2026-12-02/opacity=opacity=<p>hi</p>\n", "2026-12-12/fuzzing=fuzz=<h1>Fuzz</h1>\n"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("docs = %q, want %q", got, want)
	}
}

func TestLoadNamesTheBadFile(t *testing.T) {
	fsys := fstest.MapFS{"a/b.md": {Data: []byte("---\ntitle: [\n---\n")}}
	_, err := md.Load[meta](fsys)
	if err == nil || !strings.Contains(err.Error(), "a/b.md") {
		t.Fatalf("err = %v, want one naming a/b.md", err)
	}
}

func TestLoadMissingDir(t *testing.T) {
	if _, err := md.Load[meta](fstest.MapFS{}); err != nil {
		t.Fatal(err)
	}
}
