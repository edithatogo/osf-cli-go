#!/usr/bin/env bash
# Run upstream source mutation testing; Go fuzzing has a separate workflow.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root"
report_dir="${1:?usage: scripts/check-mutation.sh /absolute/report-directory}"
case "$report_dir" in
  /*) ;;
  *) echo 'Report directory must be an absolute path' >&2; exit 2 ;;
esac
mkdir -p "$report_dir"
gremlins_bin="${GREMLINS_BIN:-gremlins}"
version="$("$gremlins_bin" --version)"
case "$version" in
  'gremlins version 0.9.2 '*) ;;
  *) echo "Expected Gremlins 0.9.2; got $version" >&2; exit 2 ;;
esac
{
  git rev-parse HEAD
  git rev-parse 'HEAD^{tree}'
  git status --short
  go version
  printf '%s\n' "$version"
  sha256sum .gremlins.yaml internal/zenodoid/record.go internal/zenodoid/*test.go
} > "$report_dir/environment.txt"

# The overall wall clock is independent of per-mutant test/build bounds.
# No verdict cache is used: every admission run executes current-source tests.
timeout --signal=TERM --kill-after=15s 5m "$gremlins_bin" unleash \
  --config "$repo_root/.gremlins.yaml" \
  --output "$report_dir/mutation.json" ./internal/zenodoid \
  2>&1 | tee "$report_dir/mutation.log"

# Upstream intentionally returns zero when there are no mutants. A green
# repository gate must instead prove the configured package was exercised.
python3 - "$report_dir/mutation.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as stream:
    report = json.load(stream)
if report["schema_version"] != 1 or not report["baseline_verified"]:
    raise SystemExit("Mutation gate requires a verified baseline and schema version 1")
mutants = [mutant for source in report["files"] for mutant in source["mutations"]]
if not mutants:
    raise SystemExit("Mutation gate rejected an empty inventory")
if any(mutant["status"] != "KILLED" for mutant in mutants):
    raise SystemExit("Mutation gate requires every scoped mutant to be killed")
if any(mutant["package"] != "github.com/edithatogo/osf-cli-go/internal/zenodoid" for mutant in mutants):
    raise SystemExit("Mutation report contains an unexpected package")
if not (report["mutants_total"] == report["mutants_killed"] == report["verdict"]["tested"] == len(mutants)):
    raise SystemExit("Mutation inventory and verdict counts disagree")
if not report["verdict"]["pass"] or report["test_efficacy"] != 100 or report["mutations_coverage"] != 100:
    raise SystemExit("Mutation report did not meet the configured 100% thresholds")
print(f"Verified {len(mutants)} killed source mutants; no empty or incomplete success")
PY
