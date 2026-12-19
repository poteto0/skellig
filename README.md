# skellig

An islands architecture framework for Go that runs on Cloudflare Workers.

Pages are Go functions rendered on the server. Only the islands load
JavaScript in the browser. The app is an ordinary `http.Handler`, so the same
code runs under `net/http` on your machine and as a Worker.

## How it fits together

```
myapp/
  main.go          routes on http.ServeMux, then skellig.Run(mux)
  pages/*.go       pages as Go functions that return h.Node
  islands/*.ts     islands; each exports mount(el, props)
  public/          static files
  wrangler.jsonc   main: dist/worker/worker.mjs, assets: dist/assets

skellig build
  dist/assets/                   public/ + _skellig/loader.js + _skellig/islands/<name>.js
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

A page returns `skellig.ErrNotFound` to answer 404. Any other error answers
500, and nothing of the half-rendered page is sent.

Add the CLI to the app's module as a tool, and run it with `go tool`:

```sh
go get -tool github.com/poteto0/skellig/cmd/skellig
go tool skellig dev      # islands rebuilt on save, app on http://localhost:8080
go tool skellig build    # dist/ for wrangler
wrangler deploy
```

The CLI bundles islands with the esbuild Go API, so it needs no Node.js.
`wrangler` itself is the only JavaScript tool.

See [`_examples/counter`](_examples/counter) for a complete app.

## Size

Workers limits a Worker to 3 MB gzipped on the free plan and 10 MB on the paid
plan. The core avoids `html/template`, whose reflection costs about 1.2 MB
gzipped. The counter example's `app.wasm` is 1.83 MB gzipped with the
standard Go toolchain.

## Develop

```sh
nix develop
just --list
just dev     # run _examples/counter locally
just e2e     # build it and check it on workerd with wrangler dev
```

### Test

[octocov](https://github.com/k1LoW/octocov) gates code coverage: pull requests
below **85%** fail CI.

```sh
just unit-test-coverage
```
