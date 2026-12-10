# Calibration tables, 2026-12 (M6c)

Written by `run.sh`. The README says what each table is for.

## Trees

| Repo | Commit | Deep run | Class | Enforce | Go | Cap | Floor |
| --- | --- | --- | --- | --- | --- | --- | --- |
| go-tops | `9ae2824` | 47536652981 | `binary-cli` | hard | go1.27.4 | 10 | 70 |
| simplex | `831902b` | 47543235828 | `binary-service` | ratchet | go1.27.4 | 10 | 75 |
| augur | `9f2933b` | 47556011782 | `binary-service` | ratchet | go1.27.4 | 10 | 75 |
| vigil | `1d75d3e` | 47576249654 | `binary-service` | ratchet | go1.27.4 | 10 | 75 |

## Functions over each CRAP cap

| Repo | Functions | cap 4 | cap 5 | cap 6 | cap 8 | cap 10 | cap 15 | cap 30 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| go-tops | 1276 | 391 (30.6%) | 248 (19.4%) | 133 (10.4%) | 39 (3.1%) | 0 (0.0%) | 0 (0.0%) | 0 (0.0%) |
| simplex | 190 | 74 (38.9%) | 59 (31.1%) | 46 (24.2%) | 35 (18.4%) | 30 (15.8%) | 16 (8.4%) | 5 (2.6%) |
| augur | 148 | 68 (45.9%) | 54 (36.5%) | 38 (25.7%) | 29 (19.6%) | 22 (14.9%) | 9 (6.1%) | 1 (0.7%) |
| vigil | 589 | 132 (22.4%) | 82 (13.9%) | 41 (7.0%) | 16 (2.7%) | 8 (1.4%) | 1 (0.2%) | 0 (0.0%) |

## Functions over each cap by complexity alone

| Repo | Functions | cap 4 | cap 5 | cap 6 | cap 8 | cap 10 | cap 15 | cap 30 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| go-tops | 1276 | 329 (25.8%) | 209 (16.4%) | 104 (8.2%) | 28 (2.2%) | 0 (0.0%) | 0 (0.0%) | 0 (0.0%) |
| simplex | 190 | 60 (31.6%) | 44 (23.2%) | 39 (20.5%) | 31 (16.3%) | 21 (11.1%) | 10 (5.3%) | 0 (0.0%) |
| augur | 148 | 57 (38.5%) | 44 (29.7%) | 34 (23.0%) | 25 (16.9%) | 19 (12.8%) | 7 (4.7%) | 0 (0.0%) |
| vigil | 589 | 114 (19.4%) | 61 (10.4%) | 32 (5.4%) | 14 (2.4%) | 8 (1.4%) | 1 (0.2%) | 0 (0.0%) |

## CRAP distribution

| Repo | <= 4 | <= 6 | <= 8 | <= 10 | <= 15 | <= 30 | > 30 | not measured |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| go-tops | 884 | 258 | 94 | 39 | 0 | 0 | 0 | 1 |
| simplex | 116 | 28 | 11 | 5 | 14 | 11 | 5 | 0 |
| augur | 80 | 30 | 9 | 7 | 13 | 8 | 1 | 0 |
| vigil | 449 | 91 | 25 | 8 | 7 | 1 | 0 | 8 |

## Complexity distribution (nearest-rank percentiles)

| Repo | median | p90 | p99 | max |
| --- | --- | --- | --- | --- |
| go-tops | 3 | 6 | 9 | 10 |
| simplex | 3 | 11 | 27 | 29 |
| augur | 3 | 11 | 24 | 25 |
| vigil | 3 | 6 | 12 | 22 |

## Statement coverage and packages under each floor

| Repo | Statements | Coverage | Packages | Lowest package | under 70 | under 75 | under 80 | under 85 | under 90 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| go-tops | 9056 | 94.02% | 40 | `go-tops/internal/analyzers/driver` 86.3% of 51 | 0 | 0 | 0 | 0 | 4 |
| simplex | 1937 | 88.07% | 16 | `simplex/internal/vantage` 51.4% of 35 | 1 | 1 | 1 | 4 | 6 |
| augur | 1647 | 90.16% | 11 | `augur/cmd/augur` 0.0% of 1 | 1 | 1 | 1 | 3 | 3 |
| vigil | 4075 | 93.69% | 21 | `vigil/internal/sources` 79.5% of 44 | 0 | 0 | 1 | 1 | 5 |

## Packages under 85%

| Repo | Package | Statements | Uncovered | Coverage |
| --- | --- | --- | --- | --- |
| simplex | `simplex/internal/config` | 464 | 76 | 83.6% |
| simplex | `simplex/internal/outfile` | 23 | 4 | 82.6% |
| simplex | `simplex/internal/overlay` | 247 | 42 | 83.0% |
| simplex | `simplex/internal/vantage` | 35 | 17 | 51.4% |
| augur | `augur/cmd/augur` | 1 | 1 | 0.0% |
| augur | `augur/internal/policy` | 399 | 77 | 80.7% |
| augur | `augur/scripts/mkarchive` | 97 | 19 | 80.4% |
| vigil | `vigil/internal/sources` | 44 | 9 | 79.5% |

## Functions over the tree's cap and the ledger

| Repo | Cap | Over it | Functions held in the ledger |
| --- | --- | --- | --- |
| go-tops | 10 | 0 | 0 |
| simplex | 10 | 30 | 30 |
| augur | 10 | 22 | 22 |
| vigil | 10 | 8 | 8 |

## Mutation, whole module, as the deep run measured it

| Repo | Mutants | Killed | of them timed out | Survivors | Dropped | Killed share |
| --- | --- | --- | --- | --- | --- | --- |
| go-tops | 3006 | 2729 | 5 | 277 | 348 | 90.8% |
| simplex | 747 | 525 | 5 | 222 | 76 | 70.3% |
| augur | 570 | 433 | 7 | 137 | 69 | 76.0% |
| vigil | 1448 | 1379 | 3 | 69 | 143 | 95.2% |

## The committed survivors record at the pin

| Repo | Survivors | Files | Timed-out keys | Per 1000 statements | Largest file |
| --- | --- | --- | --- | --- | --- |
| go-tops | 278 | 61 | 5 | 30.7 | `internal/mutate/diff.go` 23 |
| simplex | 222 | 20 | 6 | 114.6 | `internal/config/config.go` 49 |
| augur | 137 | 15 | 5 | 83.2 | `internal/policy/policy.go` 49 |
| vigil | 69 | 12 | 3 | 16.9 | `internal/config/config.go` 19 |

## Five highest CRAP scores per tree

| Repo | Function | Complexity | Coverage | CRAP |
| --- | --- | --- | --- | --- |
| go-tops | `go-tops/internal/baseline.flat` | 10 | 100.0% | 10.00 |
| go-tops | `go-tops/internal/complexity.guardFinder.wrapsWithVerb` | 10 | 100.0% | 10.00 |
| go-tops | `go-tops/internal/cover.Parse` | 10 | 100.0% | 10.00 |
| go-tops | `go-tops/internal/exempt.Match` | 10 | 100.0% | 10.00 |
| go-tops | `go-tops/internal/initcmd.toolsModState.read` | 10 | 100.0% | 10.00 |
| simplex | `simplex/internal/vantage.NetworkLister.HasTailnetAddress` | 9 | 0.0% | 90.00 |
| simplex | `simplex/internal/overlay.nodeDesc` | 9 | 27.3% | 40.16 |
| simplex | `simplex/internal/config.parseChecks` | 29 | 85.2% | 31.73 |
| simplex | `simplex/internal/overlay.parseOverrides` | 27 | 82.4% | 31.01 |
| simplex | `simplex/internal/config.parseHolds` | 26 | 80.8% | 30.81 |
| augur | `augur/internal/policy.validator.escalate` | 13 | 46.4% | 38.98 |
| augur | `augur/scripts/mkarchive.run` | 24 | 78.3% | 29.92 |
| augur | `augur/internal/policy.validator.document` | 25 | 93.9% | 25.14 |
| augur | `augur/internal/policy.validator.hold` | 19 | 75.6% | 24.24 |
| augur | `augur/internal/engine.Evaluate` | 24 | 100.0% | 24.00 |
| vigil | `vigil/internal/config.Config.validate` | 22 | 87.2% | 23.01 |
| vigil | `vigil/internal/promclient.Query` | 14 | 93.5% | 14.05 |
| vigil | `vigil/internal/httpx.Client.Get` | 14 | 100.0% | 14.00 |
| vigil | `vigil/internal/httpx.validPath` | 14 | 100.0% | 14.00 |
| vigil | `vigil/internal/config.Overlay.validate` | 12 | 90.0% | 12.14 |

## Against the 2026-11 records

| Repo | Record | Functions | Over cap 6 | Over cap 8 | Over cap 10 | Statements | Coverage |
| --- | --- | --- | --- | --- | --- | --- | --- |
| go-tops | 2026-12 M6c | 1276 | 133 (10.4%) | 39 (3.1%) | 0 (0.0%) | 9056 | 94.02% |
| simplex | 2026-11 probe | 186 | 45 (24.2%) | 33 (17.7%) | 27 (14.5%) | 1871 | 87.76% |
| simplex | 2026-11 native | 186 | 46 (24.7%) | 34 (18.3%) | 28 (15.1%) | - | - |
| simplex | 2026-12 M6c | 190 | 46 (24.2%) | 35 (18.4%) | 30 (15.8%) | 1937 | 88.07% |
| augur | 2026-11 probe | 140 | 35 (25.0%) | 28 (20.0%) | 19 (13.6%) | 1564 | 89.71% |
| augur | 2026-11 native | 140 | 36 (25.7%) | 28 (20.0%) | 20 (14.3%) | - | - |
| augur | 2026-12 M6c | 148 | 38 (25.7%) | 29 (19.6%) | 22 (14.9%) | 1647 | 90.16% |
| vigil | 2026-11 probe | 100 | 14 (14.0%) | 9 (9.0%) | 8 (8.0%) | 854 | 87.00% |
| vigil | 2026-11 native | 100 | 14 (14.0%) | 10 (10.0%) | 8 (8.0%) | - | - |
| vigil | 2026-12 M6c | 589 | 41 (7.0%) | 16 (2.7%) | 8 (1.4%) | 4075 | 93.69% |
| cubit | 2026-11 probe | 210 | 69 (32.9%) | 47 (22.4%) | 28 (13.3%) | 2261 | 87.97% |
| cubit | 2026-11 native | 212 | 69 (32.5%) | 48 (22.6%) | 28 (13.2%) | - | - |
| scry | 2026-11 probe | 125 | 29 (23.2%) | 19 (15.2%) | 8 (6.4%) | 1089 | 87.88% |
| scry | 2026-11 native | 127 | 32 (25.2%) | 20 (15.7%) | 8 (6.3%) | - | - |
| five repos | 2026-11 probe | 761 | 192 (25.2%) | 136 (17.9%) | 90 (11.8%) | - | - |
| five repos | 2026-11 native | 765 | 197 (25.8%) | 140 (18.3%) | 92 (12.0%) | - | - |
| four trees | 2026-12 M6c | 2203 | 258 (11.7%) | 119 (5.4%) | 60 (2.7%) | - | - |

## Deep run against a local gate run (deep run / local)

| Repo | Functions | Not measured | Over cap 6 | Over cap 8 | Over cap 10 | Coverage |
| --- | --- | --- | --- | --- | --- | --- |
| go-tops | 1276 / 1276 | 1 / 1 | 133 / 133 | 39 / 39 | 0 / 0 | 94.02% / 94.02% |
| simplex | 190 / 190 | 0 / 0 | 46 / 46 | 35 / 35 | 30 / 30 | 88.07% / 88.07% |
| augur | 148 / 148 | 0 / 0 | 38 / 38 | 29 / 29 | 22 / 22 | 90.16% / 90.16% |
| vigil | 589 / 589 | 8 / 8 | 41 / 41 | 16 / 16 | 8 / 8 | 93.69% / 93.69% |
