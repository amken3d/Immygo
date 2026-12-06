#!/usr/bin/env bash
# Builds both apps, runs each one RUNS times (alternating), and writes
# results/report.md. The ImmyGo app is built against this checkout of the
# repository, so to measure another revision, check that revision out. Close other GPU-heavy apps first and stay on AC power.
#
#   RUNS=3 BENCH_SECS=12 BENCH_WARMUP=2 ./run.sh
#   ./run.sh --skip-build      # reuse bin/
set -euo pipefail
cd "$(dirname "$0")"

RUNS="${RUNS:-3}"
export BENCH_SECS="${BENCH_SECS:-12}"
export BENCH_WARMUP="${BENCH_WARMUP:-2}"
mkdir -p bin results
now_s() { date +%s.%N; }
# num evaluates an expression with bc and prints it as a JSON-safe number.
# bc alone prints values below 1 without the leading zero (".734").
num() { LC_ALL=C printf '%.2f' "$(echo "$1" | bc -l)"; }

if [[ "${1:-}" != "--skip-build" ]]; then
  echo "== building ImmyGo app"
  pushd immygo-app >/dev/null
  t0=$(now_s)
  go build -trimpath -ldflags="-s -w" -o ../bin/uibench-immygo .
  go_build=$(num "$(now_s) - $t0")
  popd >/dev/null

  echo "== building GPUI app (first build takes a while)"
  pushd gpui-app >/dev/null
  t0=$(now_s)
  cargo build --release
  rs_build=$(num "$(now_s) - $t0")
  cp target/release/uibench-gpui ../bin/uibench-gpui
  strip ../bin/uibench-gpui || true
  popd >/dev/null

  cat > results/meta.json <<JSON
{
  "immygo": {"build_seconds": ${go_build}, "binary_mb": $(num "$(stat -c %s bin/uibench-immygo)/1048576")},
  "gpui":   {"build_seconds": ${rs_build}, "binary_mb": $(num "$(stat -c %s bin/uibench-gpui)/1048576")},
  "system": {
    "kernel": "$(uname -sr)",
    "cpu": "$(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | xargs)",
    "session": "${XDG_SESSION_TYPE:-unknown}",
    "go": "$(go version | awk '{print $3}')",
    "rustc": "$(cd gpui-app && rustc --version | awk '{print $2}')",
    "bench_secs": ${BENCH_SECS}, "warmup_secs": ${BENCH_WARMUP}, "runs": ${RUNS}
  }
}
JSON
  echo "   (build times are only comparable when both caches were cold or both warm)"
else
  # meta.json is only written by a build, so with --skip-build the report
  # repeats the last build's times, sizes and settings.
  if [[ -f results/meta.json ]]; then
    echo "== --skip-build: build time, binary size and system info come from the last build ($(date -r results/meta.json '+%F %T'))"
  else
    echo "== --skip-build: no results/meta.json; build time, binary size and system info will be missing"
  fi
fi

rm -f results/immygo-*.json results/gpui-*.json
for i in $(seq 1 "$RUNS"); do
  for fw in immygo gpui; do
    echo "== run $i/$RUNS: $fw"
    BENCH_OUT="results/${fw}-${i}.json" BENCH_T0_NS="$(date +%s%N)" "./bin/uibench-${fw}"
    sleep 2
  done
done

python3 compare.py results | tee results/report.md
