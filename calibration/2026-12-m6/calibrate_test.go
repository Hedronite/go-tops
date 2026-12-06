//go:build calibration

package calibration

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestCalibrate reads, for each tree of repos.txt, the report and coverage
// profile of its deep run and the baseline committed at its pin, and writes
// results.json and tables.md. run.sh sets the environment; the record is
// written by this test and by nothing else:
//
//	CALIBRATION_WORK  repos.txt ("name sha run") and, per name, report.json,
//	                  cover.out and baseline.json; local.json where the local
//	                  re-measurement ran
//	CALIBRATION_OUT   where results.json and tables.md go
//	CALIBRATION_OLD   the calibration directory that holds the 2026-11 records
func TestCalibrate(t *testing.T) {
	work, out := env(t, "CALIBRATION_WORK"), env(t, "CALIBRATION_OUT")
	var trees []tree
	for line := range strings.Lines(string(read(t, filepath.Join(work, "repos.txt")))) {
		f := strings.Fields(line)
		if len(f) != 3 {
			t.Fatalf("repos.txt: bad line %q", line)
		}
		trees = append(trees, load(t, filepath.Join(work, f[0]), f[0], f[1], f[2]))
	}
	doc, err := json.MarshalIndent(map[string]any{"trees": trees}, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(out, "results.json"), string(doc)+"\n")
	write(t, filepath.Join(out, "tables.md"), render(t, work, env(t, "CALIBRATION_OLD"), trees))
}

// caps are the CRAP caps the tables count, the 2026-11 records' own list, and
// floors the statement coverage floors the package counts are read against.
var (
	caps   = []float64{4, 5, 6, 8, 10, 15, 30}
	floors = []float64{70, 75, 80, 85, 90}
)

func num(n int) string { return strconv.Itoa(n) }

func two(x float64) string { return strconv.FormatFloat(x, 'f', 2, 64) }

type mutation struct {
	Mutants  int `json:"mutants"`
	Killed   int `json:"killed"`
	TimedOut int `json:"timed_out"`
	Survived int `json:"survived_unexplained"`
	Dropped  int `json:"dropped"`
}

type tree struct {
	Repo      string         `json:"repo"`
	Commit    string         `json:"commit"`
	Run       string         `json:"run"`
	Class     string         `json:"class"`
	Enforce   string         `json:"enforce"`
	Go        string         `json:"go_version"`
	Cap       float64        `json:"crap_cap"`
	Floor     float64        `json:"statements_floor"`
	Packages  []pkg          `json:"packages"`
	Functions []fn           `json:"functions"`
	Mutation  mutation       `json:"mutation"`
	Survivors map[string]int `json:"survivors_record"`
	TimedOut  []string       `json:"survivors_timed_out"`
	Held      int            `json:"functions_held_in_ledger"`
}

type report struct {
	Class   string `json:"class"`
	Enforce string `json:"enforce"`
	Git     struct {
		Head string `json:"head"`
	} `json:"git"`
	Layers []struct {
		ID      string          `json:"id"`
		Outcome string          `json:"outcome"`
		Details json.RawMessage `json:"details"`
	} `json:"layers"`
}

func (r report) details(t *testing.T, id string, into any) {
	t.Helper()
	for _, l := range r.Layers {
		if l.ID == id {
			if err := json.Unmarshal(l.Details, into); err != nil {
				t.Fatalf("%s details: %v", id, err)
			}
			return
		}
	}
	t.Fatalf("the report has no %s layer", id)
}

func load(t *testing.T, dir, name, sha, run string) tree {
	t.Helper()
	var r report
	decode(t, filepath.Join(dir, "report.json"), &r)
	if r.Git.Head != sha {
		t.Fatalf("%s: the report is of %s, not the pin %s", name, r.Git.Head, sha)
	}
	var crap struct {
		Cap       float64 `json:"cap"`
		Functions []fn    `json:"functions"`
	}
	var cover struct {
		Floor float64 `json:"floor"`
		Pct   float64 `json:"statements_pct"`
	}
	var hygiene struct {
		Toolchain struct {
			Go string `json:"go_version"`
		} `json:"toolchain"`
	}
	tr := tree{Repo: name, Commit: sha, Run: run, Class: r.Class, Enforce: r.Enforce}
	r.details(t, "crap", &crap)
	r.details(t, "coverage", &cover)
	r.details(t, "hygiene", &hygiene)
	r.details(t, "mutation", &tr.Mutation)
	tr.Cap, tr.Floor, tr.Functions, tr.Go = crap.Cap, cover.Floor, crap.Functions, hygiene.Toolchain.Go
	slices.SortStableFunc(tr.Functions, func(a, b fn) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Func, b.Func)) })
	if len(tr.Functions) == 0 || tr.Mutation.Mutants == 0 {
		t.Fatalf("%s: the report measured no function or no mutant", name)
	}
	var err error
	if tr.Packages, err = packages(string(read(t, filepath.Join(dir, "cover.out")))); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if s, c := totals(tr.Packages); math.Abs(percent(c, s)-cover.Pct) > 1e-9 {
		t.Fatalf("%s: the profile gives %v%%, the report %v%%", name, percent(c, s), cover.Pct)
	}
	var base struct {
		Ledger struct {
			Functions map[string]json.RawMessage `json:"functions"`
			Survivors map[string]int             `json:"survivors"`
		} `json:"ledger"`
		TimedOut []string `json:"survivors_timed_out"`
	}
	decode(t, filepath.Join(dir, "baseline.json"), &base)
	if len(base.Ledger.Survivors) == 0 {
		t.Fatalf("%s: the committed baseline records no survivors", name)
	}
	tr.Survivors, tr.TimedOut, tr.Held = base.Ledger.Survivors, base.TimedOut, len(base.Ledger.Functions)
	return tr
}

func (tr tree) survivors() int {
	n := 0
	for _, v := range tr.Survivors {
		n += v
	}
	return n
}

func render(t *testing.T, work, old string, trees []tree) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("# Calibration tables, 2026-12 (M6c)\n\nWritten by `run.sh`. The README says what each table is for.\n")
	section := func(title string, header []string, rows [][]string) {
		fmt.Fprintf(&b, "\n## %s\n\n%s", title, table(header, rows))
	}
	rows := func(row func(tree) []string) [][]string {
		out := make([][]string, len(trees))
		for i, tr := range trees {
			out[i] = row(tr)
		}
		return out
	}
	section("Trees", []string{"Repo", "Commit", "Deep run", "Class", "Enforce", "Go", "Cap", "Floor"}, rows(func(tr tree) []string {
		return []string{tr.Repo, "`" + tr.Commit[:7] + "`", tr.Run, "`" + tr.Class + "`", tr.Enforce, tr.Go, num(int(tr.Cap)), num(int(tr.Floor))}
	}))
	capHead := []string{"Repo", "Functions"}
	for _, c := range caps {
		capHead = append(capHead, fmt.Sprintf("cap %g", c))
	}
	perCap := func(count func([]fn, float64) int) [][]string {
		return rows(func(tr tree) []string {
			row := []string{tr.Repo, num(len(tr.Functions))}
			for _, c := range caps {
				row = append(row, share(count(tr.Functions, c), len(tr.Functions)))
			}
			return row
		})
	}
	section("Functions over each CRAP cap", capHead, perCap(over))
	section("Functions over each cap by complexity alone", capHead, perCap(byComplexity))
	section("CRAP distribution", []string{"Repo", "<= 4", "<= 6", "<= 8", "<= 10", "<= 15", "<= 30", "> 30", "not measured"}, rows(func(tr tree) []string {
		row := []string{tr.Repo}
		for _, n := range histogram(tr.Functions) {
			row = append(row, num(n))
		}
		return append(row, num(notMeasured(tr.Functions)))
	}))
	section("Complexity distribution (nearest-rank percentiles)", []string{"Repo", "median", "p90", "p99", "max"}, rows(func(tr tree) []string {
		var cc []int
		for _, f := range tr.Functions {
			cc = append(cc, f.CC)
		}
		return []string{tr.Repo, num(nearestRank(cc, 50)), num(nearestRank(cc, 90)), num(nearestRank(cc, 99)), num(nearestRank(cc, 100))}
	}))
	floorHead := []string{"Repo", "Statements", "Coverage", "Packages", "Lowest package"}
	for _, f := range floors {
		floorHead = append(floorHead, fmt.Sprintf("under %g", f))
	}
	section("Statement coverage and packages under each floor", floorHead, rows(func(tr tree) []string {
		s, c := totals(tr.Packages)
		low := slices.MinFunc(tr.Packages, func(a, b pkg) int { return cmp.Compare(a.pct(), b.pct()) })
		row := []string{tr.Repo, num(s), two(percent(c, s)) + "%", num(len(tr.Packages)),
			fmt.Sprintf("`%s` %s%% of %d", short(low.Path), one(low.pct()), low.Statements)}
		for _, f := range floors {
			row = append(row, num(under(tr.Packages, f)))
		}
		return row
	}))
	var low [][]string
	for _, tr := range trees {
		for _, p := range tr.Packages {
			if p.pct() < 85 {
				low = append(low, []string{tr.Repo, "`" + short(p.Path) + "`", num(p.Statements), num(p.Statements - p.Covered), one(p.pct()) + "%"})
			}
		}
	}
	section("Packages under 85%", []string{"Repo", "Package", "Statements", "Uncovered", "Coverage"}, low)
	section("Functions over the tree's cap and the ledger", []string{"Repo", "Cap", "Over it", "Functions held in the ledger"}, rows(func(tr tree) []string {
		return []string{tr.Repo, num(int(tr.Cap)), num(over(tr.Functions, tr.Cap)), num(tr.Held)}
	}))
	section("Mutation, whole module, as the deep run measured it", []string{"Repo", "Mutants", "Killed", "of them timed out", "Survivors", "Dropped", "Killed share"}, rows(func(tr tree) []string {
		m := tr.Mutation
		return []string{tr.Repo, num(m.Mutants), num(m.Killed), num(m.TimedOut), num(m.Survived), num(m.Dropped), one(percent(m.Killed, m.Killed+m.Survived)) + "%"}
	}))
	section("The committed survivors record at the pin", []string{"Repo", "Survivors", "Files", "Timed-out keys", "Per 1000 statements", "Largest file"}, rows(func(tr tree) []string {
		s, _ := totals(tr.Packages)
		var file string
		for f, n := range tr.Survivors {
			if file == "" || n > tr.Survivors[file] || (n == tr.Survivors[file] && f < file) {
				file = f
			}
		}
		return []string{tr.Repo, num(tr.survivors()), num(len(tr.Survivors)), num(len(tr.TimedOut)),
			one(1000 * float64(tr.survivors()) / float64(s)), fmt.Sprintf("`%s` %d", file, tr.Survivors[file])}
	}))
	var top [][]string
	for _, tr := range trees {
		fs := slices.DeleteFunc(slices.Clone(tr.Functions), func(f fn) bool { return f.CRAP == nil })
		slices.SortStableFunc(fs, func(a, b fn) int { return cmp.Compare(*b.CRAP, *a.CRAP) })
		for _, f := range fs[:min(5, len(fs))] {
			top = append(top, []string{tr.Repo, "`" + short(f.Func) + "`", num(f.CC), one(*f.Cov) + "%", two(*f.CRAP)})
		}
	}
	section("Five highest CRAP scores per tree", []string{"Repo", "Function", "Complexity", "Coverage", "CRAP"}, top)
	compare(t, old, trees, section)
	local(t, work, trees, section)
	return b.String()
}

// short drops the host and owner of a module path.
func short(path string) string { return strings.TrimPrefix(path, "github.com/Hedronite/") }

// compare sets the trees beside the 2026-11 probe (its guard-neutral row, the
// one GO_TOPS.md §5.2 cites) and the 2026-11 native record, at caps 6, 8 and 10.
func compare(t *testing.T, old string, trees []tree, section func(string, []string, [][]string)) {
	t.Helper()
	var probe struct {
		Probe []struct {
			Repo      string  `json:"repo"`
			Functions int     `json:"functions"`
			Stmts     int     `json:"statements"`
			Cov       float64 `json:"stmt_cov_pct"`
			Caps      []int   `json:"caps"`
			Over      struct {
				Neutral []int `json:"neutral"`
			} `json:"functions_over_cap"`
		} `json:"probe"`
	}
	decode(t, filepath.Join(old, "2026-11-probe", "results.json"), &probe)
	var native struct {
		Repos []struct {
			Repo      string `json:"repo"`
			Functions []struct {
				CRAP float64 `json:"crap"`
			} `json:"functions"`
		} `json:"repos"`
	}
	decode(t, filepath.Join(old, "2026-11-crap", "results.json"), &native)
	header := []string{"Repo", "Record", "Functions", "Over cap 6", "Over cap 8", "Over cap 10", "Statements", "Coverage"}
	var rows [][]string
	type sum struct{ n, o6, o8, o10 int }
	var sp, sn, sm sum
	add := func(s *sum, n, o6, o8, o10 int) { s.n, s.o6, s.o8, s.o10 = s.n+n, s.o6+o6, s.o8+o8, s.o10+o10 }
	line := func(repo, record string, s sum, stmts, cov string) []string {
		return []string{repo, record, num(s.n), share(s.o6, s.n), share(s.o8, s.n), share(s.o10, s.n), stmts, cov}
	}
	names := []string{"go-tops", "simplex", "augur", "vigil", "cubit", "scry"}
	for _, name := range names {
		for _, p := range probe.Probe {
			if p.Repo != name {
				continue
			}
			at := func(c int) int { return p.Over.Neutral[slices.Index(p.Caps, c)] }
			s := sum{p.Functions, at(6), at(8), at(10)}
			add(&sp, s.n, s.o6, s.o8, s.o10)
			rows = append(rows, line(name, "2026-11 probe", s, num(p.Stmts), two(p.Cov)+"%"))
		}
		for _, r := range native.Repos {
			if r.Repo != name {
				continue
			}
			var fs []fn
			for _, f := range r.Functions {
				fs = append(fs, fn{CRAP: &f.CRAP})
			}
			s := sum{len(fs), over(fs, 6), over(fs, 8), over(fs, 10)}
			add(&sn, s.n, s.o6, s.o8, s.o10)
			rows = append(rows, line(name, "2026-11 native", s, "-", "-"))
		}
		for _, tr := range trees {
			if tr.Repo != name {
				continue
			}
			s := sum{len(tr.Functions), over(tr.Functions, 6), over(tr.Functions, 8), over(tr.Functions, 10)}
			add(&sm, s.n, s.o6, s.o8, s.o10)
			st, c := totals(tr.Packages)
			rows = append(rows, line(name, "2026-12 M6c", s, num(st), two(percent(c, st))+"%"))
		}
	}
	rows = append(rows,
		line("five repos", "2026-11 probe", sp, "-", "-"),
		line("five repos", "2026-11 native", sn, "-", "-"),
		line("four trees", "2026-12 M6c", sm, "-", "-"))
	section("Against the 2026-11 records", header, rows)
}

// local sets the deep run's figures (linux/amd64) beside a gate run of the
// same commit on the machine that ran run.sh, where it wrote local.json.
func local(t *testing.T, work string, trees []tree, section func(string, []string, [][]string)) {
	t.Helper()
	var rows [][]string
	for _, tr := range trees {
		path := filepath.Join(work, tr.Repo, "local.json")
		if _, err := os.Stat(path); err != nil {
			continue
		}
		var r report
		decode(t, path, &r)
		if r.Git.Head != tr.Commit {
			t.Fatalf("%s: the local report is of %s, not the pin", tr.Repo, r.Git.Head)
		}
		var crap struct {
			Functions []fn `json:"functions"`
		}
		var cover struct {
			Pct float64 `json:"statements_pct"`
		}
		r.details(t, "crap", &crap)
		r.details(t, "coverage", &cover)
		s, c := totals(tr.Packages)
		both := func(a, b int) string { return num(a) + " / " + num(b) }
		rows = append(rows, []string{tr.Repo,
			both(len(tr.Functions), len(crap.Functions)),
			both(notMeasured(tr.Functions), notMeasured(crap.Functions)),
			both(over(tr.Functions, 6), over(crap.Functions, 6)),
			both(over(tr.Functions, 8), over(crap.Functions, 8)),
			both(over(tr.Functions, 10), over(crap.Functions, 10)),
			two(percent(c, s)) + "% / " + two(cover.Pct) + "%"})
	}
	if len(rows) > 0 {
		section("Deep run against a local gate run (deep run / local)", []string{"Repo", "Functions", "Not measured", "Over cap 6", "Over cap 8", "Over cap 10", "Coverage"}, rows)
	}
}

func env(t *testing.T, key string) string {
	t.Helper()
	v := os.Getenv(key)
	if v == "" {
		t.Fatalf("%s is not set; run calibration/2026-12-m6/run.sh", key)
	}
	return v
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func decode(t *testing.T, path string, into any) {
	t.Helper()
	if err := json.Unmarshal(read(t, path), into); err != nil {
		t.Fatalf("%s: %v", strconv.Quote(filepath.Base(path)), err)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
