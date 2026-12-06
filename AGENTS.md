# Agent standing orders (Go-TOPS 0.5.0)

Goal: correct, dense, fast Go.
Production: the fewest lines that keep the named invariants and measured performance.
Tests: as many as the contract needs. Never write tests by reading the implementation.

The protocol text is [`GO_TOPS.md`](GO_TOPS.md). This file is the harness for work on this repo.
[`config/AGENTS.template.md`](config/AGENTS.template.md) is the file `gotops init` will write into an adopting repo. It is not the harness for this repo.

## State

Protocol **0.5.0**; **M6 done**. The kit gates itself `hard` and judges **17 of 43** laws at tier 1; `go-tops-deep.yml` runs tier 2 (timed fuzzing, stress, and whole-module mutation with the `survivors` ledger; its class does not gate benchmarks). `vigil`, `simplex` and `augur` are gated as `binary-service` under `ratchet`, which meets §19's M6 exit. The M6c kit changes merged as `6b9b607` (protocol 0.5.0), `dec7aaa` (G-42, 17 laws judged), `9ae6369` (the tier 2 and allocation layers), `7bba6d4` (whole-module mutation and the deep job), `9ae2824` (the adopter ledger route, and the pin of all three adopters) and `9221588` (the threshold review: no cap or floor moved). **Next M7** (release tier and 1.0); what M6 carried into it is listed in [`README.md`](README.md#carried-to-m7), including the reconciliation of G-43 with `layers.fuzz.targets` that `GO_TOPS.md` §7 defers to M7.

All three adopters pin `v0.0.0-20261205153101-9ae2824f9303` (kit `9ae2824`) with `judged_laws: 17`, G-42 held rows and a `survivors` record, each written on the linux/amd64 ledger leg: `vigil` (`1d75d3e`, deep run 47576249654), `simplex` (`831902b`, 47543235828) and `augur` (`9f2933b`, 47556011782). The Go floor is 1.26 for `augur` and 1.27.0 for `vigil` and `simplex`. `simplex`'s ledger leg can go red when the coverage of `internal/check.Run` shifts with test timing; a red run is judged and rerun only for that cause. The gate's tests layer always runs with `-race`, so a test that skips under the race detector never runs under the gate: `augur`'s `TestSoak` is run by its own CI instead.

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
