package mutate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/gobuild"
)

type recExec struct {
	calls []gate.Cmd
	fn    func(gate.Cmd) (gate.Output, error)
}

func (r *recExec) Run(_ context.Context, c gate.Cmd) (gate.Output, error) {
	r.calls = append(r.calls, c)
	if r.fn != nil {
		return r.fn(c)
	}
	return gate.Output{}, nil
}

func TestParsePkgLine(t *testing.T) {
	if _, ok := parsePkgLine("only-one"); ok {
		t.Fatal("one field accepted")
	}
	pl, ok := parsePkgLine("example.com/a\t/dir\t1\t0\t\tx,y\tz")
	if !ok || !pl.tests || !pl.imports["x"] || !pl.imports["y"] || !pl.imports["z"] {
		t.Fatalf("line = %+v %v", pl, ok)
	}
	pl, ok = parsePkgLine("example.com/a\t/dir")
	if !ok || pl.tests || len(pl.imports) != 0 {
		t.Fatalf("short line = %+v %v", pl, ok)
	}
}

func TestJudges(t *testing.T) {
	m := overlayPkgMeta{hasTests: map[string]bool{"own": true}, importers: map[string][]string{
		"many": {"a", "b", "c", "d", "e"},
		"four": {"a", "b", "c", "d"},
	}}
	if got := m.judges("own"); len(got) != 1 || got[0] != "own" {
		t.Fatalf("own = %v", got)
	}
	if got := m.judges("many"); len(got) != 4 || got[3] != "d" {
		t.Fatalf("many = %v", got)
	}
	if got := m.judges("four"); len(got) != 4 {
		t.Fatalf("four = %v", got)
	}
	if got := m.judges("none"); len(got) != 1 || got[0] != "none" {
		t.Fatalf("none = %v", got)
	}
}

func TestOverlayOutcomeRecordsImporters(t *testing.T) {
	own := overlayJob{rel: "a.go", pkgImport: "a", judges: []string{"a"}}
	if got := overlayOutcome(own, "KILLED"); len(got.Importers) != 0 {
		t.Fatalf("own judge recorded importers: %v", got.Importers)
	}
	external := overlayJob{rel: "a.go", pkgImport: "a", judges: []string{"b"}}
	if got := overlayOutcome(external, "KILLED"); len(got.Importers) != 1 || got.Importers[0] != "b" {
		t.Fatalf("external = %v", got.Importers)
	}
	none := overlayJob{rel: "a.go", pkgImport: "a"}
	if got := overlayOutcome(none, "NOT COVERED"); len(got.Importers) != 0 {
		t.Fatalf("no judges = %v", got.Importers)
	}
}

func TestCoverageUsesANewFileForEveryJudge(t *testing.T) {
	ex := &recExec{}
	_, _, err := runOverlayPkgCoverage(context.Background(), ex, t.TempDir(), t.TempDir(), "m",
		[]string{"a", "b"}, map[string][]string{"a": {"a"}, "b": {"judge"}}, gobuild.Build{})
	if err != nil {
		t.Fatal(err)
	}
	if len(ex.calls) != 2 {
		t.Fatalf("calls = %d", len(ex.calls))
	}
	if !strings.Contains(strings.Join(ex.calls[0].Argv, " "), "cover-1.out") || !strings.Contains(strings.Join(ex.calls[1].Argv, " "), "cover-2.out") {
		t.Fatalf("coverage files: %v", ex.calls)
	}
	if !strings.Contains(strings.Join(ex.calls[1].Argv, " "), "-coverpkg=b") {
		t.Fatalf("importer coverage lacks -coverpkg: %v", ex.calls[1].Argv)
	}
}

func TestUnmutatedBinariesGetDistinctNames(t *testing.T) {
	ex := &recExec{fn: func(c gate.Cmd) (gate.Output, error) {
		for i, a := range c.Argv {
			if a == "-o" && i+1 < len(c.Argv) {
				if err := os.WriteFile(c.Argv[i+1], []byte("bin"), 0o700); err != nil {
					return gate.Output{}, err
				}
			}
		}
		return gate.Output{}, nil
	}}
	tmp := t.TempDir()
	meta := overlayPkgMeta{pkgDirs: map[string]string{"a": tmp, "b": tmp}}
	bins, err := verifyUnmutatedOverlayBinaries(context.Background(), ex, tmp, tmp, meta,
		[]string{"a", "b"}, map[string][]string{"a": {"a"}, "b": {"b"}}, gobuild.Build{},
		normalizeOverlayOpts(OverlayOptions{}), map[string]time.Duration{"a": time.Second, "b": time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if len(bins) != 2 || !strings.Contains(bins["a"], "base-1") || !strings.Contains(bins["b"], "base-2") {
		t.Fatalf("bins = %v", bins)
	}
}

func TestPostflightSkipsUnrunAndEmptyBinaries(t *testing.T) {
	ex := &recExec{}
	meta := overlayPkgMeta{pkgDirs: map[string]string{"a": t.TempDir(), "c": t.TempDir(), "d": t.TempDir()}}
	bins := map[string]string{"a": filepath.Join(t.TempDir(), "a.test"), "b": "", "c": filepath.Join(t.TempDir(), "c.test"), "d": ""}
	if err := verifyPostflightOverlayBinaries(context.Background(), ex, meta, bins, map[string]bool{"a": true, "d": true}, gobuild.Build{},
		normalizeOverlayOpts(OverlayOptions{}), map[string]time.Duration{}); err != nil {
		t.Fatal(err)
	}
	if len(ex.calls) != 1 || ex.calls[0].Argv[0] != bins["a"] {
		t.Fatalf("calls = %v", ex.calls)
	}
	failing := &recExec{fn: func(gate.Cmd) (gate.Output, error) { return gate.Output{}, errors.New("boom") }}
	if err := verifyPostflightOverlayBinaries(context.Background(), failing, meta, bins, map[string]bool{"a": true}, gobuild.Build{},
		normalizeOverlayOpts(OverlayOptions{}), map[string]time.Duration{}); err == nil {
		t.Fatal("postflight run error was swallowed")
	}
}
