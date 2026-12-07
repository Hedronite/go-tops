package gobuild

import "testing"

func TestDefaultContextUsesTheBuild(t *testing.T) {
	b := Build{GOOS: "linux", GOARCH: "arm64", Tags: []string{"x"}, CGOEnabled: true}
	c := b.DefaultContext()
	if c.GOOS != "linux" || c.GOARCH != "arm64" || !c.CgoEnabled || len(c.BuildTags) != 1 || c.BuildTags[0] != "x" {
		t.Fatalf("DefaultContext = %+v", c)
	}
	empty := Build{}.DefaultContext()
	if empty.GOOS == "" || empty.GOARCH == "" {
		t.Fatalf("empty build lost the host platform: %+v", empty)
	}
}
