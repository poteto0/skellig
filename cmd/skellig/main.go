// Command skellig builds a skellig app for Cloudflare Workers and runs it
// locally.
//
//	skellig build   write dist/assets and dist/worker
//	skellig dev     watch the islands and scripts and run the app with go run
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"

	"github.com/poteto0/skellig/internal/build"
)

const usage = `usage: skellig <command> [flags]

commands:
  build   build dist/assets and dist/worker for wrangler
  dev     watch islands/ and _skellig/scripts/ and run the app on $PORT (8080)
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "skellig:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("no command")
	}
	fset := flag.NewFlagSet(args[0], flag.ContinueOnError)
	var c build.Config
	fset.StringVar(&c.Dir, "dir", ".", "root of the app's Go module")
	fset.StringVar(&c.Out, "out", "dist", "output directory")
	if err := fset.Parse(args[1:]); err != nil {
		return err
	}
	// absolute, so the paths stay right from the cwd of go run as well
	dir, err := filepath.Abs(c.Dir)
	if err != nil {
		return err
	}
	c.Dir = dir
	switch args[0] {
	case "build":
		return build.All(ctx, c)
	case "dev":
		return dev(ctx, c)
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

// dev rebuilds the islands and scripts on change and runs the app natively. A
// change to the Go code needs a restart.
func dev(parent context.Context, c build.Config) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	watchErr := make(chan error, 1)
	go func() {
		watchErr <- build.WatchAssets(ctx, c, func(err error) { slog.Error("skellig: build islands and scripts", "err", err) })
	}()

	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = c.Dir
	cmd.Env = append(os.Environ(), "SKELLIG_ASSETS="+c.AssetsDir())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	runErr := cmd.Run()
	cancel()
	if err := <-watchErr; err != nil {
		return err
	}
	if parent.Err() != nil {
		return nil // interrupted
	}
	return runErr
}
