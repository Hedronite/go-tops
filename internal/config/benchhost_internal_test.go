package config

import (
	"os"
	"testing"
)

// The semantic rule refuses a machine name even when it passes the schema.
func TestBenchHostRuleRejectsTheMachineName(t *testing.T) {
	name, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	c := &checker{cfg: &Config{}}
	c.cfg.Layers.Bench.Host = name
	if err := c.benchHost(); err != nil {
		t.Fatal(err)
	}
	if len(c.issues) != 1 || c.issues[0].Rule != "bench-host" {
		t.Fatalf("issues = %+v, want one bench-host", c.issues)
	}
	c.issues = nil
	c.cfg.Layers.Bench.Host = "bench-linux-16c"
	if err := c.benchHost(); err != nil || len(c.issues) != 0 {
		t.Fatalf("role label refused: %+v", c.issues)
	}
}
