# Agent standing orders (Go-TOPS 1.1.0)

Goal: correct, dense, fast Go.
Production: the fewest lines that keep the named invariants and measured performance.
Tests: as many as the contract needs. Never write tests by reading the implementation.

The protocol text is [`GO_TOPS.md`](GO_TOPS.md). This file is the harness for work on this repo.
[`config/AGENTS.template.md`](config/AGENTS.template.md) is the file `gotops init` will write into an adopting repo. It is not the harness for this repo.

## State

Protocol **1.1.0**; **v0.2.1 released**. The kit gates itself `hard` and judges **29 of 44** laws at tier 1; `go-tops-deep.yml` runs tier 2 (timed fuzzing, stress, and whole-module mutation with the `survivors` ledger; its class does not gate benchmarks). Tier 3 release layers, SARIF/JUnit reports, GoReleaser archives, the Homebrew tap and the Nix flake are in place. The law catalog is `G-01`–`G-44` (43 active, 1 retired, 14 not-evaluated); Protocol 1.1.0 activates the twelve new laws including `G-44` (GO-23 bound-aware loop fan-out), and `G-36` uses the pinned gitleaks v8.30.1 binary over the whole module redacted with no `testdata/` exclusion. `laws.required` is computed per class: 25 for `binary-cli`, 26 for `binary-service` and 28 for `library-core`. Package **0.2.1** is the `v0.2.1` release; the release links `0.2.1` and reports Protocol 1.1.0. `v0.2.1` is a patch on Protocol 1.1.0 (no protocol, schema, profile or law change) that scopes law refusals and law-pass findings to `laws.Applicable(class)` for the baseline and ratchet.

Kit v0.2.0 merges: G1 `6cba9338` (plumbing: `since`, per-class `laws.required`, driver config seam), G2 `57e5b0ea` (G-13, G-15 and kit hard burn-down), G3 `d74ee65e` (G-20 and G-39), G4 `8d6d1a01` (G-21, G-23, G-24), G5 `d727c838` (G-27, G-32, G-43), G6 `645f65df` (G-36 gitleaks v8.30.1 and G-44), G7 `489d016d` (Protocol 1.1.0 freeze, goldens, docs and count anchors) and G7b `dbfe41f8` (gate the G-27 cgo fixture test on `//go:build cgo`). Kit main `dbfe41f8` has green `ci` 49982274575, docs 49982274415 and deep 49982343556.

The three adopters are pinned to Protocol 1.0.0 (`v0.0.0-20261207162932-0b4c15b50e3f`) and cut over to Protocol 1.1.0 on `v0.2.0`: `simplex` (#55, `8602c7b`, deep 47887074853), `augur` (#26, `9567f9e`, deep 47888656929) and `vigil` (#73, `8bb788c`, deep 47917578814 on `main` after vigil#74 (`cc55475c`)). Vigil's first deep run found a real boundary-test gap in `internal/signals/note.go:28`, fixed in vigil#74 (`cc55475c`); the re-dispatch is green. `calibration/2026-12-m6/` moved no cap or floor. The Go floor is 1.26 for `augur` and 1.27.0 for `vigil` and `simplex`; the kit pins toolchain go1.27.5. The gate's tests layer always runs with `-race`, so a test that skips under the race detector never runs under the gate: `augur`'s `TestSoak` is run by its own CI instead.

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
