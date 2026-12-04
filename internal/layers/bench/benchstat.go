package bench

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// comparison is one benchmark's time per op as `benchstat -format=csv` reports
// it.
type comparison struct {
	pkg, name     string
	inBase, inRun bool
	significant   bool
	delta         float64 // percent, when significant
	samples       int     // the smaller side's, when both sides have it
}

func (c comparison) id() string { return c.pkg + ":" + c.name }

// row is a compared benchmark's entry in the report. An insignificant
// difference has no delta.
func (c comparison) row() map[string]any {
	row := map[string]any{"package": c.pkg, "benchmark": c.name, "samples": c.samples, "delta_pct": nil}
	if c.significant {
		row["delta_pct"] = c.delta
	}
	return row
}

// judge says what is wrong with one benchmark, and whether it is a regression.
// A benchmark the baseline does not have is new, and not judged.
func (c comparison) judge(limit float64) (problem string, regressed bool) {
	switch {
	case !c.inBase:
		return "", false
	case !c.inRun:
		return c.id() + ": in the baseline and not measured by this run (a baseline from another CPU or package compares nothing)", false
	case c.samples < minSamples:
		return fmt.Sprintf("%s: %d samples on one side, too few to judge (at least %d)", c.id(), c.samples, minSamples), false
	case c.significant && c.delta > limit:
		return fmt.Sprintf("%s: time per op rose %.2f%%, above %g%%", c.id(), c.delta, limit), true
	}
	return "", false
}

// parser reads benchstat's CSV: one table per unit and configuration, each
// headed by the files it holds and then by its unit.
type parser struct {
	baseline string
	pkg      string
	files    []string // the files of the current table, in column order
	timed    bool     // the current table is time per op
	rows     []comparison
}

// parse returns the time-per-op rows of benchstat's CSV output. baseline is the
// file name benchstat was given first.
func parse(out []byte, baseline string) ([]comparison, error) {
	r := csv.NewReader(bytes.NewReader(out))
	r.FieldsPerRecord, r.LazyQuotes = -1, true
	p := &parser{baseline: baseline}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return p.rows, nil
		}
		if err != nil {
			return nil, err
		}
		if err := p.record(rec); err != nil {
			return nil, err
		}
	}
}

// record applies one record: a configuration line, a table header or a row.
func (p *parser) record(rec []string) error {
	switch {
	case len(rec) == 1:
		if pkg, ok := strings.CutPrefix(rec[0], "pkg: "); ok {
			p.pkg = pkg
		}
	case rec[0] == "":
		p.header(rec)
	case p.timed && rec[0] != "geomean":
		return p.row(rec)
	}
	return nil
}

// header applies one of a table's two header records: the file names, or the
// unit, which is followed by "CI".
func (p *parser) header(rec []string) {
	if len(rec) > 2 && rec[2] == "CI" {
		p.timed = rec[1] == "sec/op"
		return
	}
	p.files, p.timed = nil, false
	for _, f := range rec {
		if f != "" {
			p.files = append(p.files, f)
		}
	}
}

// row reads one benchmark of the current time-per-op table. Each file has two
// columns, its value and its interval; two files are followed by the change
// and its p-value.
func (p *parser) row(rec []string) error {
	c := comparison{pkg: p.pkg, name: rec[0]}
	filled := func(i int) bool { return i < len(rec) && rec[i] != "" }
	switch len(p.files) {
	case 1:
		c.inBase = p.files[0] == p.baseline && filled(1)
		c.inRun = p.files[0] != p.baseline && filled(1)
	case 2:
		c.inBase, c.inRun = filled(1), filled(3)
	default:
		return fmt.Errorf("a table of %d files", len(p.files))
	}
	if c.inBase && c.inRun {
		if err := c.change(rec); err != nil {
			return fmt.Errorf("%s: %w", c.id(), err)
		}
	}
	p.rows = append(p.rows, c)
	return nil
}

var samplesRE = regexp.MustCompile(`\bn=(\d+)(?:\+(\d+))?`)

// change reads the "vs base" and "P" columns: "~" for no significant
// difference, else "+12.34%", and "p=0.000 n=10" or "p=0.545 n=10+1".
func (c *comparison) change(rec []string) error {
	if len(rec) < 7 {
		return errors.New("no change and p-value columns")
	}
	m := samplesRE.FindStringSubmatch(rec[6])
	if m == nil {
		return fmt.Errorf("no sample count in %q", rec[6])
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return err
	}
	c.samples = n
	if m[2] != "" {
		other, err := strconv.Atoi(m[2])
		if err != nil {
			return err
		}
		c.samples = min(n, other)
	}
	if rec[5] == "~" {
		return nil
	}
	c.delta, err = strconv.ParseFloat(strings.TrimSuffix(rec[5], "%"), 64)
	c.significant = err == nil
	return err
}
