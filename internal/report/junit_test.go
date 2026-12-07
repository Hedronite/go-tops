package report

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestRenderJUnitPerLayerAndLaw(t *testing.T) {
	r := exampleReport(t)
	r.DurationMS = 1500
	r.Layers = append(r.Layers, Layer{ID: "fuzz", Tier: 2, Outcome: "skip", Reason: "no fuzz target"})
	r.Laws.Results = []LawResult{
		{ID: "G-02", Verdict: "allow", Reader: "tool"},
		{ID: "G-12", Verdict: "refuse", Reason: "two findings", Reader: "tool"},
		{ID: "G-13", Verdict: "refuse", Reader: "tool"},
		{ID: "G-41", Verdict: "not-evaluated", Reason: "no_reader", Reader: "attested"},
	}
	r.Layers = append(r.Layers,
		Layer{ID: "first", Tier: 1, Outcome: "fail", Details: map[string]any{"error": "boom-details"}},
		Layer{ID: "second", Tier: 1, Outcome: "fail"},
	)

	out, err := RenderJUnit(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(out), xml.Header) {
		t.Fatal("missing XML header")
	}
	var doc junitTestsuites
	if err := xml.Unmarshal(out, &doc); err != nil {
		t.Fatalf("invalid XML: %v\n%s", err, out)
	}
	if doc.Name != "gotops" || doc.Time != "1.500" {
		t.Fatalf("root = %+v", doc)
	}
	if doc.Tests != len(r.Layers)+len(r.Laws.Results) {
		t.Fatalf("tests = %d, want %d", doc.Tests, len(r.Layers)+len(r.Laws.Results))
	}
	suites := map[string]junitSuite{}
	for _, s := range doc.Suites {
		suites[s.Name] = s
	}
	if s := suites["layer/crap"]; s.Failures != 1 || len(s.Cases) != 1 || s.Cases[0].Failure == nil {
		t.Fatalf("crap suite = %+v", s)
	}
	if s := suites["layer/fuzz"]; s.Skipped != 1 || s.Cases[0].Skipped == nil || s.Cases[0].Skipped.Message != "no fuzz target" {
		t.Fatalf("skipped suite = %+v", s)
	}
	if s := suites["law/G-12"]; s.Failures != 1 || !strings.Contains(s.Cases[0].Failure.Message, "two findings") {
		t.Fatalf("refused law suite = %+v", s)
	}
	if s := suites["law/G-41"]; s.Skipped != 1 || s.Cases[0].Skipped.Message != "no_reader" {
		t.Fatalf("not-evaluated suite = %+v", s)
	}
	if s := suites["law/G-13"]; s.Failures != 1 || s.Cases[0].Failure.Message != "G-13 refused" {
		t.Fatalf("refused law without a reason = %+v", s)
	}
	if s := suites["layer/first"]; s.Cases[0].Failure.Message != "boom-details" {
		t.Fatalf("layer {error} message = %+v", s)
	}
	if s := suites["layer/second"]; s.Cases[0].Failure.Message != "the second layer is fail" {
		t.Fatalf("layer fallback message = %+v", s)
	}
	if s := suites["law/G-02"]; s.Failures != 0 || s.Skipped != 0 || s.Cases[0].Failure != nil || s.Cases[0].Skipped != nil {
		t.Fatalf("allowed law suite = %+v", s)
	}
	if doc.Failures != 5 || doc.Skipped != 2 {
		t.Fatalf("counts failures=%d skipped=%d", doc.Failures, doc.Skipped)
	}
}

func TestRenderJUnitNegativeDurationClampsToZero(t *testing.T) {
	out, err := RenderJUnit(Report{DurationMS: -1})
	if err != nil {
		t.Fatal(err)
	}
	var doc junitTestsuites
	if err := xml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Time != "0.000" {
		t.Fatalf("time = %q", doc.Time)
	}
}
