package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// SARIFSchema is the official SARIF 2.1.0 schema URI. The renderer states it
// in every document and the tests validate against the schema kept in
// internal/report/testdata.
const SARIFSchema = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version,omitempty"`
	InformationURI string      `json:"informationUri,omitempty"`
	Rules          []sarifRule `json:"rules,omitempty"`
}

type sarifRule struct {
	ID                   string       `json:"id"`
	Name                 string       `json:"name,omitempty"`
	ShortDescription     sarifMessage `json:"shortDescription"`
	DefaultConfiguration sarifConfig  `json:"defaultConfiguration"`
}

type sarifConfig struct {
	Level string `json:"level"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations,omitempty"`
}

type sarifLocation struct {
	PhysicalLocation *sarifPhysicalLocation `json:"physicalLocation,omitempty"`
	LogicalLocations []sarifLogicalLocation `json:"logicalLocations,omitempty"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           *sarifRegion          `json:"region,omitempty"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

type sarifLogicalLocation struct {
	Name string `json:"name"`
}

type sarifAdd func(ruleID, level, text, file string, line int, logical string)

// RenderSARIF renders the report as a SARIF 2.1.0 document (§12.1). A failed
// layer is an error result; each hygiene check that failed, each CRAP
// violation, each unexplained mutation survivor and each refused or held law
// is its own result. A result with a source location carries it; a module-level
// result carries a logical location instead of a fabricated line.
func RenderSARIF(r Report) ([]byte, error) {
	doc := sarifLog{
		Schema:  SARIFSchema,
		Version: "2.1.0",
		Runs: []sarifRun{{
			Tool: sarifTool{Driver: sarifDriver{
				Name:           "gotops",
				Version:        r.ToolVersion,
				InformationURI: "https://github.com/Hedronite/go-tops",
			}},
			Results: []sarifResult{},
		}},
	}
	run := &doc.Runs[0]
	rules := map[string]sarifRule{}

	add := sarifAdd(func(ruleID, level, text, file string, line int, logical string) {
		if _, ok := rules[ruleID]; !ok {
			rules[ruleID] = sarifRule{
				ID:                   ruleID,
				Name:                 ruleID,
				ShortDescription:     sarifMessage{Text: ruleID},
				DefaultConfiguration: sarifConfig{Level: level},
			}
		}
		res := sarifResult{RuleID: ruleID, Level: level, Message: sarifMessage{Text: text}}
		switch {
		case file != "":
			loc := sarifLocation{PhysicalLocation: &sarifPhysicalLocation{ArtifactLocation: sarifArtifactLocation{URI: file}}}
			if line > 0 {
				loc.PhysicalLocation.Region = &sarifRegion{StartLine: line}
			}
			res.Locations = []sarifLocation{loc}
		case logical != "":
			res.Locations = []sarifLocation{{LogicalLocations: []sarifLogicalLocation{{Name: logical}}}}
		}
		run.Results = append(run.Results, res)
	})
	addLayerResults(r.Layers, add)
	addLawResults(r.Laws.Results, add)

	ids := make([]string, 0, len(rules))
	for id := range rules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		run.Tool.Driver.Rules = append(run.Tool.Driver.Rules, rules[id])
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("report: sarif: %w", err)
	}
	return append(b, '\n'), nil
}

func addLayerResults(layers []Layer, add sarifAdd) {
	for _, l := range layers {
		if layerFails(l.Outcome) {
			add("layer/"+l.ID, "error", layerMessage(l), "", 0, "layer/"+l.ID)
		}
		switch l.ID {
		case "hygiene":
			addHygieneResults(l, add)
		case "crap":
			addCrapResults(l, add)
		case "mutation":
			addMutationResults(l, add)
		}
	}
}

func addLawResults(results []LawResult, add sarifAdd) {
	for _, lr := range results {
		level := ""
		switch lr.Verdict {
		case "refuse":
			level = "error"
		case "held":
			level = "warning"
		}
		if level == "" {
			continue
		}
		text := lr.ID + ": " + lr.Verdict
		if lr.Reason != "" {
			text += ": " + lr.Reason
		}
		add(lr.ID, level, text, "", 0, "laws/"+lr.ID)
	}
}

// layerMessage is the reason a failed layer reports, then its {error}, then a
// sentence naming the outcome.
func layerMessage(l Layer) string {
	if l.Reason != "" {
		return l.Reason
	}
	if msg := layerError(l); msg != "" {
		return msg
	}
	return fmt.Sprintf("the %s layer is %s", l.ID, l.Outcome)
}

func layerFails(outcome string) bool {
	switch outcome {
	case "fail", "not-run", "not-reached", "tool-missing":
		return true
	}
	return false
}

func addHygieneResults(l Layer, add sarifAdd) {
	keys := make([]string, 0, len(l.Details))
	for k := range l.Details {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		check, ok := l.Details[k].(map[string]any)
		if !ok {
			continue
		}
		outcome := stringValue(check["outcome"])
		if outcome != "fail" && outcome != "tool-missing" {
			continue
		}
		msg := stringValue(check["message"])
		if msg == "" {
			msg = fmt.Sprintf("the %s check is %s", k, outcome)
		}
		add("hygiene/"+k, "error", msg, "", 0, "hygiene/"+k)
	}
}

func addCrapResults(l Layer, add sarifAdd) {
	for _, item := range sliceValue(l.Details["violations"]) {
		fn, ok := item.(map[string]any)
		if !ok {
			continue
		}
		file, line := fileAndLine(stringValue(fn["file"]))
		msg := fmt.Sprintf("%s has CRAP %s over cap %s (complexity %s, coverage %s)",
			stringValue(fn["func"]), valueText(fn["crap"]), valueText(fn["cap"]), valueText(fn["cc"]), valueText(fn["cov_pct"]))
		add("crap", "error", msg, file, line, "")
	}
}

func addMutationResults(l Layer, add sarifAdd) {
	for _, item := range sliceValue(l.Details["survivors"]) {
		s, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if s["explained"] != nil {
			continue
		}
		file := strings.TrimPrefix(stringValue(s["file"]), "./")
		line := intValue(s["line"])
		msg := fmt.Sprintf("%s survived %s (%s)", stringValue(s["function"]), stringValue(s["mutator"]), stringValue(s["status"]))
		add("mutation", "error", msg, file, line, "")
	}
}

func stringValue(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func sliceValue(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func intValue(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	}
	return 0
}

func valueText(v any) string {
	switch n := v.(type) {
	case nil:
		return "null"
	case float64:
		return strconv.FormatFloat(n, 'f', -1, 64)
	case int:
		return strconv.Itoa(n)
	}
	return fmt.Sprint(v)
}

// fileAndLine splits a report path that carries a trailing :line, as the CRAP
// details do in the protocol example. A path without one keeps line 0.
func fileAndLine(s string) (string, int) {
	s = strings.TrimPrefix(s, "./")
	if i := strings.LastIndexByte(s, ':'); i > 0 {
		if n, err := strconv.Atoi(s[i+1:]); err == nil {
			return s[:i], n
		}
	}
	return s, 0
}
