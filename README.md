# skellig

An islands architecture framework for Go that runs on Cloudflare Workers.

Pages are Go functions rendered on the server. Only islands and scripts load
JavaScript in the browser. The app is an ordinary `http.Handler`, so the same
code runs under `net/http` on your machine and as a Worker.

> [!WARNING]
> skellig is experimental. The Go API, the `skellig` CLI, and the layout of
> `dist/` can change in incompatible ways in any release, with no deprecation
> period. Pin a version if you build on it.

## How it fits together

```
myapp/
  main.go          routes on http.ServeMux, then skellig.Run(mux)
  pages/*.go       pages as Go functions that return h.Node
  islands/*.ts     islands; each exports mount(el, props)
  _skellig/
    scripts/*.ts   site-wide browser scripts
  public/          static files
  wrangler.jsonc   main: dist/worker/worker.mjs, assets: dist/assets

skellig build
  dist/assets/                   public/ + _skellig/loader.js
  dist/assets/_skellig/          islands/<name>.js, scripts/<name>.js, chunks/
  dist/worker/app.wasm           GOOS=js GOARCH=wasm go build
  dist/worker/worker.mjs ...     the JS glue of syumai/workers-go

On Workers
  /_skellig/islands/Counter.js   static assets, never reaches Go
  everything else                worker.mjs -> app.wasm (your http.Handler)
```

`skellig.Run` is the only place that knows where it runs. Outside Workers it
listens on `$PORT` and serves `dist/assets` before the app, as Workers does.
Built for `js/wasm`, it hands the handler to
[workers-go](https://github.com/syumai/workers-go).

## Write an app

```go
// main.go
func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", skellig.Page(pages.Home))
	if err := skellig.Run(mux); err != nil {
		log.Fatal(err)
	}
}

// pages/home.go
func Home(r *http.Request) (Node, error) {
	return HTML(
		Head(Title(Text("Home")), skellig.Loader()),
		Body(
			H1(Text("Hello skellig")),
			skellig.Island("Counter", skellig.Props{"start": 3},
				skellig.Hydrate(skellig.Visible), // load (default) | idle | visible
				Button(Text("3")),                // shown until the island mounts
			),
		),
	), nil
}
```

```ts
// islands/Counter.ts
export function mount(el: HTMLElement, props: { start: number }) {
  // render into el; Preact, Solid or plain DOM all work
}
```

`skellig.Island` renders
`<skellig-island name="Counter" src="/_skellig/islands/Counter.js" props='{"start":3}'>`
with its children inside. In the browser the loader imports the module and
calls `mount(el, props)` when the hydrate strategy fires.

## Scripts

Some code belongs to the whole site and not to an island, such as a menu
toggle. Write it in a TypeScript file in `_skellig/scripts/`. Then put
`skellig.Script` in the `Head`:

```go
Head(skellig.Script("menu")) // _skellig/scripts/menu.ts
```

```html
<script type="module" src="/_skellig/scripts/menu.js"></script>
```

It is a module script, so it runs after the document is parsed, as with
`defer`. It can import shared chunks, so always load it as a module. Scripts
and islands are bundled together. A module that both import is loaded once, and
they share its state.

Some code must run before the first paint, such as a theme switch. Put that
code inline in the page or in `public/`.

Every top-level `.ts`, `.tsx`, `.js` and `.jsx` file in `_skellig/scripts/` is
bundled for the browser and served publicly. A `scripts/` directory at the root
of the app is not touched, so it can hold build and deploy tooling.

## Styles

skellig does not scope CSS. Files in `public/` are served as they are, and a
selector in them applies to every element it matches, on every page that links
the file. This differs from Astro, where a `<style>` block applies only to its
own component. If you port a layout's `<style>` that styles `nav` and `ul`, it
restyles every `nav` and `ul` on the site.

Give each component a class on its root element, and nest the component's rules
under that class. Browsers support
[CSS nesting](https://developer.mozilla.org/en-US/docs/Web/CSS/CSS_nesting), so
this needs no build step.

```go
func SiteHeader() Node {
	return Header(Class("site-header"),
		Nav(Ul(Li(A(Href("/"), Text("Home"))))),
	)
}
```

```css
/* public/style.css */
.site-header {
  nav { display: flex; }
  ul { list-style: none; }
}
```

Nested rules also match the children a component is given. To leave those out,
give their container a class and end the scope there with
[`@scope`](https://developer.mozilla.org/en-US/docs/Web/CSS/@scope):

```go
func Card(title string, body ...Node) Node {
	return Section(Class("card"),
		P(Text(title)),
		Div(Class("card-body"), Group(body)),
	)
}
```

```css
@scope (.card) to (.card-body) {
  p { font-weight: bold; } /* the title, not a <p> in body */
}
```

Nesting needs Chrome 120, Safari 17.2, or Firefox 117. `@scope` needs Chrome
118, Safari 17.4, or Firefox 146. Safari 26.0 to 26.3 does not apply `@scope`
rules to `<input>` and `<textarea>`.

## Markdown

Package `md` turns Markdown files into pages. The YAML front matter decodes
into a type you choose, and the body is an `h.Node`. GitHub Flavored Markdown
is on, and raw HTML is kept, since the files are yours.

```go
//go:embed posts
var content embed.FS

type Meta struct {
	Title string   `yaml:"title"`
	Tags  []string `yaml:"tags"`
}

sub, _ := fs.Sub(content, "posts")
posts, err := md.Load[Meta](sub) // posts/2026-12-12/fuzz.md has Slug "2026-12-12/fuzz"

// in a page
Article(H1(Text(post.Meta.Title)), post.Body)
```

`md` also writes markup for a stylesheet to target:

| Markdown | HTML |
| --- | --- |
| ` ```go:pages/posts.go ` | `<div class="code-title">pages/posts.go</div>` before the `<pre>` |
| `> [!note] Title` | `<div class="callout callout-note"><div class="callout-title">Title</div>…</div>` |

A callout without a title takes its kind as the title. Any other quote stays a
`<blockquote>`.

### Hooks

Code blocks and callouts go through Go functions you can replace. Each gets
the parsed block and returns an `h.Node`. `md.DefaultCode` and
`md.DefaultCallout` are what renders without a hook, so a hook can wrap them.

```go
md.Load[Meta](sub,
	md.WithCode(func(c md.Code) Node { ... }),       // c.Lang, c.Title, c.Source
	md.WithCallout(func(c md.Callout) Node { ... }), // c.Kind, c.Title, c.Body
)
```

To highlight code, call a highlighter from the code hook. With
[chroma](https://github.com/alecthomas/chroma) it is:

```go
var formatter = html.New(html.WithClasses(false))

func highlight(c md.Code) Node {
	lexer := lexers.Get(c.Lang)
	if lexer == nil {
		return md.DefaultCode(c)
	}
	it, err := lexer.Tokenise(nil, c.Source)
	if err != nil {
		return md.DefaultCode(c)
	}
	var b strings.Builder
	if err := formatter.Format(&b, styles.Get("dracula"), it); err != nil {
		return md.DefaultCode(c)
	}
	return Group{
		If(c.Title != "", Div(Class("code-title"), Text(c.Title))),
		Raw(b.String()),
	}
}
```

chroma adds about 1.1 MB gzipped to `app.wasm`, which takes the markdown
example past the 3 MB of the free plan, and it runs on every request.

`Load` parses only the front matter. Each body becomes HTML when the page that
shows it renders, so a listing page costs no Markdown conversion. Code blocks
come out as `<pre><code class="language-go">` with no highlighting.

See [`_examples/markdown`](_examples/markdown) for a blog with drafts, tags, a stylesheet for all of these, and a callout hook in `hooks/`.

A page returns `skellig.ErrNotFound` to answer 404. Any other error answers
500, and nothing of the half-rendered page is sent.

Add the CLI to the app's module as a tool, and run it with `go tool`:

```sh
go get -tool github.com/poteto0/skellig/cmd/skellig
go tool skellig dev      # islands and scripts rebuilt on save, app on http://localhost:8080
go tool skellig build    # dist/ for wrangler
wrangler deploy
```

The CLI bundles islands and scripts with the esbuild Go API, so it needs no Node.js.
`wrangler` itself is the only JavaScript tool.

See [`_examples/counter`](_examples/counter) for a complete app.

## Size

Workers limits a Worker to 3 MB gzipped on the free plan and 10 MB on the paid
plan. The core avoids `html/template`, whose reflection costs about 1.2 MB
gzipped. The counter example's `app.wasm` is 1.86 MB gzipped with the
standard Go toolchain. Package `md` adds about 0.5 MB, its Markdown parser and
YAML decoder: the markdown example's is 2.35 MB. An app that does not import
`md` does not pay it.

## Develop

```sh
nix develop
just --list
just dev            # run _examples/counter locally
just dev markdown   # run _examples/markdown locally
just e2e            # build each example and check it on workerd with wrangler dev
```

### Test

[octocov](https://github.com/k1LoW/octocov) gates code coverage: pull requests
below **85%** fail CI.

```sh
just unit-test-coverage
```

## License

skellig is released under the [MIT License](LICENSE).

These dependencies keep their own licenses. Each one's LICENSE is in its module.

| Module | License | Where it ends up |
| --- | --- | --- |
| [syumai/workers-go](https://github.com/syumai/workers-go) | MIT | `app.wasm`, and the JS glue in `dist/worker/` |
| [yuin/goldmark](https://github.com/yuin/goldmark) | MIT | `app.wasm`, when the app imports `md` |
| [go.yaml.in/yaml/v3](https://github.com/yaml/go-yaml) | MIT and Apache-2.0 | `app.wasm`, when the app imports `md` |
| [evanw/esbuild](https://github.com/evanw/esbuild) | MIT | the `skellig` CLI only |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | BSD-3-Clause | the `skellig` CLI only |

go.yaml.in/yaml/v3 has a NOTICE file. Its Apache-2.0 part asks that the NOTICE
go along when you redistribute it, such as when you give someone an
`app.wasm` built with `md`.
