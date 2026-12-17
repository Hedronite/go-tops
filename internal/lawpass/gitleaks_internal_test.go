package lawpass

import (
	"fmt"
	"strings"
	"testing"
)

func TestCheckGitleaksExitCombinations(t *testing.T) {
	cases := []struct {
		exit, findings int
		ok             bool
		contains       string
	}{
		{0, 0, true, ""},
		{1, 1, true, ""},
		{0, 1, false, "exited 0"},
		{1, 0, false, "empty JSON array"},
		{2, 1, false, "exited 2"},
		{2, 0, false, "exited 2"},
		{0, -1, false, "exited 0"},
		{1, -1, false, "exited 1"},
		{-1, 0, false, "exited -1"},
	}
	for _, c := range cases {
		err := checkGitleaksExit(c.exit, c.findings)
		if c.ok && err != nil {
			t.Errorf("checkGitleaksExit(%d,%d) = %v, want nil", c.exit, c.findings, err)
		}
		if !c.ok && (err == nil || !strings.Contains(fmt.Sprint(err), c.contains)) {
			t.Errorf("checkGitleaksExit(%d,%d) = %v, want error containing %q", c.exit, c.findings, err, c.contains)
		}
	}
}

func TestDecodeStrictJSONBranches(t *testing.T) {
	var raw []any
	if err := decodeStrictJSON([]byte("[]"), &raw); err != nil {
		t.Fatalf("valid: %v", err)
	}
	if err := decodeStrictJSON([]byte("[] []"), &raw); err == nil || !strings.Contains(fmt.Sprint(err), "trailing JSON value") {
		t.Errorf("trailing value: %v", err)
	}
	if err := decodeStrictJSON([]byte("[] x"), &raw); err == nil || !strings.Contains(fmt.Sprint(err), "trailing data") {
		t.Errorf("trailing garbage: %v", err)
	}
	if err := decodeStrictJSON([]byte("{"), &raw); err == nil || !strings.Contains(fmt.Sprint(err), "not JSON") {
		t.Errorf("bad json: %v", err)
	}
}

func TestGitleaksStderrLineBranches(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", "no stderr"},
		{"  \n\t", "no stderr"},
		{"FTL stat /x: no such file or directory\nmore", "FTL stat /x: no such file or directory"},
		{strings.Repeat("a", 200), strings.Repeat("a", 200)},
		{strings.Repeat("a", 201), strings.Repeat("a", 200)},
	}
	for _, c := range cases {
		if got := gitleaksStderrLine([]byte(c.in)); got != c.want {
			t.Errorf("gitleaksStderrLine(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseGitleaksJSONSortsDeterministically(t *testing.T) {
	root := t.TempDir()
	doc := `[
 {"File":"` + "/ROOT/" + `z.go","StartLine":1,"RuleID":"b"},
 {"File":"` + "/ROOT/" + `m.go","StartLine":1,"RuleID":"x"},
 {"File":"` + "/ROOT/" + `m.go","StartLine":5,"RuleID":"x"},
 {"File":"` + "/ROOT/" + `a.go","StartLine":5,"RuleID":"x"},
 {"File":"` + "/ROOT/" + `a.go","StartLine":2,"RuleID":"a"},
 {"File":"` + "/ROOT/" + `a.go","StartLine":2,"RuleID":"z"}
]`
	doc = strings.ReplaceAll(doc, "/ROOT/", root+"/")
	got, err := ParseGitleaksJSON(root, []byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	want := []GitleaksFinding{
		{File: "a.go", StartLine: 2, RuleID: "a"},
		{File: "a.go", StartLine: 2, RuleID: "z"},
		{File: "a.go", StartLine: 5, RuleID: "x"},
		{File: "m.go", StartLine: 1, RuleID: "x"},
		{File: "m.go", StartLine: 5, RuleID: "x"},
		{File: "z.go", StartLine: 1, RuleID: "b"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("finding %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestInterpretGitleaksCleanAndLeakResults(t *testing.T) {
	root := t.TempDir()
	clean, err := interpretGitleaks(root, Output{ExitCode: 0, Stdout: []byte("[]\n")})
	if err != nil || len(clean.Findings) != 0 || len(clean.ByLaw) != 0 {
		t.Fatalf("clean = %+v, %v", clean, err)
	}
	leakDoc := `[{"File":"` + root + `/config.py","StartLine":1,"RuleID":"generic-api-key","Secret":"REDACTED"}]`
	leak, err := interpretGitleaks(root, Output{ExitCode: 1, Stdout: []byte(leakDoc)})
	if err != nil || len(leak.Findings) != 1 || leak.ByLaw[GitleaksLaw] != 1 {
		t.Fatalf("leak = %+v, %v", leak, err)
	}
	if _, err := interpretGitleaks(root, Output{ExitCode: 1, Stdout: nil, Stderr: []byte("FTL boom")}); err == nil || !strings.Contains(fmt.Sprint(err), "FTL boom") {
		t.Errorf("FTL error = %v", err)
	}
}
