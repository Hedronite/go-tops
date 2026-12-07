package driver

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Hedronite/go-tops/internal/gobuild"
)

// A run's build must not hide G-42: the loader keeps the process environment
// and only adds the build's own variables.
func TestRunBuildFindsTheG42LeakFinding(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module github.com/example/fx\n\ngo 1.27.0\n")
	write("cmd/fx/wait.go", `package main

func Wait() bool {
	done := make(chan bool)
	go func() { done <- true }()
	return <-done
}
`)
	write("cmd/fx/wait_test.go", `package main

import "testing"

func TestWait(t *testing.T) {
	if !Wait() {
		t.Fatal("not joined")
	}
}
`)
	res, err := RunBuild(context.Background(), dir, &gobuild.Build{GOOS: "linux", GOARCH: "amd64", CGOEnabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.ByLaw["G-42"] != 1 {
		t.Fatalf("G-42 = %d, want 1 (all: %v)", res.ByLaw["G-42"], res.ByLaw)
	}
}
