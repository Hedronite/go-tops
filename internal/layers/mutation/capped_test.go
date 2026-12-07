package mutation

import (
	"strings"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/mutate"
)

func TestResultReasonNamesCappedMutants(t *testing.T) {
	base := mutate.Evaluation{Mutants: 2, Killed: 2, Capped: 0}
	if got := resultReason(base, gate.Pass); strings.Contains(got, "capped") {
		t.Fatalf("uncapped run says %q", got)
	}
	capped := mutate.Evaluation{Mutants: 2, Killed: 2, Capped: 1, CappedKeys: []string{"a.go:F:INVERT_LOGICAL:" + strings.Repeat("0", 64)}}
	if got := resultReason(capped, gate.Pass); !strings.Contains(got, "1 capped") {
		t.Fatalf("capped run says %q", got)
	}
}
