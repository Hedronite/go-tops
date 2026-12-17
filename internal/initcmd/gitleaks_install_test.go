package initcmd

import (
	"strings"
	"testing"
)

// The drop-in workflow installs both pinned binaries, archive-checked against
// the lock hashes, before the gate runs.
func TestWorkflowInstallsThePinnedGitleaksBeforeTheGate(t *testing.T) {
	dir := newModule(t, "github.com/acme/demo", "1.26")
	if code, _, errs := run(opts(dir, "binary-cli")); code != ExitOK {
		t.Fatal(errs)
	}
	steps := workflowSteps(t, dir)
	install := indexOf2(steps, func(s step) bool { return strings.HasPrefix(s.Name, "install gitleaks") })
	gate := indexOf2(steps, func(s step) bool { return strings.Contains(s.Run, "gotops gate") })
	if install < 0 || gate < 0 || install > gate {
		t.Fatalf("the gitleaks install step (%d) must come before the gate (%d)", install, gate)
	}
	in := steps[install]
	for _, leg := range []string{"ubuntu", "macos", "floor"} {
		if got, want := ifRuns(t, in.If, "push", leg), leg != "floor"; got != want {
			t.Errorf("on push the %s leg installs gitleaks = %v, want %v (the floor leg builds and tests only)", leg, got, want)
		}
	}
	lock := asMap(t, decodeYAML(t, read(t, dir, "go-tops.lock")))
	bins, ok := lock["binaries"].([]any)
	if !ok || len(bins) < 2 {
		t.Fatalf("the lock has no gitleaks binary: %v", lock)
	}
	var bin map[string]any
	for _, raw := range bins {
		if m := asMap(t, raw); m["name"] == "gitleaks" {
			bin = m
		}
	}
	if bin == nil {
		t.Fatal("the lock has no gitleaks entry")
	}
	sums := asMap(t, bin["sha256"])
	for platform, want := range map[string]string{"linux_x64": "linux/amd64", "darwin_arm64": "darwin/arm64"} {
		hash, ok := sums[want].(string)
		if !ok {
			t.Fatalf("no %s hash in the lock", want)
		}
		if !strings.Contains(in.Run, platform) || !strings.Contains(in.Run, hash) {
			t.Errorf("the workflow does not pin %s to %s:\n%s", platform, hash, in.Run)
		}
	}
	if in.Env["VERSION"] != bin["version"] {
		t.Errorf("VERSION = %q, the lock pins %v", in.Env["VERSION"], bin["version"])
	}
	if am := asMap(t, bin["arch_map"]); am["amd64"] != "x64" {
		t.Errorf("arch_map = %v, want amd64: x64", am)
	}
}
