package lawpass

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// GitleaksLaw is the catalog law judged by the pinned gitleaks secrets
// scanner (GO_TOPS.md §8.2, §10). G7 activation hook: add "G-36" to
// lawpass.toolLawIDs and laws.liveReaders and to the launch profiles when
// protocol 1.1.0 freezes it. Run already invokes gitleaks on every law pass,
// maps each leak to G-36, and keeps only module-relative File, StartLine and
// RuleID: Match and Secret fields of the scanner report are never retained,
// logged or returned. There is no blanket testdata/ exclusion; the committed
// G-36 fixture is clean and negative leaks are synthesized only at runtime.
const GitleaksLaw = "G-36"

// GitleaksFinding is the redacted projection of one gitleaks finding. The
// scanner report also carries Match, Secret, Entropy and author data; none of
// it is kept here (V020-R4).
type GitleaksFinding struct {
	File      string
	StartLine int
	RuleID    string
}

// GitleaksResult is the result of one gitleaks scan.
type GitleaksResult struct {
	Findings []GitleaksFinding
	ByLaw    map[string]int
}

// RunGitleaks runs the pinned gitleaks binary over root:
//
//	gitleaks dir --no-banner --redact --report-format json --report-path - <root>
//
// It enforces that root is a directory, parses stdout JSON strictly, and
// distinguishes a valid leak array on exit 1 from empty or invalid JSON and
// fatal tool errors (FTL) on stderr. Findings are mapped to G-36 and contain
// only module-relative File, StartLine and RuleID.
func RunGitleaks(ctx context.Context, root string, exec Executor, tools Tools) (GitleaksResult, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return GitleaksResult{}, fmt.Errorf("gitleaks root %s: %w", root, err)
	}
	if err := requireDir(abs); err != nil {
		return GitleaksResult{}, err
	}
	argv, err := tools.Resolve(ctx, "gitleaks")
	if err != nil {
		return GitleaksResult{}, fmt.Errorf("gitleaks: %w", err)
	}
	args := append(append([]string{}, argv...), "dir", "--no-banner", "--redact",
		"--report-format", "json", "--report-path", "-", abs)
	out, err := exec.Run(ctx, abs, args)
	if err != nil {
		return GitleaksResult{}, fmt.Errorf("run gitleaks: %w", err)
	}
	return interpretGitleaks(abs, out)
}

func requireDir(root string) error {
	st, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("gitleaks root %s: %w", root, err)
	}
	if !st.IsDir() {
		return fmt.Errorf("gitleaks root %s is not a directory", root)
	}
	return nil
}

func interpretGitleaks(root string, out Output) (GitleaksResult, error) {
	findings, perr := ParseGitleaksJSON(root, out.Stdout)
	if perr != nil {
		return GitleaksResult{}, fmt.Errorf("gitleaks exited %d without a valid JSON report: %w (%s)",
			out.ExitCode, perr, gitleaksStderrLine(out.Stderr))
	}
	if err := checkGitleaksExit(out.ExitCode, len(findings)); err != nil {
		return GitleaksResult{}, err
	}
	res := GitleaksResult{Findings: findings, ByLaw: map[string]int{}}
	if len(findings) > 0 {
		res.ByLaw[GitleaksLaw] = len(findings)
	}
	return res, nil
}

func checkGitleaksExit(exit, findings int) error {
	switch {
	case exit == 0 && findings == 0:
		return nil
	case exit == 1 && findings > 0:
		return nil
	}
	if exit == 0 {
		return fmt.Errorf("gitleaks exited 0 but reported %d findings", findings)
	}
	if exit == 1 {
		return fmt.Errorf("gitleaks exited 1 with an empty JSON array (fatal tool error?)")
	}
	return fmt.Errorf("gitleaks exited %d with %d findings", exit, findings)
}

// ParseGitleaksJSON parses gitleaks' JSON report strictly: the top-level value
// must be a JSON array of objects carrying non-empty File, positive StartLine
// and non-empty RuleID. Only those three fields are kept and File is made
// module-relative. Unknown keys (Match, Secret, ...) are ignored and never
// copied into the result.
func ParseGitleaksJSON(root string, doc []byte) ([]GitleaksFinding, error) {
	trim := bytes.TrimSpace(doc)
	if len(trim) == 0 {
		return nil, errors.New("empty stdout")
	}
	if trim[0] != '[' {
		return nil, errors.New("stdout is not a JSON array")
	}
	var raw []json.RawMessage
	if err := decodeStrictJSON(trim, &raw); err != nil {
		return nil, err
	}
	findings := make([]GitleaksFinding, 0, len(raw))
	for i, elem := range raw {
		f, err := decodeGitleaksFinding(root, elem)
		if err != nil {
			return nil, fmt.Errorf("finding %d: %w", i, err)
		}
		findings = append(findings, f)
	}
	slices.SortFunc(findings, func(a, b GitleaksFinding) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartLine, b.StartLine), strings.Compare(a.RuleID, b.RuleID))
	})
	return findings, nil
}

func decodeStrictJSON(doc []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(doc))
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("not JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("trailing JSON value")
		}
		return fmt.Errorf("trailing data: %w", err)
	}
	return nil
}

type gitleaksWire struct {
	File      string `json:"File"`
	StartLine int    `json:"StartLine"`
	RuleID    string `json:"RuleID"`
}

func decodeGitleaksFinding(root string, elem json.RawMessage) (GitleaksFinding, error) {
	var w gitleaksWire
	if err := json.Unmarshal(elem, &w); err != nil {
		return GitleaksFinding{}, fmt.Errorf("not a finding object: %w", err)
	}
	if w.File == "" || w.StartLine < 1 || w.RuleID == "" {
		return GitleaksFinding{}, errors.New("missing File, StartLine or RuleID")
	}
	return GitleaksFinding{
		File:      moduleRel(root, w.File),
		StartLine: w.StartLine,
		RuleID:    w.RuleID,
	}, nil
}

func gitleaksStderrLine(stderr []byte) string {
	s := strings.TrimSpace(string(stderr))
	if s == "" {
		return "no stderr"
	}
	line, _, _ := strings.Cut(s, "\n")
	return line[:min(len(line), 200)]
}

func gitleaksIssues(findings []GitleaksFinding) []LintIssue {
	out := make([]LintIssue, 0, len(findings))
	for _, f := range findings {
		out = append(out, LintIssue{
			FromLinter: "gitleaks",
			Text:       f.RuleID,
			Pos:        Pos{Filename: f.File, Line: f.StartLine},
		})
	}
	return out
}
