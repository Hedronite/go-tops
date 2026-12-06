# Go-TOPS

<p align="center">
  <img src="docs/brand/go-tops-banner.jpg" alt="Go-TOPS product mark and wordmark" width="720" />
</p>

<p align="center"><strong>A protocol and drop-in kit for Go that is correct, dense, and fast.</strong><br/>
A written spec, a JSON Schema, per-class profiles, and a thin orchestrator (`gotops`) for the Go tools you already run.</p>

<p align="center">
  <a href="https://go.dev"><img alt="Go 1.26 language floor" src="https://img.shields.io/badge/go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white&labelColor=0A0A0A" /></a>
  <a href="https://github.com/Hedronite"><img alt="Hedronite" src="https://img.shields.io/badge/org-Hedronite-08ACF0?style=flat-square&logo=github&logoColor=white&labelColor=0A0A0A" /></a>
  <a href="GO_TOPS.md"><img alt="Protocol 0.5.0" src="https://img.shields.io/badge/protocol-0.5.0-08ACF0?style=flat-square&labelColor=0A0A0A" /></a>
  <a href="LICENSE"><img alt="License: MIT OR Apache-2.0" src="https://img.shields.io/badge/license-MIT%20OR%20Apache--2.0-08ACF0?style=flat-square&labelColor=0A0A0A" /></a>
  <a href="https://github.com/Hedronite/go-tops/actions/workflows/ci.yml"><img alt="CI workflow: ci" src="https://img.shields.io/github/actions/workflow/status/Hedronite/go-tops/ci.yml?branch=main&style=flat-square&label=ci&labelColor=0A0A0A&color=08ACF0" /></a>
  <a href="https://github.com/Hedronite/go-tops/actions/workflows/docs.yml"><img alt="Docs workflow" src="https://img.shields.io/github/actions/workflow/status/Hedronite/go-tops/docs.yml?branch=main&style=flat-square&label=docs&labelColor=0A0A0A&color=08ACF0" /></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#what-you-get">What you get</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#status">Status</a> ·
  <a href="GO_TOPS.md">Protocol</a> ·
  <a href="AGENTS.md">Harness</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

<p align="center">
  Built by <a href="https://github.com/Hedronite">Hedronite</a>. Structure adapted from <a href="https://github.com/Hedronite/rust-tops">Rust-TOPS</a>.<br/>
  CRAP scores use the 2007 Change Risk Anti-Patterns formula. This kit did not originate that metric.
</p>

---

Go-TOPS (Go Testing and Optimization Protocol Suite) is a protocol: a written spec, a JSON Schema, per-class profiles, and the `gotops` CLI that runs the Go tools you already use. This repository is the public kit for that protocol.

It is for authors of Go libraries and binaries, and for the people who own their CI, who want one gate order: hygiene, tests, coverage, CRAP and mutation on the changed lines, then the **laws** layer (17 of 43 laws at tier 1 today), with allocation budgets where a repository declares them; and at tier 2, on a schedule, timed fuzzing, stress, benchmark regression and whole-module mutation. A legacy repository can adopt it under `ratchet`, where a debt ledger holds the line and counts only fall.

The package is unreleased (`0.0.0-dev`). There is no git tag and no module version to install. Run `gotops` from this tree. Three public repositories, [`vigil`](https://github.com/Hedronite/vigil), [`simplex`](https://github.com/Hedronite/simplex) and [`augur`](https://github.com/Hedronite/augur), run the gate and the deep job beside their own CI under `ratchet`; the kit is not yet a release you can pin.

## Pins

| Plane | Pin | Where |
| --- | --- | --- |
| Protocol | 0.5.0 | [`GO_TOPS.md`](GO_TOPS.md), [`go-tops.yaml`](go-tops.yaml), [`go-tops.lock`](go-tops.lock), and the schema `protocol` constants |
| Package | 0.0.0-dev | `gotops version`. No tag exists. A release will set this at link time |
| Language floor | Go 1.26 | [`go.mod`](go.mod) and `toolchain.go_floor` in [`go-tops.yaml`](go-tops.yaml) |
| Toolchain | go1.27.4 | [`go-tops.lock`](go-tops.lock) |
| Launch classes | three | [`profiles/`](profiles/): `binary-cli`, `binary-service`, `library-core` |

## Quick start

From a clone of this repository:

```bash
go run ./cmd/gotops version
go run ./cmd/gotops check
go run ./cmd/gotops gate
```

`check` validates `go-tops.yaml` and `go-tops.lock` against their schemas, then the semantic rules. `gate` runs every enabled layer at tier 1 (hygiene, tests, coverage, CRAP, mutation, **laws**) and writes `.go-tops/report.json`. This repository's CI runs `go run ./cmd/gotops gate` and then asserts the report, including law bars in §17.

To adopt it in another module, `gotops init --class` accepts `binary-cli`, `binary-service`, or `library-core`, and `gotops baseline --init` writes the first `.go-tops/baseline.json` ledger for the `ratchet` mode. A new configuration has mutation on: a mutant that survives on a changed line fails the gate until a test kills it or `gotops survivors explain` records why it is accepted. The `go-tops-adopt`, `go-tops-gate` and `go-tops-review` skills under [`.agents/skills/`](.agents/skills/) walk an agent through the same steps.

## What you get

| | `go test` and linters alone | This kit |
| --- | --- | --- |
| Contract | Docs and tests you arrange | Protocol 0.5.0 and JSON Schemas for the config, the gate report, and the tool lock |
| Class floors | None | Three launch profiles |
| Orchestrator | You sequence the commands | `gotops` `version`, `check`, `init`, `gate`, `report`, `lock`, `doctor`, `baseline`, `survivors`, `laws` |
| CRAP | A separate tool, if any | Native CRAP on every production function: complexity, guard-neutral coverage, exemptions |
| Mutation | A separate tool, if any | Mutants on the lines a change touches, run by `gotops` itself over `go test -overlay`, with a survivor ledger whose entries expire |
| Deep layers | Jobs you write | Timed fuzzing, stress, benchmark regression and whole-module mutation at tier 2, in a deep workflow `init` writes; allocation budgets at tier 1 |
| Laws | Ad hoc `go vet` / linter rules | 17 of 43 laws at tier 1, in-process in `gotops`; kit gates itself under **`enforce: hard`** |
| Legacy code | All or nothing | `ratchet`: a debt ledger records only what is over the line, and counts only fall |
| CI on this repo | — | `gate` (Linux, macOS, language floor), `skills`, `bootstrap`, `mutation`, `law-diff`, `laws-fixtures`, `cheat-suite`, weekly `adoption`, the `go-tops-deep` job, and docs CI |

### What you do not get

| Claim | Reality |
| --- | --- |
| A released module or tag | The package is `0.0.0-dev`. Nothing is published |
| Whole-module mutation on every change | The merge gate mutates the changed lines only. The whole module runs in the tier 2 deep job, on a schedule or by dispatch |
| The whole law catalog | Tier 1 judges **17 of 43 laws**. A law that is not judged is reported as not evaluated, never as a pass |
| A test framework | `gotops` runs `go test` and the pinned tools; it does not replace them |

## How it works

Write the oracle from the contract, then the smallest production code that meets it. A test taken from the function body freezes current behavior, including bugs.

`gotops gate` runs enabled layers at or below `--max-tier` (default 1), laws last. An enabled layer with no command is `not-run` and fails the gate. A layer that was not evaluated is reported as not evaluated, never as a pass. Layers end in an outcome and laws in a verdict, with one exit table in [`GO_TOPS.md`](GO_TOPS.md).

| Path | Role |
| --- | --- |
| [`GO_TOPS.md`](GO_TOPS.md) | The protocol, 0.5.0 |
| [`schema/`](schema/) | JSON Schemas: configuration, gate report, tool lock, and shared core definitions |
| [`cmd/gotops/`](cmd/gotops/), [`internal/`](internal/) | The `gotops` CLI: one file per command, and the layers, CRAP, ratchet, runner, lock, report and `init` packages behind them |
| [`go-tops.yaml`](go-tops.yaml), [`go-tops.lock`](go-tops.lock), [`tools/`](tools/) | This repository gating itself: configuration, tool pins, and module tools |
| [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | `gate`, `skills`, `bootstrap`, `mutation`, `law-diff`, `laws-fixtures`, `cheat-suite`, weekly `adoption` |
| [`.github/workflows/go-tops-deep.yml`](.github/workflows/go-tops-deep.yml) | The deep job: tier 2 on a schedule and by hand |
| [`profiles/`](profiles/) | Launch profiles |
| [`calibration/`](calibration/) | The calibration records behind the caps and floors: the 2026-11 probe, the native CRAP re-measure and the 2026-12 threshold review |
| [`.agents/skills/`](.agents/skills/) | The adopt, gate and review skills (mirrored for other agent harnesses) |
| [`scripts/docs/`](scripts/docs/) | The docs checker that docs CI runs |
| [`config/AGENTS.template.md`](config/AGENTS.template.md) | The `AGENTS.md` section `gotops init` writes into an adopting repo |
| [`AGENTS.md`](AGENTS.md) | Editing harness for this repository ([`CLAUDE.md`](CLAUDE.md) imports it) |

## Status

Draft. Protocol **0.5.0**. Package **0.0.0-dev**. No tag.

**M6 is done.** Kit `main` judges hygiene, tests, coverage, CRAP, mutation and **17 of 43 laws** at tier 1, and its deep job runs timed fuzzing, stress and whole-module mutation with a survivor ledger; this repository gates itself **`hard`** with no exemptions. `vigil` (#68, merged as `1d75d3e`), `simplex` (#54, merged as `831902b`) and `augur` (#23, merged as `9f2933b`) run the gate as `binary-service` under **`ratchet`**, each pinned at kit `9ae2824` with `judged_laws: 17` and a survivor record, and each with a green deep run on that merge commit (runs 47576249654, 47543235828 and 47556011782). `bench` is off in all four repositories: the kit's class does not gate benchmarks, and no adopter names a benchmark host. That meets §19's M6 exit, three Hedronite repositories gated. The caps and floors were measured again on the four trees and none moved ([`calibration/2026-12-m6/`](calibration/2026-12-m6/README.md)). **M7 is next**, and declaring protocol 1.0 is part of it.

| Milestone | Contents |
| --- | --- |
| **M0, M0.5** spec | `GO_TOPS.md` 0.4.0, three schemas, profiles for three launch classes, a calibration record, docs CI |
| **M1** CLI (done) | `init`, `check`, `gate` at tier 1 (hygiene, tests, coverage), `report`, `lock`, `doctor`, `report.json`; Go-TOPS gates itself under the advisory bootstrap rule |
| **M2** CRAP and ratchet (done) | Native CRAP: complexity, guard-neutral coverage, exemptions; `baseline` and the ratchet judge; Go-TOPS gates itself with CRAP on |
| **M3** first adopter (done) | `vigil` gated under `ratchet`; the first ledger written on the pull request; the adopt, gate and review skills |
| **M4** mutation (done) | An external-engine adapter judged on gotops' own diff, the survivor ledger, mutation on in this repository and in `vigil` |
| **M5** laws and custody (done) | Protocol 0.4.7 and errata 1–3; the ✓ laws of 0.4.7 at tier 1; `gotops laws`; the law ratchet and acks; the `held` verdict; `/laws/` custody in CI; the kit under `enforce: hard`; `vigil` adopting as #42 (`3aa33f2`) |
| **M6** deep layers, second and third adopters (done) | The leak law G-42; fuzz, stress, benchmark and allocation layers; whole-module mutation, the survivor ledger and the deep job; `simplex` and `augur` adopted and all three adopters on one pin; the threshold review |
| **M7** | Release tier: tier 3, distribution through `go tool`, SARIF and JUnit; law IDs frozen, protocol 1.0 declared |

### Carried to M7

Found during M6 and not done, besides M7's own contents in §19:

- **Mutation memory.** The runner bounds a mutant's time, not its memory. A mutant that never stops can take the runner down without being named; M7 decides a per-mutant memory cap and the status a capped mutant gets. A mutant that only spins, such as `&&` turned into `||` in the directory walk of `internal/mutate/diff.go`, ends as a timed-out key.
- **Mutation scope.** A mutant is run against its own package's tests only, so a package with no tests of its own reads `NOT COVERED` (as `internal/document` in `simplex` does).
- **G-42.** The analyzer selects test files by the host's build settings, not the run's build. `sync.WaitGroup.Go` and `errgroup.Group.Go` start goroutines the predicate does not see; none of the four trees had one in production code when measured.
- **G-08.** It refuses `time.Sleep` inside a `synctest` bubble, where the clock is fake.
- **G-43 and `layers.fuzz.targets`.** The fuzz layer matches the key against `Fuzz*` function names; G-43 reads it over the functions under test. Before G-43 gets a reader, either a second key names those functions, or the protocol states how a `Fuzz*` function maps to the functions it calls. Either is a schema change. This is the M7 item that `GO_TOPS.md` §7 points at; the M7 row of §19 does not name it.
- **Default branch.** The drop-in workflows take `main` as the default branch.
- **The baseline's `judged` list.** The comment in `internal/baseline/laws.go` says a baseline without the list was written before protocol 0.5.0; 0.5.0 builds from before the list wrote such files too.
- **Benchmark host.** `layers.bench.host` is a label, and nothing stops a machine's name being written there.
- **Flakes on record.** The coverage of `simplex` `internal/check.Run` moves with test timing and can fail its ledger leg; `cmd/simplex.logRun` and the total coverage move too, far from any limit. The `go/types` race in the kit's analyzer driver, a known flake early in M6, was removed in `dec7aaa`: a recurrence is a real failure.
- **Re-pins.** Adopters keep the pin at `9ae2824`. No cap or floor moved, so a re-pin waits for a later kit.
- **Tidy-up.** The `bootstrap` job asserts a `--- PASS` line for the first-ledger test only, not for the later round trip. Each golden folder under `internal/initcmd/testdata/golden/` holds a `.golangci.yml` that `init` no longer writes.
- **From the adoption probes.** `init`'s next step does not say that a local `check` and `gate` exit 2 until the CI ledger is committed; the summary of `baseline --init` says `findings 0` while the law rows hold the mapped style findings; and `gotops check` does not compare the `gotops` pin line in `GO-TOPS.md` item 3 with `tools/go.mod`.

The full roadmap is in [`GO_TOPS.md` §19](GO_TOPS.md#19-roadmap). Version history is in [`CHANGELOG.md`](CHANGELOG.md).

## Contributing

Read [`GO_TOPS.md`](GO_TOPS.md) and [`AGENTS.md`](AGENTS.md) first. Work on a branch and open a PR ready for review when the step is complete. A change to laws, schema, profiles, thresholds or normative spec text is a protocol change: it carries the `protocol-change` label, a changelog entry, and a protocol version bump.

## Credits and license

Built by [Hedronite](https://github.com/Hedronite). Structure and many rules are adapted from [Rust-TOPS](https://github.com/Hedronite/rust-tops). CRAP scores use the 2007 Change Risk Anti-Patterns formula (Savoia and Evans); this kit did not originate that metric.

Licensed under MIT OR Apache-2.0, at your option. See [`LICENSE`](LICENSE), [`LICENSE-MIT`](LICENSE-MIT), and [`LICENSE-APACHE`](LICENSE-APACHE).

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in this work, as defined in the Apache-2.0 license, shall be dual licensed as above, without any additional terms or conditions.
