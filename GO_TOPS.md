# Go-TOPS: Go Testing and Optimization Protocol Suite

**Spec status:** 1.3.0 (1.2.0 was the previous revision) · **Date:** 2026-12-20 · **Owner:** Hedronite

> **Changes from 1.2.0 to 1.3.0:** G-47 joins the catalog as a delegated `modernize`
> tool law (acknowledge, all twelve classes, since 1.3.0), taking the release to 35 of 47
> laws judged (11 not-evaluated). `laws.required` is 31 for binary-cli, 32 for
> binary-service and 34 for library-core. `gotops gate` accepts repeated and
> comma-separated `--only` values normalized to configuration order, fails closed
> with exit 2 on empty, unknown, disabled or above-`--max-tier` selections, runs
> hygiene concurrently beside `tests -> coverage -> crap`, and emits optional
> `only`, `wall_seconds` and per-layer `seconds` in the report. The documented
> example config no longer disables `api-compat` on binary-cli: the runtime class
> skip reports it instead. (§2, §5.3, §8.1, §8.2, §9, §12.1, §12.3, §16)
>
> **Changes from 1.1.0 to 1.2.0:** Five more laws are judged at tier 1: G-05, G-06, G-31 and
> the new G-45 and G-46, taking that release to thirty-four judged rows of the then 46-row catalog (eleven not-evaluated). G-05
> flags unbuffered channel sends in goroutines without a select done/default guard, G-06 flags a
> sync.Mutex or sync.RWMutex held across blocking I/O or channel operations, G-31 refuses live
> non-loopback network, unseeded global randomness and wall-clock wait loops in tests outside
> testing/synctest, G-45 refuses statically typed-nil error returns, and G-46 flags untrusted
> taint and unconfined dynamic paths reaching os filesystem sinks unless confined by os.Root or a
> validation guard. `laws.required` is 30 for binary-cli, 31 for binary-service and 33 for
> library-core. `gotops upgrade` refreshes the kit drop-ins without clobbering repo-owned
> `go-tops.yaml`/`CODEOWNERS`; `init` requires `--owner` and keeps repo-owned files on `--force`
> unless `--reset-repo-owned` is given. (§2, §5.3, §8.2, §12.1, §16)
>
> **Changes from 1.0.0 to 1.1.0:** Twelve more laws are judged at tier 1: G-13, G-15, G-20,
> G-21, G-23, G-24, G-27, G-32, G-36, G-39, G-43 and the new G-44, taking that release's mechanical set
> (twenty-nine judged rows out of the then-44-row catalog, fourteen not-evaluated). G-36 is judged by the pinned gitleaks v8.30.1
> binary in redacted non-git directory mode over the whole module, with archive and
> executable SHA-256 values for four platforms in `go-tops.lock`, verified by `lock --verify`
> and `doctor` and installed by kit CI and `init`. `laws.required` is computed per class
> (`Applicable(class) && judged && tier <= 1`): binary-cli 25, binary-service 26,
> library-core 28. §8.2 gains a `Since` column and §10 documents gitleaks custody. (§2, §5.3,
> §8.2, §10, §12.3, §16)
>
> **Changes from 0.6.0 to 1.0.0:** Protocol freeze and distribution (M7 G6). The law catalog
> from `G-01` through `G-44`: IDs are permanent (frozen at `1.0.0` through `G-43`; `G-44` is added for `1.1.0`). An ID is retired, never renumbered or reused. Tier 3 is
> live for release builds, and `report --format sarif|junit` renders the stored report. The
> distribution guide in §1.4 covers the module tool, the three static GoReleaser targets, the
> Homebrew tap and the Nix flake, and keeps the package version (`v0.1.0`) distinct from the
> protocol. §19 records the 1.0 criterion as met. (§1.4, §8.2, §16, §19)
>
> **Changes from 0.5.0 to 0.6.0:** Release tier and the M6 carries (M7 G1). Tier 3 gains four
> layers: `reproducible` (double build with `CGO_ENABLED=0 -trimpath -buildvcs=false`, SHA-256,
> G-35), `binary-vuln` (`govulncheck -mode=binary -format json`, parsing `finding` objects and
> never trusting its exit 0), `api-compat` (`gorelease`/`apidiff` stdout, G-22, library-core
> v1+), and `sbom-sig` (SBOM plus signature/attestation verification), with the tag-triggered
> `go-tops-release.yml` drop-in. A profile's `laws.release_required` scopes release laws apart
> from `laws.required`, so a `--max-tier 1` run stays non-partial and judges 17 of 44. G-43
> reads `layers.fuzz.calls`; `layers.fuzz.targets` keeps its `Fuzz*` meaning. Mutation gains
> `gates.mutation.max_rss_mb` (default 4096, sampled RSS, `CAPPED` status) and a cross-package
> test scope for a mutated package with no test files. `layers.bench.host` must be a `bench-`
> role label. `gotops report --format sarif|junit` is locked in §12.1. (§3.2, §3.3, §6.4, §7,
> §8.2, §9, §11, §12.1)
>
> **Changes from 0.4.7 to 0.5.0:** Leak law and deep layers (M6c). G-42 states its two forms,
> its counting unit and what the profile form misses (§7, §8.2), and joins the required set of
> the three launch profiles with its reader (the 17 ✓ rows of that release). Allocation budgets are ceilings
> with a switch of their own, `layers.allocs`; `stress` takes a timeout; `bench` runs only on a
> host that matches a label, never a host name. The `deep` job is defined, with whole-module
> mutation sharded by package, by file only for a package over a shard's share, and never sampled
> (§6.4, §11). The first `survivors` record is provisional until a `deep` run on the default
> branch has checked it. A recorded `survivors` kind stays in
> the baseline when it is empty, is read under `hard` too, and obeys the raise rule of every
> entry. `baseline --status` reports a due
> law-row raise and a due survivors ledger, which the ledger leg writes on a `protocol-change`
> pull request; the raise is scoped to the newly judged laws (§6.7, §11). Protocol version
> bumped.
>
> **Changes from 0.4.6 to 0.4.7:** Laws v0.1 protocol locks (M5 G1e): custom
> `go/analysis` analyzers run in-process in `gotops`, with an optional standalone
> `cmd/gotops-laws` multichecker (`go vet -vettool`); the law lint pass embeds an
> `issues` uncap (`max-issues-per-linter: 0`, `max-same-issues: 0`,
> `uniq-by-line: false`); `//tops:ack G-NN <reason>` and `.go-tops/acks.yaml` semantics
> (R-severity laws are never ackable); `gotops laws list | explain G-NN | run` CLI contract;
> `schema/law.schema.json` for `laws/G-NN.yaml`; the CRAP layer report carries a full
> `functions` score list (F18); ruling **C9** retires when `laws.judged` equals `laws.required`
> and `laws.required_not_evaluated` is `0` (the judge reads `.laws`, not `layers[]`). Protocol
> version bumped.
>
**Modeled on:** [Rust-TOPS](https://github.com/Hedronite/rust-tops) (protocol 1.2.0 on `main`; the latest release tag, `cargo-tops` v0.3.0, carries protocol 1.1.0, and `main` holds package 0.4.0, untagged; read 2026-11-17)

> **Changes from 0.2.0 to 0.3.0:** One CRAP cap per class; authorship marking removed (§5.2, §6.2).
> Test jobs run with cgo, because `-race` requires it on Linux (§3.1, G-26). An enabled layer
> with no command is `not-run` and fails the gate (§3.3, §7). The error-guard discount applies
> in every class and only to guards that return the error; blank discards are caught (§6.3).
> Enforcement modes, with `ratchet` the adopter default (§6.7). The Bend2 parity layer and Lean
> recheck are removed; the native analyzers are the laws layer (§8.1). Protocol version bumped.
>
> **Changes from 0.1.0 to 0.2.0:** Hybrid laws architecture (native `go/analysis` primary floor + optional Bend2 parity layer + Lean recheck of catalog and pure invariants). Open decisions in §16 resolved where consensus was reached (err_guard_discount defaults, authorship trailers, Bend optional, etc.). Formal layers guidance added. Protocol version bumped.
>
> **How to read this.** Go-TOPS reuses Rust-TOPS's *shape* (a written spec, a JSON Schema,
> per-class profiles, an orchestrator CLI, a CI floor, and a laws layer) and re-derives the
> *content* for Go. Every place this spec intentionally differs from Rust-TOPS is called out in
> §14 ("Deltas from Rust-TOPS"). Everything Rust-TOPS defines that is reused here is described
> from `rust-tops` `main` as read on 2026-11-17; confirm against the repo before claiming
> parity. Values labeled **proposed** are design defaults to be tuned on real code.
> Items marked **[verify]** name Go tools whose current behavior must be confirmed at pin time.

---

## 1. What Go-TOPS is

**Go-TOPS** is "a protocol and drop-in kit for Go that is correct, dense, and fast." It has
three parts, mirroring Rust-TOPS:

1. **A written spec** (this document, `GO_TOPS.md`) defining gates, tiers,
   classes, thresholds, and rules.
2. **A JSON Schema** (`schema/go-tops.schema.json`, plus a gate-report schema) that makes the
   config and the report machine-checkable. When prose and schema disagree, fix the schema, then
   the prose.
3. **Per-class profiles** (`profiles/*.yaml`) that set floors and requirements for different
   kinds of Go code.

Plus a practice layer (human and agent working rules, §13 and `AGENTS.md`) and an orchestrator CLI,
**`gotops`**, that runs the gates.

### 1.1 Goals

- Make "done" measurable: a change is acceptable when the gate passes, and the gate is the same
  for humans and agents.
- Catch what coverage cannot: complexity-weighted risk (CRAP) and mutation survival on changed
  code.
- Encode Go's real hazards (goroutine leaks, context misuse, unbounded I/O, resource leaks, race
  conditions) as checkable **laws**, not folklore.
- Be hermetic: pinned tools and toolchain, one test run, and reproducible results for every layer but one. The vulnerability layer reads a database that moves, and says so (§3.1).
- Be honest: a layer that was not evaluated is reported as not evaluated, never as a pass.

### 1.2 Non-goals

- Not a test framework. Go-TOPS runs `go test` once and parses its JSON (§3.1), and shells out to
  fuzzing and the other tools; it does not replace them. `gotestsum` is an optional display
  wrapper.
- Not a style guide. Formatting and idiom checks belong to `gofumpt`/golangci-lint; Go-TOPS only
  requires that they pass.
- Not a replacement for review. Several layers (oracle-first testing, scar-guard) are policy
  that tooling can only partially observe.

### 1.3 Name and binary

- Protocol: **Go-TOPS**. Binary: **`gotops`**. Repo: `github.com/Hedronite/go-tops`.
- Go has no `cargo`-style external-subcommand mechanism, so there is no `go tops`. `gotops` is a
  module tool, pinned in `tools/go.mod` with every other tool (§10), so the adopter's own `go.mod`
  carries no tool dependency:
  `go get -tool -modfile=tools/go.mod github.com/Hedronite/go-tops/cmd/gotops@<ver>`, then
  `go tool -modfile=tools/go.mod gotops gate`. The `just` recipes in the drop-in hide the
  `-modfile` flag. `go install` also works, for trying the tool; a gate runs the pinned build.

### 1.4 Adoption and distribution

The protocol version and the package version move separately. Protocol **1.3.0** is the current
revision (1.2.0 was frozen after 1.1.0); the package version is **v0.1.0** when a human tags the kit.
An adopter pins the package, not the protocol.

- **Module tool (recommended).** Add the pinned tool to the adopter's tool module and run it:
  `go get -tool -modfile=tools/go.mod github.com/Hedronite/go-tops/cmd/gotops@v0.1.0`, then
  `go tool -modfile=tools/go.mod gotops gate`. Before the tag, pin a commit or pseudo-version
  and switch one line to `@v0.1.0` after the human tag.
- **Static binaries.** A tagged release publishes `.tar.gz` archives for `darwin/arm64`,
  `linux/amd64` and `linux/arm64` only (no Windows), with `checksums.txt`, SBOMs and build
  provenance. Verify the checksum before using an archive.
- **Homebrew.** `brew install Hedronite/tap/gotops`. The tap formula is generated by the
  release and installs the same static binary.
- **Nix.** `nix run github:Hedronite/go-tops -- version` runs the flake's `gotops` package; the
  flake exposes `gotops`, its app, a check and a devShell.
- **GitHub Code Scanning.** Render the stored report and upload it with the pinned action:

  ```yaml
  permissions:
    contents: read
    security-events: write
  steps:
    - run: gotops report --format sarif > gotops.sarif
    - uses: github/codeql-action/upload-sarif@74c1aea9df7c0f02e9b7bfe4a8935abf2e5e3aa6 # v3.39.5
      with:
        sarif_file: gotops.sarif
  ```

  The SARIF document is the report's finding view; it never changes the gate verdict.

---

## 2. Pins

| Item | Value |
|---|---|
| Protocol version | **1.3.0** (1.2.0 was the previous revision; frozen by the §19 criterion) |
| Package version | 0.0.0 (unreleased) |
| Language floor ("MSRV" analogue) | Go **1.26**, the oldest Go release still supported upstream (a policy: the floor moves when upstream drops support). The floor is a language version, compared in Go's own order (`go/version.Lang`), so a `go 1.26` and a `go 1.26.4` directive both meet it. Matrix tests floor and current (current: Go 1.27) |
| Toolchain pin | The exact Go release in `go-tops.lock` (§10). `GOTOOLCHAIN=local` makes the `go` command use the toolchain it ships with and never reads the `toolchain` line, so a runner with another patch release would pass silently: the gate therefore checks that `go env GOVERSION` equals the pin (§3.1, G-33). A `toolchain` line is optional: with or without one, and whether the `go` line names a language version (`go 1.26`) or a patch release (`go 1.27.4`), the pin is the release in the lock |
| Tool pins | `tools/go.mod` for module tools; `go-tops.lock` for downloaded binaries and the toolchain (§10) |
| golangci-lint | **v2.15.0** (exact; latest on 2026-11-17, released 2026-10-16; Go 1.27 support since v2.13.0) |
| gitleaks | **v8.30.1** (exact; pinned official secrets scanner for G-36; archive and executable SHA-256 values per platform in `go-tops.lock`, §10) |
| `gotestsum` | **v1.13.0** (exact; optional display wrapper over `go test -json`) |
| `govulncheck` | **v1.9.0** (exact) |
| `benchstat` | `golang.org/x/perf/cmd/benchstat` has no release tags, so a pseudo-version is pinned in `tools/go.mod` at adoption (§10); it runs at tier 2 only, on a host that matches `layers.bench.host` (§7) |
| Mutation engine | `overlay`, built into `gotops`, over `go test -overlay`. No separate tool, so no pin of its own; its mutator set and accounting are §6.4 |
| `goleak` | `go.uber.org/goleak` **v1.3.0** (exact; `goleak.VerifyTestMain` satisfies G-42 on every Go release; on 1.27 and later the `goroutineleak` profile in `runtime/pprof` is the standard-library alternative, with the limits §7 states) |

Tool versions were read from upstream release tags on 2026-11-17.

Protocol and package versions are **separate planes**, as in Rust-TOPS: a package release can
change code without changing the protocol, and a protocol change must bump the protocol version
and schema together. The report's `tool_version` is the version of the `gotops` that wrote it:
the module version its build reports, which is a release or, for an adopter that pins a commit
(D3 a), the pseudo-version of that commit under `go tool`; `0.0.0-dev` only for a development build.

---

## 3. Protocol model

### 3.1 Gate order

Gates run in this order. How a run proceeds past a failing gate, and which gates need which, is stated in §3.5.

| # | Gate | Command(s) | Pass condition |
|---|---|---|---|
| 1 | **Hygiene** | `go mod tidy -diff`; `go mod verify`; `go env GOVERSION` equals the pinned toolchain (§2); `golangci-lint fmt --diff`; `golangci-lint run` as the style pass (the kit's `.go-tops/golangci.yml`, named by `gates.hygiene.golangci_lint.config`, which `init` always writes; with the key absent the pass reads `.golangci.yml`; run from the module directory; JSON saved to `.go-tops/lint-style.json`, finding paths relative to the module); `govulncheck -json ./...`; dependency policy (the kit's `depguard` rules in that lint pass, so an adopter's own depguard rules stay in its own lint job; `go-licenses check` for the license allow list) | All clean; no reachable vulnerability |
| 2 | **Tests** | **One run** feeds gates 2, 3 and 4: `CGO_ENABLED=1 go test -json -race -shuffle=on -count=1 -coverprofile=.go-tops/cover.out -coverpkg=./... ./...` (includes `Example*` functions, the doc-test analogue). `-race` requires cgo on Linux; only darwin runs it without cgo | All pass; no race; at least one test ran |
| 3 | **Coverage** | the profile of that run, merged with integration data (`go build -cover`, `GOCOVERDIR`, `go tool covdata`); then **`test -s`** on the merged profile | Profile exists and is non-empty; class floors met, in statements (§6.1) |
| 4 | **CRAP** | native CRAP over the same profile + cyclomatic complexity (§6.2) | No production function above its cap (§6.2, §6.7) |
| 5 | **Mutation (diff)** | mutation engine restricted to lines changed against the merge base of `origin/main` (§6.4) | No unexplained survivor (`unexplained_survivors_max` is 0, §6.4) |
| 6 | **Class layers** | the layers that run a command (§7): timed fuzzing, stress, benchmark regression, allocation budgets, sanitizer legs for cgo classes, as the class requires. Allocation budgets are ceilings on `allocs/op` and gate at tier 1; time per op gates only at tier 2, on a host that matches `layers.bench.host`, with `benchstat` significance. Leak checks, seed replay and `synctest` tests run inside the test run of gate 2 and are not layers | Per-class (§5) |
| ★ | **Laws** | Go-TOPS analyzers (§8) | No `refuse`; no required law is `not-evaluated` (§3.3) |

★ The laws layer defines the floor and **executes last**, matching Rust-TOPS, where the laws layer
is tier 0 and runs after the mapped commands. Its laws with an `analyzer` reader are tier 0; its
laws with a `tool` reader are tier 1 (§3.2).

**One test run.** The suite runs once per gate run. Gate 2 parses the `go test -json` stream
natively: zero tests fails, skips are recorded, and so is the shuffle seed (the `-test.shuffle
<seed>` line each test binary prints). Gates 3 and 4 read the profile of the same run, so a
test cannot pass in one gate and be absent from another. With `-race` the cover mode is `atomic`.
`gotestsum` may wrap the same command for display; it is optional, and the gate reads the JSON,
not the wrapper's output.

**One lint pass per concern.** Gate 1 runs golangci-lint once, with the kit's style configuration
`.go-tops/golangci.yml` (`run.relative-path-mode: gomod`, so a finding's path is relative to the
module root whatever directory the gate runs in or the file sits in, and an anchored exclusion applies), and saves the JSON. There is no standalone `go vet`:
golangci-lint's `govet` runs the same analyzers. The laws layer runs its own pass with the kit's
law configuration (§8.1). The adopter's own `.golangci.yml` is never read by the law pass, and the style pass reads it
only when the key is absent, which `init` never leaves (it always writes the key), so the kit's
own config, which relies on that default, is the only exception. `init` never writes or changes
it: an adopter that already lints keeps its own rules in its own lint job, and the ledger counts findings under the kit's rules, so a repository whose own file is
looser starts its first ledger with the difference as carried debt (§6.7).

**The vulnerability layer is time-dependent.** `govulncheck` exits 0 with `-json` whatever it
finds, so the gate judges the parsed findings. The report records the database timestamp
(`db_last_modified` in the `config` message), and the layer is marked time-dependent: the same
commit can pass today and fail tomorrow, because the database moved. `-db <url>` points
`govulncheck` at a mirrored database, for a run that must be repeatable.

Step 6 mirrors Rust-TOPS's step 6 ("property tests, fuzz, Miri, Kani, Callgrind when the crate
class requires them") with Go-appropriate equivalents (§7).

### 3.2 Tiers

`gotops gate` runs every enabled layer **at or below `--max-tier`** (default **1**). A layer or
law above `--max-tier` is out of range: it is not run and is not counted against the run (§3.5).

Rust-TOPS defines tiers 0–5 (`RUST_TOPS.md` §3). Go-TOPS uses four:

| Tier | Purpose | Typical runtime | Contents |
|---|---|---|---|
| **0** | Floor, always on | seconds | Config and schema validation (`check`); the laws whose reader is `analyzer` |
| **1** | **Merge gate** (default) | minutes | Gates 1–5; the laws whose reader is `tool`; class layers that run a command at tier 1. Seed-corpus fuzz replay, leak checks and `synctest` tests run inside the test run of gate 2 and are not layers (§7) |
| **2** | **Deep / nightly** | tens of minutes to hours | Timed fuzzing; full-module mutation; long `-race -count=N` stress; benchmark regression vs baseline; full OS/arch/tag matrix |
| **3** | **Release** | variable | The four release layers of §7: `reproducible` (G-35), `binary-vuln` (`govulncheck -mode=binary -format json`), `api-compat` (G-22, `gorelease`/`apidiff`), `sbom-sig` (SBOM and signature/attestation); the laws in `laws.release_required` |

**What `--max-tier 0` judges.** Tier 0 judges the laws whose reader is `analyzer`: each reads
files itself (`go.mod`, the config, source syntax) and needs no other layer's output. It does
not judge the laws whose reader is `tool`. Those map the output of a tier 1 layer (G-12 reads
the law pass's lint JSON, §8.1; G-40 the `govulncheck` output) and are judged at tier 1. In a `--max-tier 0` run
they are out of range: listed as `not-evaluated` with reason `input_missing` and in the report's
out-of-range list, and they do not fail that run (§3.3). A `--max-tier 0` run leaves every
required `tool`-reader law out of range, so it ends `partial`, never `pass`: it means the tier 0
checks passed, not that the gate did, and CI refuses it (§3.4 rule 6).

### 3.3 Verdicts

<!-- tops-core:begin verdicts -->
There are two vocabularies: **outcomes** for layers and **verdicts** for laws. They share no
value, so a value never means two things.

**Casing.** Every enum value is lower case. Words in an outcome or a verdict are joined with `-`
(`not-run`, `not-evaluated`), words in a reason code with `_` (`no_reader`), and JSON object keys
use `snake_case`. Prose, config and the report spell each value the same way.

**Layer outcomes** say what one layer did in one run.

| Outcome | Meaning | Effect on the gate |
|---|---|---|
| `pass` | The layer ran and its rule is met | none |
| `fail` | The layer ran and its rule is broken | **fails** |
| `skip` | The class does not require the layer, or `go-tops.yaml` sets it `enabled: false` with a `reason` (a class layer of §7 needs no more; the `crap` and `mutation` gates also need an unexpired `expires`; `hygiene`, `tests` and `coverage` cannot be turned off) | Printed with the reason; the layer is not enabled, so it is not counted |
| `not-run` | The layer is enabled and in range but has no command mapped | **fails** |
| `not-reached` | The layer is enabled and in range and has a command, but a layer it needs did not pass, or `--fail-fast` stopped the run before it (§3.5) | **fails** |
| `vacuous` | The layer ran and had nothing to judge, in the one place this spec allows that: an empty mutation diff (§6.4) | Printed and counted for nothing: neither a pass nor a failure |
| `tool-missing` | A tool the layer maps could not be found | **fails** |

Everywhere else an empty result is `fail` (§3.4 rule 5).

**Law verdicts** say what one law found.

| Verdict | Meaning | Effect on the gate |
|---|---|---|
| `allow` | The law was judged and the code meets it | none |
| `ack` | The law found an instance of a soft rule and the instance carries a recorded acknowledgement (below) | none, within the limit below |
| `held` | Under `ratchet`, an instance counted within its ledger `laws` entry for that law and file (§6.7) | none |
| `refuse` | The law found an instance it forbids, or an instance of a soft rule with no acknowledgement | **fails** |
| `not-evaluated` | The law could not be judged. It carries one reason code | **fails** when the law is required (below); otherwise counted and never blocking |

**Reason codes.** Every `not-evaluated` carries exactly one.

| Code | Meaning |
|---|---|
| `no_reader` | No reader can judge the law in this run: it is `attested` and not yet attested, it is `tbd`, or its analyzer is not built |
| `config_off` | The linter, setting or layer the law reads is switched off: a `tool` reader that finds errcheck, or its `check-blank` setting, off for G-12; a feeding layer set `enabled: false` |
| `input_missing` | The output the reader needs was not produced: the layer that makes it was `not-run`, `not-reached` or `tool-missing`, or is above `--max-tier` |

**Required laws.** The class profile's `laws.required` lists the laws the class cannot go
without. A required law that is `not-evaluated` **fails the gate, whatever the reason**. A law
outside the list that is `not-evaluated` is counted in the report and never blocks. A required
law above `--max-tier`, or left out by `--only`, is out of range: the report lists it as out of
range and the run ends `partial` (below). A profile's `laws.required` holds only laws at or below
the drop-in's maximum tier, 1, so the merge gate judges every required law and this rule binds in
full there. Switching off the linter behind a required law therefore fails the gate, and a
`not-evaluated` law is never read as `allow`.

**Release-required laws.** A profile's `laws.release_required` lists the laws judged only at
tier 3: `G-35` for every class, and `G-22` for `library-core`. At a run below tier 3 they are
out of range, and because they are not in `laws.required` that never makes the run `partial`.
At tier 3 a release-required law that is `not-evaluated` **fails the gate**, whatever the
reason; one left out by `--only` is out of range and makes the tier 3 run `partial`. The key
exists so a merge gate judges every law it can, while the release gate can require more.

**Run outcome.** The report's summary has one outcome for the whole run: `fail` when any layer or
law fails by the tables above; `partial` when nothing in range failed but a required law is out
of range, because the run did not judge everything the class requires; `pass` only when the run
judged every required law and nothing failed. A `partial` run exits 0, so a developer can run a
narrow range, but it is never reported as a pass, its text output says `PARTIAL`, and CI refuses
it (§3.4 rule 6, §12.2).

**Severity and acknowledgement.** Each law has a severity in §8.2: **R** or **A**. An instance of
an R law is `refuse`. An instance of an A law is `ack` when it carries a recorded
acknowledgement and `refuse` when it does not. A recorded acknowledgement is an inline `//tops:ack G-NN <reason>` comment, where
`<reason>` is free text of at least three words, or an entry (law, file, reason, owner) in
`.go-tops/acks.yaml` (`laws.ack_ledger`). The comment carries the reason only; the file entry
carries reason and owner (§13 rule 6). A law whose catalog severity is **R** is never ackable:
an inline comment or a file entry for it counts toward the `suppressions` ledger (§6.7) but
does not change its verdict, which stays `refuse`. Under
`hard` an `ack` does not fail. Under `ratchet` the acknowledgements for a law in a file are
counted against that file's `suppressions` entry for the law (§6.7): up to the entry they are
`ack`, and when the count is above the entry the law's verdict for that file is `refuse`.
<!-- tops-core:end verdicts -->

### 3.4 Stated rules (policy)

These are inherited in spirit from Rust-TOPS and stated as protocol rules:

1. **Oracle first.** Write the oracle from the *contract* before the code. Tests derived from a
   function body freeze current behavior, including bugs.
2. **Scar-guard.** Do not split functions only to lower a CRAP score. Reviewers may reject a
   change whose only effect is to move complexity across function boundaries.
3. **Do not weaken a law** so a check passes. Fix the code, or change the law through the protocol
   change process (§13), never inline.
4. **Schema precedence.** When prose and schema disagree, fix the schema first, then the prose.
5. **No silent empties.** A coverage profile, CRAP report, or test result that is empty fails the
   gate. A green run that measured nothing is a defect. `vacuous` is for the empty mutation diff
   only (§3.3).
6. **No dry or partial gates in CI.** `--dry-run`, any "names-only" mode and any range that
   leaves a required law out of range (a `--max-tier` below its reader, or an `--only` that
   excludes it) must be refused when `CI=true`. Such a run would end `partial` (§3.3).
7. **Required means judged.** A law the profile requires that was not judged fails the gate,
   whatever the reason (§3.3).

### 3.5 Run order

`gotops gate` runs **every** enabled layer in range, in the order of §3.1 with the laws last, so
that one run shows every refusal. A layer that fails does not stop the layers that do not depend
on it. This replaces the stop-at-the-first-failure behavior of §3.1.

A layer that needs another is `not-reached` when the other is not `pass`:

| Layer | Needs |
|---|---|
| Coverage | Tests |
| CRAP | Coverage |
| Mutation | Tests (green) |
| A law whose reader is `tool` | The output it maps: the law pass (§8.1) for a delegated linter, the layer that makes it otherwise. Only that law is affected: it is `not-evaluated` with reason `input_missing`, and the laws layer still runs |

Hygiene, tests and the class layers need nothing.

- `--fail-fast` stops the run after the first layer that is `fail`, `not-run` or `tool-missing`.
  Every enabled layer in range that has not run is then `not-reached`.
- **Fewer ran than enabled fails.** The report records the number of layers enabled in range and
  the number that ran (outcome `pass`, `fail` or `vacuous`). The gate fails when they differ.
- `--only <layer>` runs that layer and the layers it needs. The others are out of range, and a
  required law among them makes the run `partial` (§3.3), which CI refuses.
- There is no `--changed`. The CRAP layer covers every production function on every run, and the
  mutation layer is scoped by `--base` (§6.4).

---

## 4. Quick start

### 4.1 Copy the files

For a new repo, copy the drop-in set and replace the placeholders:

| File | Purpose | Placeholders |
|---|---|---|
| `go-tops.yaml` | Protocol config (§9) | `{MODULE}`, `{CLASS}` |
| `go-tops.lock` | Pins for downloaded binaries and the Go toolchain (§10) | generated |
| `tools/go.mod`, `tools/go.sum` | Pins for every module tool, run with `go tool -modfile=tools/go.mod` (§10). Where `tools/go.mod` exists, because the adopter pinned `gotops` first (§4.2), `init` adds the kit's missing pins to it and removes no line; a kit tool pinned at another version is a configuration error | generated |
| `AGENTS.md` | Agent-facing commands and rules (template: `config/AGENTS.template.md`). `init` writes its block between `<!-- go-tops:begin -->` and `<!-- go-tops:end -->` | `{PROTOCOL}`, `{MODULE}`, `{CLASS}`, `{ENFORCE}`, `{COVERAGE_FLOOR}`, `{CRAP_CAP}` |
| `GO-TOPS.md` | Adoption record (§13) | generated |
| `.go-tops/golangci.yml` | The kit's golangci-lint v2 config for gate 1, **style only**: no law reads it (§8.1). `gates.hygiene.golangci_lint.config` names it, and `init` always writes the key (with the key absent the style pass reads `.golangci.yml`). It sets `run.relative-path-mode: gomod` and carries errcheck `check-blank`, `check-type-assertions` and the same `exclude-functions` list as the law pass (§8.1). The adopter's own `.golangci.yml` is never written, overwritten or changed | generated |
| `.gitignore` | `init` writes its block between `# go-tops:begin` and `# go-tops:end` and changes nothing outside the markers: `.go-tops/*`, then `!.go-tops/baseline.json`, `!.go-tops/acks.yaml`, `!.go-tops/survivors.yaml` and `!.go-tops/golangci.yml`, so a gate run's own files (the report, the coverage profile, the lint output, the downloaded binaries) are never committed and the ledgers and the kit config are | generated |
| `.go-tops/baseline.json` | Ratchet baseline (§6.7); written by `gotops baseline`, not by hand | generated |
| `.github/workflows/go-tops.yml` | CI floor (§11) | `{GO_FLOOR}`, `{GO_CURRENT}`, `{PRIMARY_PKG}` |
| `.github/CODEOWNERS` | A fragment covering the files that can weaken the gate (§11) | `{OWNER}` |
| `go.mod` | The `go` line, at or above the protocol floor (§2), and optionally a `toolchain` line. `{GO_FLOOR}` is the release or language version the module's `go` line names | `{GO_FLOOR}` |
| `justfile` | Front door recipes | |

### 4.2 Or install the orchestrator

```bash
mkdir tools && go mod init -modfile=tools/go.mod <module>/tools
go get -tool -modfile=tools/go.mod github.com/Hedronite/go-tops/cmd/gotops@<ver>
go tool -modfile=tools/go.mod gotops init --class binary-cli   # writes the drop-in set
go tool -modfile=tools/go.mod gotops check                     # validates config
go tool -modfile=tools/go.mod gotops gate                      # runs the gates (tier ≤ 1)
```

`init` writes the drop-in set above, pins the tools in `tools/go.mod`, and generates
`go-tops.lock`, so the first `gate` is already pinned. It writes no laws config: the kit embeds
it (§8.1). Where `AGENTS.md` already exists, `init` touches only the block between its markers
(§12.1).

### 4.3 Nix (optional)

An optional flake overlay exposes `gotops` and the analyzer bundle, and a `nix flake check`
verifies the law catalog names. Low priority; ship after the CLI is stable (§15).

---

## 5. Classes and profiles

A **class** describes what kind of Go code a module is. The class selects the profile: floors,
required layers, and CRAP caps. A repo declares one class per module (workspace roots use
`workspace-root` and delegate to member modules).

### 5.1 Class catalog

The schema permits twelve classes. **Launch profiles** ship for the three classes the Hedronite
repos are: `binary-cli`, `binary-service` and `library-core`. The other nine, `tui-app` and
`concurrency-runtime` among them, are schema-valid but profile-less until a repo needs one; such
a repo sets `class` and states every threshold in its own `go-tops.yaml`, each at or stricter than
the §5.2 column for its class.

| Class | Typical code | Launch profile? |
|---|---|---|
| `library-core` (default) | Reusable library with a stable API | **Yes** |
| `binary-cli` | Command-line programs | **Yes** |
| `tui-app` | Bubble Tea (or similar) terminal programs | No (schema-valid; written when a repo needs it) |
| `binary-service` | HTTP/gRPC services, exporters, daemons | **Yes** |
| `concurrency-runtime` | Schedulers, pools, pipelines, queue/worker frameworks | No (schema-valid; written when a repo needs it) |
| `library-util` | Small helper packages, low API stability | No |
| `parser-codec` | Parsers, encoders/decoders, protocol code | No (high priority next) |
| `unsafe-kernel` | Heavy `unsafe` / low-level memory code | No |
| `cgo-bridge` | cgo and foreign-function boundaries | No |
| `codegen` | Generators, analyzers, `go generate` tools (the proc-macro analogue) | No |
| `embedded-tinygo` | TinyGo / constrained targets (the `no-std-embedded` analogue) | No |
| `workspace-root` | `go.work` root coordinating modules | No |

### 5.2 Proposed floors by class

All numbers are **proposed** defaults. Tune on real repositories before 1.0.

| | `library-core` | `binary-cli` | `tui-app` | `binary-service` | `concurrency-runtime` |
|---|---|---|---|---|---|
| Statement coverage floor | 85% | 70% | 65% (model/update logic) | 75% | 90% |
| CRAP cap | 8 (provisional) | 10 | 8 (provisional) | 10 | 8 (provisional) |
| `unexplained_survivors_max` | **0** | **0** | **0** | **0** | **0** |
| Race detector | required | required | required | required | required (+ stress) |
| Leak detection (law G-42, §8.2; `goleak` on any release, or the `goroutineleak` profile on Go 1.27 and later) | G-42 applies | G-42 applies | G-42 applies | G-42 applies | G-42 applies |
| `synctest` for time/concurrency | in the test run; G-08 forbids `time.Sleep` as a wait | in the test run; G-08 | in the test run; G-08 | in the test run; G-08 | in the test run; G-08 |
| Fuzz targets (law G-43, on `layers.fuzz.targets`) | exported decoders | flag/arg parsers | input parsing | request decoders | queue/codec boundaries |
| Benchmark regression gate | tier 2 | no | no | tier 2 | tier 2 |
| API-compat check | tier 3 | no | no | no | tier 3 |
| Extra laws | G-21–G-24 | G-41 | **G-10** | G-19, G-20 | G-01–G-09 |

There is one CRAP cap per class, the same for every author: the gate is the same for humans and
agents (§1.1). What a cap means is stated in §6.2: at full coverage it is a ceiling on
complexity. How the cap binds under each enforcement mode, including what an existing function
above it may do, is stated once, in §6.7. No class is uncapped: `tui-app` and
`concurrency-runtime` have no launch profile (§5.1) and no measurement, so each takes 8, the
strictest launch cap, as a provisional value until a repo of the class is measured. A class
with no column and no profile at all (`library-util`, `parser-codec`, `unsafe-kernel`,
`cgo-bridge`, `codegen`, `embedded-tinygo` and `workspace-root`) takes the same provisional cap,
8, and the strictest floor in the table above, 90%, until it has a profile.

**Where the caps come from.** The launch caps are `binary-cli` 10, `binary-service` 10 and
`library-core` 8. They come from a measurement, not from another protocol:
`calibration/2026-11-probe/` records a syntactic probe over five Hedronite Go repos, 761
production functions at 88% statement coverage with every suite green. Under the 0.4.0 rule
(error guards discounted, guard bodies left out of coverage) 192 of the 761 functions are over a
cap of 6, 136 are over 8 and 90 are over 10. Of the functions over 10, 67 are over it by
complexity alone, which no test can change. A cap of 6 would fail about one function in four in
well-covered repos; near 10 the coverage term starts to do work (§6.2, worked examples).
`library-core` keeps the stricter value, as it did when the caps were 4 and 6. Its numbers, cap 8
and floor 85%, are **provisional** until a `library-core` tree is measured: the native repeat of
the probe (`calibration/2026-11-crap/`) agreed with it, and the 2026-12 record of the four gated
trees (`calibration/2026-12-m6/`), which moved no cap or floor, holds no `library-core` tree. The
caps of `tui-app` and `concurrency-runtime` are provisional too: they take 8 because nothing has
been measured for them. A higher number is not a weaker gate by itself: the ratchet (§6.7) and
mutation (§6.4) carry the rest.

### 5.3 Profile file shape

A profile is a file in `profiles/`. It has the same shape as `go-tops.yaml` (§9) and is
validated by the same schema, `schema/go-tops.schema.json` (§18); it omits `module` and
`version`. The three launch profiles follow. Docs CI keeps each block identical to its file and
validates the file against the schema.

A profile does not list which laws apply: that is the `classes` list of each law file (§8.3). It
lists in `laws.required` the laws whose `not-evaluated` fails the gate (§3.3): every active law
that applies to the class, has a live reader in this release and is at tier 1 or below
(`Applicable(class) && judged && tier <= 1`): 31 for `binary-cli`, 32 for `binary-service` and
34 for `library-core`. A law with no reader yet (G-41 is attested and G-29 is planned)
applies to the class and is reported, and joins the required set when its reader lands. It lists
in `laws.release_required` the release laws a release run must judge: G-35 for every class, and
G-22 for `library-core` (§3.3). The CRAP caps and floors are those of §5.2. A repo declares the
fuzz functions it runs in `layers.fuzz.targets` and the functions G-43 expects to be fuzzed in
`layers.fuzz.calls` (§7).

<!-- go-tops:example path=profiles/binary-cli.yaml schema=schema/go-tops.schema.json -->
```yaml
# profiles/binary-cli.yaml
class: binary-cli
protocol: "1.3.0"
gates:
  coverage: { statements_floor: 70 }
  crap: { cap: 10, complexity: { err_guard_discount: true, wrap_functions: [] } }
  mutation: { unexplained_survivors_max: 0 }
layers:
  fuzz: { targets: [] }               # arg and flag parsers: the repo declares the globs (G-43)
  bench: { enabled: false, reason: "binary-cli does not gate benchmarks" }
laws:
  required: [G-02, G-05, G-06, G-07, G-08, G-11, G-12, G-13, G-15, G-16, G-17, G-18, G-19, G-25, G-26, G-27, G-31, G-32, G-33, G-34, G-36, G-37, G-38, G-39, G-40, G-42, G-43, G-44, G-45, G-46, G-47]
  release_required: [G-35]
```

<!-- go-tops:example path=profiles/binary-service.yaml schema=schema/go-tops.schema.json -->
```yaml
# profiles/binary-service.yaml
class: binary-service
protocol: "1.3.0"
gates:
  coverage: { statements_floor: 75 }
  crap: { cap: 10, complexity: { err_guard_discount: true, wrap_functions: [] } }
  mutation: { unexplained_survivors_max: 0 }
layers:
  fuzz: { targets: [] }               # request decoders: the repo declares the globs (G-43)
  bench: { regression_pct: 5 }
laws:
  required: [G-02, G-05, G-06, G-07, G-08, G-11, G-12, G-13, G-15, G-16, G-17, G-18, G-19, G-20, G-25, G-26, G-27, G-31, G-32, G-33, G-34, G-36, G-37, G-38, G-39, G-40, G-42, G-43, G-44, G-45, G-46, G-47]
  release_required: [G-35]
```

<!-- go-tops:example path=profiles/library-core.yaml schema=schema/go-tops.schema.json -->
```yaml
# profiles/library-core.yaml
class: library-core
protocol: "1.3.0"
gates:
  coverage: { statements_floor: 85 }
  crap: { cap: 8, complexity: { err_guard_discount: true, wrap_functions: [] } }   # provisional (§5.2)
  mutation: { unexplained_survivors_max: 0 }
layers:
  fuzz: { targets: [] }               # exported decoders: the repo declares the globs (G-43)
  bench: { regression_pct: 5 }
laws:
  required: [G-02, G-05, G-06, G-07, G-08, G-11, G-12, G-13, G-15, G-16, G-17, G-18, G-19, G-21, G-23, G-24, G-25, G-26, G-27, G-31, G-32, G-33, G-34, G-36, G-37, G-38, G-39, G-40, G-42, G-43, G-44, G-45, G-46, G-47]
  release_required: [G-22, G-35]
```

---

## 6. Scoring and reporting model

### 6.1 Coverage

- Unit: **statements**, not lines. Go's profile counts statements (`NumStmt` per block), and
  every coverage figure, floor and key in this spec is a percentage of statements. Go has no
  native branch coverage (§15.2).
- Source: the profile of the one test run (§3.1: `-coverprofile` with `-coverpkg=./...`), merged
  with integration runs (`go build -cover` + `GOCOVERDIR` + `go tool covdata merge/textfmt`).
  With `-race` the cover mode is `atomic`. The recipe for merging a `go test` profile with
  `GOCOVERDIR` data is **[verify]** at M1; the route to test is
  `go test -cover ... -args -test.gocoverdir=DIR`, then `covdata merge`, then `textfmt`.
- Floors per class (§5.2) live in `go-tops.yaml` as `gates.coverage.statements_floor`.
- Gate fails when the profile is missing or empty (`test -s`), or holds no block of a production
  file (§3.4, rule 5).
- Coverage is computed on the module's own packages. Generated files (`*.gen.go`,
  `// Code generated ... DO NOT EDIT.`) are excluded unless `gates.coverage.exclude_generated` is
  `false`; a per-file inclusion allowlist is roadmap work.

### 6.2 CRAP

```text
CRAP(f) = comp(f)² × (1 − cov(f))³ + comp(f)          cov(f) ∈ [0,1]
```

- `comp(f)` = cyclomatic complexity of function `f` computed from the AST (§6.3).
- `cov(f)` = statement coverage of `f` from the merged profile, guard-neutral (§6.3): the sum of
  `NumStmt` over the profile blocks inside `f` whose count is above zero, divided by the sum of
  `NumStmt` over all blocks inside `f`, closures included. A function that has statements and no
  block in the profile has `cov(f) = 0`. A function with no statements left after §6.3 has
  `cov(f) = 1`. A profile that holds no block of any production file fails the layer (§3.4,
  rule 5).
- **Cap:** one per class (§5.2), the same for every author. There is no authorship marking: a
  marker that changes the cap is a marker an agent can choose. A function meets the cap when
  `CRAP(f) ≤ cap`, computed in `float64` and compared unrounded.
- **What the cap means.** At full coverage `cov(f) = 1` and `CRAP(f) = comp(f)`, so the cap is a
  ceiling on complexity. A function whose `comp(f)` is above the cap fails at every coverage
  level. A function whose `comp(f)` equals the cap passes only at `cov(f) = 1`. A function below
  the cap passes once its coverage is high enough, and needs less the further below the cap it
  sits. Coverage lowers the score of a function inside the ceiling; it never lifts one over it.
- **Scope:** every production function of the module's own packages, on every run, at every tier
  that runs the layer. Excluded: `_test.go` files, generated files (as in §6.1: `*.gen.go` and
  files with a `// Code generated ... DO NOT EDIT.` header) and `testdata/` directories. Nothing
  else is excluded; a function leaves the cap check only through an exemption (§6.8). A function
  in a file the run does not compile is not excluded either: it is not measured on that run, as
  the next bullet says. There is no diff scope for CRAP: a function's score also moves when a
  test is deleted, and the function itself does not change. The module-wide report is the output
  of every run, not a separate mode.
- **Files the run does not compile.** A coverage profile holds blocks only for the files the test
  build compiled. A file that the run's `GOOS`, `GOARCH`, build tags or `CGO_ENABLED` leave out
  (`dial_windows.go` on a Linux run) has none, and scoring its functions from that profile would
  give them `cov = 0` for a reason no test could change. So the layer **measures** a function
  when its file is one the `go` command selects for its package in this run, and does **not
  measure** the others on that run. Function identity (§6.7) is still computed over every `.go`
  file in the directory, whatever its tags, so a function has one key on every run, measured
  there or not. A function that is not measured is never passed:
  - The report counts these functions in `crapDetails.not_measured` (§12.3), and the text output
    prints the count on every run where it is above zero. A run measures every function whose
    file its own build compiles, so each leg of §11 measures what its build compiles. A function
    in a file that no leg compiles is not measured on any run, and the report counts it on
    every run.
  - Complexity needs no coverage. A function that is not measured still has `comp(f)`, computed
    from its source loaded for its own `GOOS` and `GOARCH` where the toolchain can type it, and
    otherwise with the guard discount off, which can only raise `comp(f)`. Because
    `CRAP(f) ≥ comp(f)` at every coverage (see "What the cap means"), a function that is not
    measured and whose `comp(f)` is above the cap fails like any function over the cap, unless an
    exemption (§6.8) covers it. Its row in the report has `null` for `cov_pct` and `crap`. On a
    leg that compiles the function it is scored and judged against the cap like any function
    (§6.7).
  - A function that is not measured and whose `comp(f)` is at or under the cap is counted and not
    judged on that run. That is not a pass: a run that measures it judges it.
- **Enforcement** is set by `enforce` and stated once, in §6.7. This section defines the score,
  the cap and the scope; it does not say which functions may exceed the cap under which mode.
- **Implementation:** native (not shelled out), so the formula, counting rule, and thresholds are
  protocol-controlled. Existing tools (`crap4go`, `gaze`) are useful cross-checks **[verify]**.

**Worked examples.** Every value is `CRAP = comp² × (1 − cov)³ + comp`, shown to one decimal;
a function is judged on the unrounded value.

| # | Case | Cap | `comp(f)` | Covered / total statements | `cov(f)` | `CRAP(f)` | Result |
|---|---|---|---|---|---|---|---|
| 1 | Complex and half-tested | 10 | 14 | 52 / 100 | 52.0% | 35.7 | fails |
| 2 | Under the cap, tested enough | 10 | 8 | 70 / 100 | 70.0% | 9.7 | meets |
| 3 | The same function, fewer tests | 10 | 8 | 68 / 100 | 68.0% | 10.1 | fails |
| 4 | At the cap, fully covered | 10 | 10 | 40 / 40 | 100.0% | 10.0 | meets |
| 5 | Above the cap, fully covered | 10 | 11 | 44 / 44 | 100.0% | 11.0 | fails at every coverage |
| 6 | `library-core`, at the cap, fully covered | 8 | 8 | 40 / 40 | 100.0% | 8.0 | meets |
| 7 | The same function, one statement short | 8 | 8 | 99 / 100 | 99.0% | 8.0 (8.000064) | fails: compared unrounded |
| 8 | Three guards discounted, guard bodies untested, guard-neutral coverage | 8 | 6 | 14 / 17 | 82.4% | 6.2 | meets |
| 9 | Row 8 with the guard bodies kept in coverage | 8 | 6 | 14 / 20 | 70.0% | 7.0 | meets, charged for what the discount forgave |
| 10 | Row 8 with `err_guard_discount: false` | 8 | 9 | 14 / 20 | 70.0% | 11.2 | fails |
| 11 | Dispatch table with `shape: table-switch` (§6.8) | 10 | 30 | 31 / 31 | 100.0% | 30.0 | over the cap; exempt, still printed |

Row 11 is a function whose body is one `switch` with 29 `case` clauses and a `default`, each
clause a single `return`: `comp` is 1 + 29 = 30 (the `default` is not counted), and the
statements are the `switch` itself and the 30 clause bodies, 31 in all, every one covered.
That is the table shape §6.8 defines.

Rows 8 to 10 are one function of 20 statements: 3 sit in the bodies of guards that meet §6.3, and
none of those 3 is covered; 14 of the other 17 are covered. Row 8 leaves the 3 out of both terms
(14 of 17). Row 9 shows what leaving them in would charge (14 of 20). Row 10 turns the discount
off, so the function has comp 9 and its guard bodies count.

The coverage a function needs follows from the formula: it meets a cap when
`cov(f) ≥ 1 − ((cap − comp(f)) / comp(f)²)^(1/3)`. Rounded up to 0.1%:

| Cap | `comp(f)` | Minimum `cov(f)` |
|---|---|---|
| 10 | 5 | 41.6% |
| 10 | 8 | 68.6% |
| 10 | 9 | 76.9% |
| 10 | 10 | 100.0% |
| 8 | 5 | 50.7% |
| 8 | 6 | 61.9% |
| 8 | 7 | 72.7% |
| 8 | 8 | 100.0% |

### 6.3 Complexity counting rule

Baseline (matches `gocyclo`): `1 + #(if) + #(for) + #(range) + #(case) + #(comm) + #(&&) + #(||)`.

- `default:` clauses in `switch` and `select` are not counted, so an n-way branch adds n − 1,
  as in classical McCabe.
- Function literals are counted inside the function that contains them. A closure is not a
  place to hide branches. Package-level function literals are scored on their own.

**Error guards.** Counting every `if err != nil { return err }` as a decision charges the most
for handling errors properly, and rewards the shortcuts that avoid the guard: `x, _ := f()`,
`must(f())`, and `panic`. The profile key `complexity.err_guard_discount` (default **`true`** in
every class) gives weight 0 to a guard that meets all of these:

- it is an `if` statement with no `else`, whose condition is exactly `x != nil`, where `x` is an
  identifier of type `error` assigned by the statement just before the `if` or in its init
  clause. The guard matches any such identifier, not only one spelled `err`: the discount follows
  what the code does, and a variable's name neither earns it nor loses it. Below, `err` stands
  for that identifier;
- its body is exactly one `return` statement, and the last result of that `return` is one of:
  that `err`; a call to `fmt.Errorf` whose format is a string literal and whose operand for one
  of its `%w` verbs is that `err`; or a call to a function listed in `complexity.wrap_functions`
  with that `err` as an argument. A bare `return` does not qualify.

A guard that logs, swallows the error, does other work, or classifies the error is counted
normally (and `nilerr` flags the swallowing case). A condition that tests `errors.Is`,
`errors.As` or a comparison with a sentinel is a decision and counts. A `fmt.Errorf` that formats
`err` with `%v`, or with no verb, does not wrap it and counts.

**Wrap functions.** `complexity.wrap_functions` lists the functions a repo calls instead of
`fmt.Errorf` to wrap an error. An entry is `import/path.Name`, matched against the import path of
the called function's package, as the file imports it, and its name. The default is the empty
list. List only a function whose result wraps its error argument, so that `errors.Is` finds that
argument through the result. The list sits in `go-tops.yaml`, which CODEOWNERS covers (§11).

**Guard-neutral coverage.** The discount applies to both terms of CRAP. The statements inside the
body of a discounted guard leave the numerator and the denominator of `cov(f)`: the profile
blocks that lie within the guard's body are not counted for `f`. A function is not charged in
coverage for what it was forgiven in complexity. Guard bodies are the least-tested statements in
real Go, and without this rule the untested error return the discount forgives in `comp(f)` is
charged again in `cov(f)`. When `err_guard_discount` is `false` no guard is discounted: its
decision counts in `comp(f)` and its body counts in `cov(f)`.

The discount only makes sense if discarding the error is caught. The kit's `.go-tops/golangci.yml`
therefore sets errcheck `check-blank: true` and `check-type-assertions: true`, and G-12 judges
those settings (§8.1).

Keep the key explicit in every config so scores are comparable across repos.

### 6.4 Mutation

- **Engine:** `overlay`, the mutation runner inside `gotops`. It is the only engine:
  `gates.mutation.engine` accepts `overlay` and nothing else, and that is the default (§9).
  There is no external engine, so there is no engine pin, config file or environment variable
  to obey or to ignore. A mutant is a copy of one source file, written to a temporary directory
  outside the work tree and given to the `go` command with `-overlay`. The module is never
  copied. In the work tree the engine writes only `.go-tops/mutation.diff` and the report
  (§12.3). A mutant's tests run in the package's own directory, as under `go test`, and what
  they write there stays.
- **Mutator set:** six mutators, each replacing one token:

  | Mutator | Replaces |
  |---|---|
  | `ARITHMETIC_BASE` | `+` with `-`, `-` with `+`, `*` with `/`, `/` with `*`, `%` with `*` |
  | `CONDITIONALS_BOUNDARY` | `<` with `<=`, `<=` with `<`, `>` with `>=`, `>=` with `>` |
  | `CONDITIONALS_NEGATION` | `==` with `!=`, `!=` with `==`, `<` with `>=`, `<=` with `>`, `>` with `<=`, `>=` with `<` |
  | `INCREMENT_DECREMENT` | `++` with `--`, `--` with `++` |
  | `INVERT_LOGICAL` | `&&` with `\|\|`, `\|\|` with `&&` |
  | `INVERT_NEGATIVES` | `-` with `+` |

  `INVERT_NEGATIVES` replaces a unary `-`, and the other mutators but `INCREMENT_DECREMENT`
  replace a binary operator, so a `-` gets one mutant and an assignment such as `+=` gets none.
  There is one mutant for each mutator that applies to a token on a changed line, and none on an
  unchanged line. Only the token's bytes change, so every other position, comment and directive
  in the file stays as it was.
- **The unmutated run:** the tests of each package with a changed production line run once on
  the unmutated files, as `go test` with `-coverprofile` and without `-coverpkg`. They must pass, or the layer
  fails and no result counts. This run gives the coverage that the mutant runs use, and its wall
  time is the package's baseline time. The coverage profile of the tests gate, which counts
  every package's tests, is never used for it.
- **Which mutants are run:** a mutant in a function body is run when the coverage block that
  holds its position ran; otherwise it is `NOT COVERED`. A `NOT COVERED` mutant is neither
  compiled nor run, so one that would not compile is a survivor, not `NOT VIABLE`. Three
  positions have no coverage block of their own:
  - an expression of a `case` clause in a `switch`, a type `switch` or a `select` (the send or
    receive of a `select` case included) takes the block in which that statement starts, so the
    tests judge it whenever the statement was reached, whether or not the clause's body ran;
  - a position in a statement that no block holds, such as code that follows a function literal
    in the same statement, takes the block in which the statement starts (the literal's body has
    blocks of its own);
  - a package-level `const`, `var` or `type` declaration has no coverage at all, so its mutants
    are always run (the body of a function literal in one has blocks of its own).
- **Which tests judge a mutant:** the tests of the mutant's own package, and no other package's,
  except that a package with **no test files** is mutated against the packages that directly
  import it (§6.4, "A package with no tests"). A test that imports the package through an
  intermediate package does not count; only a direct importer does.
- **How a mutant is run:** `go test -c -vet=off -overlay=<file> -o <binary> <package>` builds
  the package's test binary with the build of the gate run (its tags, `CGO_ENABLED`, `GOOS` and
  `GOARCH`), and the binary is run in the package's directory with `-test.failfast`, without
  `-race` and without `-shuffle`. It is run as `go test` runs a test binary: with
  `-test.paniconexit0`, with `-test.timeout` set to the run's time limit, and with the `bin`
  directory of `GOROOT` first on `PATH`.
- **A mutant is `killed` only by tests that pass without it:** the unmutated test binary, built
  and run the same way, must pass before the package's first mutant and again after its last,
  or the layer fails and no result counts. The second run catches what a mutant's run leaves
  behind: one stopped part way can leave a file that makes every later run fail. A package with
  no test files has no binary of its own; it is judged by its direct importers, below.
- **Only a test kills.** `-vet=off` is required: `go test` runs `go vet` checks first, and a
  mutant that `vet` rejects (`x != 1 || x != 2`, for one) would fail the build and count as
  killed with no test involved.
- **Compile check:** a mutant whose compile exits with an error is `NOT VIABLE`.
- **Bounds:** at most four mutants are in progress at once, no more than `GOMAXPROCS` and at
  least one. They compile in parallel. The test binaries of one package run one at a time,
  because they share its directory; binaries of different packages can run at the same time. A
  mutant's test run is stopped, and the mutant is `TIMED OUT`, after five times the package's
  baseline time and never less than 10 seconds, counted from the start of its binary. The
  compile has its own limit, five times the baseline time and never less than 60 seconds, and a
  compile that exceeds it fails the layer.
- **Per-mutant memory ceiling.** A mutant's test binary and every process in its group must not
  exceed `gates.mutation.max_rss_mb` MiB of resident set, sampled by the runner. The ceiling is
  sampled, not exact: the runner reads the group's RSS on an interval (25–50 ms) and SIGKILLs
  the group when the reading is over the ceiling, so a fast allocator can overshoot between
  samples. A mutant stopped this way is `CAPPED`; the sample that stopped it and the ceiling are
  recorded in the layer's details. The ceiling starts with the test binary, after the
  per-package lock, like the time limit. The default is 4096 MiB; the minimum is 64. On a
  platform with no enforceable address-space limit (macOS rejects `RLIMIT_AS` and `RLIMIT_DATA`)
  the sampled monitor is the mechanism, and on Linux it is used too so the two legs report the
  same status.
- **A package with no tests.** When a mutated production package has no `_test.go` files, the
  runner lists the packages that directly import it, keeps those with test files, and takes the
  first four by import path. It builds each importer's test binary with
  `-coverpkg=<mutated package>` (so the mutated package's blocks are attributed) and runs the
  mutants in those binaries under the same limits. A mutant is `killed` when any such test
  binary fails; it is `NOT COVERED` only when no direct importer has tests. The report's
  mutation details name the importer set (`importers`), and a package that is its own importer
  through an external test package is not counted twice.
- **Stopping a run:** on Unix every command the gate starts has its own process group, and
  stopping one kills the group, so what a test started goes with it. A run that ends
  successfully but leaves a process holding its output open for 2 seconds more is an error. An
  interrupt (SIGINT or SIGTERM) to `gate` or `baseline` stops the runs the same way, and the
  mutants' temporary directory is removed. An engine that cannot finish every mutant (an
  interrupt, an error such as that one, or a failure to write or to start a run) is `fail`: a
  partial result is never judged.
- **What the tests read at run time:** an overlay changes what the `go` command compiles, not
  what a test opens. A test that reads its own package's source files sees the unmutated file.
- **Line directives:** a changed production file with a `//line` or `/*line` directive fails the
  layer, because positions in it cannot be trusted.
- **Diff base:** the merge base of the base and `HEAD`. The base is `--base` when given, else
  `gates.mutation.base`, else `origin/main`. The report records both (§12.3). The ratchet reads
  the same diff base (§6.7).
- **The diff:** the changes from the diff base to the **working tree**, untracked production
  files included as wholly added. On a clean checkout it equals `<base>...HEAD` (three-dot). It
  is written to `.go-tops/mutation.diff` with no context lines (`--unified=0`), renames detected
  and module-relative paths, minus the files §6.2 excludes (`_test.go`, generated files,
  `testdata/`), the files of other modules (a directory with its own `go.mod`) and every non-Go
  file. A **changed line** is a line the diff adds or modifies. The module directory is resolved
  through symbolic links before files are matched and keys are made, so either path to a module
  gives the same result.
- **That diff decides what counts.** Every mutant on a changed line is judged, and no mutant is
  made on an unchanged line.
- **Diff outcomes:**
  - No merge base, or a shallow clone (`git rev-parse --is-shallow-repository` prints `true`):
    the layer is `fail`, and its message names the missing history and `fetch-depth: 0` (§11).
  - No changed line in a production Go file: the layer's outcome is `vacuous` (§3.3). A change
    to tests only, a rename with no edit and a change that only deletes lines are such diffs. It
    prints that it had nothing to look at and counts for nothing: neither a pass nor a failure.
  - Changed lines that yield no mutants are a `pass` with `0 mutants` printed (a change to
    comments, for one). The absence of changed lines is the only vacuous case.
- **Statuses:** every mutant ends in one of these; any other result is `fail`, never dropped.

  | Status | Class | Effect |
  |---|---|---|
  | `KILLED` | killed | A test of the package failed. Counted as killed |
  | `LIVED` | survivor | The tests passed. Unexplained unless explained below |
  | `NOT COVERED` | survivor | As `LIVED`. No test that judges the mutant reaches it, as above; a test that does not import the package does not count |
  | `TIMED OUT` | killed, listed | Counted as killed. Its key is listed in the report, so a reviewer sees which mutants hung instead of failing a test |
  | `CAPPED` | killed, listed | Stopped by `gates.mutation.max_rss_mb`. Counted as killed and listed in `capped_keys` |
  | `NOT VIABLE` | dropped | Does not compile; counted only in the dropped total |

- **Files the build does not compile:** a mutant in a production file that the run's build does
  not compile (§6.2) is not run on that leg. It is counted in `not_measured` and nowhere else.
- **Survivor key:** file, enclosing function, mutator, and a hash of the normalized mutated line.
  Its one text form is `<file>:<function>:<mutator>:<line_hash>`.
  - `file`: module-relative, slash-separated.
  - `function`: `Name` for a function, or `Type.Name` for a method (the receiver's type with no
    `*` and no type parameters), as an exemption's `symbol` is written (§6.8). A function literal
    belongs to its parent function (§6.3). A mutant in a package-level initializer takes the name
    of the variable or constant it initializes.
  - `mutator`: the mutator's name, such as `CONDITIONALS_BOUNDARY`.
  - `line_hash`: SHA-256, in hex, of the mutated line: the source line with the mutator's
    replacement applied at the token's position (line and column count from 1, the
    column in bytes, a tab as 1), tokenized with `go/scanner`, comments and automatic semicolons
    dropped, tokens joined by one space. The key holds no line number, because a line number
    changes on the next edit. Two mutants of one mutator on one line differ in the mutated line,
    so they have different keys. Identical lines in one function give one key.
- **Survivor accounting:** a survivor is *explained* when an unexpired entry in
  `.go-tops/survivors.yaml` has its key, or an unexpired `mutation` exemption (§6.8) covers its
  file or function. A key that differs in any part is another survivor. One entry explains every
  surviving mutant with its key. An exemption applies first: a survivor it covers is exempt,
  whatever the ledger holds. Only *unexplained* survivors count against
  `unexplained_survivors_max`. An entry has these fields, all required:

  ```yaml
  survivors:
    - file: internal/limits/parse.go
      function: parseLimit
      mutator: CONDITIONALS_BOUNDARY
      line_hash: "<sha-256 of the mutated line>"
      reason: equivalent at the boundary, the next line rejects the same input
      owner: platform
      expires: "2027-01-15"
  ```

  `reason` has at least three words and says why the mutant is accepted: why no test can tell it
  from the original, or which test is owed. `expires` is a `YYYY-MM-DD` date. An entry with a
  missing field, an unknown field, a `reason` of fewer than three words, or an `expires` that is
  not a real day, or that is today (UTC) or earlier, explains nothing and fails at tier 0: `check`
  and the gate stop before any layer runs (exit 2), naming it, with the mutation gate on or off.
  A well-formed entry that matches no survivor in this run is not an error: a diff-scoped run
  cannot see survivors outside the diff. `gotops survivors` reads and writes the file (§12.1).
- **Exemption match:** on every run with the mutation gate on, a `vacuous` one included, a
  `mutation` exemption whose `path` matches no production file, or whose `symbol` names no
  function in them, fails the layer (§6.8).
- **Counts:** `mutants` = `killed` + `survived_explained` + `survived_unexplained` + the number
  of exempt survivors. A timed-out or capped mutant is among the killed. Dropped and
  not-measured mutants are outside `mutants`.
- **Allowance:** `unexplained_survivors_max` is **`0` in every class**. Any unexplained survivor
  fails the layer. The key stays in `go-tops.yaml` so the report states the limit; `0` is its only
  valid value.
- At `--max-tier 2` the mutation layer runs the whole module in place of the diff, with the same
  mutators, statuses and key; on a schedule (§11) its run time can reach hours on large modules.
  A mutant is judged by its own package's tests, or by its direct importers when that package
  has no tests, as at tier 1. The engine interleaves packages
  in its queue, so the test binaries of several packages run at once while one package's still
  run one at a time. **Mutants are never sampled:** a per-file
  count that may only fall needs the same mutant set on every run.
- **Shards.** A run too long for one job is split. `gotops mutation-shard --shard <i>/<n>` runs
  the tier 2 mutation over shard `i`'s files and writes `.go-tops/mutation-shard-<i>-of-<n>.json`,
  which holds no verdict. **The assignment is a function of the tree and `n` alone.** The
  planned mutants of each file are counted without running any, and the share of a shard is the
  total divided by `n`, rounded up. A package whose planned count is over the share is split into
  its files; every other package stays whole. These pieces are taken largest first, ties by path,
  and each goes to the shard with the smallest planned count so far, ties to the lowest `i`. So
  shards are cut by package, a package over the share by file, and the `n` shards partition the
  module's production files. An estimate of wall time may choose `n`, never the assignment.
  `gate --max-tier 2 --mutation-shards <dir>` takes the mutation layer's results from those files
  instead of running the engine, and fails when a shard is missing, a file is in two shards or in
  none, or a shard was run at another `HEAD`. The verdict is taken on the per-file counts of all
  shards.
- The unexplained survivors of a tier 2 run are held by the `survivors` ledger kind of §6.7: one
  count per file, and a count above the ledger's value fails. A legacy survivor is debt that may
  only fall; a new survivor, or one in a file the ledger does not list, fails (an absent entry
  means 0). A timed-out mutant counts as killed at both tiers, so a mutant that times out in one
  run and lives in another moves its file's count; the report's `timed_out_keys` names them. The
  diff-scoped run at tier 1 has no such allowance: `unexplained_survivors_max` stays 0. The kit
  ships the tier 2 run and its ledger kind from M6c (§19).

### 6.5 Law verdicts

A law ends a run as `allow`, `ack`, `refuse` or `not-evaluated` with a reason code (§3.3). The
report lists, per law, its reader (§8.2) so a reader can see what was actually judged, and for a
`not-evaluated` law the reason. A required law that is `not-evaluated` fails the gate.

### 6.6 Gate report

<!-- tops-core:begin report -->
Unlike Rust-TOPS, whose CLI prints text and does not write the optional report object that its
schema describes, `gotops gate` **always** writes `.go-tops/report.json` (and prints text). Every
run that gets as far as running a layer writes it, whether the run passes, fails or was stopped by
`--fail-fast`; a run refused before any layer runs (exit 2, 3 or 4) prints its reason and writes
none. The report names every layer in range with its outcome and every law with its verdict
(§3.3). It counts `not-run`, `not-reached`, `vacuous` and `not-evaluated` separately and never
folds them into `pass` or `allow`. It records the numbers §3.5 and §3.3 judge by: layers enabled
in range and layers that ran; laws required, judged and `not-evaluated`, with the count by reason; and the laws
out of range; a run that leaves a required law out of range ends `partial`, never `pass`
(§3.3). See §12.3.
<!-- tops-core:end report -->

### 6.7 Enforcement modes

<!-- tops-core:begin enforcement -->
The top-level key `enforce` sets how floors and caps are applied. Adopters default to
`ratchet`. Go-TOPS runs `hard` on itself once its laws layer judges the profile's required laws
(M5). Until then it runs `advisory`, with an `advisory` key whose expiry is the M5 target, and its
own CI requires gates 1–3 `pass` in the report. That is the bootstrap rule: a `hard` run of a
profile that requires laws fails while no reader judges them (§3.3), so the kit does not claim
`hard` before it can meet it.

| Mode | What fails |
|---|---|
| `hard` | A production function above the CRAP cap; a package below its coverage floor; any lint finding; any law verdict `refuse`; an unexplained mutation survivor (in a tier 2 run, one above its `survivors` entry, below) |
| `ratchet` | The `hard` rules, except where the ledger below holds an entry for the thing that failed: that entry's limit applies instead. Two further limits exist only here: suppression counts and the exemption count |
| `advisory` | Nothing. Needs the `advisory` key (§9); the report prints the run as not enforced. The baseline cannot be written |

**One kind under `hard`.** The `survivors` kind (below) is tier 2 debt, which no tier 1 rule
judges, so it is read under `hard` as well as under `ratchet`. A `hard` repository's baseline
holds that kind alone, beside the `build` and `judged_laws` every baseline records, and its tier 1
rules are unchanged. A legacy survivor that an entry holds is therefore ledger debt under `hard`,
not a failure, and the custody rules of this section, the raise rule included, bind that kind as
under `ratchet`.

**Under `advisory`.** `gotops gate` exits 0 for any run that starts, whatever its layers and laws
found. Codes 2, 3 and 4 still apply, because they are decided before any layer runs (§12.2), and
`partial` and `--dry-run` are still refused in CI. The report keeps the honest result:
`summary.outcome` is the outcome the run would have under `hard` (`pass`, `fail` or `partial`) and
is never rewritten, `summary.enforced` is `false`, and `summary.advisory_expires` repeats the
`advisory.expires` date (§12.3). The text output says so:
`NOT ENFORCED (advisory, expires <date>): outcome <OUTCOME>`. A CI that must hold part of the gate
under `advisory` reads the report, as the bootstrap rule above does.

**CRAP.** A function at or under the cap may change up to the cap. A function over the cap
may not exceed its baseline score plus 0.01 (a rise of 0.01 or less is noise). A function absent
from the baseline is new and meets the cap. A function the ledger leg does not compile (below) has
no entry: §6.2 judges it on the ledger leg, and on a leg that compiles it it is held to the cap,
as a new function is. So a function scoring 2 under a cap of 10 may rise to
10, and one scoring 14.2 under a cap of 10 may not pass 14.21. Under `ratchet` no function within
the cap is held stricter than under `hard`.

**The baseline is a debt ledger.** `.go-tops/baseline.json` lists only what is over the line
today. Everything the ledger does not list is held to its `hard` rule, and an empty ledger means
`hard`, with the suppression and exemption counts held at zero. That is stricter than `hard`,
and it is allowed: a new suppression or exemption is a regression that needs the path below. The file is tracked, written
with keys sorted and one entry per line so that parallel branches merge without conflict, and
must be clean against `HEAD`.

| Ledger kind | Entry key | Entry value | The ratchet checks |
|---|---|---|---|
| `functions` | function identity (below) | CRAP score when written | score ≤ value + 0.01. Only a function over the cap that the ledger leg measures, and that no exemption covers, has an entry |
| `packages` | package import path | statement coverage % and uncovered-statement count | A package under the floor fails only when its percentage falls **and** its uncovered-statement count rises. Deleting tested code can lower the percentage without raising the uncovered count, so it does not fail. A package at or over the floor, or absent, is held to the floor |
| `findings` | linter, file | count of that linter's findings that no law maps | count ≤ value |
| `laws` | law ID, file | count of findings that make that law `refuse` | count ≤ value; under `ratchet`, at or under the entry the verdict is `held` (§3.3), not `refuse`, and above the entry or on a new file the verdict is `refuse`; under `hard` only `refuse` applies and the count is zero |
| `suppressions` | linter and file for `//nolint`; law ID and file for `//tops:ack` comments and `.go-tops/acks.yaml` entries | count of such comments and entries | count ≤ value; absent means 0. No `hard` form: under `hard` a suppression needs only its reason (§13 rule 6) |
| `exemptions` | none (one count per repo) | number of live exemption records (§6.8) | count ≤ value; absent means 0. No `hard` form: under `hard` an exemption is bounded by its expiry  |
| `survivors` | file | count of unexplained survivors from the tier 2 whole-module mutation run (§6.4) | count ≤ value; absent means 0, so a legacy survivor is debt and a new one fails  |

A finding is counted once: a finding that a law maps counts under `laws`, not under `findings`. A
count is by file, never by module, so removing a finding in one file does not pay for adding one
in another. A new file starts at 0; a deleted file's allowance does not move to another file.

Beside the ledger the file holds `judged_laws`, the number of laws the run judged (applicable to
the class, verdict other than `not-evaluated`). It is a floor, not a debt: the count may not fall
between baseline and run, so a configuration edit cannot quietly shrink what is judged.

**The ledger leg.** A ledger measures one build: which functions, statements and lint findings
exist depends on the files the build compiles, so exact equality cannot hold on two builds at
once. The file therefore records `build`: the `goos`, `goarch`, sorted build `tags` and
`cgo_enabled` of the run that wrote it. A run's build is the one its go commands use: the
`GOOS`, `GOARCH` and `CGO_ENABLED` of its test run and the tags that run passes. The run whose
build equals the recorded one is the **ledger leg**.

- **Only the ledger leg judges the ratchet.** The comparison of the run with the ledger, the
  first-ledger rule and the diff-base check below run on the ledger leg only. On any other leg
  under `ratchet`, CRAP, coverage and lint still run and report, and the ratchet judgment is
  `skip`, naming the ledger build. It is never reported as `pass`; the report says which in
  `ratchet` (§12.3). A function the ledger leg does not compile is judged against the cap on a
  leg that compiles it, as a new function would be.
- **Only the ledger leg writes.** `baseline --init` records the build it ran under, which makes
  that build the ledger leg. A later write (a refresh, `--accept-regression`, `--rename`) runs on
  the ledger leg only; on any other leg `baseline` refuses with exit 1, naming the ledger build.
- **Which files the ledger leg compiles** is found by loading with the recorded build, so any
  leg knows the set without being the ledger leg.
- **One named ledger leg.** A repo under `ratchet` names exactly one CI leg as its ledger leg, and
  CI fails when that leg reports a `ratchet` outcome of `skip` (§12.3): a build that matches no
  leg would otherwise leave every leg skipping and the ratchet never judged. `baseline --init` is
  run on that leg's build. The drop-in names its `ubuntu-latest` leg at the current toolchain. A
  repository's first ledger is written by that leg on the pull request that adds the workflow
  (§11), because the manual run needs a workflow already on the default branch.

**Writing the baseline.** Only `gotops baseline` writes the file (§12.1).

- `baseline --init` writes the first ledger. It runs the layers that feed the ledger (tests,
  coverage, CRAP, hygiene, the laws) as `gate` would and judges none of them: the ledger records
  what was **measured**, not what **passed**. It writes when the tests are green and every
  feeding layer produced non-empty output (a non-empty coverage profile, a CRAP report with at
  least one production function, saved lint output). Red thresholds do not stop it; red tests or
  an empty output do. It records what was measured and the build it measured under. It refuses when a ledger exists and under `advisory` (`--init --kind survivors`, below, adds a kind to an existing baseline). A repo with nothing
  over the line gets a valid file with an empty ledger.
- A ledger kind fed only by tier 2 (`survivors`) is recorded the same way, from a tier 2 run on
  the ledger leg: `baseline --init --kind survivors` (with `--mutation-shards <dir>` for a
  sharded run, §6.4). It adds that kind to the baseline, writing the file where there is none, changes nothing else, and refuses when the kind is already recorded. Until it is recorded, the kind
  is absent and holds at its `hard` form. **Once recorded it stays in the file**, as
  `ledger.survivors`, even when it is empty, so that a run which found no survivor is not read as
  a run that never happened; a plain write keeps the key. The kit ships the run and the kind
  from M6c (§19).
- **Newly judged laws.** Under `ratchet`, a kit release can judge a law its predecessor did not. The baseline
  records `judged`, the sorted IDs of the laws its writing run judged; a baseline without the key
  was written before 0.5.0 and holds the laws 0.4.x judged for the class: those of G-02, G-07,
  G-08, G-11, G-12, G-16, G-17, G-18, G-19, G-25, G-26, G-33, G-34, G-37, G-38 and G-40 that
  apply to it. `baseline --accept-regression --new-laws --reason <text> --owner <handle>` records
  the rows of the laws the run judges and `judged` does not hold, adds those IDs and raises
  `judged_laws`; every row it adds has a `regressions` record. **It changes nothing else:** no
  other entry is added, raised or lowered. It writes even when the new laws have no instance.
  Without `--new-laws`, `--accept-regression` keeps its meaning: every raised or added entry.
- Every later write only lowers. It lowers a value, removes an entry that is no longer over
  the line, and raises `judged_laws`. It never adds an entry and never raises one.
- **A function the ledger leg does not compile** (§6.2) gets no `functions` entry, from `--init`
  or from `--accept-regression`. On the ledger leg §6.2 judges it: one whose `comp(f)` is above
  the cap fails. On a leg that compiles it, it is scored and judged against the cap, as a new
  function would be. Its legacy debt takes a `crap` exemption (§6.8) with a reason, an owner and
  an expiry.
- **An exempt function has no `functions` entry.** `--init` writes none for it, and a refresh
  removes one that exists. The exemption count carries it.
- A write removes a `functions` entry when its function is at or under the cap, is exempt, or
  exists in no `.go` file of the directory, whatever its tags.
- Raising an entry, adding one, or lowering `judged_laws` needs
  `baseline --accept-regression --reason <text> --owner <handle>` and a PR that carries the
  `protocol-change` label. The flag records the change under `regressions` in the file. `gate`
  compares the file with its copy at the diff base (§6.4) and fails a raised or added entry, or
  a lowered `judged_laws`, that has no matching `regressions` record. A record is removed by the
  write that pays the entry back to its earlier value.
- **The `survivors` kind moves like every other.** Once the diff base holds the kind, `gate` on
  the ledger leg fails a raised or added `survivors` entry that has no matching `regressions`
  record, at tier 1 as at tier 2 and under `hard` as under `ratchet`: it compares the file with
  its copy at the diff base and needs no tier 2 run. The pull request that first records the kind
  is its first ledger, whose entries need no record; the first `deep` run on the default branch
  checks them (below). The kind is measured by tier 2, so every later write of it takes a tier 2
  run on the ledger leg (§11): `baseline --kind survivors` lowers entries and removes paid ones,
  and with `--accept-regression --reason <text> --owner <handle>`, on a `protocol-change` pull
  request, raises or adds them with their records. Neither changes another kind, and a plain
  `baseline` without `--kind` leaves every `survivors` value as it is.
- **First ledger.** When the diff base has no `.go-tops/baseline.json`, the file is a first
  ledger, and there is no copy to compare it with. `gate` accepts it without `regressions`
  records only if every entry equals what this run measures (a `functions` value within 0.01;
  counts, percentages and uncovered-statement counts exactly), no entry exists for anything the
  run measures within the line, and `judged_laws` equals the run's count. That is what
  `baseline --init` writes on that commit, so it is the only first ledger that passes. The rule
  runs on the ledger leg, and every entry is for a function, file or package that leg measures:
  an entry for one it does not measure fails, so a first ledger carries no allowance for a
  function the ledger leg cannot measure. Any entry
  above its measured value fails, so a hand-written ledger cannot carry extra allowance. A kind
  that the base copy lacks (the tier 2 `survivors` kind, recorded later) is a first ledger for
  that kind. A tier 1 run measures no survivors, so it applies no first-ledger check to it; the
  raise rule above, which only compares two files, still applies.
- **The first `survivors` record is provisional.** The run that records the kind does not check
  it: its own output equals its measurement by construction. The check is applied by the first
  `deep` run on the default branch after the record lands: every entry must equal what that run
  measures, and a file with a survivor and no entry fails. The one allowance is for the keys in
  the recording run's `timed_out_keys`, which the write keeps in the baseline as
  `survivors_timed_out`: a survivor with one of those keys may be counted or not. Until a `deep`
  run has passed this check the record is provisional, and the check applies to each `deep` run
  (§11). A check that fails is repaired by a `--kind survivors` write (§11), which replaces
  `survivors_timed_out` with its own run's keys; the record stays provisional and the next `deep`
  run checks it. From then on the count may only fall, except by a write that raises or adds an
  entry with its record, and such a write makes the record provisional again (§11).
- Under `ratchet` a missing baseline fails; deleting the file is not a reset.
- Legacy findings stay in the ledger. They are not wrapped in `//nolint` or `//tops:ack` to zero
  the count: the `suppressions` limit holds that route shut.
<!-- tops-core:end enforcement -->

**Function identity.** A function is identified by import path, receiver type (if any)
and name. Where that key occurs more than once in a package (several `init` functions, or
`foo_linux.go` and `foo_darwin.go` twins; every `.go` file in the directory counts, whatever its
build tags), the key adds the file's name, and where it still repeats within one file, its
position in source order (`init#2`). A function moved to another file keeps its entry when
`git diff -M` against the diff base pairs the two files and the receiver and name are unchanged.
For any other rename or move, `baseline --rename <old-key> <new-key>` rewrites one key (function
or package) and never changes a value; it refuses unless the old key has vanished from the code and
the new key exists. The same command moves a key that gained a file name when a twin of the
function was added. The result is reviewed as part of the PR. An unpaired rename without that
command is a new function, and a new function meets the cap.

#### First adoption of a legacy repo

The repo has 100 production functions, 8 of them over the `binary-cli` cap of 10 under the 0.4.0
rule, which counts coverage guard-neutral (vigil's counts in `calibration/2026-11-probe/`), and
no baseline. The ledger numbers
below other than those two are illustrative. Every step passes by the rule named beside it; the
measuring run is `baseline --init` itself, so no step is a red gate.

1. `gotops init --class binary-cli` writes `go-tops.yaml` with `enforce: ratchet`, and no
   baseline (§12.1). `init` runs no gate, so there is nothing to fail.
2. `gotops baseline --init` runs the feeding layers and judges none. Rule: measured, not
   passed. Tests are green and the profile and the CRAP report are non-empty, so it writes
   a ledger with 8 `functions` entries (each at its current score), no `packages` entry (every
   package meets its floor), and whatever
   `findings`, `laws`, `suppressions` and `exemptions` counts the code has today, for example 3
   `//nolint` in two files. `judged_laws` is the run's count.
3. The ledger and `go-tops.yaml` are committed on the adoption branch. Rule: the baseline is
   tracked and clean against `HEAD`. The diff base, `origin/main`, has no baseline, so the
   ledger is a first ledger (§6.7).
4. `gotops check` passes: the file exists and is clean (§12.1).
5. `gotops gate` passes. Rule: first ledger. Each entry equals this run's measurement, so no
   `regressions` record is needed. Each of the 8 functions equals its entry (limit: entry +
   0.01); the other 92 were at or under 10 when measured and are unchanged, so they meet the
   cap; every count equals its entry; `judged_laws` equals its recorded value; no tier 2 kind
   is judged at tier 1. This is the first green run, with no source edit.
6. A later PR edits one of the 8 functions, which scores 21.0, to 21.005. Rule: a rise of 0.01
   or less is noise. An edit to 22.0 fails by the same rule; that refusal is the rule working on
   new debt, not an adoption step.
7. A PR refactors one of the 8 down to 8. `gate` passes (the score fell), and
   `gotops baseline` removes its entry (writes only lower). From then on it is held to the cap
   of 10, like the other 92.
8. A PR deletes tested code. In a package at or over its floor the PR passes while the package
   stays at or over it. In a package the ledger lists as under its floor, the percentage may
   fall but the uncovered-statement count does not rise, so the package does not fail.
9. Before the `deep` schedule is enabled, one tier 2 run records the legacy survivors:
   `gotops baseline --init --kind survivors`, on the ledger leg of a `protocol-change` pull
   request (§11). The `deep` job then fails only on a survivor that is new or in a file whose
   count rose.
10. CI runs `gotops gate` (§11) on the adoption PR. The base still has no baseline, so the
    first-ledger rule applies again and the run is green on step 5's commit.

### 6.8 Exemptions

<!-- tops-core:begin exemptions -->

Every skip is data. An exemption takes functions, or mutants, out of one layer's check, in the
open and for a limited time. It is the only way to do so: a cap, a threshold or a survivor
allowance is never changed for one function.

```yaml
exemptions:
  - path: internal/wire/dispatch.go
    symbol: Server.handleOp
    layer: crap
    shape: table-switch
    reason: opcode dispatch, every arm is one call; stays a table or answers to the cap
    owner: platform
    expires: "2027-03-01"
  - path: internal/legacy/**
    layer: mutation
    reason: frozen vendor port, replaced by the new codec in the January release
    owner: protocol
    expires: "2027-01-31"
```

Each entry has these fields:

| Field | Required | Meaning |
|---|---|---|
| `path` | yes | Glob relative to the module root, slash-separated. `*` stays inside one path element; `**` crosses elements |
| `symbol` | no | One function in the files `path` matches: `Name` for a package-level function, `Type.Name` for a method (no `*`, no parentheses, no type parameters). Without `symbol` the entry covers every function in those files |
| `layer` | yes | `crap` or `mutation`. Any other value is malformed |
| `shape` | no | `table-switch`. Only with `layer: crap` and a `symbol` |
| `reason` | yes | At least three words, saying why the layer cannot judge this code |
| `owner` | yes | A non-empty person or team handle |
| `expires` | yes | A quoted `YYYY-MM-DD` date, UTC |

**Expiry is required.** An entry is in force while today (UTC) is before `expires`. On that date
and after, or when `expires` is missing or not a real calendar day, the entry exempts nothing
and the gate fails with the entry named. There is no permanent exemption.

**Malformed fails.** An entry with an unknown field, a missing required field, a `layer` outside
the table, a `shape` without `layer: crap` and `symbol`, a `symbol` without `path`, a `reason`
of fewer than three words, or a `path` that is not a valid glob exempts nothing and fails the
gate. Exemptions are read at tier 0 (§3.2), before any layer runs, so form and expiry fail first.
The layer an entry names then checks that it still matches: a `path` that matches no production
file, or a `symbol` that names no function in the matching files, fails, so an exemption leaves
the file with the code it covered.

**What an exemption does.** Under `layer: crap` the covered functions are still scored and
printed, marked exempt, and are not judged against the cap. A function the run does not measure (§6.2) is
covered like any other: a `path` matches production files whatever their build tags, and its
report row has `null` for `cov_pct` and `crap`. Under `layer: mutation` the mutants
in the covered code are not counted as survivors, and the report lists them as exempt. An
exemption changes no other layer, no law and no coverage floor; a law is acknowledged with
`//tops:ack` (§3.3). The gate prints every exemption in force, with its expiry, on every run.

**The table-shaped `switch`.** A function that is a dispatch table has a large cyclomatic
complexity and no real branching. Splitting it only to bring each part under the cap is a
scar-guard violation (§3.4, rule 2); it takes a `crap` exemption with `shape: table-switch`
instead. A function is table-shaped when:

- its body is one `switch` or type `switch` statement, optionally followed by one `return`;
- every clause of that `switch`, `default` included, has a body of exactly one statement: a
  `return`, an assignment, an expression statement or a channel send;
- that statement contains no `if`, `for`, `range`, `switch`, `select`, `go`, `defer`, function
  literal, `&&` or `||`, and at most one call expression.

With `shape: table-switch` the gate checks the shape on every run. The exemption holds only while
the function stays a table: an arm that grows a guard, a nested branch, or a second call is real
branching, the entry stops matching, and the function answers to the cap. A `switch` that is not
table-shaped has no exemption under this rule; the general rules above apply to it, as to any
function.

<!-- tops-core:end exemptions -->

**The exemption count.** The number of live exemption records, those in force on the day of the
run, is the `exemptions` ledger kind of §6.7: one count per repo. Under `ratchet` that count may
only fall, so a new exemption is a regression that §6.7 gates; under `hard` an exemption is
bounded by its expiry. This section defines the record and §6.7 defines how the count moves.

---

## 7. Class layers: Go equivalents of Rust's deep tools

Rust-TOPS lists fuzz, Miri, Kani, loom, sanitizers, and Callgrind. Go has different failure
modes and different tools. **This section lists only layers that run a command.** A condition
with no command of its own is a law with a decidable predicate (below), and anything that runs
inside the single test run of gate 2 is part of that run, not a layer.

| Rust-TOPS layer | Go-TOPS layer | Command | Tier |
|---|---|---|---|
| Fuzz | Timed fuzzing, one run per target | `go test -run='^$' -fuzz='^Name$' -fuzztime=<layers.fuzz.timed.duration>`, in the target's package | 2 |
| Miri / sanitizers (UB detection) | Stress repetition; sanitizer legs for cgo classes | `go test -race -count=<layers.stress.count> -timeout=<layers.stress.timeout> ./...`; `go test -msan` / `-asan` | 2 |
| Kani (formal) | *No Go equivalent.* Not a Go-TOPS layer, so it does not appear in config or the report | n/a | n/a |
| Callgrind (perf) | Allocation budgets: a ceiling on `allocs/op` per named benchmark, which gates on any runner | `go test -run='^$' -bench=<name> -benchmem -benchtime=1x`, `allocs/op` at most the budget; a `testing.AllocsPerRun` assertion runs inside the test run | 1 |
| Callgrind (perf) | Benchmark regression vs baseline: time per op varies with the host, so it gates only on a host that matches `layers.bench.host`, with `benchstat` significance | `go test -run='^$' -bench=. -count=10`, `benchstat` | 2 |
| `cargo deny` | Dependency policy and vulnerabilities | `govulncheck ./...`, `golangci-lint run` (`depguard`), `go mod verify` | 1 |
| MSRV job | Language-floor job: build and test on the `go` floor | `go test ./...` on the floor toolchain (CI matrix, §11) | 1 |
| Feature matrix | Build-tag × `CGO_ENABLED` × OS/arch matrix | `go test ./...` on native runners, compile only elsewhere (CI matrix, §11) | 2 |
| Release reproducibility | Double build and byte comparison, feeding G-35 | `CGO_ENABLED=0 go build -trimpath -buildvcs=false` into two isolated temp dirs; SHA-256 equality | 3 |
| Binary vulnerability scan | Vulnerability re-scan of the built artifact | `govulncheck -mode=binary -format json <binary>`; parse `finding` objects | 3 |
| API compatibility | Recorded public API surface, feeding G-22 | `gorelease` and/or `apidiff` export-data comparison | 3 |
| SBOM and signature | Artifact SBOM and provenance | SBOM generation (`go version -m`, `cyclonedx-gomod`) and signature/attestation verification | 3 |

**What is not a layer, and where it went.**

| Was | Now |
|---|---|
| Property tests (`rapid` / `gopter` **[verify]**) | `Test*` functions in the single test run of gate 2 |
| Seed-corpus fuzz replay | The test run: `go test` replays committed seeds whether or not `-fuzz` is set |
| Deterministic concurrency tests (`testing/synctest`) | The test run. G-08 forbids `time.Sleep` as a wait |
| Leak checks, "if goroutines" | Law **G-42** (§8.2): a package with a non-test `go` statement has a leak check in `TestMain` |
| Fuzz targets, "for flag/arg parsers", "for request decoders" | Law **G-43** (§8.2): a fuzz target exists for each function matching a declared `layers.fuzz.calls` glob |
| Race detection | A flag on the test run: `-race` |

**Leak checks.** `goleak.VerifyTestMain(m)` (`go.uber.org/goleak`) is a leak check on every Go
release. On a module whose `go` line is 1.27 or later the `goroutineleak` profile in
`runtime/pprof` is also accepted: `TestMain` calls `m.Run`, writes the profile with `WriteTo`,
and only then reads `Count()`, which stays 0 until a write has run a detection cycle. The profile
needs no dependency, but it reports only goroutines blocked on a primitive that nothing can
reach: it misses one blocked on a package-level channel, one in a long sleep and one spinning,
all of which `goleak` reports. Prefer `goleak`; the profile form stays accepted. G-42 (§8.2)
states both forms.

**What the G-42 reader checks.** It is syntactic. For the profile form it looks, in source order
within `TestMain`, for `m.Run`, then `WriteTo`, then a `Count()` whose value is used, then
`os.Exit` or `log.Fatal`, `log.Fatalf` or `log.Fatalln`. It does not follow the count into the
exit status, so a `TestMain` that reads the count and exits with something else passes; making a
count above zero fail the run is the author's part. A `go` statement counts in every non-test file
the build compiles, generated files and `init` functions included.

**What each of the tier 1–2 layers needs.** Each one that is on and has no input is `not-run`;
each one that is off, or may not run here, is `skip` with the reason.

- **`fuzz` (tier 2).** `layers.fuzz.targets` names the targets. The layer reads each as a `go
  list` package pattern, a colon, and a glob in `path.Match` syntax over the names of the `Fuzz*`
  functions those packages declare (`./internal/spec:FuzzParse*`). One run per matched function, for
  `layers.fuzz.timed.duration` (default `30s`). A crasher fails the layer, and its input is saved
  under `.go-tops/fuzz/<package>/<Name>/`, beside the report. A layer that is on, with a target
  that matches no function, is `not-run`. G-43 (§8.2) reads **`layers.fuzz.calls`**, a separate
  key of `package:glob` over the functions under test; each match needs a `Fuzz*` function in
  the same package that calls it and a seed under `testdata/fuzz/<FuzzName>/`. A `targets` glob
  never names a function under test, and a `calls` glob never names a fuzz function. G-43 has a
  tier 1 reader in protocol 1.1.0 and reports nothing when `layers.fuzz.calls` is empty.
- **`stress` (tier 2).** `layers.stress.count` (default 10) and `layers.stress.timeout` (default
  `60m`), which is passed as `-timeout`: `go test`'s own limit of ten minutes per package is
  shorter than a repeated run of a slow package. Any failed test or race fails. A class that does
  not require the layer (§5.2) may turn it off with a reason that names what fails under it.
- **`allocs` (tier 1).** `layers.allocs.budgets` lists `benchmark` (`<package>:<name>`, a
  sub-benchmark included) and `allocs_per_op`. A run passes when each measured `allocs/op` is at
  most its budget. **A budget is a ceiling, not an expected value:** counts differ between runs
  of one tree, so a budget carries headroom. A budget whose benchmark the run does not report
  fails. Without `layers.allocs` the layer is `skip`, "no allocation budgets declared". The layer
  has its own switch: `layers.bench` does not switch it.
- **`bench` (tier 2).** `layers.bench.host` is a **role label**, never a machine's name, and a
  layer that is on must set it. The label starts `bench-` (for example `bench-linux-16c`); the
  schema rejects any other shape, and `check` rejects a label equal to the machine's host name.
  The layer runs only where the environment variable `GOTOPS_BENCH_HOST` equals the label;
  anywhere else it is `skip`, "not the named benchmark host", and never `pass`. It compares
  `-count=10` results with `layers.bench.baseline` through `benchstat` and fails on a
  significant regression above `layers.bench.regression_pct`.

**What each release layer needs (tier 3).** These layers run only at `--max-tier 3`; a run below
it lists them out of range and is never `partial` for their absence. Each is on unless
`enabled: false` with a reason, and each fails rather than silently passing when its input is
missing.

- **`reproducible` (tier 3).** `layers.reproducible.packages` lists main packages (default
  `["./cmd/..."]`); each must build one binary. The layer builds each twice in isolated temp
  dirs with `CGO_ENABLED=0 -trimpath -buildvcs=false` and compares SHA-256; any difference fails.
  It feeds G-35. It does not set a clock or VCS state in ldflags.
- **`binary-vuln` (tier 3).** It needs `reproducible`. It runs `govulncheck -mode=binary
  -format json` on each built binary, parses the JSON stream's `finding` objects and fails on a
  reachable finding. **It never uses the JSON mode's exit code**, which is 0 even with a
  reachable vulnerable symbol. A binary that cannot be scanned fails the layer.
- **`api-compat` (tier 3).** It reads `gorelease` (a tagged module) and/or `apidiff` export data
  for a `library-core` module at v1 or later, parses the tool's stdout, and fails on a breaking
  change without a major version. A non-library class, a pre-v1 module or a module with no
  previous version (`base=none`) is `skip` with that reason, never `pass`. It feeds G-22.
- **`sbom-sig` (tier 3).** It requires an SBOM for each release artifact (`layers.sbom-sig`
  `sbom_format`, `cyclonedx-json` or `spdx-json`) and verifies a signature or attestation when
  `signature: required`. An enabled layer with no SBOM, or no verified signature/attestation
  when required, fails; it never passes on presence alone.

The kit ships the four tier 1–2 layers from M6c and the four release layers from M7 G3 (§19).

**An enabled layer with no command is `not-run` and fails the gate**, and **a mapped tool that
is missing is `tool-missing` and fails the gate** (§3.3). A layer drops out of a run only when
the class does not require it or `go-tops.yaml` sets it `enabled: false` with a `reason`; either
way it is `skip`, printed with the reason. `init` writes `enabled: false` with a reason for
layers the class does not map, rather than leaving them enabled and empty. Because Go-TOPS
pins tools in `tools/go.mod` and `go-tops.lock` (§10), a missing tool is rare. It means
the lock or the tools file is wrong, and it is still `tool-missing`, exit 1 (§12.2).

---

## 8. The Laws layer

### 8.1 Model

Laws encode Go-specific hazards as named, numbered rules. Rust-TOPS 1.1.0 defines 53 laws
(H-01…H-53) in a Bend2-based layer where 15 have fact readers judged by `bend` and 38 report
`not-evaluated`. Go-TOPS uses the same honesty model (`refuse` fails, `ack` requires
acknowledgement, `not-evaluated` never counts as a pass), implemented natively: the laws layer runs custom `go/analysis` passes in-process
in `gotops` (decision D10 a), with an optional standalone `gotops-laws` multichecker for
`go vet -vettool`. Its analyzer laws are tier 0 and always on; its delegated laws run in the law pass below, at tier 1 (§3.2).

There is no Bend2 or Lean layer. A proof over a table of facts checks the table, not the code;
the analyzers check the code. A formal layer is reconsidered only with evidence that it judges
something the analyzers do not, and only through the protocol-change process (§13).

- **Native.** Custom laws are implemented as `go/analysis` analyzers. `gotops` runs them
  **in-process** via `golang.org/x/tools/go/packages` and the analyzer driver, so the gate needs
  no second binary for them. The kit may also ship an optional standalone multichecker,
  `cmd/gotops-laws`, for direct use and for `go vet -vettool=…` in law development; adopters
  pin it only when they want that workflow. Many laws map onto existing analyzers (vet, errcheck,
  bodyclose, noctx, contextcheck, gosec, depguard); the rest are custom.
- **Readers.** Each law declares how it is judged:
  - `analyzer`: a Go-TOPS analyzer produces a verdict;
  - `tool`: delegated to a named external tool, mapped into a verdict. A delegated linter runs
    in the law pass below, under the kit's own configuration, so the linter and every setting
    the law depends on are on by construction;
  - `attested`: judged by human/agent attestation (e.g., oracle-first); reported
    `not-evaluated` until attested;
  - `tbd`: not yet implemented; reported `not-evaluated`.
- **Honesty preserved.** A law with no fact reader (or missing tool) is reported `not-evaluated`, never as a pass.

The embedded configuration is golangci-lint v2 YAML. It **must** uncap findings so no
law goes quiet behind golangci-lint defaults:

```yaml
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  uniq-by-line: false
```

**The law pass.** The laws layer runs its delegated laws as its own golangci-lint pass, apart
from the adopter-style pass of gate 1 (§3.1). `gotops` embeds the law configuration in the
binary and writes it to `.go-tops/laws.golangci.yml` on every run. The pass is

```bash
golangci-lint run --config .go-tops/laws.golangci.yml --enable-only <linters in the table below> \
  --output.json.path=.go-tops/lint-laws.json ./...
```

and each delegated law reads its findings from the saved JSON. Neither the adopter's own
`.golangci.yml` nor the style config `.go-tops/golangci.yml` is read by the law pass, so no setting in it can weaken a law, and a law cannot
go quiet because a linter was switched off, so `config_off` cannot arise for a delegated law.
The pass runs when the laws whose reader is `tool` are in range, which is tier 1 (§3.2). A pass
that did not run leaves its laws `not-evaluated` with reason `input_missing`; a result file that
is missing or does not parse fails the layer (§3.4, rule 5); a run with no findings still writes
a valid document. The pass is a second lint run over the
same packages and shares the analysis cache with gate 1; its cost is measured at M5.

**Law → linter → settings.** The settings belong to the kit. Changing one is a protocol change
(§13).

| Law | Linter | Kit-owned settings |
|---|---|---|
| G-02 | `govet` | `enable: [waitgroup]` |
| G-07 | `govet` | `enable: [copylocks]` |
| G-11 | `errorlint` | `errorf: true`, `asserts: true`, `comparison: true`. Matching on `err.Error()` is judged by a `gotops-laws` analyzer, not a linter |
| G-12 | `errcheck` | `check-blank: true`, `check-type-assertions: true`, `exclude-functions: [(io.ReadCloser).Close]` |
| G-16 | `noctx`, `contextcheck` | defaults |
| G-18 | `bodyclose`, `sqlclosecheck`, `rowserrcheck` | defaults |
| G-21 | `revive` | `rules: [exported]` (the `exported` rule only; library-core) |
| G-37 | `gosec` | `includes: [G401, G404, G501, G505]` |
| G-47 | `modernize` | defaults; version-aware from the module `go` directive (Go 1.26 floor stays clean) |

`govet` runs with `disable-all: true` and exactly the analyzers its rows name. The G-12
`exclude-functions` list is `(io.ReadCloser).Close` and nothing else. It gives a response body, or
a reader passed as `io.ReadCloser`, a passing form: `defer r.Close()`. There is no blanket
exclusion for `*os.File`: `_ = f.Close()` and an unchecked `Write` fail. A read-only file from
`os.Open` takes a `//nolint:errcheck` with a reason, which the `suppressions` ledger counts
(§6.7), never an exclusion; a file written to is checked by review (`AGENTS.md`). `init` writes
the same list into `.go-tops/golangci.yml`. The delegated laws that are not golangci-lint linters are judged in gate 1:
G-34 (`go mod tidy -diff`, `go mod verify`), G-36 (the pinned gitleaks v8.30.1 binary, §10) and
G-40 (`govulncheck`). Laws with an `analyzer` reader (G-05, G-06, G-08, G-13, G-15, G-17, G-19, G-20, G-23,
G-24, G-25, G-27, G-31, G-32, G-38, G-39, G-42, G-43, G-44, G-45, G-46) and the facts G-26 and G-33 have no row
here because no linter setting decides them.

**Every active law has a fixture.** A law without a fixture cannot be `active`: its law file fails validation (§8.3).

- A custom analyzer is tested with `analysistest` and `// want` comments in its `testdata/src/`.
- A delegated linter is tested with a fixture module under `testdata/lints/` that breaks each
  rule once, the violating line carrying `// want G-NN`. A test runs the law pass over that
  module and diffs the findings against the markers: a marked line with no finding, or a finding
  on an unmarked line, fails. This is what proves each row of the settings table fires.
- Bumping a linter's pin re-runs the fixtures. That is the upkeep, and the point.

### 8.2 Law catalog (47 laws, `G-01`…`G-47`; frozen at 1.0.0 through `G-43`; G-44 and twelve readers added in 1.1.0; G-05, G-06, G-31, G-45 and G-46 active and judged in 1.2.0; G-47 added in 1.3.0)

Severity: **R** = a violation is `refuse`, **A** = a violation is `ack` when acknowledged and `refuse` when not (§3.3). Reader: **an** = analyzer, **tl** = delegated tool,
**at** = attested, **tbd** = not yet implemented. "v0.1" marks laws targeted for the first
mechanical release. "Since" is the protocol version that added the row: `1.0.0` for the original
catalog, `1.1.0` for the twelve laws activated in 1.1.0, `1.2.0` for the five rows activated
in 1.2.0, and `1.3.0` for G-47. A retired law keeps its ID and its row, its Law cell begins `Retired`, and it counts in
the catalog but is neither active nor v0.1.

**IDs.** The IDs `G-01` through `G-47` are permanent (`G-44` is added for 1.1.0, `G-45` and
`G-46` for 1.2.0, and `G-47` for 1.3.0). A law is retired in place, never renumbered or reused, and the catalog count
stays 47 unless a later protocol adds rows after `G-47` by the process of §13.

**Concurrency**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-01 | Every `go` statement has a documented owner and an exit path (context, done channel, or finite work) | A | an (heuristic) | | 1.0.0 |
| G-02 | `wg.Add` is never called inside the goroutine it counts | R | tl (vet family) | ✓ | 1.0.0 |
| G-03 | Retired: absorbed by G-33. The language floor G-33 checks is above 1.22, where loop variables became per-iteration | R | an | | 1.0.0 |
| G-04 | Channels are closed only by their owning sender, never by a receiver | A | an (heuristic) | | 1.0.0 |
| G-05 | No unbuffered send that can strand a goroutine on early return (leak pattern) | A | an | | 1.2.0 |
| G-06 | No mutex held across blocking I/O or channel operations | A | an (heuristic) | | 1.2.0 |
| G-07 | Sync primitives are never copied | R | tl (vet `copylocks`) | ✓ | 1.0.0 |
| G-08 | Tests never call `time.Sleep` to wait for concurrency; use `synctest` | R | an | ✓ | 1.0.0 |
| G-09 | Fire-and-forget work from a request uses `context.WithoutCancel`, a bound, and a shutdown path | A | an (heuristic) | | 1.0.0 |
| G-44 | Goroutines launched in loops (`go`, `sync.WaitGroup.Go`, `errgroup.Group.Go`) are bounded by a fixed worker count, a semaphore, `errgroup.SetLimit` or an explicit `//tops:ack G-44` ack | A | an | | 1.1.0 |
| G-10 | (`tui-app`) The Bubble Tea model is mutated only inside `Update`; no model writes from goroutines or `tea.Cmd` closures | R | an | | 1.0.0 |
| G-42 | A package with a `go` statement in non-test code has a leak check in `TestMain`: a call to `goleak.VerifyTestMain(m)`, on any Go release, or, only where the module's `go` line is 1.27 or later, the `goroutineleak` profile: after `m.Run`, `pprof.Lookup("goroutineleak")` is written with `WriteTo`, and only then is its `Count()` read, which decides the exit code. `goleak.VerifyNone` does not satisfy it. A `TestMain` in the package or in its external test package counts. One finding per non-test `go` statement. The predicate is syntactic: goroutines that a called library starts are not seen | R | an | ✓ | 1.0.0 |

**Errors**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-11 | Package-boundary errors wrap with `%w`; no matching on `err.Error()` strings | R | tl (errorlint) + an | ✓ | 1.0.0 |
| G-12 | No ignored errors outside the allowlist, including blank assignments (`_ =`, `x, _ :=`) and unchecked type assertions | R | tl (errcheck with `check-blank`, `check-type-assertions`) | ✓ | 1.0.0 |
| G-13 | Library code does not `panic` or call `Must*`-style helpers for recoverable conditions; each panic outside `init` and tests carries an ack naming the programmer error | A | an (flags every call) | | 1.1.0 |
| G-14 | Exported sentinel/typed errors are documented as API | A | at | | 1.0.0 |
| G-45 | No statically typed-nil error return | R | an | | 1.2.0 |

**Context**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-15 | `context.Context` is the first parameter and is not stored in a struct | A | an | | 1.1.0 |
| G-16 | Every outbound network or database call takes a context | R | tl (noctx, contextcheck) | ✓ | 1.0.0 |
| G-17 | `context.Background()`/`TODO()` appear only in `main`, wiring, and tests | R | an | ✓ | 1.0.0 |

**Resources**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-18 | Acquired resources are released: response bodies, rows (and `rows.Err()` checked), files, timers | R | tl (bodyclose, sqlclosecheck, rowserrcheck) | ✓ | 1.0.0 |
| G-19 | HTTP clients and servers set timeouts; no `http.DefaultClient` in production code | R | an | ✓ | 1.0.0 |
| G-20 | Reads of untrusted input are bounded (`io.LimitReader`, `http.MaxBytesReader`); no `io.ReadAll` on unbounded input | A | an (heuristic) | | 1.1.0 |

**API and types**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-21 | Exported identifiers have doc comments | A | tl (revive) | | 1.1.0 |
| G-22 | The public API surface is recorded and checked for compatibility; breaking changes require a major version | R | tl (gorelease/apidiff **[verify]**) | tier 3 | 1.0.0 |
| G-23 | `init()` performs registration only; no I/O or hidden state | A | an | | 1.1.0 |
| G-24 | No package-level mutable state in `library-core` | A | an | | 1.1.0 |

**Unsafe and cgo**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-25 | `unsafe` is confined to declared packages, each use carrying a `SAFETY:` comment | R | an | ✓ | 1.0.0 |
| G-26 | cgo appears only in `cgo-bridge` modules; all other classes build and release with `CGO_ENABLED=0`. Test jobs are exempt: `-race` requires cgo on Linux | R | an + build | ✓ | 1.0.0 |
| G-27 | Packages using `unsafe` or cgo are tested under `-race` and, for cgo, a sanitizer leg | A | an | | 1.1.0 |

**Testing**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-28 | Oracle-first: tests derive from the contract, not the function body | A | **at** | | 1.0.0 |
| G-29 | Every exported decoder/parser in `parser-codec` has a fuzz target and a committed seed corpus | R | an | | 1.0.0 |
| G-30 | Golden files change only via an explicit `-update` run and are reviewed | A | at | | 1.0.0 |
| G-31 | Tests do not depend on wall clock, network, or unseeded randomness | R | an (heuristic) | | 1.2.0 |
| G-32 | Benchmarks use `b.Loop` and report allocations | A | an | | 1.1.0 |
| G-43 | Every function that matches a glob in `layers.fuzz.calls` has a `Fuzz*` function in its package that calls it, and a committed seed under `testdata/fuzz/`. A call glob is a `go list` package pattern, a colon, and a function-name glob in `path.Match` syntax (`./internal/spec:Parse*`); `layers.fuzz.targets` holds the `Fuzz*` patterns the fuzz layer runs. G-29 is the `parser-codec` case | R | an + config | | 1.1.0 |

**Modernization**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-47 | Code uses modern Go idioms suggested by the modernize analyzer | A | tl (modernize) | | 1.3.0 |

**Build and determinism**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-33 | The `go` directive's language version is at least the protocol floor, compared in Go's order (§2), and `go env GOVERSION` equals the pinned toolchain. The `toolchain` line is optional, because the pin is checked by `GOVERSION`, not by that line | R | an | ✓ | 1.0.0 |
| G-34 | `go mod tidy -diff` is clean and `go mod verify` passes | R | tl | ✓ | 1.0.0 |
| G-35 | Release builds are reproducible (`-trimpath`, no embedded timestamps) | A | tl (tier 3) | | 1.0.0 |

**Security**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-36 | No secrets in source or fixtures; pinned gitleaks v8.30.1 scans the whole module redacted and never records secret values | R | tl (gitleaks v8.30.1) | | 1.1.0 |
| G-37 | No `math/rand` for security-sensitive values; stdlib crypto only | R | tl (gosec) | ✓ | 1.0.0 |
| G-38 | SQL is parameterized; no string concatenation into `Query`/`Exec` | R | an | ✓ | 1.0.0 |
| G-39 | No `template.HTML`/unescaped output from untrusted input | A | an (heuristic) | | 1.1.0 |
| G-40 | Zero reachable vulnerabilities per `govulncheck` | R | tl | ✓ | 1.0.0 |
| G-46 | Filesystem paths from untrusted input are confined by os.Root or validated | A | an | | 1.2.0 |

**Interface contracts**

| ID | Law | Sev | Reader | v0.1 | Since |
|---|---|---|---|---|---|
| G-41 | (`binary-cli`) Exit codes are documented and stable; `--json` output matches a versioned schema | A | at | | 1.0.0 |

**v0.1 target, extended in 1.1.0, 1.2.0 and 1.3.0:** the first mechanical release targeted the 17 ✓ rows
of that release (G-03 is retired into G-33, and G-10 waits for the `tui-app` profile). Protocol
1.1.0 activated twelve `Since: 1.1.0` rows, Protocol 1.2.0 activated five `Since: 1.2.0` rows
(G-05, G-06, G-31, G-45 and G-46), and Protocol 1.3.0 adds one `Since: 1.3.0` row (G-47), so the release judges them mechanically alongside the v0.1 set
and reports the rest honestly as `not-evaluated`. The report states the release count, e.g.,
"35 of 47 laws judged": 17 active v0.1 laws plus twelve 1.1.0 rows plus five 1.2.0 rows plus one 1.3.0 row out of 47
catalog rows, retired rows included; the rest (11) are `not-evaluated`.

### 8.3 Law metadata

Each law lives in `laws/G-NN.yaml`:

```yaml
id: G-17
title: "No context.Background outside main, wiring, and tests"
severity: refuse      # refuse (catalog R) | ack (catalog A)
status: active            # active | retired | planned
classes: [library-core, binary-service, concurrency-runtime, binary-cli, tui-app]
reader: analyzer
analyzer: gotops/ctxroot
fixture: testdata/src/ctxroot
allow_paths: ["cmd/**/main.go", "internal/app/wire*.go", "**/*_test.go"]
rationale: >
  Detached contexts defeat cancellation and tracing; they hide leaks.
fix: "Accept a context parameter and pass it down."
```

**One applicability source.** A law applies to a class when the class is in the law file's
`classes` list. Nothing else says which laws apply: a profile does not list laws, and
`go-tops.yaml` does not enable or disable one. The report derives its counts from the catalog
and that list:

- `catalog`: every law row, retired ones included (47);
- `applicable`: laws whose `status` is `active` and whose `classes` holds the class;
- `applicable_judged`: applicable laws with a verdict other than `not-evaluated`; the applicable
  laws that ended `not-evaluated` are counted by reason in `not_evaluated_by_reason`, a class
  count that sums to `applicable` minus `applicable_judged`, not to `not_evaluated`;
- `judged` and `not_evaluated`: the active laws with and without a live reader in this release,
  the same for every class: the "N of M laws judged" of §8.2 (§12.3).

The class profile's `laws.required` names applicable laws whose verdict must be judged (§3.3);
every id in it must be in the catalog and apply to the class. `fixture` names the fixture of the
law (§8.1); an `active` law without one is invalid.

---

## 9. Configuration: `go-tops.yaml`

`go-tops.yaml` sits at the module root. Its shape is `schema/go-tops.schema.json` (§18), the
same shape as a class profile (§5.3). A profile omits `module` and `version`; `check` requires
both in `go-tops.yaml`. The example below is `config/go-tops.example.yaml`: docs CI keeps the
block identical to the file and validates the file against the schema, so an unknown key at any
depth fails.

<!-- go-tops:example path=config/go-tops.example.yaml schema=schema/go-tops.schema.json -->
```yaml
protocol: "1.3.0"            # must match the schema's protocol constant
version: "0.1.0"             # this config's version (non-empty)
module: github.com/acme/myapp
class: binary-cli            # one of the schema's classes
enforce: ratchet             # hard | ratchet | advisory (§6.7); adopters default to ratchet
baseline: .go-tops/baseline.json

toolchain:
  go_floor: "1.26"
  go_current: "1.27"
  cgo: false                 # builds and releases; true only for cgo-bridge.
                             # Test jobs always run with cgo for -race (§3.1)

gates:
  hygiene:
    golangci_lint: { config: .go-tops/golangci.yml }
    govulncheck:   { fail_on: reachable }
    deps:          { depguard: true, licenses: { allow: [MIT, Apache-2.0, BSD-3-Clause, BSD-2-Clause, ISC] } }
  tests:
    race: true
    shuffle: true
    count: 1
  coverage:
    statements_floor: 70
    exclude_generated: true
    integration: { enabled: true, packages: ["./cmd/..."] }
  crap:
    cap: 10
    complexity: { err_guard_discount: true, wrap_functions: [] }
  mutation:
    engine: overlay           # the only engine, and the default (§6.4)
    base: origin/main
    unexplained_survivors_max: 0
    max_rss_mb: 4096
    ledger: .go-tops/survivors.yaml

layers:
  fuzz:   { targets: ["./internal/spec:FuzzParse*"], calls: ["./internal/spec:Parse*"], timed: { duration: 5m } }
  stress: { count: 20, timeout: 60m }
  allocs: { budgets: [{ benchmark: "./internal/spec:BenchmarkParse", allocs_per_op: 12 }] }
  bench:  { enabled: false, reason: "binary-cli does not gate benchmarks" }
  reproducible: { packages: ["./cmd/..."] }             # tier 3, G-35
  binary-vuln: {}                                       # tier 3, needs reproducible
  sbom-sig: { sbom_format: cyclonedx-json, signature: required }

laws:
  ack_ledger: .go-tops/acks.yaml
  release_required: [G-35]

exemptions:
  - path: internal/wire/dispatch.go
    symbol: Server.handleOp
    layer: crap
    shape: table-switch
    reason: opcode dispatch, every arm is one call; stays a table or answers to the cap
    owner: platform
    expires: "2027-03-01"

report:
  path: .go-tops/report.json
```

**Keys.** Every key the rules of §3 to §6 add or change in 0.4.0, with the section that states
it.

| Key | Type | Meaning |
|---|---|---|
| `advisory.reason`, `advisory.owner`, `advisory.expires` | text, handle, date | Required when `enforce: advisory`, invalid otherwise. `check` fails once `expires` has passed (§6.7) |
| `laws.required` | list of law IDs | Each law is in the catalog, applies to the class (§8.3), has an `analyzer` or `tool` reader and is at tier 1 or below. `go-tops.yaml` may add IDs and may not remove or override the profile's (§3.3) |
| `enabled`, `reason`, `expires` | boolean, text, date | `enabled: false` is the only way to turn a layer off and requires a non-empty `reason`, printed with the `skip` (§3.3). A run must measure something: `gates.hygiene`, `gates.tests` and `gates.coverage` have no `enabled` key and cannot be off. `gates.crap` and `gates.mutation` may be `enabled: false` only with a `reason` and a dated `expires`; every disabled gate is listed in the report with both, and `check` fails once `expires` has passed. The class layers of §7 (`layers.fuzz`, `layers.stress`, `layers.allocs`, `layers.bench`) may be off with a `reason` alone |
| `layers.fuzz.targets` | list of globs | `<go list package pattern>:<function-name glob>`. The tier 2 fuzz layer matches the glob against `Fuzz*` function names (§7) |
| `layers.fuzz.calls` | list of globs | `<go list package pattern>:<function-name glob>` over the functions under test. G-43 reads this (§8.2); the tier 2 fuzz layer does not read it |
| `layers.fuzz.timed.duration` | duration | The `-fuzztime` of each target of the tier 2 fuzz layer; default `30s` (§7) |
| `layers.stress.count` | integer ≥ 2 | The `-count` of the tier 2 stress run; default 10 (§7) |
| `layers.stress.timeout` | duration | The `-timeout` of the stress run; default `60m` (§7) |
| `layers.allocs.budgets` | list of `benchmark`, `allocs_per_op` | Ceilings on `allocs/op` for the tier 1 allocation layer (§7) |
| `layers.bench.host` | label | The role label `GOTOPS_BENCH_HOST` must equal for the benchmark gate to run; required when the layer is on. Must start `bench-` and is never a machine's name (§7) |
| `layers.bench.baseline`, `layers.bench.regression_pct` | path, number | The tier 2 benchmark gate (§7) |
| `gates.coverage.statements_floor` | number, 0 to 100 | The floor on statement coverage (§5.2, §6.1). Renamed from `lines_floor`; the report's `lines_pct` is `statements_pct` |
| `gates.crap.cap` | number ≥ 1 | One cap per class (§5.2) |
| `gates.crap.complexity.err_guard_discount` | boolean | Existing. Now also removes the guard's body from `cov(f)` (§6.3) |
| `gates.crap.complexity.wrap_functions` | list of `import/path.Name` | Wrap functions that count as `fmt.Errorf` with `%w` for the guard rule (§6.3) |
| `gates.hygiene.govulncheck.db` | URL or path | A mirrored vulnerability database, passed as `-db`, for a run that must be repeatable (§3.1) |
| `gates.tests.race`, `gates.tests.shuffle`, `gates.tests.count` | `true`, `true`, `1` | Fixed by the command of §3.1 and the race rule of §5.2. The schema allows no other value |
| `gates.mutation.engine` | `overlay` | The only engine, built into `gotops`, and the default (§6.4). Any other value fails `check` |
| `gates.mutation.base` | git ref | The ref whose merge base with `HEAD` is the diff base when `--base` is not given; default `origin/main` (§6.4). It moves what the mutation layer and the ratchet look at, so a change to it is a gate edit, which CODEOWNERS covers (§11) |
| `gates.mutation.unexplained_survivors_max` | `0` | The only valid value, in every class (§6.4) |
| `gates.mutation.ledger` | path | The survivor ledger; entries carry the record of §6.4, `expires` required |
| `gates.mutation.max_rss_mb` | integer ≥ 64 | Per-mutant resident-set ceiling, sampled by the runner; a mutant over it is `CAPPED`. Default 4096 (§6.4) |
| `layers.reproducible.packages` | list of package patterns | Main packages built twice and compared for G-35; default `["./cmd/..."]` (§7) |
| `layers.binary-vuln`, `layers.api-compat`, `layers.sbom-sig` | layer switches | The tier 3 release layers of §7. Off with a reason only. `layers.sbom-sig.sbom_format` is `cyclonedx-json` (default) or `spdx-json`; `signature` is `required` (default) or `optional` |
| `laws.release_required` | list of law IDs | Laws judged only at tier 3; each is in the catalog, applies to the class and has a reader at tier 3. Out of range below tier 3 without making the run `partial`; a `not-evaluated` one fails a tier 3 run (§3.3). A profile states it; `go-tops.yaml` may add to it |
| `exemptions` | list of records | The record of §6.8, in `go-tops.yaml`, which CODEOWNERS covers (§11) |

**Keys removed in 0.4.0.** `laws.enable` (a law applies to a class by the `classes` list of its law file, §8.3); `gates.crap.scope` (CRAP has no diff scope, §6.2) and
`gates.mutation.scope` (tier 1 mutates the diff and tier 2 the whole module, §6.4); `layers.goleak`
and `layers.synctest` (a leak check is law G-42, and `synctest` tests run in the test run, §7);
`layers.fuzz.tier` and `layers.fuzz.replay_seed_corpus` (seed replay is part of the test run, §7).
A config that still sets one fails `check`, because the schema allows no unknown key.

**Strict YAML.** `check` reads `go-tops.yaml`, `go-tops.lock` and the two ledgers as strict YAML,
so that one text has one meaning in every YAML reader: no anchors, aliases or merge keys, no key
repeated in a mapping, no key that is not a string, no second document, and no unquoted date (an
unquoted `2027-03-01` is a timestamp, not the text the schema asks for, so a date is written in
quotes). A file that breaks one of these fails `check`, exit 2, before the schema is consulted.

Config files the drop-in set may include: `go-tops.yaml`, `go-tops.lock`, `AGENTS.md`,
`.github/workflows/go-tops.yml`, `justfile`, `.go-tops/` (the ledgers,
the kit lint config and the report) and the `.gitignore` block.

---

## 10. Tool pins: `tools/go.mod` and `go-tops.lock`

Purpose: make the gate reproducible, with one pin mechanism for each kind of tool.

- **Module tools** (`gotops`, `gotestsum`, `govulncheck`, `benchstat`,
  `go-licenses` v2.0.1) live in `tools/go.mod` as `tool` lines and are run with
  `go tool -modfile=tools/go.mod <name>`. That file and its `go.sum` are the lock for them, and
  the Go checksum database verifies them. The adopter's own `go.mod` and `go.sum` stay free of
  tool dependencies. `go-tops.lock` does not repeat these versions.
- **`go-tops.lock`** holds only what a module cannot: the downloaded binaries (golangci-lint
  and the pinned official gitleaks v8.30.1 secrets scanner; their projects advise binary
  installs), each with its URL template and SHA-256 per OS/arch, and the Go toolchain with its
  exact version. It is YAML, and
  `schema/lock.schema.json` (§18) validates it, with `additionalProperties: false` at every
  object.
- **A downloaded binary** resolves to `.go-tops/bin/<name>` (gitignored), then to `PATH`. A
  repository with a test that walks the module tree (a name guard, a scrub) keeps the binary
  outside it, on `PATH`: a walk reads the files of `.go-tops/bin/` as it reads any file of the
  module, gitignored or not, and finds the binary's bytes. The drop-in installs the linter
  outside the checkout, and `init` and `GO-TOPS.md` say how to do the same on a developer's
  machine.
  Whatever path is used, the gate checks the file's SHA-256 against `go-tops.lock` for the host
  platform before it runs it, and a mismatch is exit 2 (§12.2). The hash it compares is
  `executable_sha256` where the entry has `extract` (the installed file is the executable, and an
  archive hash cannot verify it), and `sha256` where it has not.
- **`gitleaks` v8.30.1 custody (G-36).** The pinned official secrets scanner is a
  downloaded binary of `go-tops.lock`: four platform archive `sha256` values and the
  extracted `executable_sha256` values for `darwin/arm64`, `darwin/amd64`, `linux/amd64` and
  `linux/arm64`, with `arch_map: {amd64: x64}` for the upstream asset name. It resolves to
  `.go-tops/bin/gitleaks` or `PATH` and is hash-checked like golangci-lint before every run;
  `lock --verify` and `doctor` apply the same executable hash check. The law pass invokes it
  non-git over the whole module root, including `testdata/`, with
  `gitleaks dir --no-banner --redact --report-format json --report-path - <root>` and no
  blanket `testdata/` exclusion. Exit `0` with an empty JSON array is clean; exit `1` with a
  finding array is a violation mapped to G-36; any other exit, empty output or malformed JSON
  fails the law pass closed. Only module-relative `File`, `StartLine` and `RuleID` are kept;
  `Match`, `Secret`, entropy and author fields are never printed, logged or persisted. Kit CI
  (`ci.yml`) and the `init` drop-in workflows install the same pinned release and verify its
  archive SHA-256.
- **`gotops lock --verify`** re-checks every pin. For a module tool it builds the binary and
  reads the module version with `go version -m` (a `go install` build reports its own version as
  `dev`, so `--version` text is never compared), then compares it with `tools/go.mod`. For a
  downloaded binary it compares the SHA-256 of the installed executable, as above, and for the
  toolchain it compares `go env GOVERSION`.
- **Trust model:** checksum-verified. Where an upstream release is mutable or unsigned, use
  trust-on-first-use and record that in the lock. `gotops lock --update` is a reviewed change,
  never an automatic one.

**The lock file.** The example below is `config/go-tops.example.lock`: docs CI keeps the block
identical to the file and validates the file against the schema.

| Key | Meaning |
|---|---|
| `protocol` | The protocol constant of the schema (§2) |
| `toolchain` | The exact Go release, `go1.x.y`. `go env GOVERSION` must equal it |
| `trust.mode`, `trust.note` | `checksum` (each SHA-256 copied from the upstream release checksum file) or `tofu` (trust on first use), and a note saying where the values came from or why trust on first use was needed |
| `binaries` | At least one entry: a lock with no binary pins nothing |
| `binaries[].name`, `.version` | The tool and its exact release, with no leading `v` |
| `binaries[].url` | An `https` URL template. The only placeholders are `{version}`, `{os}` and `{arch}` |
| `binaries[].extract` | Optional. Where the executable sits inside the downloaded archive, as a template with the same placeholders. Absent when the download is the executable |
| `binaries[].arch_map` | Optional map from a Go GOARCH token to the upstream asset architecture token used for `{arch}` in the URL and extract templates, such as `amd64: x64` for gitleaks |
| `binaries[].sha256` | The SHA-256 of the downloaded file (the archive, when there is an `extract` path), one per platform: `darwin/arm64`, `darwin/amd64`, `linux/amd64` and `linux/arm64`. All four are required. It is what a download is checked against when it is fetched |
| `binaries[].executable_sha256` | The SHA-256 of the executable inside the archive, one per platform, the same four keys. Required on every entry that has `extract`, and absent on one that has not |

<!-- go-tops:example path=config/go-tops.example.lock schema=schema/lock.schema.json -->
```yaml
protocol: "1.3.0"               # must match the schema protocol constant
toolchain: go1.27.5             # go env GOVERSION must equal this

trust:
  mode: checksum
  note: archive SHA-256 values copied from the upstream release checksum file; executable SHA-256 values computed from those verified archives

binaries:
  - name: golangci-lint
    version: "2.15.0"
    url: https://github.com/golangci/golangci-lint/releases/download/v{version}/golangci-lint-{version}-{os}-{arch}.tar.gz
    extract: golangci-lint-{version}-{os}-{arch}/golangci-lint
    sha256:
      darwin/arm64: d1e409481a8ca846c4bc97e781eb5cb1bd5c23353a0b3977a1cbda1b1b6447d5
      darwin/amd64: 767b899a28285e88ded2823d5dcc4bc5ef681173eb2d80f029a7b17ee4ece3b8
      linux/amd64: 9b7fe6a6bf6334b98decf8d86b11415ea7889afdabdd1959fdce23af2a9ebcea
      linux/arm64: b4d8f17068b35ee6060cc2f69a16fb48740d706fbba81661c318649c114a6998
    executable_sha256:
      darwin/arm64: 71b89744ef6dd92dad9026b70489d1ad660da79ef90dfb5aabe995d916bec8a9
      darwin/amd64: e04962742507a5f37a4002a7a8b2b549f6864f17807eb5d534d947f6311a051f
      linux/amd64: d9af4564c05beb2f5e130119aec45e5e89d28e5017d558d3ca382659f2427894
      linux/arm64: 14680d7674eb1fed0405446670e15dcffb74e979ef0dcd41f998c088fd6babfb
  - name: gitleaks
    version: "8.30.1"
    url: https://github.com/gitleaks/gitleaks/releases/download/v{version}/gitleaks_{version}_{os}_{arch}.tar.gz
    arch_map:
      amd64: x64
    extract: gitleaks
    sha256:
      darwin/arm64: b40ab0ae55c505963e365f271a8d3846efbc170aa17f2607f13df610a9aeb6a5
      darwin/amd64: dfe101a4db2255fc85120ac7f3d25e4342c3c20cf749f2c20a18081af1952709
      linux/amd64: 551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb
      linux/arm64: e4a487ee7ccd7d3a7f7ec08657610aa3606637dab924210b3aee62570fb4b080
    executable_sha256:
      darwin/arm64: ba52fb1bfabbcde42f032afad3d6e0b19dff8ed105229a16e7caa338bbc0e84f
      darwin/amd64: cee01fea7173f1b779dff188e1c26ecbcb4027d394acc573b23aaf0be260e291
      linux/amd64: 88f91962aa2f93ac6ab281d553b9e125f5197bbbce38f9f2437f7299c32e5509
      linux/arm64: 00e91bbe655bd7c47753e8cfe61cb76ea1a5d7e7702fe161ee40102b46b3823b
```

---

## 11. CI floor

**Ruling C9 (drop-in gate judge).** The report has no `laws` entry in `layers[]` (its ids are
the tier 0–1 layers only, e.g. hygiene, tests, coverage, crap, mutation). The drop-in judge and
`go-tops-gate` skill read the laws verdict from `.laws` (`judged`, `required`,
`required_not_evaluated`, `results[].verdict`) and from `summary.failed`, alongside the
`layers[]` outcomes.

While `laws.judged == 0` and `laws.judged` is below `laws.required` (M5 readers not yet live), the
gate may exit `1` with `laws` alone in `summary.failed` and every required law `not-evaluated`
(`laws.required_not_evaluated == laws.required`, no `refuse` in `laws.results`): that is a pass when
every listed tier 0–1 layer in `layers[]` passes or skips as today and the ratchet passes on the
ledger leg.

While `0 < laws.judged < laws.required` (some M5 readers live before all are judged), the gate may
exit `1` with `laws` alone in `summary.failed` when no law is `refuse`, every judged required law is
`allow`, `ack` or `held`, and every unjudged required law is `not-evaluated` with `no_reader`
(`laws.required_not_evaluated` equals `laws.required` minus `laws.judged`): that is a pass under the
same layer and ratchet bar as above.

**C9 retires** when `laws.judged` equals `laws.required` and `laws.required_not_evaluated` is `0`.
After that, `gotops gate` exits `0` only when `summary.outcome` is `pass`, every tier 0–1 layer in
`layers[]` passes or skips, the ratchet passes on the ledger leg, `laws.required_not_evaluated` is
`0`, and no law in `laws.results` has verdict `refuse`. The verdict `held` is not `refuse` and does
not fail the retired C9 judge (it is ledger debt already counted, §3.3, §6.7). The pre-M5 carve-out
no longer applies.
Implementation and tests live in **G4** (`internal/initcmd/`, skills); vigil refreshes the ledger at
`judged_laws: 16` in **G7**.

The drop-in workflow `.github/workflows/go-tops.yml` (placeholders `{GO_FLOOR}`, `{GO_CURRENT}`,
`{PRIMARY_PKG}`) runs the same command a developer runs. It repeats no tool as a step, apart from the floor leg below: a job that
runs tools one by one can be green while the gate is red.

| Job | Trigger | Content |
|---|---|---|
| `gate` | pull request, push to `main` | Checkout with `fetch-depth: 0` (the mutation diff needs history, §6.4); the pinned toolchain; `go tool -modfile=tools/go.mod gotops gate` (tier ≤ 1); upload `.go-tops/` (`report.json` and the saved lint and coverage output, without the downloaded binaries and without `baseline.json`) with `if: always()`. Legs: `ubuntu-latest` at `{GO_CURRENT}` (the full gate); `macos-latest` at `{GO_CURRENT}` (the full gate); `ubuntu-latest` with `GOTOOLCHAIN` set to the release the module's `go` line names (`{GO_FLOOR}`, kept whole: `go 1.27.0` runs the release 1.27.0, and `go 1.26` runs the latest 1.26 patch release; when `{GO_FLOOR}` names a release, `go_current` names the pinned release, because Go orders the release 1.27.0 above the language version 1.27), running `go build ./...` and `CGO_ENABLED=1 go test -race -shuffle=on -count=1 ./...` in place of the gate (the language-floor leg, below) |
| `deep` | schedule, `workflow_dispatch`; `pull_request` to record the `survivors` kind | `gotops gate --max-tier 2` on a schedule or dispatch, in `.github/workflows/go-tops-deep.yml` (below) |
| `release` | tag | `gotops gate --max-tier 3`: `reproducible` (G-35), `binary-vuln`, `api-compat` (G-22), `sbom-sig`, defined below |

**The `release` job.** The drop-in's third workflow, `.github/workflows/go-tops-release.yml`, is
written by `init` (M7 G3). It triggers on a pushed SemVer tag matching `v*`, checks out the
tagged commit with `fetch-depth: 0`, installs the pinned toolchain and tools, and runs
`gotops gate --max-tier 3` before any artifact is published; a red release gate stops the job.
Its `permissions:` are minimal: `contents: read` for the checkout, `id-token: write` for an
attestation, and `attestations: write` where GitHub artifact attestations are used. Actions are
pinned by commit SHA. It does **not** create a tag, a GitHub Release or a Homebrew tap push
unless the repository's own release step is configured for it; the kit's own `release.yml` (M7
G5) publishes the four channels off a human tag, gated by Tier 3. It never builds Windows.

**The `deep` job.** The drop-in's second workflow, `.github/workflows/go-tops-deep.yml`, runs on
a schedule, by hand and on pull requests, on `ubuntu-latest` at `{GO_CURRENT}`, with
`fetch-depth: 0`, `permissions:` of `contents: read`, `actions: read` and `pull-requests: read`,
actions pinned by commit SHA and the same pinned linter. On a schedule or a dispatch it runs
`gotops gate --max-tier 2`: timed fuzzing, whole-module mutation,
`stress`, allocation budgets and `bench`, which skips on a hosted runner (§7). Every job states
its `timeout-minutes`, and no hosted job exceeds the runner's six hours, so a module whose
mutation run does not fit runs it as a matrix of shard jobs (`gotops mutation-shard`, §6.4)
followed by the gate job with `--mutation-shards`; a failed or missing shard fails the run. Every
job uploads its report.

- **The matrix.** Tests run only on native runners: `CGO_ENABLED=0 go test ./...` on
  `ubuntu-latest` (`linux/amd64`) and on `macos-latest` (`darwin/arm64`). `linux/arm64` and
  `darwin/amd64` are compiled only, with `go build ./...` and `go test -c -o /dev/null ./...`,
  which run nothing. A repo adds a build-tag entry by a CODEOWNERS-reviewed edit.
- **On a pull request it only records.** The run reads `gotops baseline --status`. On
  `survivors-due`, a pull request labeled `protocol-change` records the kind (below), and without
  the label the run fails and names it. On `first-ledger-due` or `law-rows-due` it does nothing
  and says that the gate workflow writes those first. On `present` or `not-ratchet` it does
  nothing. Anything else fails the run.
- **Not before the record.** A scheduled run, and a dispatch that runs the gate, reads the same
  status first and goes on only on `present` or `not-ratchet`. While it says `survivors-due` or
  `law-rows-due`, the run does no tier 2 work and fails, naming the `protocol-change` pull request
  that writes what is due. So the schedule takes effect only once the record is on the default
  branch.
- **While the record is provisional.** The job asks whether a scheduled or dispatched run of this
  workflow on the default branch (the drop-in asks for `main`) has passed at a commit whose
  `survivors` record this one adds nothing to: every entry is there at least as high, with every
  `regressions` record of the kind. While none has, the record is provisional and the gate runs
  with `--first-record survivors`, which applies the check of §6.7. So a first record is checked,
  and so is one that a later write raised, added to or recorded again; one whose counts only fell
  is not. A lookup that fails fails the run.
- **Writing the kind later.** A dispatch of this workflow on a pull request's branch, with the
  input `survivors` set to `lower` or `raise` (and for `raise` a reason, an owner and the
  pull request's `protocol-change` label), runs the
  tier 2 mutation on the ledger leg, then `baseline --kind survivors`, with
  `--accept-regression` for `raise`, and uploads `.go-tops/baseline.json` as `go-tops-baseline`
  to be committed to that branch unchanged.

CI rules (carried from Rust-TOPS's lessons):

- CI **refuses** `--dry-run` and any names-only mode.
- The gate fails on an empty coverage profile or empty CRAP output (§3.4), and so does CI.
- **The floor leg is the one exception.** A gate pinned at the current toolchain cannot say
  whether the module still builds on the floor, and `gotops gate --only tests` would leave the
  required laws out of range, a `partial` run that CI refuses (§3.3, §3.5). So the leg runs the
  build and the tests directly, on the floor toolchain, and the gate judges everything else on the
  other legs.
- **Every leg of `gate` is a required check.** The macOS leg is required wherever the kit runs on
  Macs, which is every repo whose developers or users run macOS: Darwin differs from Linux in
  cgo, paths and the toolchain, and a gate that only ran on Linux says nothing about the machine
  a developer uses. A repo that never runs on macOS drops the leg by a CODEOWNERS-reviewed edit
  of the workflow. There is **no Windows leg**: Go-TOPS judges no Windows-specific behavior, and
  a repo that ships on Windows adds its own leg.
- **Each leg measures its own build.** The CRAP layer scores the functions in the files the leg's
  build compiles and counts the rest as not measured (§6.2). `_darwin.go` code is measured on the
  macOS leg and `_linux.go` code on the Ubuntu legs; a repo adds a leg, or a `deep` matrix entry,
  for any other build it wants measured. The kit ships no Windows leg, so a `_windows.go` function
  is not measured in any report: it is counted on every run and held only to the complexity
  ceiling of §6.2. Under `ratchet` one of the builds is the ledger leg (§6.7): the other legs run
  and report, and their ratchet judgment is `skip`. The drop-in names its `ubuntu-latest` leg at
  `{GO_CURRENT}` as the ledger leg, and its CI fails when that leg's `ratchet.outcome` is `skip`.
- **The first ledger rides the adoption pull request.** `workflow_dispatch` runs only a workflow
  that is on the default branch, and the adoption pull request is what adds it, so the manual run
  cannot write the first ledger; a ledger written on a developer's machine has the wrong build
  (§6.7). On a `pull_request` the ubuntu leg, the ledger leg, runs `gotops baseline
  --status` and reads the `state` of the one JSON line it prints. Exit 0 with `first-ledger-due`
  says a first ledger is due: the leg runs `baseline --init` on its own build, uploads
  `.go-tops/baseline.json` as the `go-tops-baseline` artifact and fails the run until that file is
  committed, unchanged. Exit 1 with `present`, `deleted` or `not-ratchet` runs the gate and its judge
  as usual. Any other pair, apart from the two later due states below, a missing or unknown state included, fails the run. The macOS leg asks
  the same and, while a first ledger is due, runs no gate: it has no ledger to read. The ledger
  travels only in the `go-tops-baseline` artifact. The manual run (`workflow_dispatch`, `init` or `refresh`) stays for a
  repository whose workflow is on the default branch.
- **Law rows and survivors ride a `protocol-change` pull request.** A new kit release can judge a
  new law, and a repository's first tier 2 record has no entry to extend; the ledger leg's build
  writes both on the pull request. `baseline --status` reports them, with exit 0 like every due
  write: `law-rows-due`, under `ratchet` only, when the baseline exists and the release judges a
  law for the class that its `judged` does not hold (§6.7), naming the IDs in `laws`;
  `survivors-due` when no law rows are due, the mutation gate is on and the baseline records no
  `survivors` kind, under `ratchet` or `hard`. The writes happen only on a `pull_request` labeled
  `protocol-change`:
  - **Law rows:** the ubuntu leg runs `baseline --accept-regression --new-laws`. The reason comes
    from the pull request in an environment variable, never spliced into the script, and the
    owner from CODEOWNERS.
  - **Survivors:** a whole-module run does not fit the `gate` job's `timeout-minutes: 30`, so the
    write is the deep workflow's, which runs on the pull request for it, on the ledger leg's runner
    and toolchain, in the shard form: shard jobs (`gotops mutation-shard`, §6.4) that upload their
    results, then a write job that runs `baseline --init --kind survivors --mutation-shards`; each
    states `timeout-minutes: 360`. It keeps the run's `timed_out_keys` in the baseline (§6.7).

  Either write uploads `.go-tops/baseline.json` as `go-tops-baseline` and fails the run until that
  file is committed unchanged. **Without the label the run fails and names the label.** While law
  rows are due the macOS leg runs no gate; while only the `survivors` kind is due the gate legs
  run as usual and the deep workflow's write job holds its run red.
- **Labeling starts a run.** The `pull_request` trigger of both drop-in workflows lists `opened`,
  `synchronize`, `reopened`, `labeled` and `unlabeled`: without the label events a label added after
  the push starts nothing, and a rerun replays the old event with the old labels.
- **No `law-diff` job in the adopter drop-in.** An adopter has no law files to diff. The risk on
  the adopter's side is an edit to the files that set the gate, so the drop-in ships a CODEOWNERS
  fragment covering `go-tops.yaml`, `.go-tops/`, `go-tops.lock`, `tools/`,
  `.github/workflows/go-tops.yml` and `.github/workflows/go-tops-deep.yml`. The Go-TOPS repo keeps its own `law-diff` check, which fails
  PRs that weaken or remove a law without a protocol-change label.
- **The first `deep` run on the default branch checks the `survivors` record.** That kind is fed
  only by the whole-module mutation run, so no tier 1 run can check it, and the pull request that
  records it commits what its own run wrote. The record is provisional until a `deep` run has
  passed the first-ledger check of §6.7. From the pull request on, the raise rule binds the kind
  as it binds every other: `gate` fails a raised or added `survivors` entry with no matching
  `regressions` record. Until the kind is recorded it is absent and holds at its `hard` form. The
  kit ships the `deep` job and these writes in M6c.
- A layer the class requires runs in these jobs; none ships as a commented-out job. A layer is
  off only by `enabled: false` with a reason, and for `crap` and `mutation` also a dated `expires`
  (§3.3, §7).
- Pin actions by commit SHA; minimal `permissions:`; cache `GOMODCACHE`/`GOCACHE` by `go.sum` and
  `tools/go.sum`.

---

## 12. The `gotops` CLI

### 12.1 Subcommands

| Command | Behavior |
|---|---|
| `init --class <c> --owner <handle>` | Writes `go-tops.yaml`, `go-tops.lock`, `tools/go.mod` with its pins (added to the file, without removing a line, where one exists), `.go-tops/golangci.yml` (the kit's style rules; the adopter's own `.golangci.yml` is never written or changed), the workflow, the CODEOWNERS fragment, `justfile`, the `.gitignore` block and the adoption record `GO-TOPS.md`. It writes no laws config: the kit embeds it. Where `AGENTS.md` exists it writes only between `<!-- go-tops:begin -->` and `<!-- go-tops:end -->`, replacing the block on a re-run and appending the pair when absent; one marker without the other is a configuration error. Where `AGENTS.md` is absent it creates the file with the block. `--owner` is required: the module path names only an organisation, which is not a valid CODEOWNERS owner (a user or `@org/team` is); `init` refuses without it and never derives a bare organisation. `--force` overwrites kit-owned files but keeps an existing `go-tops.yaml` and `.github/CODEOWNERS` as repo-owned; `--reset-repo-owned` with `--force` replaces those two from the templates. `--offline` skips `go mod tidy` for `tools/go.sum`. Refuses to overwrite any other existing file without `--force`. |
| `upgrade [--offline] [--owner <handle>] [--dry-run]` | Refreshes the Go-TOPS drop-in files in an initialized module without overwriting repo-owned state: edits only the top-level `protocol:` line of `go-tops.yaml` (preserving comments, ordering and all other keys), preserves an existing `.github/CODEOWNERS` byte-for-byte (or writes one from `--owner` when absent; refuses without `--owner` and never derives a bare organisation), renders the workflows from the configured `toolchain.go_floor`/`go_current`, refreshes `go-tops.lock`, `GO-TOPS.md`, `.go-tops/golangci.yml`, `justfile`, merges the `AGENTS.md` and `.gitignore` blocks, and bumps the `gotops` require line in `tools/go.mod` when the build is a release while preserving unrelated pins, comments and replaces. `--offline` skips `go mod tidy`; `--dry-run` prints planned writes and changes nothing. Refuses exit 2 when `go-tops.yaml` is missing, invalid or names an unknown class. Idempotent: a second run prints `nothing to write` and changes no file. |
| `check` | Validates `go-tops.yaml` against the **JSON Schema** (full validation, an improvement over Rust-TOPS's partial checks), plus semantic checks: protocol id, non-empty version, module name, language floor ≤ current, `gates.crap.cap` not above the class column of §5.2 and `gates.coverage.statements_floor` not below it (a class with no column takes the cap 8 and the floor 90% of §5.2), an `enabled: false` without a `reason`, a disabled `gates.crap` or `gates.mutation` without an `expires` that has not passed, an `enabled` key on `gates.hygiene`, `gates.tests` or `gates.coverage`, every `laws.required` ID in the catalog, applying to the class, with a reader and at tier 1 or below, every exemption well formed and unexpired (§6.8), every entry of `.go-tops/survivors.yaml` valid against `survivorEntry`, with an `expires` that is a real day after today (UTC), and every entry of `.go-tops/acks.yaml` valid against `ackEntry` in `schema/core.schema.json` (§6.4, §3.3), `go-tops.lock` valid against `schema/lock.schema.json` (§10), `enforce: advisory` carrying the `advisory` key (reason, owner, an `expires` that has not passed), and under `ratchet` the baseline file exists and is clean against `HEAD`. |
| `baseline` | Writes `.go-tops/baseline.json` (§6.7), the only command that does. `--init` measures and writes the first ledger, with the build it ran under, when the tests are green and every feeding layer produced non-empty output (thresholds may be red); `--init --kind survivors [--mutation-shards <dir>]` records the tier 2 survivor counts the same way, under `ratchet` or `hard`; `--kind survivors` lowers that kind from a tier 2 run and, with `--accept-regression`, raises or adds its entries (§6.7); the recording write keeps the run's `timed_out_keys` as `survivors_timed_out`. Without `--kind`, no write changes a `survivors` value. The kit ships these in M6c and refuses the kind until then. A plain `baseline` only lowers entries and removes paid ones. `--accept-regression --reason <text> --owner <handle>` is the one way to raise an entry or lower `judged_laws` (the PR carries the `protocol-change` label); with `--new-laws` it records only the rows of newly judged laws and changes nothing else (§6.7). `--rename <old-key> <new-key>` moves one key. Refused under `advisory`, and `--init` is refused when a ledger exists (`--init --kind survivors` only when that kind is recorded). Every write after `--init` runs on the ledger leg, the run whose build equals the `build` the file records (§6.7); on any other leg it exits 1 and names the ledger build. `--init` is run on the build of the leg the repo names as its ledger leg. `--status [--base <ref>]` writes nothing and prints one JSON line whose `state` is, with exit 0 for a due write, `first-ledger-due` (`enforce` is `ratchet` and neither the base ref's tree nor the working tree has a ledger), `law-rows-due` or `survivors-due` (§11); or `present`, `deleted` or `not-ratchet` (exit 1; `deleted` is a ledger the diff base or `HEAD` has and the tree lacks, which `--init` refuses too; `not-ratchet` is `enforce: advisory`, or `hard` with no `survivors` write due), or `error` (exit 2: it cannot tell, which a caller treats as a failure). |
| `gate` | Runs every enabled layer at or below `--max-tier` (default 1), in order, each judged (§3.5), laws last. Options: `--max-tier N`, `--fail-fast`, `--dry-run` (refused in CI), `--base <ref>`, `--json`, `--only <layer>[,<layer>...]` (repeatable and comma-separated; values are trimmed, deduplicated and normalized to configuration order, preserving `laws` as a boolean include and auto-closing each layer's `Needs`; empty, unknown, config-disabled or above-`--max-tier` selections fail closed with exit 2 and write no report; `ratchet` is not selectable; a range that leaves a required law out ends `partial` and is refused in CI), `--mutation-shards <dir>` (with `--max-tier 2`: the mutation layer reads shard results, §6.4), `--first-record survivors` (with `--max-tier 2`: the check of §6.7 for a provisional record). A mapped tool that is missing is `tool-missing` and exits 1. Under `ratchet` the judgment against the ledger is made on the ledger leg only and is `skip` elsewhere (§6.7). Exit codes: §12.2. |
| `mutation-shard --shard <i>/<n>` | Runs the tier 2 mutation over shard `i`'s files and writes `.go-tops/mutation-shard-<i>-of-<n>.json`; it gives no verdict (§6.4). Exit `0` when the shard ran, `1` when it could not, `2` on bad arguments or configuration, `3` on an environment error. |
| `laws list` | Prints every catalog row: id, title, severity, reader, status, whether it is v0.1, and whether a reader is live in this release. Writes nothing. Exit `0`; exit `2` on a malformed catalog. |
| `laws explain G-NN` | Prints one law's metadata (`laws/G-NN.yaml`, §8.3): rationale, fix, `allow_paths`, reader, analyzer or tool name, and fixture path. Exit `0`; exit `1` when the id is absent from the catalog; exit `2` on bad arguments or malformed catalog. |
| `laws run` | Runs the laws layer alone at the gate's `--max-tier` (default 1), honors `--only laws` semantics, and writes `.go-tops/report.json` when a layer runs. Exit `0` when every law in range is `allow`, `ack` (within the ratchet limit, §3.3) or `not-evaluated` and not required; exit `1` on `refuse`, a required `not-evaluated`, or an layer error; exit `2` on configuration errors; exit `3` on environment errors, as `gate` (§12.2). |
| `report [--format text \| json \| junit \| sarif]` | Renders the last report. `text` is the default; `json` is the report itself; `sarif` emits SARIF v2.1.0 and `junit` emits JUnit XML (§12.1, below). Exit `0` when a report exists and the format is implemented, `2` on a bad format or a missing report, `3` on an unreadable report. The format never changes the verdict of the run that wrote it. |
| `lock [--verify \| --update]` | Verifies or updates tool pins (§10). `--verify` reads the lock, valid against `schema/lock.schema.json`, then reads each module tool's version with `go version -m`, compares each downloaded binary's SHA-256, and compares `go env GOVERSION` with the pinned toolchain. `--update` is a reviewed change, never run in CI. |
| `doctor` | Diagnoses environment: Go version against the protocol floor and against the configured `toolchain.go_floor` when one is set (compared in Go's order, §2) and against the pinned toolchain, a C compiler (cgo is required for `-race`), tool presence, each resolved binary's SHA-256 against `go-tops.lock` for the host as the gate checks it (a binary the lock refuses is `fail`, never `ok`), `GOFLAGS`, `GOTOOLCHAIN`, cgo state. |
| `survivors [list \| explain \| expire]` | The mutation survivor ledger (§6.4). `list` prints each entry as live or expired and writes nothing. `explain <key> --reason <text> --owner <handle> --expires <date>` adds one entry for a key the last report lists as an unexplained survivor. It refuses with exit 1, writing nothing, when the report is missing, lists no survivors, was made at another `HEAD` or does not list the key as unexplained, and when the ledger holds the key already; bad arguments (a missing flag, a reason of fewer than three words, a day that is not after today) are exit 2. `expire` removes the entries whose `expires` is today (UTC) or earlier and prints each; with none it writes nothing. `list` and `expire` exit 0, also with no ledger file, and every subcommand exits 2 on a malformed ledger or configuration. A write rewrites the whole file in one form, entries in key order, so comments are not kept. An expired entry fails the gate before any layer runs, so there is no new report while one exists: the order is `expire`, `gate`, `explain`. |
| `version` | Protocol, package, and pinned-tool versions. |

**SARIF and JUnit (`report --format`).** Both read the last `.go-tops/report.json` and render
it; neither runs a gate or changes a file. `sarif` emits a SARIF **v2.1.0** document validated
against the official SARIF schema: `$schema`, `version: "2.1.0"`, one run whose driver is
`gotops` with its package version, a `rules` entry for every law or layer that can produce a
finding, and `results` with `ruleId`, `level` (`error` for `refuse`/a failed layer, `warning`
for `ack`/`note` findings), `message.text`, and a `locations` entry with the artifact URI
(module-relative, slash-separated) and line/column when the report carries one. Hygiene
findings, CRAP violations, mutation survivors and law refusals/held findings are results;
a result without a source location (a module-level law) carries the run's logical location
instead of a fabricated line. `junit` emits JUnit XML: one `<testsuite>` per layer that ran and
one per law result, with `tests`, `failures`, `skipped` and `time` attributes; a failed layer or
a `refuse` is a `<failure>` with its message, a `skip`/`not-evaluated` is `<skipped>` with its
reason, and a pass is a bare `<testcase>`. Counts come from the report, not recomputed. A
malformed or missing report is exit 2, never an empty document.

### 12.2 Exit codes

<!-- tops-core:begin exit-codes -->
One table maps every outcome and verdict (§3.3) to an exit code. Codes 2, 3 and 4 are decided
before any layer runs. A run that starts returns 0 or 1.

| Code | When |
|---|---|
| 0 | Every layer in range is `pass`, `skip` or `vacuous`; every law is `allow`, `ack` (within the ratchet limit, §3.3) or `not-evaluated` and either not required or out of range. A run that leaves a required law out of range exits 0 and reports `partial`, not `pass` (§3.3) |
| 1 | Any layer is `fail`, `not-run`, `not-reached` or `tool-missing`; any law is `refuse`; any required law in range is `not-evaluated`; fewer layers ran than are enabled in range; a ratchet limit (§6.7) is exceeded |
| 2 | The configuration or its custody is invalid: a schema or semantic failure of `check` (including a missing or dirty baseline under `ratchet` and an expired `advisory`), or a tool lock mismatch (a pinned tool present at another version or hash; an absent tool is `tool-missing`, code 1) |
| 3 | An environment error that is not a missing tool: an unreadable repository, no C compiler where `-race` needs one |
| 4 | Refused by policy when `CI=true`: `--dry-run`, a names-only mode, or a range that leaves a required law out of range (a `--max-tier` below its reader, or an `--only` that excludes it), which would end `partial` |

A missing tool has one code: 1.

Under `enforce: advisory` a run that starts exits 0 whatever its layers and laws found, and codes
2, 3 and 4 apply as above. The report's `summary.outcome` still holds the outcome the run would
have had under `hard`, and `summary.enforced` is `false` (§6.7, §12.3).
<!-- tops-core:end exit-codes -->

### 12.3 Report: `.go-tops/report.json`

Written by every `gate` run that gets as far as running a layer (§6.6). Schema file:
`schema/gate-report.schema.json`. The example below is `config/gate-report.example.json`: docs
CI keeps the block identical to the file and validates the file against the schema.

<!-- go-tops:example path=config/gate-report.example.json schema=schema/gate-report.schema.json -->
```json
{
  "protocol": "1.3.0",
  "tool_version": "0.0.0",
  "module": "github.com/acme/myapp",
  "class": "binary-cli",
  "enforce": "ratchet",
  "git": { "head": "abc1234", "base": "origin/main", "dirty": false },
  "max_tier": 1,
  "started_at": "2026-11-17T18:00:00Z",
  "duration_ms": 184211,
  "wall_seconds": 184.211,
  "vuln_db_timestamp": "2026-11-17T09:12:44Z",
  "layer_counts": { "enabled_in_range": 5, "ran": 5 },
  "ratchet": { "outcome": "pass",
    "ledger_build": { "goos": "linux", "goarch": "amd64", "tags": [], "cgo_enabled": true },
    "run_build":    { "goos": "linux", "goarch": "amd64", "tags": [], "cgo_enabled": true } },
  "exemptions": [
    { "path": "internal/wire/dispatch.go", "symbol": "Server.handleOp", "layer": "crap", "shape": "table-switch",
      "reason": "opcode dispatch, every arm is one call; stays a table or answers to the cap",
      "owner": "platform", "expires": "2027-03-01" }
  ],
  "layers": [
    {
      "id": "hygiene", "tier": 1, "seconds": 8.2, "outcome": "pass",
      "details": { "golangci_lint": "v2.15.0", "findings": 0,
                   "tidy": { "outcome": "pass" },
                   "verify": { "outcome": "pass" },
                   "toolchain": { "outcome": "pass", "go_version": "go1.27.4", "pinned": "go1.27.4" },
                   "format": { "outcome": "pass", "files": [] },
                   "lint": { "outcome": "pass", "findings": 0, "by_linter": {} },
                   "vulnerabilities": { "outcome": "pass", "db_last_modified": "2026-11-17T09:12:44Z", "time_dependent": true,
                                        "fail_on": "reachable", "reachable": [], "other": 0 },
                   "licenses": { "outcome": "pass", "allowed": ["MIT", "Apache-2.0", "BSD-3-Clause", "BSD-2-Clause", "ISC"] } }
    },
    {
      "id": "tests", "tier": 1, "seconds": 120.5, "outcome": "pass",
      "details": { "packages": 41, "tests": 812, "race": true, "skipped": 3, "shuffle_seed": 91823 }
    },
    {
      "id": "coverage", "tier": 1, "seconds": 0.4, "outcome": "pass",
      "details": { "statements_pct": 78.4, "floor": 70, "profile_bytes": 48211 }
    },
    {
      "id": "crap", "tier": 1, "outcome": "fail", "seconds": 31.7,
      "details": { "cap": 10, "not_measured": 3,
        "functions": [ { "func": "ParseSpec", "file": "internal/spec/parse.go:41",
                           "cc": 14, "cov_pct": 52.0, "crap": 35.7, "cap": 10, "baseline": null },
                         { "func": "dial", "file": "internal/net/dial_windows.go:12",
                           "cc": 12, "cov_pct": null, "crap": null, "cap": 10, "baseline": null } ],
        "violations": [ { "func": "ParseSpec", "file": "internal/spec/parse.go:41",
                          "cc": 14, "cov_pct": 52.0, "crap": 35.7, "baseline": null },
                        { "func": "dial", "file": "internal/net/dial_windows.go:12",
                          "cc": 12, "cov_pct": null, "crap": null, "baseline": null } ] }
    },
    {
      "id": "mutation", "tier": 1, "seconds": 23.0, "outcome": "pass",
      "details": { "base": "origin/main", "base_sha": "9f3c1e0b7a5d4c2e8f1a6b3d0c9e5a7f2b4d6c81",
                   "mutants": 63, "killed": 62, "survived_explained": 1, "survived_unexplained": 0,
                   "max": 0, "timed_out": 0, "timed_out_keys": [], "capped": 0, "capped_keys": [],
                   "dropped": 0, "not_measured": 0, "exempt": [],
                   "survivors": [
                     { "key": "internal/limits/parse.go:parseLimit:CONDITIONALS_BOUNDARY:b82c563b57fab7510b79dc60e5d89aae1f2b19038fbe00067391e54320495e58",
                       "file": "internal/limits/parse.go", "function": "parseLimit", "mutator": "CONDITIONALS_BOUNDARY",
                       "line_hash": "b82c563b57fab7510b79dc60e5d89aae1f2b19038fbe00067391e54320495e58",
                       "line": 41, "status": "LIVED", "explained": "ledger" }
                   ] }
    }
  ],
  "laws": {
    "catalog": 47, "judged": 35, "not_evaluated": 11,
    "applicable": 33, "applicable_judged": 31, "required": 31, "required_not_evaluated": 0,
    "not_evaluated_by_reason": { "no_reader": 1, "config_off": 0, "input_missing": 1 },
    "out_of_range": ["G-35"],
    "results": [
      { "id": "G-02", "verdict": "allow", "reader": "tool" },
      { "id": "G-05", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-06", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-07", "verdict": "allow", "reader": "tool" },
      { "id": "G-08", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-11", "verdict": "allow", "reader": "tool" },
      { "id": "G-12", "verdict": "allow", "reader": "tool" },
      { "id": "G-13", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-15", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-16", "verdict": "allow", "reader": "tool" },
      { "id": "G-17", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-18", "verdict": "allow", "reader": "tool" },
      { "id": "G-19", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-25", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-26", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-27", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-31", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-32", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-33", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-34", "verdict": "allow", "reader": "tool" },
      { "id": "G-35", "verdict": "not-evaluated", "reason": "input_missing", "reader": "tool" },
      { "id": "G-36", "verdict": "allow", "reader": "tool" },
      { "id": "G-37", "verdict": "allow", "reader": "tool" },
      { "id": "G-38", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-39", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-40", "verdict": "allow", "reader": "tool" },
      { "id": "G-41", "verdict": "not-evaluated", "reason": "no_reader", "reader": "attested" },
      { "id": "G-42", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-43", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-44", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-45", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-46", "verdict": "allow", "reader": "analyzer" },
      { "id": "G-47", "verdict": "allow", "reader": "tool" }
    ]
  },
  "summary": { "outcome": "fail", "exit_code": 1, "failed": ["crap"], "enforced": true }
}
```

Report rules:

- `wall_seconds` is the run's wall-clock duration in seconds; `duration_ms` is kept for compatibility. Each `layers[]` entry carries `seconds`, its wall-clock duration. `only` is present only when `--only` selected a range that differs from the full enabled range with laws: it lists the normalized explicit requested names in configuration order and is absent on a full run or an equivalent selection.
- Every layer in range is present with an `outcome` from §3.3. A `skip` carries its `reason`. A
  layer that is `not-run`, `not-reached` or `tool-missing` is present and fails the run.
  `layer_counts` holds the layers enabled in range and the layers that ran; the run fails when
  they differ (§3.5).
- A mutation result carries `timed_out`/`timed_out_keys` and `capped`/`capped_keys`; a capped
  mutant is among `killed` and `mutants`, and its key has the same form as a survivor key.
- A law result carries a `verdict`, and a `not-evaluated` law carries its reason code. The laws
  counts are of two kinds. `catalog`, `judged` and `not_evaluated` describe the release and are
  the same for every class: the catalog rows, the active laws with a live reader, and the active
  laws without one, which is the "35 of 47 laws judged" of §8.2. `applicable` (§8.3),
  `applicable_judged`, `required`, `required_not_evaluated`, `not_evaluated_by_reason` and
  `out_of_range` describe this run for the class: the laws that apply, the ones among them with
  a verdict other than `not-evaluated`, the ones the profile requires, the required ones that
  ended `not-evaluated` (above zero fails the gate), the applicable ones that ended
  `not-evaluated` by reason (a class count: its sum is `applicable` minus `applicable_judged`,
  and not `not_evaluated`), and the laws above `max_tier`. A `not-evaluated` law is never folded
  into `allow`.
- The tests layer's `details` carry the `skipped` count and the `shuffle_seed` of the shuffled
  test run. `vuln_db_timestamp` is the timestamp of the vulnerability database the run read, and
  is `null` when the layer did not run. The vulnerability layer is time-dependent: the same commit can change verdict when the database
  does.
- A CRAP violation with `"baseline": null` is a function with no entry in the ledger, so it is
  held to the cap. Otherwise `baseline` is its ledger score, and the function may not exceed it
  by more than 0.01 (§6.7).
- `details` is required, and typed, for five layers whenever they ran (outcome `pass`, `fail` or
  `vacuous`): hygiene (`golangci_lint`, a release such as `v2.15.0` or `unknown`; `findings` of the
  adopter-style lint pass; and one object per check of gate 1, `tidy`, `verify`, `toolchain`
  (`go_version`, `pinned`), `format` (`files`), `lint` (`findings`, `by_linter`),
  `vulnerabilities` and `licenses` (`allowed`), and `depguard` only when `deps.depguard` is true,
  each with an `outcome` of `pass`, `fail` or
  `tool-missing` and a `message` that says why when it did not pass; `vulnerabilities` also
  carries `db_last_modified`, `time_dependent: true`, `fail_on`, `reachable` (OSV IDs, with
  `fixed_version` where known) and `other`, and it can change verdict with no code change,
  because the database moves, §3.1), tests (`packages`, `tests`, `race`, `skipped`,
  `shuffle_seed`), coverage (`statements_pct`, `floor`, `profile_bytes`), CRAP (`cap`, `functions`,
  `violations`, `functions`, every production function the run scored (`func`, `file`, `cc`, `cov_pct`,
  `crap`, `cap`, `baseline`), newest for `go-tops-review` (F18); `exempt` for functions scored under an exemption, and `not_measured`, the number
  of production functions in files the run's build does not compile, §6.2; a row of `violations`
  or `exempt` for such a function has `null` for `cov_pct` and `crap`) and mutation (below). A
  layer of these five whose outcome is `fail` may carry `{ "error": "<text>" }`
  instead, when its tool output was empty or did not parse: there is no measurement to report,
  and the layer is `fail`, never `not-run` (§3.4, rule 5). The error form is valid only with
  outcome `fail`, and its text has a non-space character. `exemptions` lists every exemption in
  force on the day of the run, as the records of §6.8.
- The mutation `details` carry `base` and `base_sha`, the base the run used and the commit of the
  diff base (§6.4); the counts `mutants`, `killed`, `survived_explained`,
  `survived_unexplained`, `max`, `timed_out`, `dropped` and `not_measured` (mutants in files the
  run's build does not compile); `timed_out_keys`, one survivor key per timed-out mutant;
  `exempt`, one survivor key per surviving mutant under a `mutation` exemption; and `survivors`,
  one row per surviving mutant, with `key`, `file`, `function`, `mutator`, `line_hash`, `line`,
  `status` (`LIVED` or `NOT COVERED`) and `explained`. `explained` is always present: `ledger`,
  or `null`. An exempt survivor has its row, with `explained` `null` and its key in `exempt`. So
  the rows number `survived_explained` + `survived_unexplained` + the length of `exempt`, and the
  unexplained ones are the rows with `explained` `null` whose key is not in `exempt`. A key
  repeats where mutants share it (§6.4). An empty list is `[]`, never `null`.
- `ratchet` appears only under `enforce: ratchet`. It is the ratchet judgment of §6.7: `outcome`
  is `pass` or `fail` on the ledger leg and `skip` on any other, `ledger_build` is the `build`
  the baseline records and `run_build` is the build of this run. `skip` is exactly the case in
  which the two differ, and it never counts as `pass`.
- The summary's `exit_code` is 0 or 1: a run refused before any layer runs writes no report
  (§12.2). `outcome` is the outcome the run would have under `hard` and is never rewritten.
  `enforced` is `false` exactly when `enforce` is `advisory`: then `exit_code` is 0 whatever the
  `outcome`, and `advisory_expires` holds the `advisory.expires` date of the configuration (§6.7).
  Under any other mode `enforced` is `true`, `advisory_expires` is absent, and `exit_code` is 1
  when `outcome` is `fail` and 0 when it is `pass` or `partial`.

---

## 13. Policies

Practice rules for humans and agents, enforced by review and, where possible, by the laws layer. They
live in this section and `init` writes them into the adopting repo's `AGENTS.md`; there is no
separate policies file:

1. Write the oracle from the contract before the code (G-28).
2. Never split a function only to lower its CRAP score (scar-guard).
3. Never weaken a law, linter config, or threshold to make a change pass. Change them through the
   protocol-change process: a PR that touches `laws/`, `schema/`, `profiles/`, or thresholds
   carries a `protocol-change` label and a changelog entry, and is reviewed by a protocol owner.
4. Fix schema first, then prose.
5. Explain every accepted mutation survivor (reason, owner, expiry).
6. No `//nolint` without the linter name and a reason; no `//tops:ack` without a reason of at least three words; no `.go-tops/acks.yaml` entry without a reason and an owner.
7. Agent-authored code meets the same gate and the same CRAP cap as human code.
8. Do not edit generated files; fix the generator.
9. Prefer deleting code to adding configuration.
10. Keep `AGENTS.md` current: it is the contract between the repo and its agents.

`AGENTS.md` (written by `init` between `<!-- go-tops:begin -->` and `<!-- go-tops:end -->`, so
existing agent instructions outside the markers survive) lists: the `just` recipes; the exact
`gotops` commands; the class and its floors; the laws that apply to the class; the survivor/ack
ledgers; and the rules above.

**The adoption record `GO-TOPS.md`.** Every adopting repo keeps a `GO-TOPS.md` at its root: the
one page a reader or an agent opens to learn what the repo adopted. It records:

1. that the repo adopts Go-TOPS, with a link to <https://github.com/Hedronite/go-tops>;
2. the protocol version adopted;
3. the `gotops` version and the pinned tool versions, from `tools/go.mod` and `go-tops.lock`;
4. the class and its thresholds, from `go-tops.yaml`;
5. how to run the gate locally;
6. where the baseline and the survivor ledger live, and how to refresh the baseline;
7. every exemption in force (§6.8);
8. known deviations from the protocol.

`init` writes it with items 2 to 4 and 6 filled from the config. Keep it current when the
config, an exemption or a ledger path changes. A record that disagrees with `go-tops.yaml` is
wrong; the config wins.

---

## 14. Deltas from Rust-TOPS

| Area | Rust-TOPS (`rust-tops` `main`, read 2026-11-17) | Go-TOPS (this spec) | Why |
|---|---|---|---|
| Invocation | `cargo tops` external subcommand | `go tool gotops` / `gotops` | Go has no external-subcommand mechanism |
| Test runner | `cargo nextest` + `cargo test --doc` | One `go test -json -race -shuffle=on -count=1` run, incl. `Example*`, parsed natively; `gotestsum` is optional display | Native equivalents; one run feeds tests, coverage and CRAP |
| Coverage | `cargo llvm-cov` → LCOV | The profile of that run (`-coverprofile`, `-coverpkg=./...`) + `covdata` merge, in statements; LCOV optional | Go's own format; integration via `GOCOVERDIR`; Go has no line or branch figure |
| CRAP | external `cargo crap --lcov` | **Native** implementation | Control of formula and counting rule; no mature single Go tool |
| Mutation | `cargo mutants --in-diff` | A native diff-scoped runner over `go test -overlay` | No second tool to pin or configure, and no copy of the module |
| Deps/supply chain | `cargo deny check` | `govulncheck` + `depguard` + license scan + `go mod verify` | Go splits these concerns |
| Deep layers | fuzz, Miri, Kani, loom, sanitizers, Callgrind (mostly unmapped) | fuzz, race, goleak, synctest, benchstat, allocation budgets (**mapped**) | Go's tools are in the stdlib/ecosystem and cheap to run |
| Laws engine | Bend2 `LAWS.bend` (53 laws, 15 judged) | Native `go/analysis` multichecker (47 laws); no Bend or Lean layer | Analyzers judge the code itself; a proof over a fact table judges the table |
| CRAP caps | Human and agent caps | One cap per class | A cap the author can select by marking is not a cap |
| Unmapped layer | `NotRun`; fails the gate | `not-run`; fails the gate | Same rule: an enabled layer that ran nothing proves nothing |
| Enforcement | `gate` judges the coverage floors and the CRAP threshold on new and changed functions; a CRAP baseline holds existing ones (§2.1, §16); no mode setting | `hard`, `ratchet` (adopter default), `advisory`, with a baseline file (§6.7) | Adopt on existing code without splitting functions to pass |
| Tiers | Tiers 0–5 with a cadence per layer (§3); `gate` default `--max-tier 1` | Tiers 0–3 defined in §3.2 | Four cadences cover Go's layers: laws, merge gate, nightly, release |
| Classes | 11 in schema, 8 with profiles | 12 in schema, 3 with launch profiles (`binary-cli`, `binary-service`, `library-core`; adds `tui-app`) | Profiles follow the repos that exist |
| `check` | Validates `rust-tops.yaml` against the schema | Full JSON Schema validation | Same rule |
| Report | Optional report schema exists; CLI does not write it | Always writes `report.json` | Make results inspectable |
| `init` | Does not write the lock file | Writes the lock file and `tools/go.mod` with its pins | First gate run is already pinned |
| CI floor | The drop-in runs `cargo tops gate --max-tier 1` with `fetch-depth: 0`; mutation and Darwin lanes are overlay comments | One `gate` job running `gotops gate`, with a required macOS leg and no Windows leg; scheduled tier 2 and tag tier 3 jobs; `fetch-depth: 0` | A job that runs tools one by one can be green while the gate is red |
| Missing tool | Missing mapped tool fails gate | Same: `tool-missing`, exit 1; tools are pinned in `tools/go.mod` and `go-tops.lock` | Hermeticity |
| Toolchain pin | `rust-toolchain.toml`, MSRV | The exact release in `go-tops.lock`, checked against `go env GOVERSION`; a language floor in the `go` line; a floor leg in CI | `GOTOOLCHAIN=local` never reads the `toolchain` line |
| Reproducible env | Nix flake | Optional Nix flake (later) | Lower priority |

---

## 15. What you get / what you do not get

### 15.1 What you get

| | Go alone | + Go-TOPS |
|---|---|---|
| Format, vet, lint | ✓ (manual) | pinned, config included |
| Race-checked shuffled tests | manual | enforced, in one run that also feeds coverage and CRAP |
| Merged unit + integration coverage | manual | automated, non-empty enforced |
| Complexity-weighted risk (CRAP) | ✗ | native, capped per class |
| Diff-scoped mutation testing | ✗ | adapter + survivor ledger |
| Goroutine-leak and concurrency discipline | convention | laws + `goleak`/`synctest` layers |
| Reachability-based vulnerability gate | manual | enforced |
| Machine-readable gate report | ✗ | `report.json` |
| Agent contract | ✗ | `AGENTS.md` + policies |
| One gate, locally and in CI | manual | `gotops gate`, one CI job |

### 15.2 What you do not get (v0.1 honesty)

- No built-in test engine; Go-TOPS orchestrates existing tools.
- Only a minority of laws are judged mechanically; the rest report `not-evaluated`.
- No formal-verification layer (Kani analogue); it is not a Go-TOPS layer.
- Mutation testing has six mutators, judges a mutant only by its own package's tests, and does
  not change what a test reads from disk at run time (§6.4).
- Only three of twelve classes have profiles at launch (`binary-cli`, `binary-service`, `library-core`).
- Coverage statistics reflect statement coverage; Go has no native branch coverage.
- No platform-specific law coverage at v0.1: the gate runs on Linux and macOS and judges the same laws on both; there is no Windows leg.
- Published `examples/` are not packaged as importable modules.

---

## 16. Decisions (resolved for v1.1.0; remaining calibration items noted)

1. **Complexity rule (`err_guard_discount`):** **true** in every class, for guards that only return the error (wrapped or not). errcheck `check-blank` and `check-type-assertions` are required, so discarding the error is not cheaper than handling it. Explicit in every profile. (§6.3) *Changed in 0.3.0; 0.2.0 turned it off for `library-core` and `concurrency-runtime`.*
2. **Authorship marking:** None. One CRAP cap per class for every author. (§5.2, §6.2) *Changed in 0.3.0; 0.2.0 used an `Authored-By: agent` trailer that raised the cap.*
3. **Mutation engine:** a native runner over `go test -overlay`, built into `gotops`. It replaced the external engine that M4 shipped with. (§6.4) *Changed in 0.4.6.*
4. **Formal layers:** No Bend2 parity layer and no Lean recheck. The native analyzers are the laws layer. Reconsidered only with evidence that a formal layer judges something the analyzers do not. (§8.1) *Changed in 0.3.0.*
5. **Thresholds:** The CRAP caps come from a measurement (§5.2) and are recalibrated from the first three adopters before protocol 1.0 (§19). Floors remain **proposed** until then.
6. **`parser-codec` priority:** High priority immediately after the five launch classes.
7. **Laws numbering (frozen in 1.0.0):** `G-01` through `G-44` are permanent. Retire rather than renumber; never reuse an ID. Prefix `G-NN`.
8. **Report format extras:** Defer SARIF/JUnit to M7 or later. `report.json` sufficient for v0.2.
9. **Distribution:** Module + `go install` / `go tool` first. GoReleaser binaries and Nix flake later (M7).
10. **Naming:** Confirmed **Go-TOPS** / `gotops` / `github.com/Hedronite/go-tops`.
11. **Enforcement:** `enforce` is `hard`, `ratchet` or `advisory`. Adopters default to `ratchet`; Go-TOPS runs `hard` on itself once its laws layer judges the profile's required laws (M5) and `advisory` until then (decisions 29 and 31). (§6.7) *New in 0.3.0; amended in 0.4.1.*
12. **Race and cgo:** Test jobs run with `CGO_ENABLED=1` because `-race` requires cgo on Linux. Builds and releases stay `CGO_ENABLED=0` outside `cgo-bridge`. (§3.1, G-26) *New in 0.3.0.*
13. **Unmapped layers:** An enabled layer with no command is `not-run` and fails the gate. (§3.3, §7) *New in 0.3.0.*
14. **CRAP caps from a measurement:** `binary-cli` and `binary-service` 10, `library-core` 8; `tui-app` and `concurrency-runtime` take 8 until a repo of the class is measured. One cap per class for every author. The `library-core` cap and the two unmeasured caps are provisional. (§5.2, §6.2, `calibration/2026-11-probe/`) *New in 0.4.0.*
15. **The ratchet is a debt ledger:** the baseline lists only what is over the line, a function at or under the cap may change up to the cap, counts only fall, and a raise needs `--accept-regression` and the `protocol-change` label. A first ledger passes only if it equals the measurement. (§6.7) *New in 0.4.0.*
16. **A required law that is not judged fails:** a law in the profile's `laws.required` that is `not-evaluated` fails the gate, whatever the reason. A run that leaves a required law out of range is `partial`, never `pass`, and CI refuses it. (§3.3, §3.4) *New in 0.4.0.*
17. **Two vocabularies, one exit table:** layers end in an outcome and laws in a verdict, with one casing rule, and a missing tool has one exit code. (§3.3, §12.2) *New in 0.4.0.*
18. **Run everything:** every enabled layer in range runs, with dependency short circuits; `--fail-fast` is the option; fewer layers ran than enabled fails. Conditions with no command are laws. (§3.5, §7) *New in 0.4.0.*
19. **Exemptions expire:** an exemption names a path, a layer and an owner, and its expiry is required. A table-shaped `switch` takes one instead of a split. (§6.8) *New in 0.4.0.*
20. **Mutation allowance is zero in every class:** statuses map to survivors, killed and dropped; a survivor has a stable key; tier 2 survivors are ledgered per file. (§6.4) *New in 0.4.0.*
21. **A seam for the shared core:** the sections on verdicts, the report, enforcement, exemptions and exit codes sit between `tops-core` markers, and the shared definitions live in `schema/core.schema.json`, so a TOPS shared core can replace them by a checked sync. (§3.3, §6.6, §6.7, §6.8, §12.2, §18) *New in 0.4.0.*
22. **Schemas, profiles and examples are files:** `schema/`, `profiles/` and `config/` hold them, and docs CI keeps every example block in this document identical to its file and valid against its schema. (§5.3, §9, §12.3, §18) *New in 0.4.0.*
23. **One test run:** `go test -json -race -shuffle=on -count=1 -coverprofile=… -coverpkg=./...` feeds the tests, coverage and CRAP gates, parsed natively; `gotestsum` is optional display. (§3.1) *New in 0.4.0.*
24. **Laws read their own lint pass:** the kit embeds the law lint configuration and runs it as its own pass, so editing the adopter's `.golangci.yml` cannot weaken a law; every enabled law has a fixture. (§8.1) *New in 0.4.0.*
25. **Tool pins:** module tools live in `tools/go.mod` and run with `go tool -modfile`; `go-tops.lock` holds downloaded binaries and the toolchain only. (§10) *New in 0.4.0.*
26. **One CI job and house standard first:** the drop-in is one job that runs `gotops gate`, with `fetch-depth: 0`; a macOS leg is required where the kit runs on Macs, and there is no Windows leg. (§11) *New in 0.4.0.*
27. **Launch profiles follow adopters:** `binary-cli`, `binary-service` and `library-core`; `tui-app` and `concurrency-runtime` are schema-valid without a profile. (§5.1) *New in 0.4.0.*
28. **The language floor is a policy:** the oldest Go release still supported upstream, compared as a language version, with the toolchain pin checked separately. (§2) *New in 0.4.0.*
29. **The kit's bootstrap:** until its laws layer judges the profile's required laws (M5), Go-TOPS runs `advisory` on itself, with the `advisory` key, an expiry at the M5 target and a CI that requires gates 1–3 `pass`; then it runs `hard`. (§6.7, §17, §19) *New in 0.4.1.*
30. **The tool lock has a schema:** `schema/lock.schema.json` validates `go-tops.lock`, and `config/go-tops.example.lock` is a checked example. (§10, §18) *New in 0.4.1.*
31. **What `gate` exits under `advisory`:** 0 for a run that starts; codes 2, 3 and 4 still apply. The report keeps the outcome the run would have under `hard`, with `summary.enforced` `false` and `summary.advisory_expires`. (§6.7, §12.2, §12.3) *New in 0.4.1.*
32. **The lock pins the executable:** an entry with `extract` carries `executable_sha256` per platform, and the gate and `lock --verify` compare the installed executable with it, because the archive hash cannot verify an installed file. (§10) *New in 0.4.2.*
33. **Strict YAML:** the files `check` reads are strict YAML, so one text has one meaning in every reader. (§9) *New in 0.4.2.*
34. **Hygiene details are typed:** the hygiene layer reports `golangci_lint`, `findings` and one object per check of gate 1 (`tidy`, `verify`, `toolchain`, `format`, `lint`, `vulnerabilities`, `licenses`), each with its `outcome`, or `{error}` when it measured nothing. (§12.3) *New in 0.4.2.*
35. **Files outside the run's build are not measured, never passed:** the CRAP layer scores the production functions in files the run compiles, counts the rest in the report (`not_measured`) and still holds each to the complexity ceiling. Identity stays computed over every `.go` file. (§6.2, §12.3) *New in 0.4.3.*
36. **The ledger leg:** the baseline records its build, only the run with that build writes it or judges the ratchet, every entry of a first ledger is measured there, and the other legs report the ratchet judgment as `skip`, never `pass`. A function the ledger leg does not compile has no entry and takes a `crap` exemption. A repo under `ratchet` names exactly one CI leg as its ledger leg, and CI fails when that leg's ratchet outcome is `skip`. (§6.7, §11, §12.1, §12.3) *New in 0.4.3.*
37. **The first adoption of a real repository (M3):** the kit lint pass reads `.go-tops/golangci.yml` and never the adopter's `.golangci.yml`, which `init` leaves byte for byte; `init` adds the kit's pins to an existing `tools/go.mod`, writes a marked `.gitignore` block and keeps the whole release of the `go` line as the floor; the first ledger is written by the ledger leg on the adoption pull request, asked by `baseline --status`; a repository whose tests walk the tree keeps the lint binary outside it. (§4.1, §6.7, §8.1, §10, §11, §12.1) *New in 0.4.4.*
38. **Mutation, measured before it was built (M4):** `gotops` configures the engine by flags alone and ignores its files and variables; six mutators are on; the kit's own diff, from the diff base to the working tree, decides which mutants count; a survivor key has one text form and the report lists every survivor; mutants in files a build does not compile are counted apart; an expired survivor entry fails at tier 0; `survivors list`, `explain` and `expire` are defined; the engine's per-package meaning of `NOT COVERED` is stated; the tier 2 ledger kind is M6. (§6.4, §6.7, §9, §11, §12.1, §12.3) *New in 0.4.5.*
39. **The native mutation engine:** `overlay` is the only engine, and the external one and its pin are gone; `vet` is off in every mutant run, so only a test kills; a mutant that does not compile is `NOT VIABLE`; a `case` expression and code after a function literal take their statement's coverage, and a package-level declaration is always run; one package's test binaries run one at a time, and its unmutated binary must pass before and after them; a test's run-time reads see unmutated files. (§2, §4.1, §6.4, §9, §10) *New in 0.4.6.*
40. **Laws v0.1 protocol (M5 G1e):** in-process custom analyzers (D10 a); law-pass `issues` uncap; `//tops:ack` and `acks.yaml` semantics with R laws never ackable; `gotops laws` subcommands; `law.schema.json`; CRAP `functions` in the report (F18); C9 retires when `laws.judged` equals `laws.required` and `laws.required_not_evaluated` is `0`, with the verdict read from `.laws` and `summary.failed`. (§3.3, §8.1, §11, §12.1, §12.3, §18) *New in 0.4.7.*
41. **Leak law and deep layers (M6c):** G-42 accepts `goleak.VerifyTestMain` on any release, or the `goroutineleak` profile on Go 1.27 and later with `WriteTo` before `Count()`, and counts one finding per non-test `go` statement; allocation budgets are ceilings with their own switch; `stress` has a timeout; `bench` matches a host label, never a host name; whole-module mutation is sharded by package, by file only for a package over a shard's share, and never sampled; the first `survivors` record is provisional until the first `deep` run on the default branch applies the first-ledger check; the `deep` matrix tests on native runners and compiles the rest; a recorded `survivors` kind stays in the baseline when empty, is read under `hard` too and obeys the raise rule; G-42 joins `laws.required` in the three launch profiles with its reader (then 17 of 44); the ledger leg writes due law rows, scoped to the newly judged laws, and a due survivors ledger on a `protocol-change` pull request. (§6.4, §6.7, §7, §9, §11, §12.1) *New in 0.5.0.*
42. **Release tier and M6 carries (M7 G1):** tier 3 defines `reproducible` (G-35), `binary-vuln`
    (JSON stream, never its exit code), `api-compat` (G-22, stdout parse, skip with reason) and
    `sbom-sig`, with a tag-triggered drop-in; `laws.release_required` scopes release laws apart
    from `laws.required` so tier 1 stays non-partial at 17 of 44; G-43 reads `layers.fuzz.calls`
    while `layers.fuzz.targets` keeps its `Fuzz*` meaning; mutation gains
    `gates.mutation.max_rss_mb` and `CAPPED`, and a direct-importer test scope (first four by
    path, `-coverpkg`) for a package with no tests; `layers.bench.host` is a `bench-` role label;
    `report --format sarif|junit` is locked. (§3.2, §3.3, §6.4, §7, §8.2, §9, §11, §12.1)
    *New in 0.6.0.*
43. **Protocol 1.0.0 freeze and distribution (M7 G6):** the catalog from `G-01` through `G-44` is permanent;
    §19's criterion is met by `vigil`, `simplex` and `augur` under `ratchet` at tier 1 on the
    launch `binary-service` profile, with `calibration/2026-12-m6/` recording no cap or floor
    move; §1.4 names the four distribution channels and the `v0.1.0` package pin. (§1.4, §8.2,
    §16, §19) *New in 1.0.0.*
44. **Protocol 1.1.0 law expansion (G7):** the twelve laws G-13, G-15, G-20, G-21, G-23, G-24,
    G-27, G-32, G-36, G-39, G-43 and G-44 are active and judged at tier 1, taking that release to
    twenty-nine judged rows out of the then-44-row catalog (fourteen not-evaluated). G-21 is judged by the pinned revive `exported`
    linter; G-36 by the pinned gitleaks v8.30.1 binary, redacted over the whole module with no
    `testdata/` exclusion; G-44 is the new Go-POIRE bound-aware loop fan-out law. `laws.required`
    is computed per class (`Applicable(class) && judged && tier <= 1`): binary-cli 25,
    binary-service 26, library-core 28. §8.2 carries a `Since` column and §10 documents gitleaks
    custody. The package version stays 0.1.0 until the 0.2.0 release. (§2, §5.3, §8.2, §10,
    §12.3, §16) *New in 1.1.0.*
45. **Protocol 1.2.0 law expansion and upgrade DX:** G-05, G-06, G-31, G-45 and G-46 are active
    and judged at tier 1 across all twelve classes, taking that release to thirty-four judged rows
    of the then 46-row catalog (eleven not-evaluated). G-31 and G-45 are refused; G-05, G-06 and G-46 are acknowledged.
    `laws.required` is 30 for binary-cli, 31 for binary-service and 33 for library-core. `gotops
    upgrade` refreshes the drop-ins without clobbering `go-tops.yaml` or `CODEOWNERS`, and `init
    --force` keeps those repo-owned files unless `--reset-repo-owned` is given. (§2, §5.3, §8.2,
    §12.1, §16) *New in 1.2.0.*

46. **Protocol 1.3.0 modernization and gate DX:** G-47 joins the catalog as a delegated `modernize`
    tool law (acknowledge, all twelve classes, since 1.3.0), taking the release to 35 of 47 laws
    judged (11 not-evaluated). `laws.required` is 31 for binary-cli, 32 for binary-service and 34
    for library-core. `gotops gate` accepts repeated and comma-separated `--only` values, fails
    closed exit 2 on empty, unknown, disabled or above-`--max-tier` selections, preserves needs
    closure and runs hygiene concurrently beside `tests -> coverage -> crap`; reports gain optional
    `only`, `wall_seconds` and `layers[].seconds`. (§2, §5.3, §8.1, §8.2, §9, §12.1, §12.3, §16)
    *New in 1.3.0.*

---

## 17. Repository layout

In the repository today:

```text
go-tops/
├── .github/
│   ├── CODEOWNERS
│   └── workflows/
│       ├── ci.yml                   # the gate job and the report assertion (§11)
│       └── docs.yml                 # docs CI
├── calibration/2026-11-probe/       # the CRAP calibration record: README, probe/, run.sh, results.json
├── cmd/gotops/                      # CLI entry: one file per command
├── config/
│   ├── AGENTS.template.md           # the AGENTS.md that gotops init writes
│   ├── go-tops.example.yaml         # the §9 example
│   ├── go-tops.example.lock         # the §10 example
│   └── gate-report.example.json     # the §12.3 example
├── internal/
│   ├── cli/                         # command registry
│   ├── config/                      # go-tops.yaml load, schema validation, class defaults
│   ├── cover/                       # coverage profile parse and merge
│   ├── doctor/                      # environment diagnosis
│   ├── gate/                        # layer runner, tiers, outcomes
│   ├── initcmd/                     # gotops init
│   ├── laws/                        # the §8.2 catalog table; the laws layer stub
│   ├── layers/                      # hygiene, tests and coverage
│   ├── lock/                        # go-tops.lock load, verify, update
│   └── report/                      # report writer and text renderer
├── profiles/                        # binary-cli, binary-service, library-core (§5.3)
├── schema/
│   ├── go-tops.schema.json          # go-tops.yaml and profiles
│   ├── gate-report.schema.json      # .go-tops/report.json
│   ├── lock.schema.json             # go-tops.lock
│   └── core.schema.json             # shared definitions; the TOPS shared core replaces it by sync
├── scripts/docs/                    # the docs checker (Go, its own go.mod)
├── tools/                           # go.mod and go.sum: pinned module tools, run with go tool -modfile
├── .gitignore  .golangci.yml  .markdownlint-cli2.jsonc
├── AGENTS.md  CHANGELOG.md  CLAUDE.md  GO_TOPS.md  README.md
├── embed.go  go.mod  go.sum
├── go-tops.yaml                     # Go-TOPS gates itself
├── go-tops.lock
└── LICENSE  LICENSE-APACHE  LICENSE-MIT
```

Still planned (§19):

```text
go-tops/
├── internal/
│   ├── layers/                      # crap, mutation, fuzz, bench... (hygiene, tests and coverage exist)
│   ├── complexity/                  # AST cyclomatic counting
│   ├── crap/                        # scoring, guard-neutral coverage, identity
│   ├── mutate/                      # the overlay engine, the diff and survivor keys
│   ├── survivors/                   # the survivor ledger
│   └── analyzers/                   # go/analysis analyzers (G-NN)
├── laws/                            # G-NN.yaml metadata
├── testdata/lints/                  # fixture module: one break per delegated rule (§8)
└── examples/                        # one repo per launch class
```

**Self-hosting:** Go-TOPS must pass its own gate at tier 1 before any release. Its own CRAP
output is published in CI artifacts from M2, when the CRAP layer lands, and its survivor ledger
from M4, when the mutation layer does. It runs `hard` on itself once its laws
layer judges the profile's required laws (M5). Until then it runs `advisory` under the bootstrap
rule of §6.7: `go-tops.yaml` carries an `advisory` key whose expiry is the M5 target, and its own
CI requires gates 1–3 `pass` in the report, so the gate keeps its teeth on what the CLI already
builds.

---

## 18. JSON Schema

The schemas are files in `schema/`, JSON Schema 2020-12:

| File | What it validates |
|---|---|
| `schema/go-tops.schema.json` | `go-tops.yaml` and the class profiles in `profiles/`: one shape for both. `additionalProperties: false` at every object, so an unknown key at any depth fails. Its `protocol` is the constant `1.3.0` |
| `schema/gate-report.schema.json` | `.go-tops/report.json` (§12.3): every layer with its tier and outcome, every law with its verdict and reason code, the laws counts, the vulnerability database timestamp and the shuffle seed |
| `schema/core.schema.json` | The definitions the configuration and report schemas share: layer outcomes, law verdicts, reason codes, run outcomes, enforcement modes, law IDs, the baseline ledger and the exemption record. Both `$ref` it and define none of these again. It is a local copy: the TOPS shared core will replace it by a checked sync |
| `schema/law.schema.json` | Each `laws/G-NN.yaml` (§8.3): id, title, severity, status, classes, reader, analyzer or tool name, fixture, allow_paths, rationale, fix. `additionalProperties: false` |
| `schema/lock.schema.json` | `go-tops.lock` (§10): the toolchain, the trust mode and the downloaded binaries, each with an exact version, a URL template and a SHA-256 for each of four platforms. `additionalProperties: false` at every object. Its `protocol` is the constant `1.3.0` |

`schema/core.schema.json` also defines the entries of the two ledger files that `check`
validates: `survivorEntry` for `.go-tops/survivors.yaml` (§6.4) and `ackEntry` for
`.go-tops/acks.yaml` (§3.3).

When prose and schema disagree, fix the schema first, then the prose (§3.4). The schemas carry
no `$id`: their `$ref`s are relative, so a checkout validates with no network. A published
`$id` URL waits until the schemas are published. Docs CI validates the example blocks of §5.3,
§9, §10 and §12.3 against these schemas on every pull request.

---

## 19. Roadmap

The plan of record. Each milestone is a set of slices, one branch and one pull request each.

| Milestone | Contents | Exit criterion |
|---|---|---|
| **M0.5** protocol 0.4.0 | This document, the schemas, the launch profiles and the docs CI that checks them | 0.4.0 merged; every example in this document validates against its schema |
| **M1** `gotops` CLI | `init`, `check`, `gate` at tiers 0–1, `report.json`; Go-TOPS gates itself | Self-hosting at tier 1 under the bootstrap rule of §6.7 |
| **M2** native CRAP and the ratchet | Complexity and CRAP, guard-neutral coverage, the baseline ledger, exemptions | The gate fails a complex uncovered function and passes a legacy repo under `ratchet` |
| **M3** first adopter | `vigil` gated under `ratchet`; adopt, gate and review skills | One real repo gated |
| **M4** mutation | An external-engine adapter, the survivor ledger, diff outcomes, a spike on an overlay runner | The gate fails a deliberately weak test |
| **M5** laws v0.1 | Analyzers and the kit's law lint pass for the ✓ laws of §8.2; the law ratchet and the ack ledger; the kit switches its own gate from `advisory` to `hard` (§6.7) | The report states the judged count truthfully for each class; `vigil` runs laws under `ratchet`; Go-TOPS runs `hard` on itself |
| **M6** deep layers, second and third adopters | Leak and time laws, tier 2 layers; `simplex` adopts as `binary-service` and `augur` adopts | Three Hedronite repos gated |
| **M7** release tier and 1.0 | Tier 3, distribution through `go tool`, SARIF and JUnit; law IDs frozen | Protocol 1.0 declared on the criterion below. The release is tagged by a human: an act, not a further criterion |

**The 1.0 criterion — MET (2026-12-07).** Protocol 1.0 is declared because three Hedronite
repos are gated under `ratchet` at tier 1 on the launch `binary-service` profile, with the CRAP
caps recalibrated from their data: `vigil` (`1d75d3e`), `simplex` (`831902b`) and `augur`
(`9f2933b`). `calibration/2026-12-m6/` records the measurement and moves no cap or floor.
Nothing else gates it.

---

## 20. Contributing, credits, license

- **Contributing:** read this spec and the schemas first; follow the policies in §13 and
  `AGENTS.md`; do not weaken laws; protocol-affecting PRs carry the `protocol-change` label.
- **Credits:** Hedronite. Structure and many rules adapted from Rust-TOPS. CRAP is credited to
  the 2007 "Change Risk Anti-Patterns" metric (Savoia and Evans).
- **License:** MIT OR Apache-2.0 (`LICENSE-MIT`, `LICENSE-APACHE`), matching Rust-TOPS.

---

## Appendix A: Gate order at a glance

```text
tier 0 (floor)      check · config and schema validation · analyzer laws
tier 1 (merge gate)
  1 hygiene   → mod tidy -diff · mod verify · fmt · lint · govulncheck · deps
  2 tests     → one run: go test -json -race -shuffle=on -count=1 -coverprofile
                (Examples, seed replay, synctest tests, leak checks run inside it)
  3 coverage  → read from that run's profile · floors
  4 crap      → native CRAP over the same profile · one cap per class · ratchet vs baseline
  5 mutation  → diff-scoped · unexplained survivors 0 · vacuous on an empty diff
  6 class     → layers that run a command · allocation budgets at tier 1
  ★ laws      → analyzer laws (tier 0) and tool laws (tier 1), judged last
                refuse fails · a required law not-evaluated fails
tier 2 (nightly)    timed fuzz · full mutation · race stress · bench regression · full matrix
tier 3 (release)    reproducible build · binary govulncheck · SBOM/sig · API compat
```

## Appendix B: Sources

The Rust-TOPS repository, the tool versions and the Go 1.27 APIs were read on 2026-11-17 (Go APIs against go1.27.4); other pages are cited as in 0.3.0.

- Rust-TOPS repository (<https://github.com/Hedronite/rust-tops>), `main` at `77056c9`; latest release tag `v0.3.0` (2026-11-15)
- Go coverage for integration tests (<https://go.dev/doc/build-cover>)
- Go `tool` directive proposal (<https://go.googlesource.com/proposal/+/master/design/48429-go-tool-modules.md>)
- `testing/synctest` (<https://pkg.go.dev/testing/synctest>)
- gocyclo counting rules (<https://pkg.go.dev/github.com/fzipp/gocyclo>)
- `go help build`, the `-overlay` flag (<https://pkg.go.dev/cmd/go>)
- CRAP tools: crap4go (<https://github.com/unclebob/crap4go>)
- golangci-lint v2.15.0, 2026-10-16 (<https://golangci-lint.run>; release notes on
  <https://github.com/golangci/golangci-lint/releases>)
- Go 1.27 APIs named in the template: `synctest.Sleep`
  (<https://pkg.go.dev/testing/synctest#Sleep>), `httptest.NewTestServer`
  (<https://pkg.go.dev/net/http/httptest#NewTestServer>), the `goroutineleak` profile
  (<https://pkg.go.dev/runtime/pprof>)
