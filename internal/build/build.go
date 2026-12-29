// Package build turns a skellig app into the files Workers deploys:
//
//	<out>/assets/            public/ and the browser bundles, served by Workers static assets
//	<out>/assets/_skellig/   loader.js, islands/<name>.js, scripts/<name>.js and chunks/
//	<out>/worker/            worker.mjs and the JS glue of workers-go, and app.wasm
package build

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/evanw/esbuild/pkg/api"

	"github.com/poteto0/skellig"
	"github.com/poteto0/skellig/client"
)

// Config locates an app.
type Config struct {
	// Dir is the root of the app's Go module.
	Dir string
	// Out is where the build is written, relative to Dir unless absolute.
	Out string
}

func (c Config) abs(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(c.Dir, p)
}

// AssetsDir is where the static assets are written.
func (c Config) AssetsDir() string { return filepath.Join(c.abs(c.Out), "assets") }

// WorkerDir is where the Worker script and app.wasm are written.
func (c Config) WorkerDir() string { return filepath.Join(c.abs(c.Out), "worker") }

// All builds the assets and the Worker.
func All(ctx context.Context, c Config) error {
	if err := Assets(c); err != nil {
		return err
	}
	return Worker(ctx, c)
}

// Assets writes public/, the loader, the islands and the scripts to AssetsDir.
func Assets(c Config) error {
	opts, err := prepareAssets(c)
	if err != nil {
		return err
	}
	if len(opts.EntryPointsAdvanced) == 0 {
		return nil
	}
	res := api.Build(opts)
	return messagesErr(res.Errors)
}

// WatchAssets builds the assets, then rebuilds the islands and scripts
// whenever their sources change, until ctx is done. A failed rebuild is
// reported to onErr and the watch goes on.
func WatchAssets(ctx context.Context, c Config, onErr func(error)) error {
	opts, err := prepareAssets(c)
	if err != nil {
		return err
	}
	if len(opts.EntryPointsAdvanced) == 0 {
		<-ctx.Done()
		return nil
	}
	opts.Plugins = append(opts.Plugins, api.Plugin{
		Name: "skellig-report",
		Setup: func(b api.PluginBuild) {
			b.OnEnd(func(r *api.BuildResult) (api.OnEndResult, error) {
				if err := messagesErr(r.Errors); err != nil {
					onErr(err)
				}
				return api.OnEndResult{}, nil
			})
		},
	})
	bctx, cerr := api.Context(opts)
	if cerr != nil {
		return messagesErr(cerr.Errors)
	}
	defer bctx.Dispose()
	if err := bctx.Watch(api.WatchOptions{}); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}

// prepareAssets resets AssetsDir, copies public/ and the loader into it, and
// returns the esbuild options of the islands and scripts.
func prepareAssets(c Config) (api.BuildOptions, error) {
	dir := c.AssetsDir()
	if err := os.RemoveAll(dir); err != nil {
		return api.BuildOptions{}, err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return api.BuildOptions{}, err
	}
	public := filepath.Join(c.Dir, "public")
	if _, err := os.Stat(public); err == nil {
		if err := os.CopyFS(dir, os.DirFS(public)); err != nil {
			return api.BuildOptions{}, fmt.Errorf("copy public/: %w", err)
		}
	}
	loader := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(skellig.LoaderPath, "/")))
	if err := os.MkdirAll(filepath.Dir(loader), 0o750); err != nil {
		return api.BuildOptions{}, err
	}
	//nolint:gosec // a public asset, read by anyone
	if err := os.WriteFile(loader, client.Loader, 0o644); err != nil {
		return api.BuildOptions{}, err
	}

	entries, err := entryPoints(c.Dir)
	if err != nil {
		return api.BuildOptions{}, err
	}
	root, err := filepath.Abs(c.Dir)
	if err != nil {
		return api.BuildOptions{}, err
	}
	return api.BuildOptions{
		AbsWorkingDir:       root,
		EntryPointsAdvanced: entries,
		Outdir:              filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(skellig.AssetsPrefix, "/"))),
		ChunkNames:          "chunks/[name]-[hash]",
		Bundle:              true,
		Splitting:           true,
		Format:              api.FormatESModule,
		Target:              api.ES2020,
		MinifyWhitespace:    true,
		MinifyIdentifiers:   true,
		MinifySyntax:        true,
		LogLevel:            api.LogLevelSilent,
		Write:               true,
	}, nil
}

var entryDirs = []struct{ src, urlPrefix string }{
	{"islands", skellig.IslandsPrefix},
	{"_skellig/scripts", skellig.ScriptsPrefix},
}

var sourceExts = map[string]bool{".ts": true, ".tsx": true, ".js": true, ".jsx": true}

// entryPoints lists islands/<name>.{ts,tsx,js,jsx} and
// _skellig/scripts/<name>.{ts,tsx,js,jsx} of the app, each written as
// {islands,scripts}/<name>.js. One build takes them all, so they share modules
// and their state.
func entryPoints(app string) ([]api.EntryPoint, error) {
	var entries []api.EntryPoint
	seen := map[string]string{}
	for _, d := range entryDirs {
		files, err := os.ReadDir(filepath.Join(app, filepath.FromSlash(d.src)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			ext := filepath.Ext(f.Name())
			if f.IsDir() || !sourceExts[ext] || strings.HasSuffix(f.Name(), ".d.ts") {
				continue
			}
			out := strings.TrimPrefix(d.urlPrefix, skellig.AssetsPrefix) + strings.TrimSuffix(f.Name(), ext)
			src := path.Join(d.src, f.Name())
			if prev, ok := seen[out]; ok {
				return nil, fmt.Errorf("%s and %s both build %s%s.js", prev, src, skellig.AssetsPrefix, out)
			}
			seen[out] = src
			entries = append(entries, api.EntryPoint{InputPath: filepath.Join(app, filepath.FromSlash(src)), OutputPath: out})
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].OutputPath < entries[j].OutputPath })
	return entries, nil
}

func messagesErr(msgs []api.Message) error {
	if len(msgs) == 0 {
		return nil
	}
	lines := api.FormatMessages(msgs, api.FormatMessagesOptions{Kind: api.ErrorMessage})
	return errors.New(strings.Join(lines, ""))
}

// Worker writes the Worker script and app.wasm to WorkerDir. The JS glue comes
// from workers-assets-gen of the workers-go version in the app's go.mod, so it
// always matches the Go side.
func Worker(ctx context.Context, c Config) error {
	dir := c.WorkerDir()
	if err := goCmd(ctx, c.Dir, nil, "run", "github.com/syumai/workers-go/cmd/workers-assets-gen", "-mode", "go", "-o", dir); err != nil {
		return fmt.Errorf("generate the worker glue: %w", err)
	}
	env := []string{"GOOS=js", "GOARCH=wasm"}
	if err := goCmd(ctx, c.Dir, env, "build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(dir, "app.wasm"), "."); err != nil {
		return fmt.Errorf("build app.wasm: %w", err)
	}
	return nil
}

func goCmd(ctx context.Context, dir string, env []string, args ...string) error {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
