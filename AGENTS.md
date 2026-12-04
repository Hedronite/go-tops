# Agent standing orders (Go-TOPS 0.4.7)

Goal: correct, dense, fast Go.
Production: the fewest lines that keep the named invariants and measured performance.
Tests: as many as the contract needs. Never write tests by reading the implementation.

The protocol text is [`GO_TOPS.md`](GO_TOPS.md). This file is the harness for work on this repo.
[`config/AGENTS.template.md`](config/AGENTS.template.md) is the file `gotops init` will write into an adopting repo. It is not the harness for this repo.

## State

Protocol **0.4.7** (errata 1–3 included); **M5 done**, **M6a done** and **M6b done**: `augur` is gated as `binary-service` under `ratchet` (#19, merged as `65d9099`), after `vigil` and `simplex`. That is 3 of 3 Hedronite repositories, which meets §19's M6 adopter bar; the kit gates itself `hard` and **16 of 43** laws are judged at tier 1. **Next M6c** (leak and time laws, tier 2).

All three adopters run the drop-in, each with `judged_laws: 16` and a ledger recorded on the linux/amd64 ledger leg: `vigil` (`3aa33f2`) pins `v0.0.0-20261129040633-f6fe6e126e55` (kit `f6fe6e1`), `simplex` (`236d927`) pins `v0.0.0-20261129051326-412437d94977` (kit `412437d`) and `augur` (`65d9099`) pins `v0.0.0-20261130121019-18bbfb18c54f` (kit `18bbfb1`); the three builds carry the same code. The Go floor is 1.26 for `augur` and 1.27.0 for `vigil` and `simplex`. `simplex`'s ledger leg can go red, about one run in six, when `internal/check.Run`'s coverage shifts with test timing; a red run is judged and rerun only for that cause, and a deterministic test in simplex is carried. `augur`'s probe found no value that moved between runs on an unchanged tree, so it has no recorded flake. The gate's tests layer always runs with `-race`, so a test that skips under the race detector never runs under the gate: `augur`'s `TestSoak` is run by its own CI instead. The kit text also carries three gaps the probes found: `init`'s next step does not say a local `check` and `gate` exit 2 until the CI ledger is committed; `baseline --init`'s summary says `findings 0` while the law rows hold the mapped style findings; and `gotops check` does not compare the `gotops` pin line in `GO-TOPS.md` item 3 with `tools/go.mod`.

Points from 0.3.0 that code must follow (see the change note at the top of `GO_TOPS.md`):

1. One CRAP cap per class, for every author. There is no authorship trailer.
2. Test jobs run with `CGO_ENABLED=1`, because `-race` needs cgo on Linux. Builds and releases use `CGO_ENABLED=0`.
3. An enabled layer with no command is `not-run` and fails the gate. Only `enabled: false` in config turns a layer off.
4. The error-guard discount applies in every class, and only to guards that return the error. Blank discards (`_ =`, `x, _ :=`) are caught by errcheck `check-blank`.
5. Adopters are gated by `ratchet` against `.go-tops/baseline.json`. This repo gates itself **`hard`** at tier 1.
6. Custom `go/analysis` laws run in-process inside `gotops` (D10 (a)); an optional `cmd/gotops-laws` multichecker exists for development.

## Do this

1. Read the section of `GO_TOPS.md` you are changing, and the schema once it exists. Fix the schema first, then the prose (§3.4).
2. A change to `laws/`, `schema/`, `profiles/`, a threshold, or normative text in `GO_TOPS.md` is a protocol change. It carries the `protocol-change` label and a `CHANGELOG.md` entry, and bumps the protocol version together with the schema (§2, §13).
3. Once code lands: write the oracle from the contract first, then the smallest shape that satisfies it, then run the gate. Go-TOPS gates itself (§17). Nothing is released until its own gate is green at tier 1.

## Git

- Work on a branch and open a PR ready for review when the step is complete. Never push `main`, force-push, tag or publish a release.
- Fixes are new commits on the PR branch.
- No secrets, tokens, local paths or internal notes in the repo.

## Forbidden

- Writing tests from the current function body.
- Splitting a function only to lower its CRAP score (scar-guard).
- Weakening a law, linter setting or threshold so a check passes.
- Counting `not-evaluated`, an unmapped layer, or an empty report as a pass.
- `//nolint` without the linter name and a reason.
- Discarding an error with `_` outside an allowlist with a reason.
- `context.Background()` or `context.TODO()` outside `main`, wiring and tests.
- `time.Sleep` in tests to wait on concurrency. Use `testing/synctest`.
- Editing generated files. Fix the generator.
- Adding a dependency that does not delete code or buy measured safety or performance.
