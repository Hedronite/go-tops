package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// The protocol version is stated in several places and must be one value: the
// header line of GO_TOPS.md, the "Protocol version" row of its section 2 table,
// and the protocol constant of each schema that has one (core.schema.json
// holds shared definitions and has none).
var (
	headerVersionRe = regexp.MustCompile(`^\*\*Spec status:\*\*\s+(\S+)`)
	protocolRowRe   = regexp.MustCompile(`^\|\s*Protocol version\s*\|\s*\*\*([^*]+)\*\*`)
	versionSchemas  = []string{"schema/go-tops.schema.json", "schema/gate-report.schema.json", "schema/lock.schema.json"}
	protocolLineRe  = regexp.MustCompile(`^\s*protocol:\s*"?([0-9]+\.[0-9]+\.[0-9]+)"?\s*(?:#.*)?$`)
)

type versionSource struct {
	Where, Version string
}

func checkVersion(r *repo) checkResult {
	res := checkResult{}
	add := func(file string, line int, format string, a ...any) {
		res.Findings = append(res.Findings, finding{file, line, fmt.Sprintf(format, a...)})
	}
	var srcs []versionSource
	f, ok := r.byRel[catalogFile]
	if !ok {
		add(catalogFile, 0, "not found")
		return res
	}
	for i, line := range f.Lines {
		if f.InFence[i] {
			continue
		}
		if m := headerVersionRe.FindStringSubmatch(line); m != nil {
			srcs = append(srcs, versionSource{fmt.Sprintf("%s:%d header", f.Rel, i+1), m[1]})
		}
		if m := protocolRowRe.FindStringSubmatch(line); m != nil {
			srcs = append(srcs, versionSource{fmt.Sprintf("%s:%d section 2 row", f.Rel, i+1), m[1]})
		}
	}
	if len(srcs) != 2 {
		add(catalogFile, 0, "want one header version line and one section 2 Protocol version row, found %d version statements", len(srcs))
	}
	for _, s := range versionSchemas {
		data, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(s)))
		if err != nil {
			add(s, 0, "not found: the protocol constant lives here")
			continue
		}
		var sch struct {
			Properties struct {
				Protocol struct {
					Const string `json:"const"`
				} `json:"protocol"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(data, &sch); err != nil || sch.Properties.Protocol.Const == "" {
			add(s, 0, "no properties.protocol.const")
			continue
		}
		srcs = append(srcs, versionSource{s + " protocol const", sch.Properties.Protocol.Const})
	}
	srcs = append(srcs, profileProtocolSources(r, add)...)
	for _, s := range srcs[1:] {
		if s.Version != srcs[0].Version {
			add(catalogFile, 0, "%s says %q but %s says %q", s.Where, s.Version, srcs[0].Where, srcs[0].Version)
		}
	}
	if len(srcs) > 0 {
		res.Summary = fmt.Sprintf("protocol %s in %d places", srcs[0].Version, len(srcs))
	}
	return res
}

// profileProtocolSources reads the protocol constant of the class profiles and
// the kit's own config and lock, when those files are present. A protocol
// change must bump them with the schemas, and docs CI then fails on a stale one.
func profileProtocolSources(r *repo, add func(string, int, string, ...any)) []versionSource {
	var rels []string
	profiles, err := filepath.Glob(filepath.Join(r.Root, "profiles", "*.yaml"))
	if err == nil {
		sort.Strings(profiles)
		for _, p := range profiles {
			rel, rerr := filepath.Rel(r.Root, p)
			if rerr == nil {
				rels = append(rels, filepath.ToSlash(rel))
			}
		}
	}
	for _, rel := range []string{"go-tops.yaml", "go-tops.lock"} {
		if _, err := os.Stat(filepath.Join(r.Root, rel)); err == nil {
			rels = append(rels, rel)
		}
	}
	var out []versionSource
	for _, rel := range rels {
		data, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		ver := ""
		for _, line := range regexp.MustCompile(`\r?\n`).Split(string(data), -1) {
			if m := protocolLineRe.FindStringSubmatch(line); m != nil {
				ver = m[1]
				break
			}
		}
		if ver == "" {
			add(rel, 0, "no protocol field")
			continue
		}
		out = append(out, versionSource{rel + " protocol", ver})
	}
	return out
}
