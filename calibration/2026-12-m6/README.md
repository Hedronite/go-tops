# Calibration record: the M6c trees (2026-12)

GO_TOPS.md §19 asks for the CRAP caps to be recalibrated from the adopters' data before protocol 1.0. This record measures the four trees gated at the end of M6c with the gate's own CRAP, complexity, coverage and mutation figures, sets them beside the two 2026-11 records, and says for each class whether a cap or floor moves.

**Result: no cap or floor changes.** The profiles are as they were.

## What was measured

| Repo | Class | Mode | Pinned commit | Deep run on the default branch |
|---|---|---|---|---|
| go-tops | `binary-cli` | `hard` | `9ae2824f9303df491a7e66b79aa4aeee3988fd93` | 47536652981 |
| simplex | `binary-service` | `ratchet` | `831902ba776e0b39ef458e0dc661eaa3cf4962f8` | 47543235828 |
| augur | `binary-service` | `ratchet` | `9f2933b0a65da88fa611d39ae6b5758810bfd2d4` | 47556011782 |
| vigil | `binary-service` | `ratchet` | `1d75d3ea6e2e901dcd56ae6aef48a74d72599480` | 47576249654 |

All four are public Hedronite repos, gated by the kit at `9ae2824` (protocol 0.5.0). No tree has an exemption. No tree of `library-core` is among them.

## Method

**Source of the figures.** Each repository's `go-tops-deep` workflow ran by dispatch on its default branch at the pinned commit: `gotops gate --max-tier 2` on a GitHub-hosted `ubuntu-latest` runner (linux/amd64, go1.27.4), which is the ledger build. Its `go-tops-deep` artifact holds the gate's `report.json` and the coverage profile `cover.out` of the tests layer.

- **CRAP and complexity:** the CRAP layer's function list in `report.json`, every production function with its complexity (§6.3, error guards discounted), guard-neutral coverage and CRAP (§6.2). A function the build does not compile has no CRAP and counts against a cap by complexity alone.
- **Coverage:** statement coverage per package, from `cover.out` (`-race -coverpkg=./...`). A block listed by several test binaries counts once, covered when any of them ran it. The total equals the report's `statements_pct`, and the scorer fails if it does not.
- **Mutation:** the mutation layer's counts in `report.json`, whole module.
- **Survivors:** the `survivors` kind of `.go-tops/baseline.json` as committed at the pin, which is the ledger the gate holds the tree to.
- **Percentiles** are by nearest rank.

**Cross-check.** `run.sh` also runs the gate's tests, coverage and CRAP layers on each pinned commit on the machine it runs on, with `gotops gate --only crap` (`CI` unset, `origin/main` set to the pin). The committed tables come from darwin/arm64 with go1.27.4.

**Reproduce.** From this directory:

```bash
./run.sh /tmp/calibration-out
```

It needs git, go1.27.4, `gh` signed in and network access to github.com, and writes `results.json` and `tables.md`. The commands it runs for each tree are:

```bash
gh run download <run> -R Hedronite/<repo> -n go-tops-deep -D deep
git -C src show <commit>:.go-tops/baseline.json
go run ./cmd/gotops gate --only crap                           # go-tops
go tool -modfile=tools/go.mod gotops gate --only crap          # the adopters
go test -tags calibration -count=1 -run '^TestCalibrate$' ./calibration/2026-12-m6/
```

GitHub keeps the artifacts until 2027-03-05. After that `results.json` is the record of what they held, and the survivors and the local cross-check are still reproducible from the commits. `ARTIFACTS=<dir>` reads artifacts already downloaded. Reruns give a byte-identical `results.json`; `tables.md` can differ only in the local cross-check's coverage, as below.

## Results

The full tables are in [`tables.md`](tables.md).

| Repo | Functions | Over cap 8 | Over cap 10 | Held in the ledger | Complexity p90 / max | Coverage | Lowest package | Survivors |
|---|---|---|---|---|---|---|---|---|
| go-tops | 1276 | 39 (3.1%) | 0 | 0 | 6 / 10 | 94.02% | 86.3% | 278 |
| simplex | 190 | 35 (18.4%) | 30 (15.8%) | 30 | 11 / 29 | 88.07% | 51.4% | 222 |
| augur | 148 | 29 (19.6%) | 22 (14.9%) | 22 | 11 / 25 | 90.16% | 0.0% (1 statement) | 137 |
| vigil | 589 | 16 (2.7%) | 8 (1.4%) | 8 | 6 / 22 | 93.69% | 79.5% | 69 |

- In every tree the functions over cap 10 are exactly as many as the ledger holds.
- In the committed tables the deep run (linux/amd64) and the local gate run (darwin/arm64) agree on every count and on coverage to two decimals.
- The whole-module mutation runs killed 90.8% (go-tops), 70.3% (simplex), 76.0% (augur) and 95.2% (vigil) of the mutants that ran. go-tops measured 277 survivors against the 278 its ledger records, which the ratchet allows.
- The coverage of one simplex function varies between runs, so a rerun of the local cross-check can differ from these figures in simplex's total coverage (88.07% and 88.18% have both been seen).

## Against the 2026-11 records

The 2026-11 [probe](../2026-11-probe/README.md) was syntactic and the [native record](../2026-11-crap/README.md) repeated it with the gate's own code. Both measured simplex, augur and vigil, at older commits, plus cubit and scry, which are not gated.

| Repo | Over cap 10, probe | Over cap 10, native 2026-11 | Over cap 10, now | Functions, then and now |
|---|---|---|---|---|
| simplex | 27 (14.5%) | 28 (15.1%) | 30 (15.8%) | 186, 190 |
| augur | 19 (13.6%) | 20 (14.3%) | 22 (14.9%) | 140, 148 |
| vigil | 8 (8.0%) | 8 (8.0%) | 8 (1.4%) | 100, 589 |

- **simplex and augur** have changed little since 2026-11, so their shares have too: the ratchet holds their old debt and has not required anyone to pay it down.
- **vigil** grew from 100 functions to 589. Its eight functions over cap 10 are the same eight as in the native 2026-11 record, so none of the new ones is over it, and its highest complexity fell from 37 to 22.
- **go-tops** was not in the 2026-11 records.
- The pooled shares (12.0% over cap 10 across five repos then, 2.7% across four trees now) are not comparable: the repositories differ, and go-tops alone is 58% of the functions now.

## Recommendation

A number moves here only when a gated tree shows that the current one is wrong: a cap or floor that code cannot meet without exemptions, or one so far from what the gate lets through that it does not bind. Where one tree is all there is for a class, its figures can show a number to be too strict but not that every program of the class could meet a stricter one.

| Class | CRAP cap | Coverage floor | Bench threshold |
|---|---|---|---|
| `binary-cli` | 10, **no change** | 70%, **no change** | no bench gate |
| `binary-service` | 10, **no change** | 75%, **no change** | 5%, **no change**, dedicated host only |
| `library-core` | 8, **no change** (still provisional) | 85%, **no change** | 5%, **no change**, dedicated host only |

**`binary-cli`** (go-tops).

- **Cap:** 1276 functions meet cap 10 with no exemption, and the highest complexity is 10, so the cap binds and can be met. 39 functions (3.1%) score above 8 and at most 10; cap 8 would fail them at once under `hard`. Nothing measured here shows that functions at 9 or 10 are a problem.
- **Floor:** every package is at 86.3% or higher, so the tree would clear a floor of 85 as it stands. One tree, the protocol's own, is not enough to bind the class to it.

**`binary-service`** (simplex, augur, vigil).

- **Cap:** vigil shows that new code meets 10: 489 more functions, and the same eight over it as before. Moving to 8 would add 5, 7 and 8 held entries in the three trees (the functions scoring above 8 and at most 10) and fail no new class of problem these figures can name. A higher cap, 15, would release 14 of simplex's 30 held functions, 13 of augur's 22 and 7 of vigil's 8 from debt that the ratchet is there to hold.
- **Floor:** two packages are under 75 (simplex `internal/vantage`, 51.4% of 35 statements; augur `cmd/augur`, one statement), both held by the ratchet. A floor of 80 would add one package, vigil `internal/sources` (79.5%); a floor of 85 would add six in all. No tree shows 75 to be wrong.

**`library-core`.** No tree of the class was measured, so nothing here confirms or moves its numbers, and the cap stays provisional.

**Bench, for every class that gates it.** No tree has `layers.bench` on, so this record holds no benchmark data. The 5% threshold holds only on a dedicated host: on a shared, loaded machine, runs of one commit have differed by more than 5% and tested as significant (seen when the layer was reviewed; not reproduced here). A repo turns `bench` on only with `layers.bench.host` naming a dedicated machine's label.

**Unchanged.** `unexplained_survivors_max` stays 0 on a diff. The survivor ledgers are debt that may only fall; their sizes per thousand statements (30.7, 114.6, 83.2 and 16.9 in the table's order) set no threshold.

## Limits

- Four trees from one project, written over a short period. They are the adopters this protocol is for, not a sample of Go in general.
- No defect data: the record says where code sits against a number, not whether code over it fails more often.
- One build per figure. A function that build does not compile is counted by complexity alone (1 in go-tops, 8 in vigil).
- Statement coverage from one run of the tests layer, not merged across platforms.

## Files

| Path | What it is |
|---|---|
| [`run.sh`](run.sh) | Fetches the artifacts and commits, runs the cross-check, writes the two files below |
| [`results.json`](results.json) | What was read: every function, package, mutation count and survivor entry per tree |
| [`tables.md`](tables.md) | The tables |
| [`calibrate_test.go`](calibrate_test.go) | The scorer, built only with `-tags calibration` |
| [`tables_lib_test.go`](tables_lib_test.go), [`tables_test.go`](tables_test.go) | The counting rules and their tests |
