package build_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/poteto0/skellig/client"
	"github.com/poteto0/skellig/internal/build"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func dirNames(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return strings.Join(names, ",")
}

func TestAssets(t *testing.T) {
	app := t.TempDir()
	writeFiles(t, app, map[string]string{
		"public/style.css":      "body{}",
		"public/img/a.svg":      "<svg/>",
		"islands/Counter.ts":    `import { shared } from "./lib/shared"; export function mount(el: HTMLElement, p: {n: number}) { el.textContent = shared + p.n }`,
		"islands/Hello.jsx":     `import { shared } from "./lib/shared"; export function mount(el) { el.textContent = shared }`,
		"islands/lib/shared.ts": `export const shared: string = "s"`,
		"islands/types.d.ts":    `declare const x: number`,
		"islands/README.md":     "not an island",
	})
	c := build.Config{Dir: app, Out: "dist"}
	// a file left by the last build is removed
	writeFiles(t, c.AssetsDir(), map[string]string{"stale.js": "old"})

	if err := build.Assets(c); err != nil {
		t.Fatal(err)
	}
	assets := c.AssetsDir()
	if got := readFile(t, filepath.Join(assets, "style.css")); got != "body{}" {
		t.Errorf("style.css = %q", got)
	}
	if got := readFile(t, filepath.Join(assets, "img", "a.svg")); got != "<svg/>" {
		t.Errorf("img/a.svg = %q", got)
	}
	if got := readFile(t, filepath.Join(assets, "_skellig", "loader.js")); got != string(client.Loader) {
		t.Error("loader.js is not the client loader")
	}
	for _, name := range []string{"Counter", "Hello"} {
		js := readFile(t, filepath.Join(assets, "_skellig", "islands", name+".js"))
		if !strings.Contains(js, "mount") {
			t.Errorf("%s.js does not export mount: %s", name, js)
		}
	}
	if got := dirNames(t, filepath.Join(assets, "_skellig", "islands")); got != "Counter.js,Hello.js" {
		t.Errorf("islands/ = %s, want Counter.js,Hello.js", got)
	}
	if got := dirNames(t, filepath.Join(assets, "_skellig", "chunks")); got == "" {
		t.Error("chunks/ is empty, want the shared code split out")
	}
	if _, err := os.Stat(filepath.Join(assets, "stale.js")); !os.IsNotExist(err) {
		t.Errorf("stale.js survived the build: %v", err)
	}
}

func TestAssetsWithoutIslands(t *testing.T) {
	c := build.Config{Dir: t.TempDir(), Out: "dist"}
	if err := build.Assets(c); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(c.AssetsDir(), "_skellig", "loader.js")); err != nil {
		t.Error(err)
	}
}

func TestAssetsScripts(t *testing.T) {
	app := t.TempDir()
	writeFiles(t, app, map[string]string{
		"_skellig/scripts/menu.ts":     `const label: string = "menu-script"; document.title = label`,
		"_skellig/scripts/theme.js":    `document.title = "theme-script"`,
		"_skellig/scripts/types.d.ts":  `declare const x: number`,
		"_skellig/scripts/lib/util.ts": `export const u = 1`,
		"_skellig/scripts/README.md":   "not a script",
		"scripts/deploy.ts":            `import "node:fs"`, // the app's own tooling
	})
	c := build.Config{Dir: app, Out: "dist"}
	if err := build.Assets(c); err != nil {
		t.Fatal(err)
	}
	scripts := filepath.Join(c.AssetsDir(), "_skellig", "scripts")
	if got := dirNames(t, scripts); got != "menu.js,theme.js" {
		t.Errorf("scripts/ = %s, want menu.js,theme.js", got)
	}
	if js := readFile(t, filepath.Join(scripts, "menu.js")); !strings.Contains(js, "menu-script") {
		t.Errorf("menu.js = %s", js)
	}
}

func TestAssetsSharedBetweenIslandAndScript(t *testing.T) {
	app := t.TempDir()
	writeFiles(t, app, map[string]string{
		"lib/store.ts":             `export const store = { value: "shared-state" }`,
		"islands/menu.ts":          `import { store } from "../lib/store"; export function mount(el: HTMLElement) { el.textContent = store.value }`,
		"_skellig/scripts/menu.ts": `import { store } from "../../lib/store"; store.value = "from-script"`,
	})
	c := build.Config{Dir: app, Out: "dist"}
	if err := build.Assets(c); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(c.AssetsDir(), "_skellig")
	chunk := dirNames(t, filepath.Join(out, "chunks"))
	if js := readFile(t, filepath.Join(out, "chunks", chunk)); !strings.Contains(js, "shared-state") {
		t.Errorf("chunk %s does not hold the shared module: %s", chunk, js)
	}
	for _, f := range []string{"islands/menu.js", "scripts/menu.js"} {
		js := readFile(t, filepath.Join(out, filepath.FromSlash(f)))
		if !strings.Contains(js, `"../chunks/`+chunk+`"`) {
			t.Errorf("%s does not import chunk %s: %s", f, chunk, js)
		}
		if strings.Contains(js, "shared-state") {
			t.Errorf("%s has its own copy of the shared module: %s", f, js)
		}
	}
}

func TestAssetsErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"two files of one island", map[string]string{"islands/A.ts": "", "islands/A.tsx": ""}, "islands/A.ts and islands/A.tsx both build /_skellig/islands/A.js"},
		{"two files of one script", map[string]string{"_skellig/scripts/a.js": "", "_skellig/scripts/a.ts": ""}, "_skellig/scripts/a.js and _skellig/scripts/a.ts both build /_skellig/scripts/a.js"},
		{"scripts is a file", map[string]string{"_skellig/scripts": ""}, "not a directory"},
		{"syntax error", map[string]string{"islands/A.ts": "export function ("}, "A.ts"},
		{"missing import", map[string]string{"islands/A.ts": `import "./nope"`}, "nope"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := t.TempDir()
			writeFiles(t, app, tc.files)
			err := build.Assets(build.Config{Dir: app, Out: "dist"})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestWatchAssets(t *testing.T) {
	app := t.TempDir()
	writeFiles(t, app, map[string]string{"islands/A.ts": `export function mount(el: HTMLElement) { el.textContent = "one" }`})
	c := build.Config{Dir: app, Out: filepath.Join(t.TempDir(), "out")}
	out := filepath.Join(c.AssetsDir(), "_skellig", "islands", "A.js")

	ctx, cancel := context.WithCancel(t.Context())
	errs := make(chan error, 10)
	done := make(chan error, 1)
	go func() { done <- build.WatchAssets(ctx, c, func(err error) { errs <- err }) }()

	waitFor := func(what string, ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	contains := func(s string) func() bool {
		return func() bool { b, _ := os.ReadFile(out); return strings.Contains(string(b), s) }
	}
	waitFor("the first build", contains("one"))

	writeFiles(t, app, map[string]string{"islands/A.ts": "export function ("})
	select {
	case err := <-errs:
		if !strings.Contains(err.Error(), "A.ts") {
			t.Errorf("rebuild error = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a broken island reported no error")
	}

	writeFiles(t, app, map[string]string{"islands/A.ts": `export function mount(el: HTMLElement) { el.textContent = "two" }`})
	waitFor("the rebuild after the fix", contains("two"))

	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestWatchAssetsScript(t *testing.T) {
	app := t.TempDir()
	writeFiles(t, app, map[string]string{"_skellig/scripts/a.ts": `document.title = "one"`})
	c := build.Config{Dir: app, Out: "dist"}
	out := filepath.Join(c.AssetsDir(), "_skellig", "scripts", "a.js")

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- build.WatchAssets(ctx, c, func(err error) { t.Error(err) }) }()

	waitFor := func(s string) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			if b, _ := os.ReadFile(out); strings.Contains(string(b), s) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %q", s)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	waitFor("one")
	writeFiles(t, app, map[string]string{"_skellig/scripts/a.ts": `document.title = "two"`})
	waitFor("two")

	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestWatchAssetsWithoutIslands(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := build.WatchAssets(ctx, build.Config{Dir: t.TempDir(), Out: "dist"}, func(error) {}); err != nil {
		t.Fatal(err)
	}
}

// TestAllExample builds _examples/counter the way wrangler does.
func TestAllExample(t *testing.T) {
	if testing.Short() {
		t.Skip("builds app.wasm")
	}
	dir, err := filepath.Abs("../../_examples/counter")
	if err != nil {
		t.Fatal(err)
	}
	c := build.Config{Dir: dir, Out: t.TempDir()}
	if err := build.All(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"worker.mjs", "runtime.mjs", "wasm_exec.js", "app.wasm"} {
		if info, err := os.Stat(filepath.Join(c.WorkerDir(), f)); err != nil || info.Size() == 0 {
			t.Errorf("worker/%s: %v", f, err)
		}
	}
	wasm := readFile(t, filepath.Join(c.WorkerDir(), "app.wasm"))
	if !strings.HasPrefix(wasm, "\x00asm") {
		t.Error("app.wasm is not wasm")
	}
	if _, err := os.Stat(filepath.Join(c.AssetsDir(), "_skellig", "islands", "Counter.js")); err != nil {
		t.Error(err)
	}
}

func TestWorkerErrors(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go")
	}
	app := t.TempDir()
	writeFiles(t, app, map[string]string{"go.mod": "module x\n\ngo 1.26\n", "main.go": "package main\nfunc main() {}\n"})
	err := build.Worker(t.Context(), build.Config{Dir: app, Out: "dist"})
	if err == nil || !strings.Contains(err.Error(), "generate the worker glue") {
		t.Errorf("err = %v, want the glue step to fail without workers-go in go.mod", err)
	}
}
