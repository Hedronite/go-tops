package calibration

import (
	"slices"
	"testing"
)

func at(v float64) *float64 { return &v }

// The contract is GO_TOPS.md §6.2: over the cap means above it, compared
// unrounded, and a function that is not measured is judged by its complexity.
func TestOverAndByComplexity(t *testing.T) {
	fs := []fn{
		{CC: 3, CRAP: at(10)},
		{CC: 3, CRAP: at(10.0000001)},
		{CC: 11, CRAP: at(11)},
		{CC: 10},
		{CC: 12},
	}
	if got := over(fs, 10); got != 3 {
		t.Errorf("over(10) = %d, want 3", got)
	}
	if got := byComplexity(fs, 10); got != 2 {
		t.Errorf("byComplexity(10) = %d, want 2", got)
	}
	if got := notMeasured(fs); got != 2 {
		t.Errorf("notMeasured = %d, want 2", got)
	}
}

func TestNearestRankAndHistogram(t *testing.T) {
	xs := []int{5, 1, 4, 2, 3, 6, 7, 8, 9, 10}
	for p, want := range map[int]int{50: 5, 90: 9, 99: 10, 100: 10, 0: 1} {
		if got := nearestRank(xs, p); got != want {
			t.Errorf("nearestRank(%d) = %d, want %d", p, got, want)
		}
	}
	var fs []fn
	for _, s := range []float64{1, 4, 4.5, 6, 8, 10, 10.01, 15, 30, 31} {
		fs = append(fs, fn{CRAP: at(s)})
	}
	fs = append(fs, fn{CC: 99})
	if got, want := histogram(fs), []int{2, 2, 1, 1, 2, 1, 1}; !slices.Equal(got, want) {
		t.Errorf("histogram = %v, want %v", got, want)
	}
}

// A block listed by several test binaries counts once, covered by any of them.
func TestPackagesMergeBlocks(t *testing.T) {
	ps, err := packages("mode: atomic\n" +
		"m/a/x.go:1.1,2.2 3 0\n" +
		"m/a/x.go:1.1,2.2 3 5\n" +
		"m/a/y.go:1.1,2.2 1 0\n" +
		"m/b/z.go:3.1,4.2 2 0\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []pkg{{Path: "m/a", Statements: 4, Covered: 3}, {Path: "m/b", Statements: 2}}
	if !slices.Equal(ps, want) {
		t.Fatalf("packages = %+v, want %+v", ps, want)
	}
	if s, c := totals(ps); s != 6 || c != 3 {
		t.Errorf("totals = %d, %d, want 6, 3", s, c)
	}
	if got := under(ps, 75); got != 1 {
		t.Errorf("under(75) = %d, want 1: a package at the floor is not under it", got)
	}
}

func TestPackagesRefuseABadLine(t *testing.T) {
	for _, bad := range []string{"m/a/x.go:1.1,2.2 3\n", "m/a/x.go:1.1,2.2 x 1\n", "m/a/x.go:1.1,2.2 1 x\n", "nofile 1 1\n"} {
		if _, err := packages(bad); err == nil {
			t.Errorf("packages(%q) accepted it", bad)
		}
	}
}

func TestTableAndShare(t *testing.T) {
	got := table([]string{"a", "b"}, [][]string{{"1", share(1, 8)}})
	if want := "| a | b |\n| --- | --- |\n| 1 | 1 (12.5%) |\n"; got != want {
		t.Errorf("table = %q, want %q", got, want)
	}
}
