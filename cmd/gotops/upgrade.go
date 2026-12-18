package main

import (
	"errors"
	"flag"
	"io"
	"os"

	gotops "github.com/Hedronite/go-tops"
	"github.com/Hedronite/go-tops/internal/cli"
	"github.com/Hedronite/go-tops/internal/initcmd"
)

func init() {
	cli.Register(cli.Command{
		Name:    "upgrade",
		Summary: "upgrade the Go-TOPS drop-in files and config protocol in this module",
		Run:     runUpgrade,
	})
}

const upgradeUsage = `Usage: gotops upgrade [--offline] [--owner <handle>] [--dry-run]

Refreshes the Go-TOPS drop-in files in the module in the current directory:
updates only the top-level protocol line of go-tops.yaml, preserves an existing
.github/CODEOWNERS byte-for-byte (or writes one from --owner when absent),
renders the workflows from the configured go_floor and go_current, refreshes
go-tops.lock, GO-TOPS.md, .go-tops/golangci.yml and justfile, merges AGENTS.md
and .gitignore blocks, and bumps the gotops pin in tools/go.mod when this build
is a release. It is idempotent and writes nothing when everything is current.

Flags:
  --offline  do not run go mod tidy for tools/go.sum
  --owner    CODEOWNERS owner (required when .github/CODEOWNERS is absent)
  --dry-run  print the planned changes and write nothing
`

func runUpgrade(env cli.Env, args []string) int {
	fs := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	offline := fs.Bool("offline", false, "")
	owner := fs.String("owner", "", "")
	dryRun := fs.Bool("dry-run", false, "")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			env.Stdout.Printf("%s", upgradeUsage)
			return 0
		}
		env.Stderr.Printf("gotops upgrade: %v\n\n%s", err, upgradeUsage)
		return cli.ExitUsage
	}
	if fs.NArg() > 0 {
		env.Stderr.Printf("gotops upgrade: takes no arguments, got %q\n\n%s", fs.Args(), upgradeUsage)
		return cli.ExitUsage
	}
	dir, err := os.Getwd()
	if err != nil {
		env.Stderr.Printf("gotops upgrade: %v\n", err)
		return cli.ExitEnvironment
	}
	ctx, stop := signalContext()
	defer stop()
	return initcmd.RunUpgrade(ctx, initcmd.UpgradeOptions{
		Dir: dir, Owner: *owner, Offline: *offline, DryRun: *dryRun,
		Assets: gotops.Files(), KitVersion: kitVersion(),
	}, env.Stdout, env.Stderr)
}
