package report

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func sarifSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	raw, err := os.ReadFile("testdata/sarif-schema-2.1.0.json")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft4)
	if err := c.AddResource("mem:///sarif-schema-2.1.0.json", doc); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("mem:///sarif-schema-2.1.0.json")
	if err != nil {
		t.Fatal(err)
	}
	return sch
}

func validateSARIF(t *testing.T, out []byte) {
	t.Helper()
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if err := sarifSchema(t).Validate(inst); err != nil {
		t.Fatalf("SARIF schema: %v\n%s", err, out)
	}
}

func TestRenderSARIFValidatesAndLocatesFindings(t *testing.T) {
	r := exampleReport(t)
	r.ToolVersion = "1.2.3"
	for i := range r.Layers {
		if r.Layers[i].ID != "hygiene" {
			continue
		}
		r.Layers[i].Outcome = "fail"
		r.Layers[i].Reason = "one hygiene check failed"
		r.Layers[i].Details["tidy"] = map[string]any{"outcome": "fail", "message": "go.mod needs tidy"}
		r.Layers[i].Details["format"] = map[string]any{"outcome": "pass"}
	}
	for i := range r.Layers {
		if r.Layers[i].ID != "mutation" {
			continue
		}
		rows, ok := r.Layers[i].Details["survivors"].([]any)
		if !ok {
			t.Fatal("the example mutation details lost their survivors")
		}
		r.Layers[i].Details["survivors"] = append(rows,
			map[string]any{
				"key":  "internal/limits/parse.go:parseLimit:CONDITIONALS_BOUNDARY:" + strings.Repeat("a", 64),
				"file": "internal/limits/parse.go", "function": "parseLimit", "mutator": "CONDITIONALS_BOUNDARY",
				"line_hash": strings.Repeat("a", 64), "line": float64(41), "status": "LIVED", "explained": nil,
			},
			map[string]any{
				"key":  "internal/explained.go:explained:ARITHMETIC_BASE:" + strings.Repeat("b", 64),
				"file": "internal/explained.go", "function": "explained", "mutator": "ARITHMETIC_BASE",
				"line_hash": strings.Repeat("b", 64), "line": float64(99), "status": "LIVED", "explained": "ledger",
			},
		)
	}
	r.Laws.Results = append(r.Laws.Results,
		LawResult{ID: "G-12", Verdict: "held", Reason: "ledger", Reader: "tool"},
		LawResult{ID: "G-13", Verdict: "held", Reader: "tool"},
	)
	r.Layers = append(r.Layers,
		Layer{ID: "first", Tier: 1, Outcome: "fail", Details: map[string]any{"error": "boom-details"}},
		Layer{ID: "second", Tier: 1, Outcome: "fail"},
	)
	for i := range r.Layers {
		if r.Layers[i].ID == "hygiene" {
			r.Layers[i].Details["toolchain"] = map[string]any{"outcome": "tool-missing"}
		}
		if r.Layers[i].ID == "crap" {
			rows, ok := r.Layers[i].Details["violations"].([]any)
			if !ok {
				t.Fatal("the example CRAP details lost their violations")
			}
			r.Layers[i].Details["violations"] = append(rows,
				map[string]any{"func": "NoLine", "file": "internal/no-line.go", "cc": float64(11), "crap": 35.75, "cap": float64(10), "cov_pct": 50.25},
			)
		}
		if r.Layers[i].ID == "mutation" {
			rows, ok := r.Layers[i].Details["survivors"].([]any)
			if !ok {
				t.Fatal("the example mutation details lost their survivors")
			}
			r.Layers[i].Details["survivors"] = append(rows, "not-a-row")
		}
	}

	out, err := RenderSARIF(r)
	if err != nil {
		t.Fatal(err)
	}
	validateSARIF(t, out)

	var doc sarifLog
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Schema != SARIFSchema || doc.Version != "2.1.0" || len(doc.Runs) != 1 {
		t.Fatalf("document header = %q %q runs=%d", doc.Schema, doc.Version, len(doc.Runs))
	}
	run := doc.Runs[0]
	if run.Tool.Driver.Name != "gotops" || run.Tool.Driver.Version != "1.2.3" {
		t.Fatalf("driver = %+v", run.Tool.Driver)
	}
	rules := map[string]bool{}
	for _, rule := range run.Tool.Driver.Rules {
		rules[rule.ID] = true
	}
	for _, want := range []string{"layer/hygiene", "hygiene/tidy", "hygiene/toolchain", "layer/first", "layer/second", "crap", "mutation", "G-12", "G-13"} {
		if !rules[want] {
			t.Errorf("missing rule %q in %v", want, rules)
		}
	}
	var crap, mutation, hygiene, law *sarifResult
	for i := range run.Results {
		res := &run.Results[i]
		switch res.RuleID {
		case "crap":
			if len(res.Locations) > 0 && res.Locations[0].PhysicalLocation != nil && res.Locations[0].PhysicalLocation.ArtifactLocation.URI == "internal/spec/parse.go" {
				crap = res
			}
		case "mutation":
			mutation = res
		case "hygiene/tidy":
			hygiene = res
		case "G-12":
			law = res
		}
	}
	if crap == nil || crap.Locations[0].PhysicalLocation.Region == nil || crap.Locations[0].PhysicalLocation.Region.StartLine != 41 {
		t.Errorf("crap result has no source location: %+v", crap)
	}
	if mutation == nil || len(mutation.Locations) == 0 || mutation.Locations[0].PhysicalLocation == nil ||
		mutation.Locations[0].PhysicalLocation.Region == nil || mutation.Locations[0].PhysicalLocation.Region.StartLine != 41 ||
		mutation.Level != "error" {
		t.Errorf("mutation result = %+v", mutation)
	}
	if hygiene == nil || len(hygiene.Locations) == 0 || len(hygiene.Locations[0].LogicalLocations) == 0 || hygiene.Message.Text != "go.mod needs tidy" {
		t.Errorf("hygiene result = %+v", hygiene)
	}
	if law == nil || law.Level != "warning" || len(law.Locations) == 0 || len(law.Locations[0].LogicalLocations) == 0 {
		t.Errorf("held law level = %+v", law)
	}
	if law := foundResult(run.Results, "layer/first"); law == nil || law.Message.Text != "boom-details" || len(law.Locations[0].LogicalLocations) == 0 {
		t.Errorf("layer {error} message = %+v", law)
	}
	if law := foundResult(run.Results, "layer/second"); law == nil || law.Message.Text != "the second layer is fail" {
		t.Errorf("layer fallback message = %+v", law)
	}
	if law := foundResult(run.Results, "hygiene/toolchain"); law == nil || law.Message.Text != "the toolchain check is tool-missing" {
		t.Errorf("hygiene fallback message = %+v", law)
	}
	if law := foundResult(run.Results, "G-13"); law == nil || law.Message.Text != "G-13: held" {
		t.Errorf("held law without a reason = %+v", law)
	}
	if !strings.Contains(foundResult(run.Results, "crap").Message.Text, "35.7") {
		t.Errorf("crap message lost the decimal score: %+v", foundResult(run.Results, "crap"))
	}
	if res := resultForURI(run.Results, "internal/no-line.go"); res == nil || !strings.Contains(res.Message.Text, "35.75") {
		t.Errorf("crap message lost a precise decimal score: %+v", res)
	}
	if res := resultForURI(run.Results, "internal/no-line.go"); res == nil || len(res.Locations) != 1 || res.Locations[0].PhysicalLocation.Region != nil {
		t.Errorf("a path without a line got a region: %+v", res)
	}
	if resultForURI(run.Results, "internal/explained.go") != nil {
		t.Errorf("an explained survivor was reported as a finding")
	}
	if s, n := fileAndLine(":41"); s != ":41" || n != 0 {
		t.Errorf("fileAndLine(:41) = %q, %d", s, n)
	}
}

func resultForURI(results []sarifResult, uri string) *sarifResult {
	for i := range results {
		if len(results[i].Locations) > 0 && results[i].Locations[0].PhysicalLocation != nil &&
			results[i].Locations[0].PhysicalLocation.ArtifactLocation.URI == uri {
			return &results[i]
		}
	}
	return nil
}

func foundResult(results []sarifResult, id string) *sarifResult {
	for i := range results {
		if results[i].RuleID == id {
			return &results[i]
		}
	}
	return nil
}

func TestRenderSARIFPassingReportHasNoResults(t *testing.T) {
	r := Report{ToolVersion: "0.1.0", Layers: []Layer{{ID: "tests", Outcome: "pass"}}, Laws: Laws{Results: []LawResult{{ID: "G-02", Verdict: "allow"}}}}
	out, err := RenderSARIF(r)
	if err != nil {
		t.Fatal(err)
	}
	validateSARIF(t, out)
	var doc sarifLog
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Runs[0].Results) != 0 || len(doc.Runs[0].Tool.Driver.Rules) != 0 {
		t.Fatalf("a clean report produced findings: %+v", doc.Runs[0])
	}
}
