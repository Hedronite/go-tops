# Go-TOPS

<p align="center">
  <img src="docs/brand/go-tops-banner.jpg" alt="Go-TOPS product mark and wordmark" width="720" />
</p>

<p align="center"><strong>A protocol and drop-in kit for Go that is correct, dense, and fast.</strong><br/>
A written spec, a JSON Schema, per-class profiles, and a thin orchestrator (`gotops`) for the Go tools you already run.</p>

<p align="center">
  <a href="https://go.dev"><img alt="Go 1.26 language floor" src="https://img.shields.io/badge/go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white&labelColor=0A0A0A" /></a>
  <a href="https://github.com/Hedronite"><img alt="Hedronite" src="https://img.shields.io/badge/org-Hedronite-08ACF0?style=flat-square&logo=github&logoColor=white&labelColor=0A0A0A" /></a>
  <a href="GO_TOPS.md"><img alt="Protocol 1.3.0" src="https://img.shields.io/badge/protocol-1.3.0-08ACF0?style=flat-square&labelColor=0A0A0A" /></a>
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

It is for authors of Go libraries and binaries, and for the people who own their CI, who want one gate order: hygiene, tests, coverage, CRAP and mutation on the changed lines, then the **laws** layer (35 of 47 laws judged at tier 1 today), with allocation budgets where a repository declares them; and at tier 2, on a schedule, timed fuzzing, stress, benchmark regression and whole-module mutation. A legacy repository can adopt it under `ratchet`, where a debt ledger holds the line and counts only fall.

The package is **0.4.0** (tag `v0.4.0`). Three public repositories, [`vigil`](https://github.com/Hedronite/vigil), [`simplex`](https://github.com/Hedronite/simplex) and [`augur`](https://github.com/Hedronite/augur), run the gate and the deep job beside their own CI under `ratchet`.

## Pins

| Plane | Pin | Where |
| --- | --- | --- |
| Protocol | 1.3.0 | [`GO_TOPS.md`](GO_TOPS.md), [`go-tops.yaml`](go-tops.yaml), [`go-tops.lock`](go-tops.lock), and the schema `protocol` constants |
| Package | 0.4.0 (tag `v0.4.0`) | `gotops version`; the release links `0.4.0` at link time and reports Protocol 1.3.0 |
| Language floor | Go 1.26 | [`go.mod`](go.mod) and `toolchain.go_floor` in [`go-tops.yaml`](go-tops.yaml) |
| Toolchain | go1.27.5 | [`go-tops.lock`](go-tops.lock) |
| Pinned tools | golangci-lint 2.15.0, gitleaks v8.30.1 | [`go-tops.lock`](go-tops.lock) |
| Launch classes | three | [`profiles/`](profiles/): `binary-cli`, `binary-service`, `library-core` |

## Quick start

From a clone of this repository:

```bash
go run ./cmd/gotops version
go run ./cmd/gotops check
go run ./cmd/gotops gate
```

`check` validates `go-tops.yaml` and `go-tops.lock` against their schemas, then the semantic rules. `gate` runs every enabled layer at tier 1 (hygiene, tests, coverage, CRAP, mutation, **laws**) and writes `.go-tops/report.json`. This repository's CI runs `go run ./cmd/gotops gate` and then asserts the report, including law bars in §17.

To adopt it in another module, `gotops init --class` accepts `binary-cli`, `binary-service`, or `library-core` (with `--owner`), `gotops upgrade` refreshes an existing drop-in without clobbering repo-owned `go-tops.yaml` or `CODEOWNERS`, and `gotops baseline --init` writes the first `.go-tops/baseline.json` ledger for the `ratchet` mode. A new configuration has mutation on: a mutant that survives on a changed line fails the gate until a test kills it or `gotops survivors explain` records why it is accepted. The `go-tops-adopt`, `go-tops-gate` and `go-tops-review` skills under [`.agents/skills/`](.agents/skills/) walk an agent through the same steps.

## What you get

| | `go test` and linters alone | This kit |
| --- | --- | --- |
| Contract | Docs and tests you arrange | Protocol 1.3.0 and JSON Schemas for the config, the gate report, and the tool lock |
| Class floors | None | Three launch profiles |
| Orchestrator | You sequence the commands | `gotops` `version`, `check`, `init`, `upgrade`, `gate`, `report`, `lock`, `doctor`, `baseline`, `survivors`, `laws` |
| CRAP | A separate tool, if any | Native CRAP on every production function: complexity, guard-neutral coverage, exemptions |
| Mutation | A separate tool, if any | Mutants on the lines a change touches, run by `gotops` itself over `go test -overlay`, with a survivor ledger whose entries expire |
| Deep layers | Jobs you write | Timed fuzzing, stress, benchmark regression and whole-module mutation at tier 2, in a deep workflow `init` writes; allocation budgets at tier 1 |
| Laws | Ad hoc `go vet` / linter rules | 35 of 47 laws judged at tier 1 across the `G-01`–`G-47` catalog, including the pinned gitleaks v8.30.1 `G-36` scan; kit gates itself under **`enforce: hard`** |
| Legacy code | All or nothing | `ratchet`: a debt ledger records only what is over the line, and counts only fall |
| CI on this repo | — | `gate` (Linux, macOS, language floor), `skills`, `bootstrap`, `mutation`, `law-diff`, `laws-fixtures`, `cheat-suite`, `distribution`, `poire-go`, weekly `adoption`, the `go-tops-deep` job, and docs CI |

### What you do not get

| Claim | Reality |
| --- | --- |
| Windows binaries | Release archives cover `darwin/arm64`, `linux/amd64` and `linux/arm64` only (no Windows) |
| Whole-module mutation on every change | The merge gate mutates the changed lines only. The whole module runs in the tier 2 deep job, on a schedule or by dispatch |
| The whole law catalog | Tier 1 judges **35 of 47 laws**. A law that is not judged is reported as not evaluated, never as a pass |
| A test framework | `gotops` runs `go test` and the pinned tools; it does not replace them |

## How it works

Write the oracle from the contract, then the smallest production code that meets it. A test taken from the function body freezes current behavior, including bugs.

`gotops gate` runs enabled layers at or below `--max-tier` (default 1), laws last. An enabled layer with no command is `not-run` and fails the gate. A layer that was not evaluated is reported as not evaluated, never as a pass. Layers end in an outcome and laws in a verdict, with one exit table in [`GO_TOPS.md`](GO_TOPS.md).

| Path | Role |
| --- | --- |
| [`GO_TOPS.md`](GO_TOPS.md) | The protocol, 1.3.0 |
| [`schema/`](schema/) | JSON Schemas: configuration, gate report, tool lock, and shared core definitions |
| [`cmd/gotops/`](cmd/gotops/), [`internal/`](internal/) | The `gotops` CLI: one file per command, and the layers, CRAP, ratchet, runner, lock, report and `init` packages behind them |
| [`go-tops.yaml`](go-tops.yaml), [`go-tops.lock`](go-tops.lock), [`tools/`](tools/) | This repository gating itself: configuration, tool pins, and module tools |
| [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | `gate`, `skills`, `bootstrap`, `mutation`, `law-diff`, `laws-fixtures`, `cheat-suite`, `distribution`, `poire-go`, weekly `adoption` |
| [`.github/workflows/go-tops-deep.yml`](.github/workflows/go-tops-deep.yml) | The deep job: tier 2 on a schedule and by hand |
| [`.github/workflows/release.yml`](.github/workflows/release.yml), [`.goreleaser.yaml`](.goreleaser.yaml), [`nix/gotops.nix`](nix/gotops.nix) | Tag-triggered Tier 3 release gate, archive and SBOM publishing, and the Homebrew tap and Nix package |
| [`profiles/`](profiles/) | Launch profiles |
| [`calibration/`](calibration/) | The calibration records behind the caps and floors: the 2026-11 probe, the native CRAP re-measure and the 2026-12 threshold review |
| [`.agents/skills/`](.agents/skills/) | The adopt, gate and review skills (mirrored for other agent harnesses) |
| [`scripts/docs/`](scripts/docs/) | The docs checker that docs CI runs |
| [`config/AGENTS.template.md`](config/AGENTS.template.md) | The `AGENTS.md` section `gotops init` writes into an adopting repo |
| [`AGENTS.md`](AGENTS.md) | Editing harness for this repository ([`CLAUDE.md`](CLAUDE.md) imports it) |

## Status

Protocol **1.3.0**. Package **0.4.0** (tag `v0.4.0`).

**v0.4.0 is the Protocol 1.3.0 release.** The kit gates itself **`hard`** at tier 1 (35 of 47 laws judged, 0 exemptions) and its deep job runs tier 2. Tier 3 release layers, SARIF/JUnit reports, GoReleaser archives, the Homebrew tap and a Nix flake are in place. The law catalog is `G-01`–`G-47` (46 active, 1 retired, 11 not-evaluated); Protocol 1.3.0 adds G-47 (`modernize`) and `G-36` uses the pinned gitleaks v8.30.1 binary over the whole module redacted with no `testdata/` exclusion. `laws.required` is 31 for `binary-cli`, 32 for `binary-service` and 34 for `library-core`. `gotops gate` accepts repeated and comma-separated `--only` values, fails closed exit 2 on empty, unknown, disabled or above-`--max-tier` selections, runs hygiene concurrently beside `tests -> coverage -> crap`, and emits `only`, `wall_seconds` and per-layer `seconds`; `gotops upgrade` refreshes the drop-in files while preserving repo-owned `go-tops.yaml` and `CODEOWNERS`, and `init --owner` requires an explicit owner.

The v0.4.0 kit merges are G1 `d79a5d0e` (PR #95: multi-value fail-closed `--only`, concurrent `hygiene`, `judgedSince` 1.3.0), G2 `aa9428e6` (PR #96: isolated 209-finding `modernize` burn-down across 64 files and sequential `load.Packages` in all 15 analyzer self-tests) and G3 `4c707fdb` (PR #97: Protocol 1.3.0 freeze, G-47 `modernize`, optional `only`/`wall_seconds`/`layers[].seconds` report parity, 35 of 47 laws judged, 31/32/34 required). Main `4c707fdb` push runs: `ci` 50588441902, `docs` 50588441903, `go-tops-deep` 50588445992.

**v0.3.0 was the Protocol 1.2.0 release.** The kit gates itself **`hard`** at tier 1 (thirty-four judged rows of the then-46-row catalog, 0 exemptions) and its deep job runs tier 2. The law catalog was `G-01` through `G-46` (forty-five active, one retired, eleven not-evaluated); Protocol 1.2.0 activated G-05, G-06, G-31, G-45 and G-46. `laws.required` was 30 for `binary-cli`, 31 for `binary-service` and 33 for `library-core`. The v0.3.0 kit merges are G1 `37c25f37` (PR #88: `gotops upgrade`, non-destructive `init --force`, bare-org refusal, multi-version `judgedSince`), G2 `a21b35e2` (PR #89: G-06 mutex across direct blocking I/O and channel operations), G3 `681a2bd4` (PR #90: G-05 unbuffered channel send strand), G4 `9ad0d05e` (PR #91: G-31 test determinism R core), G5 `76f61b21` (PR #92: G-45 typed-nil error R and G-46 os.Root/path containment A) and G6 `4f3699ab` (PR #93: Protocol 1.2.0 freeze, law metadata, goldens, docs, count and CI anchors). Main `4f3699ab` has green `ci` (50240994890), docs (50240994918) and deep (50241033876).

**v0.2.1 is a patch release on Protocol 1.1.0.** It filters law refusal counts and law-pass findings to `laws.Applicable(class)` before the baseline ledger and the ratchet read them, so non-applicable class laws (for example `library-core` `G-21`, `G-23` and `G-24` on a `binary-service` repository) no longer become ratchet rows. Protocol, schemas, profiles and the law catalog are unchanged.

**v0.2.0 was the Protocol 1.1.0 release.** The kit gates itself **`hard`** at tier 1 (twenty-nine judged rows out of the then-44-row catalog, no exemptions) and its deep job runs tier 2. Tier 3 release layers, SARIF/JUnit reports, GoReleaser archives, the Homebrew tap and a Nix flake are in place. The law catalog was `G-01` through `G-44` (43 active, 1 retired, fourteen not-evaluated); Protocol 1.1.0 activated the twelve new laws including `G-44` (GO-23 bound-aware loop fan-out) and pinned gitleaks v8.30.1 for `G-36`, scanning the whole module redacted with no `testdata/` exclusion. `laws.required` was computed per class as 25 for `binary-cli`, 26 for `binary-service` and 28 for `library-core`.

The v0.2.0 kit merges are G1 `6cba9338` (plumbing: `since`, per-class `laws.required`, driver config seam), G2 `57e5b0ea` (G-13, G-15 and kit hard burn-down), G3 `d74ee65e` (G-20 and G-39), G4 `8d6d1a01` (G-21, G-23, G-24), G5 `d727c838` (G-27, G-32, G-43), G6 `645f65df` (G-36 gitleaks v8.30.1 and G-44), G7 `489d016d` (Protocol 1.1.0 freeze, goldens, docs and count anchors) and G7b `dbfe41f8` (gate the G-27 cgo fixture test on `//go:build cgo`). Main `dbfe41f8` has green `ci` (49982274575), docs (49982274415) and deep (49982343556).

The three adopters are pinned to Protocol 1.0.0 (`v0.0.0-20261207162932-0b4c15b50e3f`) and cut over to Protocol 1.1.0 on `v0.2.0`: `simplex` (#55, `8602c7b`, deep 47887074853), `augur` (#26, `9567f9e`, deep 47888656929) and `vigil` (#73, `8bb788c`, deep 47917578814 on `main` after vigil#74 (`cc55475c`)). Vigil's initial deep run found a real boundary-test gap in `internal/signals/note.go:28`, fixed in vigil#74 (`cc55475c`); the re-dispatch is green. That meets §19's 1.0 criterion, including [`calibration/2026-12-m6/`](calibration/2026-12-m6/README.md), which moved no cap or floor.

| Milestone | Contents |
| --- | --- |
| **M0, M0.5** spec | `GO_TOPS.md` 0.4.0, three schemas, profiles for three launch classes, a calibration record, docs CI |
| **M1** CLI (done) | `init`, `check`, `gate` at tier 1 (hygiene, tests, coverage), `report`, `lock`, `doctor`, `report.json`; Go-TOPS gates itself under the advisory bootstrap rule |
| **M2** CRAP and ratchet (done) | Native CRAP: complexity, guard-neutral coverage, exemptions; `baseline` and the ratchet judge; Go-TOPS gates itself with CRAP on |
| **M3** first adopter (done) | `vigil` gated under `ratchet`; the first ledger written on the pull request; the adopt, gate and review skills |
| **M4** mutation (done) | An external-engine adapter judged on gotops' own diff, the survivor ledger, mutation on in this repository and in `vigil` |
| **M5** laws and custody (done) | Protocol 0.4.7 and errata 1–3; the ✓ laws at tier 1; `gotops laws`; the law ratchet and acks; the `held` verdict; `/laws/` custody in CI; the kit under `enforce: hard` |
| **M6** deep layers, second and third adopters (done) | The leak law G-42; fuzz, stress, benchmark and allocation layers; whole-module mutation, the survivor ledger and the deep job; `simplex` and `augur` adopted; the threshold review |
| **M7** release tier and 1.0 (done) | Tier 3, SARIF/JUnit, distribution through `go tool`, binaries, Homebrew and Nix; law IDs frozen, Protocol 1.0.0 declared; all three adopters re-pinned |
| **v0.2.0** Laws v0.2 and Protocol 1.1.0 (done) | Twelve newly judged laws (twenty-nine judged rows of the then-44 catalog), per-class `laws.required` (25/26/28), `G-44` GO-23 fan-out, `G-36` via pinned gitleaks v8.30.1, Protocol 1.1.0 freeze, docs count anchors and the v0.2.0 release |
| **v0.3.0** Upgrade DX and Protocol 1.2.0 (done) | Five newly judged laws (thirty-four judged rows of the then-46 catalog), per-class `laws.required` (30/31/33), `gotops upgrade`, non-destructive `init --force`, `G-45`/`G-46`, Protocol 1.2.0 freeze and the v0.3.0 release |
| **v0.4.0** DX parity and Protocol 1.3.0 (done) | 35 of 47 laws judged, per-class `laws.required` (31/32/34), repeated/comma fail-closed `--only`, concurrent `hygiene`, G-47 `modernize`, optional `only`/`wall_seconds`/`layers[].seconds`, Protocol 1.3.0 freeze and the v0.4.0 release |

### After v0.4.0

Future work, not part of the v0.4.0 release:

- Judge the remaining not-evaluated catalog laws in `G-01`–`G-47`.
- Sync the shared `tops-core` definitions when the build-room spec lands.
- Recalibrate the `library-core` cap once a real Go library adopter exists.
- Turn on `layers.bench` on a dedicated benchmark host.

The full roadmap is in [`GO_TOPS.md` §19](GO_TOPS.md#19-roadmap). Version history is in [`CHANGELOG.md`](CHANGELOG.md).

## Contributing

Read [`GO_TOPS.md`](GO_TOPS.md) and [`AGENTS.md`](AGENTS.md) first. Work on a branch and open a PR ready for review when the step is complete. A change to laws, schema, profiles, thresholds or normative spec text is a protocol change: it carries the `protocol-change` label, a changelog entry, and a protocol version bump.

## Credits and license

Built by [Hedronite](https://github.com/Hedronite). Structure and many rules are adapted from [Rust-TOPS](https://github.com/Hedronite/rust-tops). CRAP scores use the 2007 Change Risk Anti-Patterns formula (Savoia and Evans); this kit did not originate that metric.

Licensed under MIT OR Apache-2.0, at your option. See [`LICENSE`](LICENSE), [`LICENSE-MIT`](LICENSE-MIT), and [`LICENSE-APACHE`](LICENSE-APACHE).

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in this work, as defined in the Apache-2.0 license, shall be dual licensed as above, without any additional terms or conditions.
