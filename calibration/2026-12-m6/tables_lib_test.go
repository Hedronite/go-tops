package calibration

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// caps are the CRAP caps the tables count, the 2026-11 records' own list, and
// floors the statement coverage floors the package counts are read against.
var (
	caps   = []float64{4, 5, 6, 8, 10, 15, 30}
	floors = []float64{70, 75, 80, 85, 90}
)

// fn is one production function of a gate report's CRAP layer. Cov and CRAP
// are nil for a function the run's build does not compile.
type fn struct {
	Func string   `json:"func"`
	File string   `json:"file"`
	CC   int      `json:"cc"`
	Cov  *float64 `json:"cov_pct"`
	CRAP *float64 `json:"crap"`
}

// over counts the functions above limit as the CRAP layer judges them
// (GO_TOPS.md §6.2): a measured function by its CRAP, compared unrounded, and
// one that is not measured by its complexity.
func over(fs []fn, limit float64) int {
	n := 0
	for _, f := range fs {
		if (f.CRAP != nil && *f.CRAP > limit) || (f.CRAP == nil && float64(f.CC) > limit) {
			n++
		}
	}
	return n
}

// byComplexity counts the functions whose complexity alone is above limit:
// no test can bring them under it.
func byComplexity(fs []fn, limit float64) int {
	n := 0
	for _, f := range fs {
		if float64(f.CC) > limit {
			n++
		}
	}
	return n
}

// notMeasured counts the functions the run's build does not compile.
func notMeasured(fs []fn) int {
	n := 0
	for _, f := range fs {
		if f.CRAP == nil {
			n++
		}
	}
	return n
}

// nearestRank is the p-th percentile of xs by the nearest-rank rule: the
// smallest value with at least p percent of the values at or under it.
func nearestRank(xs []int, p int) int {
	s := slices.Sorted(slices.Values(xs))
	i := (p*len(s) + 99) / 100
	return s[max(i, 1)-1]
}

// histogram counts the measured CRAP scores up to and including each edge of
// 4, 6, 8, 10, 15 and 30, and above 30.
func histogram(fs []fn) []int {
	edges := []float64{4, 6, 8, 10, 15, 30, math.Inf(1)}
	out := make([]int, len(edges))
	for _, f := range fs {
		if f.CRAP == nil {
			continue
		}
		out[slices.IndexFunc(edges, func(e float64) bool { return *f.CRAP <= e })]++
	}
	return out
}

// pkg is the statement coverage of one package.
type pkg struct {
	Path       string `json:"package"`
	Statements int    `json:"statements"`
	Covered    int    `json:"covered"`
}

func (p pkg) pct() float64 { return percent(p.Covered, p.Statements) }

func percent(part, whole int) float64 {
	if whole == 0 {
		return 100
	}
	return 100 * float64(part) / float64(whole)
}

// packages reads a coverage profile written with -coverpkg=./..., where a block
// appears once per test binary: a block counts once, covered when any run of it
// counted. Packages come back in path order.
func packages(profile string) ([]pkg, error) {
	type block struct {
		stmts int
		hit   bool
	}
	blocks := map[string]block{}
	for line := range strings.Lines(profile) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 3 {
			return nil, fmt.Errorf("coverage line %q: want three fields", line)
		}
		stmts, err := strconv.Atoi(f[1])
		if err != nil {
			return nil, fmt.Errorf("coverage line %q: %w", line, err)
		}
		count, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, fmt.Errorf("coverage line %q: %w", line, err)
		}
		blocks[f[0]] = block{stmts: stmts, hit: blocks[f[0]].hit || count > 0}
	}
	by := map[string]pkg{}
	for key, b := range blocks {
		file, _, ok := strings.Cut(key, ":")
		slash := strings.LastIndex(file, "/")
		if !ok || slash < 0 {
			return nil, fmt.Errorf("coverage block %q names no package", key)
		}
		p := by[file[:slash]]
		p.Path = file[:slash]
		p.Statements += b.stmts
		if b.hit {
			p.Covered += b.stmts
		}
		by[p.Path] = p
	}
	out := make([]pkg, 0, len(by))
	for _, p := range by {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b pkg) int { return cmp.Compare(a.Path, b.Path) })
	return out, nil
}

func totals(ps []pkg) (statements, covered int) {
	for _, p := range ps {
		statements += p.Statements
		covered += p.Covered
	}
	return statements, covered
}

// under counts the packages whose coverage is below floor.
func under(ps []pkg, floor float64) int {
	n := 0
	for _, p := range ps {
		if p.pct() < floor {
			n++
		}
	}
	return n
}

// table is one Markdown table: the header, then one row per slice.
func table(header []string, rows [][]string) string {
	var b strings.Builder
	line := func(cells []string) { b.WriteString("| " + strings.Join(cells, " | ") + " |\n") }
	line(header)
	rule := make([]string, len(header))
	for i := range rule {
		rule[i] = "---"
	}
	line(rule)
	for _, r := range rows {
		line(r)
	}
	return b.String()
}

func num(n int) string { return strconv.Itoa(n) }

func one(x float64) string { return strconv.FormatFloat(x, 'f', 1, 64) }

func two(x float64) string { return strconv.FormatFloat(x, 'f', 2, 64) }

func share(part, whole int) string { return fmt.Sprintf("%d (%s%%)", part, one(percent(part, whole))) }
