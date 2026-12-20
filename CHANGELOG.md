# Changelog

All notable changes to this project are listed here. The protocol version and the package version are separate (see `GO_TOPS.md` §2). Package versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.4.0] - 2026-12-20

### Protocol 1.3.0 freeze — G-47 modernize, DX parity and report timing

- **Package 0.4.0.** The kit cuts `v0.4.0` on Protocol `1.3.0`. The tag and GitHub Release are created by the maintainer from the merged release commit; no agent creates a tag, release, or pushes the tap.
- **Protocol 1.3.0.** G-47 joins the catalog as a delegated `modernize` tool law (`severity: acknowledge`, `reader: tool`, all twelve classes, `since: "1.3.0"`), taking the release to **35 of 47 laws judged** (`G-01`–`G-47`; 46 active, 1 retired, 11 not-evaluated). `laws.required` is 31 for `binary-cli`, 32 for `binary-service` and 34 for `library-core`; `release_required` is unchanged.
- **G-47 (GO-16 modernize).** The delegated law lint pass enables golangci-lint `modernize`, maps its findings to G-47, and ships a Go 1.26-floor marker fixture in `testdata/lints/`.
- **Gate DX parity.** `gotops gate --only` accepts repeated and comma-separated layers, normalizes explicit names to configuration order, and fails closed with exit 2 (no report) on empty, unknown, disabled or above-`--max-tier` selections while preserving `laws` as a boolean include and `Needs()` auto-closure. Hygiene runs concurrently beside the serial `tests -> coverage -> crap` chain with deterministic plan-order assembly and `--fail-fast` cancellation.
- **Report fields.** `schema/gate-report.schema.json` gains optional `only`, `wall_seconds` and per-layer `seconds`, matching Rust-TOPS 1.7.0 while keeping `duration_ms`; gate runs emit wall and layer timings and the normalized `only` selection when it differs from the full enabled range.
- **Protocol files.** Schemas, profiles, examples, `init` goldens, upgrade fixtures, skills fixtures, docs counts and CI report assertions move to 1.3.0. The example config no longer disables `api-compat` on `binary-cli`, matching the generated config and runtime class skip.

### Kit merges (v0.4.0)

| Step | PR | Merge SHA | Contents |
|---|---|---|---|
| G1 | #95 | `d79a5d0e2da7c2f173252130eb103e8a9d0b7894` | Multi-value fail-closed `--only`, concurrent `hygiene`, `judgedSince` 1.3.0 |
| G2 | #96 | `aa9428e61f74ed7b29be3b2ea204b1cac6337f8c` | Isolated 209-finding `modernize` burn-down across 64 files and sequential `load.Packages` in all 15 analyzer self-tests |
| G3 | #97 | `4c707fdbc4effc74938b2a76bf2b19010ef14807` | Protocol 1.3.0 freeze: G-47 `modernize` delegated tool law, optional `only`/`wall_seconds`/`layers[].seconds` report schema parity, 35/47 Tier-1 judged, 31/32/34 required |

Main `4c707fdb` push runs: `ci` **50588441902**, `docs` **50588441903**, `go-tops-deep` **50588445992**.

## [0.3.0] - 2026-12-18

### Upgrade DX, five new laws and Protocol 1.2.0

- **Package 0.3.0.** The kit cuts `v0.3.0` on Protocol `1.2.0`. The tag and GitHub Release are created by the maintainer from the merged release commit; no agent creates a tag, releases or pushes the tap.
- **Protocol 1.2.0.** Five more laws are judged at tier 1: G-05, G-06, G-31 and the new G-45 and G-46, taking the release to **34 of 46 laws judged** (`G-01`–`G-46`; 45 active, 1 retired, 11 not-evaluated). `laws.required` is 30 for `binary-cli`, 31 for `binary-service` and 33 for `library-core`.
- **New readers.** G-05 flags unbuffered channel sends in goroutines without a select done/default guard, G-06 flags a mutex held across blocking I/O or channel operations, G-31 refuses live non-loopback network, unseeded global randomness and wall-clock wait loops in tests outside `testing/synctest`, G-45 refuses statically typed-nil error returns, and G-46 flags untrusted taint and unconfined dynamic paths reaching `os` filesystem sinks unless confined by `os.Root` or a validation guard.
- **Upgrade DX.** `gotops upgrade` refreshes the drop-in files while editing only the top-level `protocol:` line of `go-tops.yaml` and preserving `.github/CODEOWNERS` byte-for-byte; `init` requires `--owner`, and `--force` keeps repo-owned `go-tops.yaml` and `.github/CODEOWNERS` unless `--reset-repo-owned` is given.
- **Protocol files.** Schemas, profiles, examples, `init` goldens, upgrade fixtures, the gate report example and the documentation count anchors move to 1.2.0.
- **Green main runs.** Kit `main` `4f3699ab`: `ci` **50240994890** green, docs **50240994918** green, `go-tops-deep` **50241033876** green on attempt 1.

### Kit merges (v0.3.0)

| Step | PR | Merge SHA | Contents |
|---|---|---|---|
| G1 | #88 | `37c25f37e2a4656bd38f3d7a544ac0274f039f47` | `gotops upgrade`, non-destructive `init --force`, bare-org refusal, multi-version `judgedSince` |
| G2 | #89 | `a21b35e25c9993ef36e7b4592effaa0aa6a91981` | G-06 mutex across direct blocking I/O and channel operations |
| G3 | #90 | `681a2bd4a78fa76bad4ab4d7eb2004956f43406a` | G-05 unbuffered channel send strand |
| G4 | #91 | `9ad0d05e98dc6b9c09016f009808b0a8fb8bce5b` | G-31 test determinism `R` core |
| G5 | #92 | `76f61b216473c2d3af27527727b0f527ab13c9ff` | G-45 typed-nil error `R` and G-46 `os.Root`/path containment `A` |
| G6 | #93 | `4f3699abfb0326903ee7286e1601fa35d5d2807b` | Protocol 1.2.0 freeze, law metadata, goldens, docs, count and CI anchors |

## [0.2.1] - 2026-12-17

### Ratchet law class scoping

- **Patch release, Protocol stays 1.1.0.** No protocol, schema, profile or law catalog change.
- **Class-applicability filter for `enforce: ratchet`.** The law stage now filters both lint and analyzer refusal counts and the law pass's own findings to `laws.Applicable(class)` before the ledger and ratchet read them. A `binary-service` or `binary-cli` repository no longer records or fails on the `library-core`-only `G-21`, `G-23` and `G-24` rows, and `binary-cli` and `library-core` no longer count `binary-service`-only `G-20`; applicable law rows stay intact. `baseline --init` and `gate` share the filter, so the ledger and gate measure the same class-scoped law rows. Caught on the first Protocol 1.1.0 adopter cutover.

## [0.2.0] - 2026-12-17

### Laws v0.2 and Protocol 1.1.0

- **Package 0.2.0.** The kit cuts `v0.2.0` on Protocol `1.1.0`. The tag and GitHub Release are created by the maintainer from the merged release commit; no agent creates a tag, releases or pushes the tap.
- **Protocol 1.1.0.** Twelve more laws are judged at tier 1, taking the release to **29 of 44 laws judged** (`G-01`–`G-44`; 43 active, 1 retired, 14 not-evaluated). `laws.required` is computed per class: 25 for `binary-cli`, 26 for `binary-service` and 28 for `library-core`. `GO_TOPS.md` §8.2 carries a `Since` column and §10 documents gitleaks custody.
- **G-36 and gitleaks v8.30.1.** `G-36` is judged by the pinned official gitleaks `v8.30.1` secrets scanner, verified by archive and executable SHA-256 across all four platforms (`darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64`). It scans the whole module redacted with no `testdata/` exclusion and never records a secret value.
- **G-44 (GO-23).** `G-44` is the new Go-POIRE bound-aware loop fan-out law across all twelve classes: `go`, `sync.WaitGroup.Go` and `errgroup.Group.Go` inside loops must be bounded by a fixed worker count, a semaphore, `errgroup.SetLimit` or an explicit `//tops:ack`.
- **Green main runs.** Kit `main` `dbfe41f8`: `ci` **49982274575** green, docs **49982274415** green, `go-tops-deep` **49982343556** green (all 12 whole-module mutation shards, deep gate and cgo-off ubuntu/macos tests).

### Kit merges

| Step | PR | Merge SHA | Contents |
|---|---|---|---|
| G1 | #78 | `6cba93382055f9e42433ddc62bfe9e2a913bd6bb` | Plumbing: `since` field, per-class `laws.required`, driver config seam |
| G2 | #79 | `57e5b0ea85292ad43421874ee02e32d2bb717a4a` | G-13 (panic/Must) and G-15 (`context.Context`) plus kit hard burn-down |
| G3 | #80 | `d74ee65e35615c631e1bcd54db78f3724f3617ac` | G-20 (= GO-09 bounded reads) and G-39 (template escaping) |
| G4 | #81 | `8d6d1a014b1b7a65c9a3053351924e2a98deeb25` | G-21 (revive `exported`), G-23 (`init` registration) and G-24 (package mutable state) |
| G5 | #82 | `d727c838c6a49aa5b1c19d33a1d26329fad8afeb` | G-27 (unsafe/cgo `-race`), G-32 (`b.Loop`/`ReportAllocs`) and G-43 (fuzz caller and seed) |
| G6 | #83 | `645f65df5a746c9b8ae3e8b5e2d94bc1c12cf1df` | G-36 (pinned gitleaks `v8.30.1` secrets) and G-44 (GO-23 bound-aware loop fan-out) |
| G7 | #84 | `489d016d657a5b4243a6b0ee1f612e9ff982e97a` | Protocol 1.1.0 freeze, goldens, docs and count anchors |
| G7b | #85 | `dbfe41f8e2dc8cdc347d4bfbd0c34186ec0cc0ad` | Gate the G-27 cgo fixture test on `//go:build cgo` |

## [0.1.0] - 2026-12-15

### M7 done: release tier, distribution and Protocol 1.0.0

- **M7 is done.** The kit merges are G1 `3578da1` (Protocol 0.6.0), G2 `4572315` (M6 carries), G3 `7ccfd5a` (Tier 3 layers and the release drop-in), G4 `7c54b40` (SARIF/JUnit), G5 `19825cb` (GoReleaser, Homebrew, Nix and `go tool`) and G6 `0b4c15b` (Protocol 1.0.0 freeze and the adoption/distribution guide).
- **Green kit runs.** Kit main `0b4c15b`: `ci` 47867110903, docs 47867122162, deep 47867250180.
- **All three adopters are on Protocol 1.0.0**, pinned to `v0.0.0-20261207162932-0b4c15b50e3f`: `simplex` (#55, `8602c7b`, deep 47887074853), `augur` (#26, `9567f9e`, deep 47888656929) and `vigil` (#73, `8bb788c`, deep 47917578814 on `main` after vigil#74 (`cc55475c`)). Vigil's first deep run found a real boundary-test gap in `internal/signals/note.go:28`, fixed in vigil#74 (`cc55475c`); the re-dispatch is green.
- **M6 carries closed.** Tier 3, SARIF/JUnit, distribution, law-ID freeze and the M6 carry fixes are in. Future work is the remaining catalog laws, the shared `tops-core` sync, `library-core` recalibration and a dedicated benchmark host.
- **Release candidate.** The package is ready for the human signed `v0.1.0` tag (D1 a). No agent tag, GitHub Release or Homebrew tap push has happened.
- **`init` drop-in release workflow.** The generated `go-tops-release.yml` now runs the tier 1 gate under `CI=true` and then the four release layers one at a time with `CI=false` scoped to that step, instead of a single bare `--max-tier 3` run that timed out on adopters' tag builds; the `actions/upload-artifact` pin comment is corrected to `v7.0.2`.
- **Toolchain pin `go1.27.5`.** `go-tops.lock`, the bundled `init` lock and the kit workflows pin go1.27.5 (Go floor stays 1.26; Protocol stays 1.0.0), clearing the four reachable `go1.27.4` stdlib advisories (`GO-2026-7038`, `GO-2026-7049`, `GO-2026-7051`, `GO-2026-7052`). The distribution and release workflows install GoReleaser and cyclonedx-gomod with `GODEBUG=http2client=0` and a three-attempt retry.

### Protocol 1.0.0 (M7 G6): law-ID freeze and distribution

- **Protocol 1.0.0.** `GO_TOPS.md`, the three schemas, the three launch profiles, the kit config and lock, the examples and the `init` goldens move from `0.6.0` to `1.0.0`. The package version remains separate: `v0.1.0` is a later human tag.
- **Law IDs frozen.** `G-01` through `G-43` are permanent. A law is retired in place, never renumbered or reused; §8.2 and §16 state the freeze.
- **§19 criterion met.** `vigil` (`1d75d3e`), `simplex` (`831902b`) and `augur` (`9f2933b`) are gated under `ratchet` at tier 1 on the `binary-service` profile; `calibration/2026-12-m6/` records the measurement and moves no cap or floor.
- **Adoption and distribution guide.** §1.4 covers the pinned module tool, the three static GoReleaser targets, the Homebrew tap, the Nix flake, the `v0.1.0` package pin transition, and a pinned GitHub Code Scanning SARIF upload.
- **Carry-forwards.** The G-22 and G-35 rationales no longer describe a missing M7 G3 reader; `CI=false` in the release workflow is scoped to the selective Tier 3 loop, so the tier-1 gate runs under `CI=true`.

### Package (M7 G5): GoReleaser, Homebrew, Nix and `go tool`

- **GoReleaser.** `.goreleaser.yaml` builds static `darwin/arm64`, `linux/amd64` and `linux/arm64` archives only, with `CGO_ENABLED=0 -trimpath -buildvcs=false` and `-X main.packageVersion={{ .Version }}`, a `checksums.txt`, cyclonedx-gomod SBOMs, and a `Hedronite/homebrew-tap` `Formula/gotops.rb` with an explicit release `url_template`. The formula push is skipped when the tap secret is absent, so a snapshot and a tokenless release render it as an artifact.
- **Release workflow.** A `v*` tag runs the Tier 3 gate first, then GoReleaser; it attests the archives and checksums, pushes the tap only with `HOMEBREW_TAP_TOKEN`, and otherwise uploads the rendered formula. It never creates or pushes a tag.
- **Nix.** `flake.nix` and `flake.lock` follow the single `nixpkgs` input, three-system, `callPackage`, apps, checks, devShells and `nixfmt-tree` layout; `nix/gotops.nix` packages `cmd/gotops` with `buildGoModule`.
- **CI.** A distribution job checks the GoReleaser snapshot (three archives, no Windows, injected version), the rendered formula with `ruby -c`, a clean `go get -tool` consumer, and `nix flake check` plus `nix build`.

### Package (M7 G4): SARIF and JUnit renderers

- **`gotops report --format sarif`.** Renders SARIF v2.1.0 with the driver `gotops` and its package version, a rule for each failing layer, failed hygiene check, CRAP violation, unexplained mutation survivor and refused or held law, and results with the artifact URI and line the report carries. Module-level findings carry a logical location instead of a fabricated line. The document validates against the official SARIF 2.1.0 schema in tests.
- **`gotops report --format junit`.** Renders JUnit XML with one testsuite per layer and per law result, preserving failures, skipped checks with their reasons, counts and the run's total time.
- **CLI.** `ParseFormat` accepts `text`, `json`, `junit` and `sarif`; the `ErrNotYet` placeholder and its M7 wording are gone, and `report --help` lists all four formats.

### Package (M7 G3): Tier 3 layers and the release workflow

- **Tier 3 layers run at `--max-tier 3`.** `reproducible` builds every `layers.reproducible.packages` main package twice under `CGO_ENABLED=0 -trimpath -buildvcs=false`, keeps the first binary in `.go-tops/release/`, and compares SHA-256; a clock ldflag in `GOFLAGS` fails before any build. `binary-vuln` scans each release binary with `govulncheck -mode=binary -format=json` and fails on a reachable finding. `api-compat` runs pinned `gorelease` for `library-core`, passes with a reason when no previous release exists, and fails on incompatible output. `sbom-sig` requires a build-info SBOM for every release binary and, when signatures are required, a matching `.sig`.
- **Law evidence.** The release layers feed G-35 (all classes) and G-22 (`library-core`) through `release_required`, so a tier 1 run stays non-partial and a tier 3 run judges both.
- **Drop-in release workflow.** `init` writes `.github/workflows/go-tops-release.yml`, tag-triggered, SHA-pinned, with `contents: read` and no tag push; goldens for all three classes carry it. The kit self-host enables `reproducible` for `./cmd/gotops` and optional SBOM signatures.
- **Verification.** Tier 1 remains `hard` and green (69/69 mutants killed, 17/17 required laws judged). The four tier 3 layers pass selectively on the kit and together on a small `library-core` fixture; timestamp, vulnerable-binary and breaking-API plants each fail tier 3.

### Protocol 0.6.0 (M7 G1): release tier and the M6 carries

- **Protocol 0.6.0.** Tier 3 is defined: `reproducible` (G-35; double build with `CGO_ENABLED=0 -trimpath -buildvcs=false`, SHA-256), `binary-vuln` (`govulncheck -mode=binary -format json`, parsing `finding` objects and never its exit code), `api-compat` (G-22; `gorelease`/`apidiff` stdout, skip with reason for non-library/pre-v1/`base=none`) and `sbom-sig` (SBOM plus signature/attestation), with the tag-triggered `go-tops-release.yml` contract (§3.2, §7, §11).
- **Tier 3 law scoping.** `laws.release_required` is separate from `laws.required`; G-35 gains every class and G-22 stays `library-core`. A `--max-tier 1` run stays non-partial and judges 17 of 43; a tier 3 run must judge its release-required laws (§3.3, profiles, `laws/G-22.yaml`, `laws/G-35.yaml`).
- **G-43 input.** `layers.fuzz.calls` is the `package:glob` over functions under test; `layers.fuzz.targets` keeps its `Fuzz*` meaning (§7, §8.2, §9, `laws/G-43.yaml`).
- **Mutation.** `gates.mutation.max_rss_mb` (integer ≥ 64, default 4096) with the `CAPPED` status, `capped` and `capped_keys` in the report; a package with no test files is judged by up to four direct importers with `-coverpkg=<mutated package>`, and is `NOT COVERED` only when none has tests (§6.4, both schemas).
- **Bench and reports.** `layers.bench.host` must be a `bench-` role label, never a machine name; `gotops report --format sarif|junit` is locked as SARIF v2.1.0 and JUnit XML over the last report (§7, §12.1).
- **Schema and config.** `schema/go-tops.schema.json`, `schema/gate-report.schema.json` and `schema/lock.schema.json` carry protocol `0.6.0`; profiles, kit config, lock and examples move with them. The kit's Go config types and `check` understand `release_required` and the new keys; the report writes `capped: 0` and `capped_keys: []` until the M7 G2 runner can produce a capped mutant.

### Package (M6c G8): M6 done

- **M6 is done** (GO_TOPS.md §19): three Hedronite repositories are gated. `vigil` (#68, merged as `1d75d3e`), `simplex` (#54, `831902b`) and `augur` (#23, `9f2933b`) run `binary-service` under `ratchet` at the M6c pin, kit `9ae2824`, each with a green deep run on its merge commit (47576249654, 47543235828 and 47556011782).
- **M6c in the kit:** protocol 0.5.0 (`6b9b607`), the G-42 leak-check reader and 17 of 43 laws judged (`dec7aaa`), the `fuzz`, `stress`, `allocs` and `bench` layers (`9ae6369`), whole-module mutation, the `survivors` kind and the deep job (`7bba6d4`), the adopter ledger route (`9ae2824`) and the threshold review (`9221588`), which moved no cap or floor.
- **Next was M7.** What M6 carried into it was tracked in `README.md` under "Carried to M7"; those carries are closed by M7.

### Protocol 0.5.0 text (M6c G7): threshold review

- **No cap or floor moves.** `calibration/2026-12-m6/` measures the four trees gated at the end of M6c (this repository, simplex, augur and vigil) with the gate's own CRAP, complexity, coverage and mutation figures and sets them beside the 2026-11 records. The CRAP caps stay 10, 10 and 8 and the coverage floors 70, 75 and 85 for `binary-cli`, `binary-service` and `library-core`; no tree of `library-core` was measured, so its cap stays provisional. The bench threshold of 5% holds only on a dedicated host. The profiles are unchanged, and adopters keep their pin.
- **Corrections to `GO_TOPS.md`.** No rule changes, so the protocol version stays 0.5.0:
  - §6.4, §6.7 and §7 no longer say that the `survivors` kind and the four deep layers are still to ship.
  - §11 puts the `survivors` write jobs in the deep workflow, states that workflow's `pull_request` trigger, and states that a raised or re-recorded `survivors` record is checked for equality again.
  - §7 states what the G-42 reader checks: for the `goroutineleak` form it is positional and does not follow `Count()` into the exit status; `go` statements in generated files count. The profile form stays accepted, with its blind spots stated; `goleak` is the form to prefer.
  - §7 and §9 state that the tier 2 `fuzz` layer matches `layers.fuzz.targets` against `Fuzz*` function names, and that G-43 reads the same key over the functions under test; the two are to be reconciled before G-43 has a reader (M7). **G-43 does not change:** its §8.2 row and `laws/G-43.yaml` are as before, and the judged count stays 17.
  - The example target in §9 and in `config/go-tops.example.yaml` is now `./internal/spec:FuzzParse*`. The old `./internal/spec:Parse*` matches no `Fuzz*` name, so a config that copied it would have had the `fuzz` layer read `not-run`.
  - §5.2 states that `library-core`'s cap and floor stay provisional until a tree of the class is measured.

### Package (M6c G5): the adopter ledger route

- **Two writes ride a `protocol-change` pull request** (GO_TOPS.md §11). Each runs on the ledger leg's build, uploads `go-tops-baseline` and fails the run until the file is committed unchanged. Without the label the run fails and names it.
  - **Law rows:** `baseline --status` reports `law-rows-due` under `ratchet` and names the laws. The `ubuntu` leg of `go-tops.yml` runs `baseline --accept-regression --new-laws`, with the pull request's title as the reason and the CODEOWNERS owner of `/.go-tops/`. The write records the rows of the newly judged laws, their `//tops:ack` rows included, adds the laws to `judged` and changes nothing else.
  - **Survivors:** the drop-in `go-tops-deep.yml` now runs on pull requests too, and records the kind from its shard jobs while `survivors-due`.
- **`judged`:** `baseline --init` records the IDs of the laws it judged. A baseline without the key holds the laws 0.4.x judged, so under `ratchet` an earlier ledger reports `law-rows-due` for G-42 once the pin moves.
- **Re-recording `survivors`,** under `hard` as under `ratchet`: dispatch `go-tops-deep` on a pull request's branch with `raise` when a count rose, which writes what the run measures, or `lower` when none did. Deleting the baseline fails the gate. The drop-in's provisional lookup checks a record again after a write that raises it, and counts only scheduled and dispatched runs of the default branch.
- **`mutation-shard`** with the mutation gate off runs no mutant, writes no result and says why; the drop-in's shard job then uploads none.
- **Re-pinning:** run `init --force`, because both workflows change. An earlier drop-in stops on `law-rows-due`.
- **M6c pin candidate:** the `main` commit that merges this entry. Adopters pin it by commit; it has no git tag.

### Package (M6c G4): tier 2 mutation and the deep job

- **Tier 2 mutation** (GO_TOPS.md §6.4): at `--max-tier 2` the mutation layer runs every production line of the module, with tier 1's mutators, statuses and keys. The engine now interleaves packages in its queue at both tiers.
  - `gotops mutation-shard --shard i/n` runs one shard and writes its result. The assignment depends only on the tree and `n`.
  - `gate --max-tier 2 --mutation-shards <dir>` reads the results. It fails on a missing or doubled shard, another `HEAD` or build, a file in two shards or none, or a missing mutant.
- **The `survivors` kind** (§6.7): `baseline --init --kind survivors` records it, `--kind survivors` lowers it and `--accept-regression` raises it, on the ledger build only. A tier 2 run holds each file to its entry; `--first-record survivors` checks a provisional record for equality, allowing only its recorded timed-out keys.
  - `gate` fails a raised or added entry, a changed `survivors_timed_out` list without the write's record, and a removed kind, under `hard` as under `ratchet`.
  - `baseline --status` reports `survivors-due`.
- **The deep job:** `init` writes `.github/workflows/go-tops-deep.yml` and owns it in CODEOWNERS. The gate workflow proceeds while only the survivors record is due. The kit has its own deep workflow, which records the kit's first survivors on a `protocol-change` pull request.
- **`init`** pins `benchstat`, and its class layers are off with a reason that no longer names a milestone.
- **Smaller fixes:** `--dry-run` shows a layer that would skip itself here, such as `bench` off the named host; a `stress` run that hits `-timeout` says so.
- **Killing a step:** a step that times out or is cancelled has its process group signalled again until nothing is left in it. A process being started as the first signal was sent could survive it and hold the step's output.

### Package (M6c G3): the class layers run

- **`fuzz`, `stress`, `allocs` and `bench` replace their stubs** (GO_TOPS.md §7). A layer that is on with nothing to run is `not-run`; one that is off, or may not run here, is `skip` with the reason. The gate report types each layer's details.
  - **`fuzz` (tier 2):** one run per `Fuzz` function that a `layers.fuzz.targets` glob matches, for `timed.duration` (default `30s`). A glob that matches none is `not-run`, and a run that executed nothing fails. A crasher fails, and its input moves to `.go-tops/fuzz/<package>/<Name>/`.
  - **`stress` (tier 2):** `go test -race -count=<count> -timeout=<timeout> ./...`, by default `10` and `60m`.
  - **`allocs` (tier 1):** each budget is a ceiling on `allocs/op` over one iteration; a budget whose benchmark the run does not report fails. The layer has its own switch, no longer `layers.bench`'s, and is skipped with "no allocation budgets declared" when there are none.
  - **`bench` (tier 2):** only where `GOTOPS_BENCH_HOST` equals `layers.bench.host`. `benchstat` compares `-count=10` results with the baseline. It fails on a significant rise in time per op above `regression_pct`, on a baseline benchmark the run did not measure, on a side with fewer than 4 samples and when nothing was compared. `host`, `regression_pct` and `baseline` are all needed, else `not-run`.
- **Kit tests:** `internal/cli` passes at any `-count`; its default-registry probe registered itself on every run.

### Package (M6b): augur, the third adopter

- **`Hedronite/augur` is gated by Go-TOPS.** [#19](https://github.com/Hedronite/augur/pull/19) merged `05aa5af` as `65d9099` on 2026-12-04 UTC, onto `e36ab1a`, as `binary-service` under `ratchet` with a Go 1.26 floor. With `vigil` and `simplex` that is 3 of 3 Hedronite repositories, which meets §19's M6 adopter bar. M6 is not done: M6c (leak and time laws, tier 2) is next. The 1.0 criterion also asks for CRAP caps recalibrated from the adopters' data, which is not done.
  - **The drop-in set:** `go-tops.yaml`, `go-tops.lock`, `tools/go.mod` and `tools/go.sum` (pinned to `v0.0.0-20261130121019-18bbfb18c54f`, kit `18bbfb1`), `AGENTS.md`, `GO-TOPS.md`, `.go-tops/golangci.yml`, the `.gitignore` block, `.github/workflows/go-tops.yml`, `.github/CODEOWNERS`, `justfile` and the first ledger: 12 files, +897. #19 changes no augur Go, `go.mod`, `go.sum`, `.golangci.yml`, `Makefile`, `scripts/`, `testdata/`, `docs/` or existing workflow.
  - **The ledger** is the `go-tops-baseline` artifact of the pull request's own ubuntu ledger leg, committed unchanged: build `linux/amd64` with cgo on, `judged_laws: 16`, 22 functions over the cap, one package under the floor (`cmd/augur`, 0%) and 58 law instances over 23 (law, file) rows. `gate (ubuntu)` reads it under `ratchet` (`pass`, exit 0), `gate (macos)` passes with the ratchet skipped for its build, and `gate (floor)` builds and tests on Go 1.26.
  - **The probe** measured the tree first: 22 CRAP functions over the cap, `cmd/augur` at 0% against the 75% floor, and five laws `held` (G-11, G-12, G-17, G-19, G-37). No value moved between runs on the unchanged tree.
  - **The plant** (on a throwaway clone of the pull request head, not in the tree): a new file with one G-17 instance gives `refuse` and exit 1.
  - **Fixed in augur on the way:** the adoption pull request's `FuzzPolicySchema` job failed on an older augur bug that also failed on `main`. Its harness showed the schema a rewritten form of `expires_at`, and the schema's pattern also accepted a leap second that the parser refused. [#20](https://github.com/Hedronite/augur/pull/20) fixed both separately and merged as `e36ab1a` before #19.
  - **Carried (kit):** the gate's tests layer always runs with `-race`, so a test that skips under the race detector never runs under the gate. In augur that is `TestSoak`, which augur's own CI runs without `-race`. The two text gaps listed for `init` and `baseline --init` under M6a showed up again.

### Package (M6a): simplex, the second adopter

- **`Hedronite/simplex` is gated by Go-TOPS.** [#51](https://github.com/Hedronite/simplex/pull/51) merged `8bbfb0e` as `236d927` on 2026-11-30, off `91d60f1`: the drop-in set from `gotops init --class binary-service --owner @VirtualMachinist`, the tools pin and the first ledger. Two of the three Hedronite repositories §19 names are gated; M6b (`augur`) and M6c (leak and time laws, tier 2) are next.
  - **The drop-in set:** `go-tops.yaml`, `go-tops.lock`, `tools/go.mod` and `tools/go.sum` (pinned to `v0.0.0-20261129051326-412437d94977`, kit `412437d`), `AGENTS.md`, `GO-TOPS.md`, `.go-tops/golangci.yml`, the `.gitignore` block, `.github/workflows/go-tops.yml`, `.github/CODEOWNERS` and `justfile` — 12 files, +918, and nothing else: no simplex Go, `go.mod`, `go.sum`, `.golangci.yml`, `scripts/` or existing-workflow change.
  - **The ledger** is the `go-tops-baseline` artifact of the pull request's own ubuntu ledger leg: build `linux/amd64` with cgo on, `judged_laws: 16`, 30 functions over the cap, one package under the floor and 174 law instances over 45 (law, file) rows, committed unchanged. `gate (ubuntu)` reads it under `ratchet` (`pass`, exit 0), and `gate (macos)` and `gate (floor)` join it.
  - **The plant** (on a throwaway clone of the pushed head, not in the tree): a new file with one G-17 instance gives `refuse` and exit 1.
  - **The probe** measured the tree first: 30 CRAP functions over the cap, `internal/vantage` at 51.43% against the 75% floor, seven laws `held` (G-08, G-11, G-12, G-16, G-17, G-19, G-37).
  - **Carried (simplex):** the ledger leg can go red, about one run in six, when `internal/check.Run`'s coverage shifts with test timing (12.20 against the 12.08 entry; 12.02 is under the entry and passes); a red run is judged and rerun only for that cause, and a deterministic test in simplex is carried. Refresh simplex's ledger only from a run whose `internal/check.Run` reads 12.08: a refresh that lowers it to 12.02 makes the common value fail.
  - **Carried (kit text, not code):** `init`'s next step does not say a local `check` and `gate` exit 2 until the CI ledger is committed; `baseline --init`'s summary says `findings 0` while the law rows hold the mapped style findings; and `gotops check` does not compare the `gotops` pin line in `GO-TOPS.md` item 3 with `tools/go.mod`, so a mismatch is caught only by reading.

### Package (M5): laws, ratchet glue, custody

- **Laws layer, protocol 0.4.7 and its errata.** Compiled from the step READYs on kit `main` (**G6** #56 → `cd0bd73`, then **G5b** #58 → `06198d7` and **G5c** #59 → `f6fe6e1`, 2026-11-28/29 UTC). **16 of 43** laws are judged at tier 1, the kit gates itself **`hard`** with no exemptions, the ledger ratchets law rows down, and a filed instance the ledger already carries is reported **`held`**.
  - **Protocol 0.4.7 (G1e, #47) and three errata (#48, #52, #57):** the law catalog schema; `//tops:ack` and `.go-tops/acks.yaml`, where an R law is never ackable; `gotops laws list|explain|run`; the C9 retirement; the interim C9 while only part of the required set is judged; and the `held` verdict in the core schema.
  - **Catalog and CLI (G1, #49):** 43 `laws/G-NN.yaml` embedded as the single applicability source, and the docs checker holds them to GO_TOPS.md §8.2.
  - **Delegated lint pass (G2, #50):** the kit-owned `laws.golangci.yml` runs isolated into `.go-tops/lint-laws.json`; a missing or unreadable document fails closed; the gate-1 hygiene results feed G-34 and G-40.
  - **Fact laws and analyzers (G3, #53):** G-26 and G-33 as fact laws; six in-process `go/analysis` analyzers (G-08, G-11, G-17, G-19, G-25, G-38) with `// want` true-positive and true-negative fixtures.
  - **Fixtures, drop-in and skills (G4, #54):** `testdata/lints/` breaking every delegated lint law once with a marker diff; the C9 carve-out retired in the drop-in and the gate skill; the review skill prints CRAP figures per touched function.
  - **Law ratchet and acks (G5, #55):** laws are judged before the ratchet, which holds law counts and `judged_laws` under custody; `//tops:ack` and `.go-tops/acks.yaml` are wired (an R law is never ackable), and `Execute`/`assemble` sit under CRAP 10 with no exemptions.
  - **Custody (G6, #56):** `/laws/` in CODEOWNERS; the `law-diff`, `laws-fixtures` and cheat-suite checks in CI; the kit under `enforce: hard` with zero exemptions; a planted violation turned CI red and its revert turned it green.
  - **Held refusals under `ratchet` (G5b, #58):** an instance the in-tree ledger carries is `held` on every leg rather than `refuse`; a count over its entry, or a new file, still refuses.
  - **The ledger records the laws (G5c, #59):** `--init` writes, a plain `baseline` lowers and removes, and `--accept-regression` records the law rows the ratchet reads; one instance is one row (a finding the law pass counted is not also a `findings` row); a write refuses when the law pass did not judge every required law; both lint passes allow serial runners; and the analyzer driver counts a finding once.
  - **Adopter (`Hedronite/vigil` #42, merged as `3aa33f2`):** pinned to `v0.0.0-20261129040633-f6fe6e126e55`, `judged_laws: 16`, 42 held law rows from one `--accept-regression` on a native linux/amd64 runner, and the gate passes with six laws `held`; no vigil Go code, `ci.yml`, `.golangci.yml`, `go.mod` or `go.sum` changes.
  - **Carried to M6 and beyond:**
    - Tier-2 whole-module laws run and `survivors`-style ledger kinds.
    - `go-tops-review` figures only above the CRAP cap (F18); `gates.tests.tags` (B16).
    - Engine / mutation: a heavy-host `TIMED OUT` as killed with `timed_out_keys` (E24); a `switch` without a tag reported `NOT COVERED`.
    - `go/types` race: a rare flake through `x/tools/go/packages` concurrent test-variant loading (LAWS-PROBE L18); a red run is judged against that stack before any rerun, and M6 looks for an upstream fix or splits the analyzer load.

### Package (M4.5): overlay cutover

- **The native engine is the only one.** `internal/mutate` mutates through `go test -overlay` (#45), and protocol 0.4.6 (below) makes it the engine. The external adapter, its tests and its pin are gone from the code and from `tools/go.mod` (12 indirect modules with it); the `mutation` layer needs only `go`.
  - Added with the engine (#45): every command the gate starts has its own process group, killed as one on a time limit or on SIGINT or SIGTERM (`gate`, `baseline`), with 2 seconds for its output to close; a module reached through a symbolic link gives the same files and survivor keys as by its real path.
  - The kit gates its own diffs with the engine.

### Package (M4)

- **Mutation on the diff.** Compiled from the step READYs: the engine probe (G0), the protocol 0.4.5 bundle (G1e, #39), the adapter and diff (G1, #40), the survivor ledger, CLI, drop-in and skills (G2, #41), the overlay spike (G3), the kit's own gate (G4, #43), the `vigil` change (G5, `Hedronite/vigil` #33) and the exit (G6).
  - Engine probe (G0): gremlins v0.6.0 was run on scratch clones of the kit (`0f0c4fe`) and `vigil` (`8bb786c`), nothing pushed. It filed findings E1 to E21; E22 to E25 came during the build. Those that shaped the adapter: the engine's `--diff` drops changed lines in a hunk with two edits, finds nothing in a module in a subdirectory and mutates the whole module on an empty diff; at its default workers and timeout real survivors read `TIMED OUT`, which counts as killed; for a package whose name differs from its directory it runs the wrong tests; and its `GREMLINS_*` variables beat its config file.
  - Protocol 0.4.5 (G1e, #39): see the entry under Changed.
  - Adapter and diff (G1, #40):
    - The `mutation` layer at tier 1 (`internal/mutate`, `internal/layers/mutation`). `gotops` computes its own diff from the merge base to the working tree, writes `.go-tops/mutation.diff` and judges only the mutants on changed production lines. A shallow clone or a missing merge base fails, naming `fetch-depth: 0`.
    - The engine gets every setting as a flag, with an empty config file and no `GREMLINS_*` variable: six mutators on, at most four workers, `--timeout-coefficient=5` and `GOFLAGS=-count=1`. Git's diff settings are pinned for `gotops` and for the engine.
    - It fails closed on a `SKIPPED` mutant on a changed line, on an expected mutant the engine did not report, on a line directive in a changed file, and on tests that fail in a copy of the module made as the engine makes it.
    - A survivor has one key; a `mutation` exemption covers it by file or function. Mutants in files the build does not compile are counted in `not_measured`.
    - Carries from M3 closed: the `baseline --init` summary counts findings and files (F14), and `baseline --status` prints `build.tags` as `[]` (F15). The refusal of `baseline --kind survivors` names M6.
  - Survivor ledger, CLI, drop-in and skills (G2, #41):
    - `.go-tops/survivors.yaml` explains a survivor by its exact key. Every field is required, the reason has at least three words and the expiry is a real day after today (UTC); a bad or expired entry fails `check` at tier 0, with mutation on or off. `gotops survivors list | explain | expire`.
    - `init` turns mutation on and pins gremlins v0.6.0. The drop-in judge takes `vacuous` for mutation and refuses an unexplained survivor, and a `skip` without a later date. The leg artifacts leave out the baseline (F16).
    - `go-tops-gate` and `go-tops-review` report the mutation counts and survivors, and the weekly adoption job runs the skills against the real `gotops` (F17).
  - Overlay spike (G3), a record only: a diff-only runner on `go test -overlay`, with four of the six mutators, gave the same killed-or-survivor class as gremlins on 21 of 21 shared mutants, ran 1.23 to 39.19 times faster on the kit and `vigil` cases and copied no module. Verdict: go, as an adapter slice after M4. M4 keeps gremlins.
  - The kit's own gate (G4, #43, which replaces #42, closed unmerged):
    - `go-tops.yaml` turns mutation on, and the report assertion requires `pass` or `vacuous`, never `skip`.
    - `testdata/mutation` holds a boundary with a weak, a strong and an empty test; a tagged test (`-tags mutation`) runs the real gate on each, in a `mutation` CI job on Linux and macOS.
    - Demonstrated on the pull request: the planted weak test turned `gate` red on mutation alone, naming the survivor ([run 45731115471](https://github.com/Hedronite/go-tops/actions/runs/45731115471)), and its revert turned it green ([run 45735510884](https://github.com/Hedronite/go-tops/actions/runs/45735510884)).
  - `vigil` (G5, `Hedronite/vigil` #33, merged `835a6c1` on 2026-11-26 UTC):
    - The pin is `v0.0.0-20261126014032-ae70e548474f` (kit `ae70e54`) with gremlins v0.6.0, which raises three shared indirect modules in `tools/go.mod` (`cobra`, `pflag`, `go-colorable`). Mutation is on; `init` rewrote the configuration, lock, workflow, record and its `AGENTS.md` block.
    - `vigil`'s `ci.yml`, `.golangci.yml`, `go.mod`, `go.sum`, baseline and code are unchanged. Its checks and every `gate` leg were green with mutation `vacuous`.
    - On a scratch clone, a weak test planted beside a changed line failed the gate naming the survivor, and a strong test passed.
  - Exit (G6): two green `gate` runs on `vigil` `main` ([run 45743084710](https://github.com/Hedronite/vigil/actions/runs/45743084710), both attempts) and two on kit `main` ([run 45737352822](https://github.com/Hedronite/go-tops/actions/runs/45737352822), both attempts), mutation `vacuous` in each.
  - **Repos initialised before M4** have mutation off with an `expires`. Move the pin, add the engine with `go get -tool -modfile=tools/go.mod github.com/go-gremlins/gremlins/cmd/gremlins@v0.6.0`, then re-run `gotops init --class <class> --force` (it rewrites `go-tops.yaml`, so keep any edits you made aside).
  - Carried:
    - `go-tops-review` gives figures only for functions over the cap (F18), and `gates.tests.tags` (B16).
    - Under heavy host load the engine can report a real survivor as `TIMED OUT`, which counts as killed and is listed in `timed_out_keys` (E24). To M5 or M6.
    - A mutant in a `case` expression of a `switch` without a tag reads `NOT COVERED` whatever the tests do, because the coverage profile holds no block there (E25). Write the condition as an `if`, or explain the survivor. To the adapter slice after M4.
    - Under Go 1.27 the engine reports a mutant that does not compile as `KILLED`, not `NOT VIABLE` (E12). To the adapter slice.
    - The tier 2 whole-module run and its `survivors` ledger kind (M6).
    - Three small things in the mutation fixture and configuration: its git repository does not set `commit.gpgsign=false`; the weak case checks the status and the key apart rather than on one row; and one comment line in `go-tops.yaml` is over-long.

### Package (M3)

- **The first adopter, `vigil`.** Compiled from the step READYs: the dry run (G0), the kit fixes (G1, #35), the protocol 0.4.4 bundle (G1e, #36), the skills and drop-in (G2, #37), the adoption pull request in `vigil` (G3, `Hedronite/vigil` #24) and the exit (G4).
  - Dry run (G0): `vigil` `main` `4a71f03` was adopted in a scratch clone against the kit at `1a34736`, nothing pushed. It filed 13 frictions (F1 to F13: 2 blocking, 2 high, 4 medium, 5 low), and the first real run added three low ones (F14 to F16). `vigil` needs no `gates.tests.tags`.
  - Kit fixes (G1, #35):
    - A leg whose build differs from the ledger's now skips the ratchet instead of failing it: `crap.Compiled` selects the ledger build's files with `go/build` and reads the functions from the source, so no C toolchain for another OS is needed, and a function only this leg compiles is still held to the cap.
    - `gotops baseline --status [--base REF]` is read-only and prints one JSON line: exit 0 with `first-ledger-due`, 1 with `present`, `deleted` or `not-ratchet`, 2 with `error` (it cannot tell).
    - A lint config outside the module root works: the result path is absolute and finding names are read module-relative.
    - `doctor` refuses a downloaded binary whose SHA-256 the lock does not hold and checks the configured `go_floor`; the report's `tool_version` is the build's module version, a pseudo-version for an adopter that pins a commit.
  - Protocol 0.4.4 (G1e, #36): see the entry under Changed.
  - Skills, drop-in and `init` (G2, #37):
    - `go-tops-adopt`, `go-tops-gate` and `go-tops-review` (`SKILL.md` and a Nushell script each, mirrored byte-identical into `.claude/skills` and `.cursor/skills`) print one JSON object `{ok, command, error, data}`; `ok` follows §3.3 and the C9 judge, and a missing Nushell, tool or report is `ok: false`.
    - The drop-in judge reads the report at every exit code. On a pull request the ubuntu leg asks `baseline --status`; when a first ledger is due it runs `baseline --init` on its own build, uploads `go-tops-baseline` and fails the run until that file is committed unchanged, and the macOS leg runs no gate meanwhile.
    - `init` writes the kit lint config to `.go-tops/golangci.yml` and never the adopter's `.golangci.yml`, merges into an existing `tools/go.mod` without dropping a line, writes a marked `.gitignore` block, keeps the whole release of the `go` line as the floor, and names no laws command before it exists.
    - Kit CI gains a `skills` job (Nushell 0.108.0, ubuntu and macOS) and a `bootstrap` job that runs the template's own first-ledger steps.
  - Adoption (G3, `Hedronite/vigil` #24, merged `8bb786c` on 2026-11-19):
    - `vigil`'s `check` job, `.golangci.yml`, `ci.yml`, `go.mod` and `go.sum` are unchanged. `tools/go.mod` pins `gotops` at `v0.0.0-20261119162302-608716388245`, the pseudo-version of kit `main` `6087163` (no tag).
    - The first ledger was written by the ubuntu leg on run 1 of the pull request and committed byte for byte. Its build is `linux/amd64`, cgo on, no tags. It records 8 functions over the CRAP cap, 0 packages under the floor, 64 lint findings in 15 files under the kit's rules, and 0 suppressions and exemptions.
    - Run 2: `check (ubuntu-latest)`, `check (macos-latest)`, `gate (ubuntu)` (ratchet `pass`), `gate (macos)` (ratchet `skip`, a different build) and `gate (floor)` all green; the gate exits 1 on the not-yet-judged required laws alone, which the C9 judge accepts.
  - Exit (G4): two green `gate` runs on `vigil` `main` after the merge, both judged by C9: the merge push ([run 44573685762](https://github.com/Hedronite/vigil/actions/runs/44573685762)) and its re-run, a second judged execution on the same commit ([attempt 2](https://github.com/Hedronite/vigil/actions/runs/44573685762/attempts/2)). Making the `gate` jobs required in `vigil`'s ruleset is a dated follow-up, on or after 2026-12-03 if they stay green.
  - Carried: `gates.tests.tags` (B16; `vigil` needs none), the live skills test in the weekly adoption job, `go-tops-review` figures only for functions over the cap, and the three low rows F14 to F16.

### Package (M2)

- **Native CRAP and the ratchet** (`internal/complexity`, `internal/crap`, `internal/gobuild`, `internal/exempt`, `internal/baseline`, `internal/ratchet`, `cmd/gotops/baseline.go`). Compiled from the step READYs; protocol 0.4.3 (rulings C2 and C3 of M2) is under Changed. The package is still unreleased (0.0.0).
  - Complexity (G0): the §6.3 count (`default` is not counted; closures count inside their function; a package-level literal is scored on its own), checked against gocyclo on a fixture corpus with the discount off. The error-guard discount is typed through `go/packages` and keyed on what the code does, not on the name `err`. The body spans of discounted guards are exposed for coverage, and `TableShape` implements the three conditions of §6.8.
  - CRAP (G1): `crap.Score` maps profile blocks to function spans, closures included, with guard-neutral `cov(f)`; `CRAP = comp² × (1 − cov)³ + comp` in `float64`, compared with the cap unrounded. Function identity (§6.7) is defined once, in `internal/crap`. The build is defined once, in `internal/gobuild` (GOOS, GOARCH, tags, cgo, with the race tag `go test -race` adds). A function in a file the run's build does not compile is not measured, is counted in `crapDetails.not_measured`, and is held to its complexity. The CRAP layer is gate 4, tier 1.
  - Exemptions (G2): `path` globs and `symbol` matched through the scorer's identity; an exempt function is scored and listed under `crapDetails.exempt`, not judged. An entry that matches nothing fails, a `shape: table-switch` entry holds only while the function stays a table, an expired entry exempts nothing, and every exemption in force is printed with its expiry on every run. `exempt.Count` is the live count for the ledger.
  - `baseline` (G3): the only writer of `.go-tops/baseline.json`.
    - `--init` runs the feeding layers (tests, coverage, CRAP, hygiene) and judges none; it writes the measured ledger when the tests are green and every output is non-empty, and refuses when a ledger exists in the tree or at `HEAD`, under `advisory`, or when a feeding layer did not run. A package under its coverage floor does not stop it.
    - The ledger kinds are `functions`, `packages`, `findings`, `suppressions` (`nolint` and `ack`, counted from source comments and `acks.yaml`), `exemptions` and `judged_laws`. The file has sorted keys and one entry per line, and records its build.
    - A plain write only lowers values and removes paid or exempt entries. `--accept-regression --reason --owner` raises or adds an entry, or lowers `judged_laws`, and records it under `regressions`. `--rename OLD NEW` rewrites one function or package key and never a value, and refuses unless the old key has vanished from every `.go` file and the new one exists.
    - Every write needs a ledger that matches `HEAD` and the ledger leg's build, and runs the feeding layers under `enforce: hard`, so it never runs the ratchet judgment.
  - The ratchet (G4): `gate` under `enforce: ratchet` reads the ledger at the merge base of `--base` through git (at the path the base commit's own `go-tops.yaml` names) and judges each kind: a function over the cap against its entry plus 0.01, a package by the two-condition rule, counts per file, the exemption count, `judged_laws`. A raised or added entry without a `regressions` record fails; with no base copy the file is a first ledger and must equal what the run measures. Only the ledger leg judges. Any other leg reports the ratchet as `skip`, naming both builds, and holds to `hard` what the ledger build does not compile. A partial run leaves the ratchet out and ends `partial`. The report gains a top-level `ratchet` object.
  - Calibration (G5): the scorer run over five public Hedronite repos at pinned SHAs against the earlier probe, every difference explained; the caps stand. A gaze cross-check on a fixture module, and `testdata/weak-test`, a module whose untested complex function the gate fails on `crap`.
  - Adoption (G6): `init` writes `gates.crap` enabled at the class cap and keeps `mutation` off with a reason and an expiry, and prints `gotops baseline --init` as the next step. The drop-in workflow stays one job and gains a `workflow_dispatch` trigger (`init` or `refresh`) that runs the baseline on the ubuntu ledger leg. Until M5 its gate step judges exit 1 by ruling C9: every tier 0 to 1 layer passes and the only failed items are the class's required laws, not evaluated. An end-to-end test (build tag `adoption`) takes a legacy module through `init`, `baseline --init`, `check` and the gate under `ratchet`, for a module at the root and in a subdirectory.
  - Self-host and exit (G7):
    - `go-tops.yaml` has CRAP on at cap 10. Every kit function meets the cap except `gate.Execute` and `gate.assemble`, which take `crap` exemptions (owner `maintainer`, expiry 2027-03-31, the M5 date).
    - Thirteen functions were reduced by a split with its own responsibility, or given the tests their coverage lacked: `tests.Parse`, `tests.judge`, `Coverage.Run`, `gate.Main`, `toGateConfig`, `lock.validate`, `cover.Profile.Summarize`, `updateLock`, `checker.tighten`, `gate.makePlan`, `gate.runLayers`, `hygiene` `run.lint` and `parseVulns`.
    - Fixed an M1 hygiene defect: the one lint pass ran with golangci-lint's default caps (3 findings with the same text, 50 per linter), and which files kept their findings varied from run to run, so `baseline --init` and the gate counted different per-file findings on the same code and a first ledger failed the ratchet. The pass now runs uncapped (`--max-issues-per-linter=0 --max-same-issues=0`). Found by the exit demonstration on a scratch clone of vigil.
    - The ratchet's hygiene reason now names each check by its command (`golangci-lint fmt --diff: …`), as the layer does, where it named it by its details key (`format: …`) before.
    - The ratchet calls `hygiene.Fold` for the layer's own folding and `baseline.Feeds.Packages` and `Findings` for the figures of a partial range, so each has one implementation. `baseline` finds a committed ledger from the module directory, so a module in a subdirectory is handled. Fixtures read the protocol version from `Protocol()`.
    - The kit's CI assertion step requires hygiene, tests, coverage and CRAP to be `pass`, and a weekly `adoption` job (also `workflow_dispatch`) runs the adoption end-to-end test.
  - **Repos initialised before M2:** the `go-tops.yaml` that M1 `init` wrote has `gates.crap` with `enabled: false` and an expiry of 2027-01-31, after which `check` fails. Re-run `gotops init --class <class> --force` (it rewrites `go-tops.yaml`, so keep any edits you made aside), or turn CRAP on by hand by deleting the `enabled`, `reason` and `expires` lines of `gates.crap`. Then run `gotops baseline --init` and commit the ledger with the configuration.

### Package (M1)

- **The `gotops` CLI** (the root module `github.com/Hedronite/go-tops`: `cmd/gotops/`, `internal/`, `tools/`). Compiled from the step READYs; protocol 0.4.1, 0.4.2 and 0.4.3 are under Changed. The package is unreleased (0.0.0).
  - Scaffold (G0): the root module at `go 1.26`, with `embed.go` serving the schemas, profiles and AGENTS template; the `gotops` shell with a self-registering command registry, `version`, an unknown command exiting 2 and `--help` listing the commands; the kit's strict `.golangci.yml`; and `ci.yml` with Linux, macOS and language-floor legs, SHA-pinned actions and an aggregate `ci` job.
  - `check` (G2):
    - It validates `go-tops.yaml` against the embedded schema, and `go-tops.lock` and the ledger files against theirs. Each issue is a JSON-pointer line, and an invalid configuration exits 2.
    - It enforces the semantic rules of §12.1: the class column bounds, dated reasons on disabled gates, required laws against the catalog, the advisory expiry, a valid and clean ratchet baseline, a present lock and no duplicate binary names. A config may tighten its class profile and never loosen it.
    - The runtime dependencies are `santhosh-tekuri/jsonschema/v6` and `go.yaml.in/yaml/v3`, with a fuzz target over load and validate.
  - `gate` runner (G3):
    - It runs every enabled layer in range in §3.1 order, judges the laws last, writes `.go-tops/report.json` and exits by the §12.2 table. It takes `--max-tier`, `--fail-fast`, `--only`, `--dry-run`, `--base` and `--json`, and refuses `--dry-run` and `partial` ranges with exit 4 under `CI=true`.
    - Under `enforce: advisory` a started run exits 0, the report keeps the honest outcome with `enforced: false` and `advisory_expires`, and the text says `NOT ENFORCED`.
    - `internal/laws` holds the §8.2 table with a drift test; the laws layer is a stub in which every applicable law is `not-evaluated`. `config.Effective` merges the class defaults before the gate reads a config. The tool resolver runs module tools through `go tool -modfile`, downloaded binaries from `.go-tops/bin/<name>` then `PATH`, and reports `tool-missing` when a tool is absent.
  - Hygiene gate (G4):
    - It runs `go mod tidy -diff`, `go mod verify`, the toolchain pin, `golangci-lint fmt --diff`, one adopter-style lint run saved to `.go-tops/lint-style.json`, `govulncheck -json` judged from its findings (time-dependent, database timestamp recorded) and `go-licenses check`. With `deps.depguard: true` the lint config must enable depguard.
    - `internal/lock` loads `go-tops.lock` against the lock schema and checks a downloaded binary's SHA-256 before it runs (exit 2 on a mismatch). `tools/go.mod` pins gotestsum v1.13.0, govulncheck v1.9.0 and go-licenses v2.0.1.
  - Tests and coverage gates (G5, G5e):
    - One `go test -json -race -shuffle=on -count=1 -coverprofile -coverpkg=./...` run, parsed natively. It fails on a failing test, a data race, a build failure, an unshuffled run or no test run, and records packages, tests, skips and the shuffle seed. It needs a C compiler (exit 3 without).
    - Coverage is statements per package and in total from that run's profile. It fails below the class floor and on a missing, empty or block-less profile, merges duplicate blocks and excludes generated files. `internal/cover` reads the profile. The unit-plus-integration merge recipe (`-test.gocoverdir`, `covdata merge`, `textfmt`) is verified.
    - The run overrides an inherited `GOFLAGS`, so `-skip`, `-short`, `-vet=off` and `-run` cannot hide tests. A race is read from the result (a failed test, or exit 66), not from a logged line. The zero-test rule and the `tests` figure count leaf tests only. The coverage gate fails when `gates.coverage.integration.enabled` is true, until the integration merge is implemented.
  - `init` (G6): `gotops init --class <c>` for `binary-cli`, `binary-service` and `library-core` writes the §12.1 drop-in set, with the lock from embedded pins, an `AGENTS.md` block between markers and `GO-TOPS.md`. It never writes a baseline and never overwrites without `--force`.
  - `report`, `lock`, `doctor`, `version` (G7):
    - `report [--format text|json]` renders the last report, and `junit` and `sarif` exit 2 naming M7. There is one text renderer, which the gate prints.
    - `lock --verify` re-checks the toolchain, each downloaded binary by its executable's SHA-256 and each module tool by `go version -m`; a mismatch exits 2 and a missing tool exits 1. `lock --update` re-hashes each pin for every platform and is refused with exit 4 under `CI=true`.
    - `doctor` checks Go against the floor and the pin, a C compiler (exit 3 without one), tools, `GOFLAGS`, `GOTOOLCHAIN` and cgo; `version` lists the pinned tools.
    - `init` enables depguard in the lint config when `deps.depguard` is true, its floor leg guards its toolchain, and `tools/go.mod` is tidied with `go -C tools mod tidy`.
  - Drop-in workflow (G7e): the workflow `gotops init` writes installs the pinned, SHA-checked golangci-lint before the gate on each gate leg, and uploads `.go-tops/` with hidden files included and `.go-tops/bin/` excluded; `init --offline` notes the setup-go cache requirement.
  - Self-host (G8):
    - Go-TOPS gates itself at tier 1 under the bootstrap rule of §6.7. `go-tops.yaml` is `binary-cli` with `enforce: advisory`, with the `advisory` key (the laws layer, which judges the 16 required laws, lands at M5; expires 2027-03-31). CRAP and mutation are off with a reason and an `expires`, for M2 and M4. `go-tops.lock` pins the Go release and golangci-lint v2.15.0 with the SHA-256 of each archive and of each executable.
    - `ci.yml` is the one `gate` job of §11. Ubuntu and macOS legs install the pinned golangci-lint, run `go run ./cmd/gotops gate` and upload `.go-tops/` with `if: always()`; a floor leg builds and tests on the floor release with a `GOVERSION` guard. A report-assertion step then fails unless hygiene, tests and coverage are `pass`, CRAP and mutation are `skip` with an unexpired `expires`, every required law is `not-evaluated` for `no_reader`, and the run is reported not enforced.
    - The kit's lint config enables depguard with a strict allow list: the standard library, this module and the two runtime dependencies. `.go-tops/bin/` and the gate's saved lint output are ignored.

### Changed

- **Protocol 0.5.0** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`, `laws/G-08.yaml`, `laws/G-42.yaml`). Leak law and deep layers (M6c). The text lands first; the analyzer, the four layers, the tier 2 run and the ledger writes follow in M6c.
  - **G-42:** `goleak.VerifyTestMain` on any Go release, or on Go 1.27 and later the `goroutineleak` profile written with `WriteTo` before `Count()` is read (read alone, `Count()` stays 0 for a real leak). The profile form's blind spots are stated. One finding per non-test `go` statement, and a `TestMain` in the external test package counts (§7, §8.2). G-42 joins `laws.required` of the three launch profiles with its reader: 17 of 43 laws.
  - **G-08:** the fix text depends on the module's `go` line and names `synctest.Sleep` for 1.27; the law's verdicts are unchanged, a sleep inside a bubble included.
  - **Allocation budgets** are ceilings, not exact counts, with their own switch and keys (`layers.allocs`). `layers.stress.timeout` is new. `layers.bench.host` is a label matched with `GOTOPS_BENCH_HOST`, never a host name (§7, §9).
  - **Tier 2:** the `deep` job (`go-tops-deep.yml`); whole-module mutation sharded with `mutation-shard` and `gate --mutation-shards`, by package and by file only for a package over a shard's share, never sampled; the `deep` matrix tests on `ubuntu-latest` and `macos-latest` and compiles `linux/arm64` and `darwin/amd64` (§6.4, §11).
  - **Ledger:** a recorded `survivors` kind stays when empty, is read under `hard` too, and a raised or added entry without a `regressions` record fails `gate`; `baseline --kind survivors` lowers it and, with `--accept-regression`, raises it, from a dispatch of the `deep` workflow; the first record is provisional until the first `deep` run on the default branch applies the first-ledger check, with `survivors_timed_out` as its only allowance; the baseline records `judged`; `baseline --accept-regression --new-laws` changes only newly judged laws' rows; `baseline --status` adds `law-rows-due` and `survivors-due`, written by the ledger leg on a `protocol-change` pull request, whose label events start the run (§6.7, §11, §12.1).

- **Protocol 0.4.7** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`, `init`, skills drop-in). Laws v0.1 protocol locks (M5 G1e), text only until G1–G3 implement readers.
  - D10 (a): custom `go/analysis` laws run in-process in `gotops`; optional `cmd/gotops-laws` multichecker for `go vet -vettool` (§8.1).
  - Law lint pass: embedded `laws.golangci.yml` must set `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` (§8.1).
  - Acknowledgements: inline `//tops:ack G-NN <reason>` (≥3 words); `.go-tops/acks.yaml` entries carry reason and owner; R-severity laws are never ackable (§3.3).
  - CLI: `gotops laws list | explain G-NN | run` with exit codes in §12.1.
  - `schema/law.schema.json` for `laws/G-NN.yaml`; CRAP report `details.functions` lists every scored function with `cc`, `cov_pct`, `crap`, `cap`, `baseline` (F18).
  - **Errata (0.4.7):** **C9 interim** (§11) — while `0 < laws.judged < laws.required`, a run whose only `summary.failed` item is `laws` passes when no law is `refuse`, every judged required law is `allow` or `ack`, and every unjudged required law is `not-evaluated` with `no_reader`; at `judged == required`, C9 retires as before.
  - **Errata (0.4.7):** `schema/law.schema.json` — `classes` requires at least one entry only when `status: active` and `v01: true`; retired catalog rows and laws with no launch class may use `classes: []`.
  - **Errata (0.4.7):** **`held` law verdict** (§3.3) — under `ratchet`, instances at or under the ledger `laws` entry for a law and file are `held`, not `refuse`; `schema/core.schema.json` `verdict` enum; §6.7 `laws` row and retired C9 (§11) cross-references.
  - Ruling C9: the drop-in judge reads `.laws` (`judged`, `required`, `required_not_evaluated`, `results[].verdict`) and `summary.failed`, not a `laws` layer in `layers[]` (§11). C9 retires when `laws.judged` equals `laws.required` and `laws.required_not_evaluated` is `0`; implementation in G4.
  - Version 0.4.7 in the header, the §2 row, the schema constants, the profiles, the examples, the kit config and lock, the README, `AGENTS.md`, the 12 init goldens, and the docs checker fixtures.
  - **Repos on 0.4.6:** set `protocol: "0.4.7"` in `go-tops.yaml` and `go-tops.lock` and re-run `gotops init --force` when the drop-in workflow changes.

- **Protocol 0.4.6** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`, `init`). Mutation runs inside `gotops`.
  - The engine (§2, §6.4, §9, §10, §16 item 39): `overlay`, a runner over `go test -overlay`, is the only engine and the default; `gates.mutation.engine` accepts nothing else. gremlins, its pin in `tools/go.mod` and every rule about its config files and variables are gone, and so are the two statuses only it reported (`SKIPPED`, `RUNNABLE`). No module copy is made. In the work tree the engine writes only `.go-tops/mutation.diff` and the report; a mutant's tests run in the package's own directory.
  - A mutant's test binary is built with `go test -c` and run the way `go test` runs it, and the unmutated binary must pass the same way, before a package's mutants and again after them. At most four mutants are in progress at once: they compile in parallel, and one package's test binaries run one at a time. A test run is stopped after five times the package's baseline time (never under 10 seconds) and a compile after five times (never under 60).
  - Only a test kills: `go vet`, which `go test` runs first, is off in every mutant run. Under 0.4.5 a mutant that `vet` rejected counted as killed with no test involved.
  - A mutant that does not compile is `NOT VIABLE` (it read `KILLED` before). A `case` expression (of a `switch`, a type `switch` or a `select`) and code after a function literal take their statement's coverage, and a package-level declaration is always run (all read `NOT COVERED` before). A `NOT COVERED` mutant is not compiled. A mutant is judged by its own package's tests only, and a test that reads its source at run time sees the unmutated file.
  - A `-` gets one mutant: `ARITHMETIC_BASE` when it is binary, `INVERT_NEGATIVES` when it is unary (0.4.5 made both). Survivor keys are unchanged; a ledger entry for the mutant that is no longer made matches nothing, which is not an error.
  - **Repos on 0.4.5:** set `protocol: "0.4.6"` in `go-tops.yaml` and `go-tops.lock`, delete a `gates.mutation.engine: gremlins` line if there is one, move the `gotops` pin, and drop the engine's pin with `go get -modfile=tools/go.mod -tool github.com/go-gremlins/gremlins/cmd/gremlins@none`. `init` never removes a line from `tools/go.mod`.

- **Protocol 0.4.5** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`). Mutation, measured before it is built (M4): the text, the schemas and the version for what the engine probe and the design review found. The code that follows it is not in this change.
  - The engine (§6.4, §4.1, §9, §16 item 38): `gotops` gives gremlins every setting as a flag with an empty `--config` file and no `GREMLINS_*` variable, and never obeys a `.gremlins.yaml` or an engine config file elsewhere. Six mutators are on and five off, with each replacement listed. `gates.mutation.engine` accepts `gremlins` alone, so any other value now fails `check`. A package whose name differs from its directory runs the whole module's tests, and a test that fails on the engine's unmutated copy fails the layer.
  - The diff (§6.4, §9): from the diff base to the working tree, untracked files included; module-relative; without the files of other modules. It alone decides which mutants count, and the engine's own `--diff` is not trusted. The base is `--base`, then `gates.mutation.base`, then `origin/main`.
  - Statuses and counts (§6.4): `SKIPPED` is dropped outside the diff and fails on a changed line; `RUNNABLE` fails; `NOT COVERED` means no test in the same package reaches the line; mutants in files the build does not compile are counted in `not_measured`; no engine output with exit 0 is `0 mutants` only when the engine prints `No results to report.`; an interrupted run prints `Shutting down gracefully...` instead and is `fail`.
  - Survivors (§6.4, §12.1, §12.3): the key has one text form, `<file>:<function>:<mutator>:<line_hash>`; one entry explains every mutant with its key; an expired entry fails `check` at tier 0 with mutation on or off; `survivors list`, `explain` and `expire` are defined with their exit codes and write the file in one form.
  - Report (`schema/gate-report.schema.json`, §12.3): the mutation details gain `base`, `base_sha`, `not_measured` and `survivors`, one row per surviving mutant; `timed_out_keys` and `exempt` hold survivor keys. A report with mutation details of the 0.4.4 shape no longer validates.
  - CI floor and the rest (§2, §6.7, §11, §12.1, §17): the first-ledger text matches the drop-in (`--status` takes no base, and the macOS leg runs no gate while a ledger is due); the leg artifacts hold no ledger; the tier 2 `survivors` ledger kind arrives with M6.

- **Protocol 0.4.4** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`, `scripts/docs/`). The first adoption of a real repository (M3, rulings R5 and R6 and friction rows F2, F3, F4, F5, F6 and F7) bundled into one bump. Text only: no new key and no new schema shape.
  - The kit lint pass (R5, F4; §4.1, §6.7 text, §8.1, §9, §11, §12.1, §16 item 37): gate 1 runs golangci-lint with the kit's `.go-tops/golangci.yml`, named by `gates.hygiene.golangci_lint.config` and written by `init` with `run.relative-path-mode: gomod`. The adopter's own `.golangci.yml` is never read by the law pass, is read by the style pass only when the key is absent (`init` always writes it), and is never written or changed by `init`, so an adopter that already lints needs no `--force` and keeps its own lint job and rules. The ledger counts findings under the kit's rules: a repository whose own file is looser starts its first ledger with the difference as carried debt. The CODEOWNERS fragment no longer names `.golangci.yml`.
  - The first ledger (F2, R6; §6.7, §11, §12.1): `workflow_dispatch` runs only a workflow on the default branch, which the adoption pull request is what adds, so the manual run cannot write the first ledger. On a `pull_request` the ubuntu leg runs `gotops baseline --status` (one JSON line: exit 0 with `first-ledger-due`, which only `enforce: ratchet` gives, 1 with `present`, `deleted` or `not-ratchet`, 2 with `error`, a failure); when one is due it runs `baseline --init` on its own build, uploads `go-tops-baseline` and fails the run until the file is committed unchanged. The manual run stays for a repository whose workflow is on the default branch.
  - `init` and the files around it (F3, F5, F7; §4.1, §11): where `tools/go.mod` exists `init` adds the kit's missing pins and removes no line, and a kit tool pinned at another version is a configuration error; `init` writes a marked `.gitignore` block (`.go-tops/*` with the baseline, the two ledgers and the kit lint config kept tracked); the floor keeps the whole release the `go` line names, and `go_current` then names the pinned release, because Go orders the release 1.27.0 above the language version 1.27.
  - The CLI rows (F10, F12, F13; §12.1, §2): `doctor` checks each resolved binary's SHA-256 against `go-tops.lock` as the gate does, and the configured `go_floor` as well as the protocol floor; `tool_version` in the report is the version the build reports, the pseudo-version under `go tool`.
  - The agent template (F11; `config/AGENTS.template.md`): the commands block no longer documents `gotops laws run`, which exits 2 as an unknown command until the laws layer lands at M5.
  - The lint binary (F6; §10): a repository with a test that walks the module tree keeps `golangci-lint` outside it, on `PATH`, because a walk reads `.go-tops/bin/` too.
  - Version 0.4.4 in the header, the §2 row, the three schema constants, the profiles, the examples, the kit's own config and lock, the README, `AGENTS.md`, and the docs checker's self-tests.
- **GO_TOPS.md §17, no version bump** (descriptive text). "In the repository today" lists the tree M1 built: the root module files, `go-tops.yaml` and `go-tops.lock`, `ci.yml`, `cmd/gotops/`, `internal/` with `cli`, `config`, `cover`, `doctor`, `gate`, `initcmd`, `laws`, `layers`, `lock` and `report`, and `tools/`. The second tree keeps only what is still planned, and the self-hosting paragraph says the CRAP output is published from M2 and the survivor ledger from M4.
- **Protocol 0.4.3** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`, `scripts/docs/`). Rulings C2 and C2b of M2: a build-tagged file has no coverage block on a run that does not compile it, so CRAP says what it measures and never passes what it did not.
  - Scope (§6.2): the CRAP layer scores the production functions in the files the run's build compiles (`GOOS`, `GOARCH`, tags, `CGO_ENABLED`). The others are not measured on that run, are counted and are never passed. Function identity is still computed over every `.go` file, whatever its tags.
  - Complexity needs no coverage (§6.2): a function that is not measured still has `comp(f)`, from its own `GOOS` and `GOARCH` where it can be typed and with the guard discount off otherwise. One above the cap fails like any function over the cap, unless an exemption covers it; one at or under the cap is counted and not judged.
  - Ledger leg (§6.7, ruling C3): the baseline records its `build` (`goos`, `goarch`, sorted `tags`, `cgo_enabled`; required in `core.schema.json#/$defs/baseline`), and the run whose build matches is the ledger leg. Only the ledger leg writes the baseline and runs the ratchet judgment, the first-ledger rule included; on another leg `baseline` refuses with exit 1, naming the ledger build. Every entry of a first ledger is measured on the ledger leg and equals the measure. On the other legs CRAP, coverage and lint still run and the ratchet judgment is `skip`, naming the ledger build, never `pass`. A function the ledger leg does not compile gets no entry: §6.2 judges it on the ledger leg, it is held to the cap on a leg that compiles it, and its legacy debt takes a `crap` exemption (`path` matches production files whatever their build tags, §6.8). An exempt function has no `functions` entry: a refresh removes it and the exemption count carries it. A repo under `ratchet` names exactly one CI leg as its ledger leg (the drop-in names its `ubuntu-latest` leg), `baseline --init` runs on that leg's build, and CI fails when that leg reports a ratchet outcome of `skip` (ruling C3b).
  - Report (§12.3): `crapDetails.not_measured`, an optional count rendered as a text line when above zero. A `violations` or `exempt` row for a function that is not measured has `null` for `cov_pct` and `crap`, both or neither (`oneOf`). `ratchet`, an optional object present only under `enforce: ratchet`, holds the judgment (`pass`, `fail` or `skip`), the ledger build and the run's build. The example carries them.
  - §11 says each leg measures its own build and that the kit ships no Windows leg, so a `_windows.go` function stays not measured. §16 item 35 is new. Version 0.4.3 in the header, the §2 row, the three schema constants, the profiles, the examples, the kit's own config and lock, and the test fixtures that name it.
- **Protocol 0.4.2** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`, `scripts/docs/`). The three findings M1 raised while the CLI was built, bundled into one bump.
  - The lock pins the executable (QA of the lock verify draft): an entry with `extract` carries `executable_sha256` per platform, required with `extract` and absent without it, because the SHA-256 of an archive cannot verify the installed executable. §10 says which hash the gate and `lock --verify` compare. The example lock carries the four golangci-lint v2.15.0 executable hashes, computed from archives whose SHA-256 equals the upstream checksum file, and its trust note says so.
  - Strict YAML (§9): no anchors, aliases or merge keys, repeated or non-string keys, second documents or unquoted dates in the files `check` reads.
  - Typed hygiene `details` (§12.3): `golangci_lint`, `findings` and one object per check of gate 1 (`tidy`, `verify`, `toolchain`, `format`, `lint`, `vulnerabilities`, `licenses`), or the `{error}` form; the vulnerabilities check is time-dependent, so it can change verdict with no code change. The report example carries them, and the schema allows each check only its own keys, and an optional `depguard` check appears only when `deps.depguard` is true.
  - Version 0.4.2 in the header, the §2 row, the three schema constants, the profiles and the examples. Docs checker self-tests plant a missing, extra and malformed `executable_sha256` and the hygiene cases.
- **Protocol 0.4.1** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`, `scripts/docs/`). It settles how Go-TOPS gates itself before its laws layer exists, and the lock schema that §18 had deferred.
  - Self-hosting bootstrap (D1): §6.7, §17 and §19 say that Go-TOPS runs `advisory` on itself, with an `advisory` key whose expiry is the M5 target, until its laws layer judges the profile's required laws, and `hard` after; until then its own CI requires gates 1–3 `pass` in the report. §16 item 11 is requalified; items 29 to 31 are new. The §19 M1 exit reads "self-hosting at tier 1 under the bootstrap rule of §6.7".
  - `gate` under `advisory`: a run that starts exits 0; codes 2, 3 and 4 still apply. `summary.outcome` stays the outcome the run would have under `hard`; `summary.enforced` is `false` and `summary.advisory_expires` is present; the text output says `NOT ENFORCED (advisory, expires <date>): outcome <OUTCOME>`. Stated in §6.7, §12.2 and §12.3; `gate-report.schema.json` ties the summary to `enforce` and the report example carries `enforced`.
  - The lock schema: `schema/lock.schema.json` (2020-12, strict) with `protocol`, `toolchain` (an exact `go1.x.y`), `trust` (`checksum` or `tofu`, with a note) and `binaries[]` (name, exact version, URL template, optional `extract`, and a SHA-256 for each of darwin/arm64, darwin/amd64, linux/amd64 and linux/arm64). `config/go-tops.example.lock` is the marked §10 example, with the golangci-lint v2.15.0 checksums from its release file. §18 lists four schemas and the deferral is gone.
  - Lock and report hardening (QA): `binaries` needs at least one entry and `trust.note` a non-space character; when `enforced` is `true` the summary `exit_code` follows the `outcome` (`fail` is 1, `pass` and `partial` are 0).
  - Backend findings: a failed tests, coverage, CRAP or mutation layer may carry `{error}` in place of its figures; §10 says a downloaded binary resolves to `.go-tops/bin/<name>`, then `PATH`, and is checked against the lock before it runs.
  - `config/AGENTS.template.md` takes a `{PROTOCOL}` placeholder in place of the stale 0.3.0 line, and its verification paragraph follows the §3.1 gate order; §4.1 lists the placeholder.
  - §6.1 no longer promises a per-file inclusion allowlist for generated files: they are excluded unless `gates.coverage.exclude_generated` is `false`, and a per-file inclusion allowlist is roadmap work.
  - §12.1: `check` validates `go-tops.lock` against the lock schema and `lock --verify` reads the lock by it. The §19 M5 row says the kit switches its own gate to `hard` there.
  - Version 0.4.1 in the header, the §2 row, the three schema constants, the profiles and the examples.
  - Docs checker: the version check covers the lock schema; a `.lock` example is read as YAML; §10 is an example section, so an unmarked block there fails; six examples. Self-tests plant a bad lock key, a short SHA, a missing platform and the advisory report cases.
- **Protocol 0.4.0** (`GO_TOPS.md`, `schema/`, `profiles/`, `config/`). R-numbers are findings of the 2026-11-16 assessment; X-numbers are the 2026-11-17 decisions.
  - Facts and pins:
    - R28: the header and §1 cite Rust-TOPS protocol 1.2.0 on `main` and the release tag `cargo-tops` v0.3.0; "destined to become" and "(proposed)" are removed; §14 is rechecked against `rust-tops` `main`, with five corrections and the tiers row.
    - R28 / Q12: the build-suite companion line is removed; Appendix B cites avito-tech go-mutesting v2.3.1.
    - R29: §2 pins golangci-lint v2.15.0, gotestsum v1.13.0, govulncheck v1.9.0, gremlins v0.6.0 and goleak v1.3.0; benchstat has no release tags, so (settled in the mechanics step) a pseudo-version is pinned in `tools/go.mod` at adoption and it runs at tier 2 only, on a named host; template G-08 names `synctest.Sleep` and `httptest.NewTestServer`.
  - Ratchet:
    - R1: a function at or under the cap may change up to the cap; one over it may not exceed its baseline plus 0.01; a function absent from the baseline is new and meets the cap.
    - R2: the baseline is a debt ledger of what is over the line; an empty ledger means `hard`, with suppression and exemption counts held at zero.
    - R3: a first-ledger rule for a diff base with no baseline; `baseline --init` measures without judging when tests are green and the feeding output is non-empty; later writes only lower; a raise needs `--accept-regression` and the `protocol-change` label; `baseline` is refused under `advisory`.
    - R4: per-law, per-file finding counts are ledgered, plus per-linter counts for findings no law maps.
    - R5: a package under its floor fails only if its percentage falls and its uncovered-statement count rises.
    - R6: per-file counts of `//nolint`, `//tops:ack` and `acks.yaml` entries are ledgered.
    - R8: the judged-law count may not fall.
    - R19: function identity covers repeated names; renames go through `git diff -M` or `baseline --rename`.
    - The exemption count per repo and the per-file tier 2 unexplained-survivor count are ledgered; a new `advisory` key (reason, owner, expiry); the template states the rule.
  - CRAP and mutation:
    - R15: CRAP covers every production function on every run; `scope: diff` is removed for CRAP (§6.2).
    - R16: guard-neutral coverage; the error guard is narrowed to `err != nil` with one `return` of `err` or `fmt.Errorf` with `%w`; a new `wrap_functions` key (§6.3).
    - R17: a new §6.8 Exemptions with a required expiry; expired or malformed records fail; the table-shaped `switch`; the exemption count is tied to the §6.7 ledger.
    - R18 / X2: caps `binary-cli` 10, `binary-service` 10 and `library-core` 8 (provisional), 8 (provisional) for classes without a launch profile, citing the calibration record; the cap is stated as a complexity ceiling (§5.2, §6.2).
    - R20: mutation statuses are mapped; a survivor has a key; the survivor ledger needs an expiry; `unexplained_survivors_max: 0` in every class.
    - R21 (§6.4 half): no merge base or a shallow clone fails; an empty diff is `vacuous`.
  - Verdicts, run order and exits:
    - R7: two vocabularies, layer outcomes and law verdicts with reason codes; one casing rule; `enabled: false` needs a reason; `ack` is defined against the §6.7 suppressions count; one exit table, with a missing tool exit 1 and a missing or dirty baseline, an expired `advisory` or a lock mismatch exit 2.
    - R7 / X3: a required law that is `not-evaluated` fails whatever the reason; other laws are counted; a required law above `--max-tier` is listed as out of range; a run that leaves one out ends `partial`, never `pass`, and is refused in CI (exit 4).
    - R9: every enabled layer in range runs, with dependency short circuits; `--fail-fast` is opt-in; fewer layers run than enabled fails; `--changed` and `--keep-going` are removed; §3.2 states what tier 0 judges.
    - R14: G-42 (leak check in `TestMain`) and G-43 (fuzz target per declared glob); §7 lists only command layers; the catalog goes from 41 to 43 laws.
    - R29 (§7 half): the `goroutineleak` profile for Go 1.27 and later, `goleak` for 1.26.
  - Mechanics:
    - R10: one test run, `go test -json -race -shuffle=on -count=1` with coverage, parsed natively; coverage in statements, with the key renamed `statements_floor`.
    - R11: one adopter-style lint pass and no standalone `go vet`; G-03 is retired into G-33.
    - R12, R13: a kit-embedded law pass with a law, linter and settings table; a fixture for every enabled law; applicability from each law's classes list.
    - R22, R21 (§11 half), X4: one gate job plus scheduled and tag jobs; a macOS leg required, no Windows leg; no `law-diff` in the adopter drop-in; `fetch-depth: 0`.
    - R23: module tools in `tools/go.mod`; `go-tops.lock` for downloaded binaries and the toolchain; `lock --verify` reads `go version -m`.
    - R24: the floor is a language version in Go's order; GOVERSION is checked against the pin; the toolchain line is optional.
    - R25: the vulnerability DB timestamp is recorded, the layer is marked time-dependent and `-db` is supported; the license tool is `go-licenses` v2.0.1.
    - R26: allocation counts at tier 1; time per op at tier 2 on a named host.
    - R27: launch profiles `binary-cli`, `binary-service` and `library-core`; G-10 is out of v0.1.
    - R30: `init` markers and a `GO-TOPS.md` adoption record; the errcheck `exclude-functions` is `(io.ReadCloser).Close`, and a read-only `*os.File` takes a counted `//nolint:errcheck` with a reason.
    - Counts: 16 active v0.1 laws of 43.
  - Schemas and profiles:
    - R31: `schema/go-tops.schema.json`, `schema/gate-report.schema.json` and `schema/core.schema.json` (JSON Schema 2020-12, strict objects, protocol constant 0.4.0, shared `$defs`); the three launch profiles; `config/go-tops.example.yaml` and `config/gate-report.example.json`; the §5.3, §9 and §12.3 blocks are marked and byte-identical to their files.
    - R31: one shape for profile and config; `enabled: false` needs a reason; `advisory` is conditional on `enforce: advisory`; `laws.enable` is removed; `laws.required` names applicable laws.
    - X1: the shared-core seam, `schema/core.schema.json` with a sync `$comment`, and the run outcome `pass`, `fail` or `partial`.
    - R10: `gates.coverage.statements_floor` replaces `lines_floor`, and the report's `lines_pct` is `statements_pct`.
    - R4 (report): catalog-level and class-level law counts, with `applicable_judged`.
    - R14: `layers.goleak`, `layers.synctest` and `layers.fuzz.replay_seed_corpus` are removed and `layers.fuzz.targets` is added.
    - R25: `gates.hygiene.govulncheck.db`. R10: `gates.tests.race`, `shuffle` and `count` are fixed by the schema. R31: `check` validates survivor and ack entries; the report types its layer details and lists every exemption in force.
    - R18 / A11: a class with no column takes cap 8 (provisional) and the strictest floor, and `check` rejects a config looser than its class.
    - A run must measure something: `hygiene`, `tests` and `coverage` cannot be off; `crap` and `mutation` may be off only with a reason and a dated expiry, and every disabled gate is listed in the report.
    - Keys removed: `gates.mutation.scope` goes alongside `gates.crap.scope` (tier 1 mutates the diff, tier 2 the whole module), and `laws.enable`, `layers.goleak`, `layers.synctest` and `layers.fuzz.replay_seed_corpus` go with them.
    - §16 records the 0.4.0 decisions; §17 shows the real tree; §18 points to the schema files; §19 is the plan of record with one 1.0 criterion; Appendix A shows one test run.
- **Protocol 0.3.0** (`GO_TOPS.md`, schema sketch, `config/AGENTS.template.md`):
  - One CRAP cap per class; the `Authored-By: agent` trailer and the separate agent cap are removed (§5.2, §6.2).
  - Test jobs run with `CGO_ENABLED=1`, because `-race` requires cgo on Linux; G-26 exempts test jobs (§3.1).
  - New verdict `not-run`: an enabled layer with no command fails the gate. Kani is no longer a skipped layer (§3.3, §7).
  - `err_guard_discount` defaults to `true` in every class and is defined narrowly. errcheck `check-blank` and `check-type-assertions` are required, and G-12 covers blank discards (§6.3).
  - New `enforce` key (`hard`, `ratchet`, `advisory`) with a `.go-tops/baseline.json` ratchet and a `gotops baseline` command. Adopters default to `ratchet` (§6.7, §12.1).
  - Laws with a `tool` reader report `not-evaluated` when the linter or setting they depend on is off (§8.1).
  - The Bend2 parity layer and Lean recheck are removed (§8.1, §17, §19).
  - The AGENTS template names the check behind each rule, drops `require.Eventually`, narrows the `Close` rule, pairs `io.ReadAll` with a bounded reader, and verifies with `go tool gotops gate` alone.
  - The CRAP value in the report example is corrected to 35.7 (CC 14, 52% coverage).
- The AGENTS template is renamed `config/AGENTS.template.md`, so it renders and counts as Markdown, and is not loaded as a nested `AGENTS.md` by agent harnesses.

### Added

- Docs CI (`.github/workflows/docs.yml`, M0.5-2): read-only, every action pinned by commit SHA, superseded runs cancelled, one aggregate `docs` check that fails unless every job succeeded; the markdown lint tool is pinned through its action's committed bundle.
- Docs checker (`scripts/docs/`, its own module with two direct dependencies): offline relative links and anchors; every count stated in `GO_TOPS.md` and `README.md` against the law catalog; `go-tops:example` blocks byte-identical to their files and valid against their schemas, with a YAML or JSON block in §5.3, §9 or §12.3 that lacks a marker failing; balanced and named `tops-core` markers; a reason on every disabled lint rule; the workflow floor; and one protocol version in the header, §2 and both schemas. Self-tests plant each failure.
- `.github/CODEOWNERS` on the protocol, schema, profiles, config, calibration, scripts and `.github`.
- Calibration record `calibration/2026-11-probe/` (M0.5-5, record half): five Hedronite repos at pinned commits, 761 functions, the functions-over-cap table by rule and cap, the per-repo table, the Go version and the gremlins trial counts, with the standard-library probe and `run.sh`, which reproduces `results.json` from clean clones. At cap 6, 199 of 761 functions fail the 0.3.0 rule and 156 of those are complexity alone; at cap 4, 298 fail.
- `GO_TOPS.md`: the Go-TOPS protocol, draft 0.2.0.
- `config/AGENTS.template.md`: the `AGENTS.md` that `gotops init` will write.
- `AGENTS.md` and `CLAUDE.md`: standing orders for agents working on this repo.
- Dual license, MIT OR Apache-2.0.
