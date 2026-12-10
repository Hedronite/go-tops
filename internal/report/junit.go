package report

import (
	"encoding/xml"
	"fmt"
)

type junitTestsuites struct {
	XMLName  xml.Name     `xml:"testsuites"`
	Name     string       `xml:"name,attr"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Skipped  int          `xml:"skipped,attr"`
	Time     string       `xml:"time,attr"`
	Suites   []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Skipped  int         `xml:"skipped,attr"`
	Time     string      `xml:"time,attr"`
	Cases    []junitCase `xml:"testcase"`
}

type junitCase struct {
	Classname string        `xml:"classname,attr"`
	Name      string        `xml:"name,attr"`
	Time      string        `xml:"time,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
	Skipped   *junitSkipped `xml:"skipped,omitempty"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Body    string `xml:",chardata"`
}

type junitSkipped struct {
	Message string `xml:"message,attr"`
}

// RenderJUnit renders the report as JUnit XML (§12.1): one testsuite per layer
// and one per law result. A failed layer or a refused law is a failure, a
// skipped layer or a not-evaluated law is a skipped testcase with its reason,
// and a pass is a bare testcase. The document time comes from the report.
func RenderJUnit(r Report) ([]byte, error) {
	doc := junitTestsuites{
		Name: "gotops",
		Time: seconds(r.DurationMS),
	}
	for _, l := range r.Layers {
		s := layerSuite(l)
		doc.Suites = append(doc.Suites, s)
		doc.Tests++
		doc.Failures += s.Failures
		doc.Skipped += s.Skipped
	}
	for _, lr := range r.Laws.Results {
		s := lawSuite(lr)
		doc.Suites = append(doc.Suites, s)
		doc.Tests++
		doc.Failures += s.Failures
		doc.Skipped += s.Skipped
	}
	b, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("report: junit: %w", err)
	}
	out := append([]byte(xml.Header), b...)
	return append(out, '\n'), nil
}

func layerSuite(l Layer) junitSuite {
	s := junitSuite{Name: "layer/" + l.ID, Tests: 1, Time: "0.000"}
	c := junitCase{Classname: "gotops/layer", Name: l.ID, Time: "0.000"}
	switch {
	case layerFails(l.Outcome):
		msg := layerMessage(l)
		c.Failure = &junitFailure{Message: msg, Body: msg}
		s.Failures = 1
	case l.Outcome == "skip":
		c.Skipped = &junitSkipped{Message: l.Reason}
		s.Skipped = 1
	}
	s.Cases = []junitCase{c}
	return s
}

func lawSuite(lr LawResult) junitSuite {
	s := junitSuite{Name: "law/" + lr.ID, Tests: 1, Time: "0.000"}
	c := junitCase{Classname: "gotops/law", Name: lr.ID, Time: "0.000"}
	switch lr.Verdict {
	case "refuse":
		msg := lr.ID + " refused"
		if lr.Reason != "" {
			msg += ": " + lr.Reason
		}
		c.Failure = &junitFailure{Message: msg, Body: msg}
		s.Failures = 1
	case "not-evaluated":
		msg := lr.Reason
		if msg == "" {
			msg = "not evaluated"
		}
		c.Skipped = &junitSkipped{Message: msg}
		s.Skipped = 1
	}
	s.Cases = []junitCase{c}
	return s
}

func seconds(ms int64) string {
	return fmt.Sprintf("%.3f", float64(max(ms, 0))/1000)
}
