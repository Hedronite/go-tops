package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Hedronite/go-tops/internal/cli"
	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/layers/mutation"
	"github.com/Hedronite/go-tops/internal/mutate"
)

func init() {
	cli.Register(cli.Command{
		Name:    "mutation-shard",
		Summary: "run the tier 2 mutation over one shard of the module (--shard I/N)",
		Run:     runMutationShard,
	})
}

const mutationShardUsage = `usage: gotops mutation-shard --shard I/N

Runs the tier 2 whole-module mutation over the files of shard I of N and writes
.go-tops/mutation-shard-I-of-N.json, which holds no verdict. The assignment is a
function of the tree and N (GO_TOPS.md §6.4). gate --max-tier 2
--mutation-shards DIR reads the results. With the mutation gate off it runs no
mutant, writes no result and says why.
Exit codes:
  0  the shard ran, or the mutation gate is off
  1  it could not
  2  usage error or invalid configuration
  3  environment error
`

// parseShard reads "I/N".
func parseShard(args []string) (i, n int, err error) {
	set := flag.NewFlagSet("mutation-shard", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	shard := set.String("shard", "", "")
	if err := set.Parse(args); err != nil {
		return 0, 0, err
	}
	// Without a "/" the right side is empty, which is no number.
	left, right, _ := strings.Cut(*shard, "/")
	i, ierr := strconv.Atoi(left)
	n, nerr := strconv.Atoi(right)
	if set.NArg() > 0 || errors.Join(ierr, nerr) != nil || i < 1 || i > n {
		return 0, 0, errors.New("give --shard I/N with 1 <= I <= N")
	}
	return i, n, nil
}

// shardConfig is the configuration of the module in dir, or the exit code of a
// run that cannot read it, which it has said.
func shardConfig(ctx context.Context, env cli.Env, dir string) (gate.Config, int) {
	cfg, err := loadGateConfig(ctx, dir)
	if err == nil {
		return cfg, 0
	}
	env.Stderr.Printf("gotops mutation-shard: %v\n", err)
	if _, ok := errors.AsType[*gate.EnvError](err); ok {
		return cfg, cli.ExitEnvironment
	}
	return cfg, cli.ExitUsage
}

func runMutationShard(env cli.Env, args []string) int {
	i, n, err := parseShard(args)
	if err != nil {
		return usageError(env, "mutation-shard", mutationShardUsage, err)
	}
	ctx, stop := signalContext()
	defer stop()
	dir, err := os.Getwd()
	if err != nil {
		env.Stderr.Printf("gotops mutation-shard: %v\n", err)
		return cli.ExitEnvironment
	}
	cfg, code := shardConfig(ctx, env, dir)
	if code != 0 {
		return code
	}
	if sw, ok := cfg.Layers[mutation.ID]; ok && !sw.Enabled {
		env.Stdout.Printf("shard %d of %d skipped: the mutation gate is off: %s\n", i, n, sw.Reason)
		return 0
	}
	build, err := runBuild(ctx, dir)
	if err != nil {
		env.Stderr.Printf("gotops mutation-shard: read the build: %v\n", err)
		return cli.ExitEnvironment
	}
	s, err := mutate.RunShard(ctx, gate.Env{Dir: dir, Config: cfg, Exec: gate.OS{}}, build, i, n, mutate.OverlayOptions{})
	if err != nil {
		env.Stderr.Printf("gotops mutation-shard: %v\n", err)
		return 1
	}
	rel, err := s.Write(dir)
	if err != nil {
		env.Stderr.Printf("gotops mutation-shard: %v\n", err)
		return cli.ExitEnvironment
	}
	env.Stdout.Printf("%s written: shard %d of %d, %d file(s), %d mutant(s)\n", rel, i, n, len(s.Files), len(s.Mutants))
	return 0
}
