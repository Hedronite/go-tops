package config_test

import (
	"os"
	"testing"
)

// layers.bench.host is a role label; this machine's host name is refused (§7).
func TestBenchHostRejectsTheMachineName(t *testing.T) {
	name, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	d := baseDoc(t)
	setPath(d, "layers.bench.host", name)
	res := check(t, writeModule(t, d, nil))
	if len(res.Issues) == 0 || res.Issues[0].Pointer != "/layers/bench/host" {
		t.Fatalf("machine host name was not refused: %+v", res.Issues)
	}
}
