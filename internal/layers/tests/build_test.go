package tests

import (
	"context"
	"testing"

	"github.com/Hedronite/go-tops/internal/gate"
)

func TestRunRecordsTheResolvedBuild(t *testing.T) {
	env, _ := newEnv(t, answer(goodStream()))
	if r := (Tests{}).Run(context.Background(), env); r.Outcome != gate.Pass {
		t.Fatalf("run = %+v", r)
	}
	if env.Build.GOOS == "" || env.Build.GOARCH == "" {
		t.Fatalf("build not recorded: %+v", env.Build)
	}
}
