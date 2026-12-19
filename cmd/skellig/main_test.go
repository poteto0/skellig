package main

import (
	"strings"
	"testing"
)

func TestRunErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "no command"},
		{[]string{"deploy"}, `unknown command "deploy"`},
		{[]string{"build", "-nope"}, "flag provided but not defined"},
	} {
		if err := run(t.Context(), tc.args); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("run(%q) = %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestBuild(t *testing.T) {
	if testing.Short() {
		t.Skip("builds app.wasm")
	}
	if err := run(t.Context(), []string{"build", "-dir", "../../_examples/counter", "-out", t.TempDir()}); err != nil {
		t.Fatal(err)
	}
}

func TestDev(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go")
	}
	// the app exits at once, which ends dev with its error
	dir := t.TempDir()
	err := run(t.Context(), []string{"dev", "-dir", dir})
	if err == nil {
		t.Fatal("dev of a dir with no Go module succeeded")
	}
}
