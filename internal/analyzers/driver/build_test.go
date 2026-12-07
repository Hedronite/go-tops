package driver

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Hedronite/go-tops/internal/gobuild"
)

func TestRunArch(t *testing.T) {
	if got := runArch(nil); got != "amd64" {
		t.Fatalf("nil = %q", got)
	}
	if got := runArch(&gobuild.Build{}); got != "amd64" {
		t.Fatalf("empty = %q", got)
	}
	if got := runArch(&gobuild.Build{GOARCH: "386"}); got != "386" {
		t.Fatalf("386 = %q", got)
	}
}

func TestRunBuildUsesTheBuild(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/driverfixture\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package driverfixture\n\nfunc F() int { return 1 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := RunBuild(context.Background(), dir, &gobuild.Build{GOOS: "linux", GOARCH: "arm64", CGOEnabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if res.ByLaw == nil {
		t.Fatalf("result = %+v", res)
	}
}
