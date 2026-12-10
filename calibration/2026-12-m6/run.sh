#!/bin/sh
# Reproduces the 2026-12 (M6c) calibration record.
#
# For each of the four trees at its M6c pin it downloads the go-tops-deep
# artifact of the dispatched deep run at that commit (the gate's own report and
# coverage profile, linux/amd64), reads the baseline committed at the pin, and
# runs the gate's tests, coverage and CRAP layers here as a cross-check. Then it
# writes results.json and tables.md (default: next to this script; or into the
# directory given as the first argument). LOCAL=0 skips the local gate runs, and
# with them the last table.
#
# Needs git, go, gh (signed in: GitHub serves run artifacts only to a signed-in
# caller) and network access to github.com. GitHub keeps the artifacts until
# 2027-03-05; results.json holds what was read from them. ARTIFACTS=<dir> reads
# artifacts already downloaded, <dir>/<repo>/ holding each. It uses the local
# toolchain only (GOTOOLCHAIN=local), keeps Go's caches inside the temporary
# directory, writes to no repository and removes the temporary directory on exit.
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)
OUT=${1:-$HERE}
LOCAL=${LOCAL:-1}
# name : commit : go-tops-deep run on the default branch at that commit
TREES="
go-tops:9ae2824f9303df491a7e66b79aa4aeee3988fd93:47536652981
simplex:831902ba776e0b39ef458e0dc661eaa3cf4962f8:47543235828
augur:9f2933b0a65da88fa611d39ae6b5758810bfd2d4:47556011782
vigil:1d75d3ea6e2e901dcd56ae6aef48a74d72599480:47576249654
"

W=$(mktemp -d)
# Go makes its module cache read-only; make it writable so the cleanup works.
trap 'chmod -R u+w "$W" 2>/dev/null; rm -rf "$W"' EXIT
mkdir -p "$W/gotmp"
export GOMODCACHE="$W/gomod" GOCACHE="$W/gocache" GOTMPDIR="$W/gotmp" GOTOOLCHAIN=local

: >"$W/repos.txt"
for entry in $TREES; do
	name=${entry%%:*}
	rest=${entry#*:}
	sha=${rest%:*}
	run=${rest#*:}
	mkdir -p "$W/$name"
	if [ -n "${ARTIFACTS:-}" ]; then
		cp -R "$ARTIFACTS/$name" "$W/$name/deep"
	else
		gh run download "$run" -R "Hedronite/$name" -n go-tops-deep -D "$W/$name/deep"
	fi
	cp "$W/$name/deep/report.json" "$W/$name/deep/cover.out" "$W/$name/"
	git init -q "$W/$name/src"
	git -C "$W/$name/src" fetch -q "https://github.com/Hedronite/$name.git" "$sha"
	git -C "$W/$name/src" checkout -q --detach FETCH_HEAD
	if [ "$(git -C "$W/$name/src" rev-parse HEAD)" != "$sha" ]; then
		echo "run.sh: $name is not at $sha" >&2
		exit 1
	fi
	git -C "$W/$name/src" show "HEAD:.go-tops/baseline.json" >"$W/$name/baseline.json"
	if [ "$LOCAL" = 1 ]; then
		# --only narrows the run to the CRAP layer and what it needs; a narrowed
		# run is refused when CI is set. The gate's own diff base is the commit
		# itself, so nothing of the tree counts as changed.
		git -C "$W/$name/src" update-ref refs/remotes/origin/main HEAD
		if [ "$name" = go-tops ]; then
			(cd "$W/$name/src" && CI= go run ./cmd/gotops gate --only crap >"$W/$name/local.log" 2>&1 || true)
		else
			(cd "$W/$name/src" && CI= go tool -modfile=tools/go.mod gotops gate --only crap >"$W/$name/local.log" 2>&1 || true)
		fi
		if ! cp "$W/$name/src/.go-tops/report.json" "$W/$name/local.json"; then
			echo "run.sh: the local gate wrote no report for $name. Last lines:" >&2
			tail -n 20 "$W/$name/local.log" >&2
			exit 1
		fi
	fi
	echo "$name $sha $run" >>"$W/repos.txt"
	echo "$name ok"
done

mkdir -p "$OUT"
(cd "$ROOT" && CALIBRATION_WORK="$W" CALIBRATION_OUT="$OUT" CALIBRATION_OLD="$HERE/.." \
	go test -tags calibration -count=1 -run '^TestCalibrate$' ./calibration/2026-12-m6/)
echo "wrote $OUT/results.json and $OUT/tables.md"
