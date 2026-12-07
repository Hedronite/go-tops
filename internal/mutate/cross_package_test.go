package mutate

import (
	"slices"
	"testing"

	"github.com/Hedronite/go-tops/internal/gobuild"
)

// A mutated package with no test files is judged by its direct importers'
// tests, and its mutants are killed rather than reported NOT COVERED (§6.4).
func TestMutantsInAPackageWithoutTestsAreKilledByImporterTests(t *testing.T) {
	dir := gitSetupOverlayRepo(t, map[string]string{
		"go.mod": "module example.com/scope\n\ngo 1.26\n",
		"internal/doc/doc.go": `package doc

func Budget(n int) bool {
	return n > 1
}
`,
		"internal/use/use.go": `package use

// Use keeps the package listable; the test below is what judges doc.
func Use() {}
`,
		"internal/use/use_test.go": `package use

import (
	"testing"

	"example.com/scope/internal/doc"
)

func TestBudgetZero(t *testing.T) {
	if doc.Budget(0) {
		t.Fatal("Budget(0) must be false")
	}
}
`,
	})
	writeTreeFiles(t, dir, map[string]string{
		"internal/doc/doc.go": `package doc

func Budget(n int) bool {
	return n > 0
}
`,
	})
	ev, err := runOverlayOnDir(t, dir, gobuild.Build{CGOEnabled: true}, OverlayOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if ev.Killed == 0 || ev.SurvivedUnexplained != 0 || len(ev.Survivors) != 0 {
		for _, sv := range ev.Survivors {
			t.Logf("survivor status=%s", sv.Status)
		}
		t.Fatalf("killed=%d survivors=%d importers=%v", ev.Killed, ev.SurvivedUnexplained, ev.Importers)
	}
	want := "example.com/scope/internal/use"
	if !slices.Contains(ev.Importers, want) {
		t.Fatalf("importers = %v, want %s", ev.Importers, want)
	}
	details := ev.Details()
	got, ok := details["importers"].([]string)
	if !ok {
		t.Fatalf("report importers = %T, want []string", details["importers"])
	}
	if !slices.Contains(got, want) {
		t.Fatalf("report importers = %v, want %s", got, want)
	}
}

// With no importer that has tests, the package keeps the NOT COVERED reading.
func TestMutantsInAPackageWithoutTestsOrImportersStayNotCovered(t *testing.T) {
	dir := gitSetupOverlayRepo(t, map[string]string{
		"go.mod": "module example.com/lonely\n\ngo 1.26\n",
		"doc.go": `package lonely

func Budget(n int) bool {
	return n > 1
}
`,
	})
	writeTreeFiles(t, dir, map[string]string{
		"doc.go": `package lonely

func Budget(n int) bool {
	return n > 0
}
`,
	})
	ev, err := runOverlayOnDir(t, dir, gobuild.Build{CGOEnabled: true}, OverlayOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if ev.Killed != 0 || ev.SurvivedUnexplained == 0 || ev.Capped != 0 {
		t.Fatalf("evaluation = %+v, want NOT COVERED survivors", ev)
	}
	if len(ev.Importers) != 0 {
		t.Fatalf("importers = %v, want none", ev.Importers)
	}
}
