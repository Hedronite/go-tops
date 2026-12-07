package mutate

import (
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gobuild"
)

// A mutant that only allocates is stopped by the per-mutant RSS ceiling and
// reported as CAPPED, counted as killed and listed (section 6.4).
func TestMemoryCapStopsARunawayMutant(t *testing.T) {
	dir := gitSetupOverlayRepo(t, map[string]string{
		"go.mod": "module example.com/memcap\n\ngo 1.26\n",
		"budget.go": `package memcap

func Budget(n int) bool {
	return n > 1
}
`,
		"budget_test.go": `package memcap

import "testing"

func TestBudgetZero(t *testing.T) {
	if Budget(0) {
		t.Fatal("Budget(0) must be false")
	}
}
`,
	})
	writeTreeFiles(t, dir, map[string]string{
		"budget.go": `package memcap

func Budget(n int) bool {
	return n > 0
}
`,
		"budget_test.go": `package memcap

import (
	"testing"
	"time"
)

var sink [][]byte

func TestBudgetZero(t *testing.T) {
	if Budget(0) {
		for i := 0; i < 400; i++ {
			b := make([]byte, 4<<20)
			for j := 0; j < len(b); j += 4096 {
				b[j] = byte(i)
			}
			sink = append(sink, b)
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("Budget(0) must be false")
	}
}
`,
	})
	build := gobuild.Build{CGOEnabled: true}
	ev, err := runOverlayOnDir(t, dir, build, OverlayOptions{MaxRSSMB: 64})
	if err != nil {
		t.Fatal(err)
	}
	if ev.Capped < 1 || ev.Capped != ev.Killed || ev.SurvivedUnexplained != 0 {
		t.Fatalf("evaluation = %+v, want at least one capped mutant counted as killed with no survivors", ev)
	}
	if len(ev.CappedKeys) != ev.Capped {
		t.Fatalf("capped keys = %d, want %d", len(ev.CappedKeys), ev.Capped)
	}
	for _, k := range ev.CappedKeys {
		if !strings.Contains(k, ":Budget:") {
			t.Errorf("capped key %q is not the Budget mutant", k)
		}
	}
}
