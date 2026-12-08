#!/usr/bin/env bash
# Builds the apps, runs each one RUNS times (taking turns), and writes
# results/report.md. The ImmyGo app is built against this checkout of the
# repository, so to measure another revision, check that revision out.
# Close other GPU-heavy apps first and stay on AC power.
#
#   RUNS=3 BENCH_SECS=12 BENCH_WARMUP=2 ./run.sh
#   FRAMEWORKS="immygo gio" ./run.sh     # a subset
#   ./run.sh --skip-build                # reuse bin/
#
# Needs Go (and, for fyne, the OpenGL and X11 headers); Rust (rustup installs the pinned toolchain) for gpui, tauri and
# slint; Node.js for electron; WebKitGTK 4.1 and GTK 3 for tauri.
set -euo pipefail
cd "$(dirname "$0")"

RUNS="${RUNS:-3}"
FRAMEWORKS="${FRAMEWORKS:-immygo gio fyne gogui shirei gpui electron tauri slint}"
export BENCH_SECS="${BENCH_SECS:-12}"
export BENCH_WARMUP="${BENCH_WARMUP:-2}"
mkdir -p bin results
now_s() { date +%s.%N; }
# num evaluates an expression with bc and prints it as a JSON-safe number.
# bc alone prints values below 1 without the leading zero (".734").
num() { LC_ALL=C printf '%.2f' "$(echo "$1" | bc -l)"; }

# build_<fw> builds one app into bin/uibench-<fw> and prints the size, in
# bytes, of what would ship: the binary, or Electron's whole app directory.
build_go() { # framework: builds <framework>-app
  (cd "$1-app" && go build -trimpath -ldflags="-s -w" -o "../bin/uibench-$1" .) >&2
  stat -c %s "bin/uibench-$1"
}
build_immygo() { build_go immygo; }
build_gio() { build_go gio; }
build_fyne() { build_go fyne; }
build_gogui() { build_go gogui; }
build_shirei() { build_go shirei; }
build_cargo() { # dir binary
  (cd "$1" && cargo build --release && cp "target/release/$2" "../bin/$2" && strip "../bin/$2") >&2
  stat -c %s "bin/$2"
}
build_gpui() { build_cargo gpui-app uibench-gpui; }
build_tauri() { build_cargo tauri-app uibench-tauri; }
build_slint() { build_cargo slint-app uibench-slint; }
build_electron() {
  (
    cd electron-app
    npm ci --no-audit --no-fund
    node node_modules/electron/install.js # fetches Electron itself if npm skipped it
    rm -rf web && cp -r ../web-app web
    npx @electron/packager . uibench-electron --platform=linux --arch=x64 --out=out --overwrite --quiet
  ) >&2
  ln -sfn ../electron-app/out/uibench-electron-linux-x64/uibench-electron bin/uibench-electron
  du -sb electron-app/out/uibench-electron-linux-x64 | cut -f1
}

if [[ "${1:-}" != "--skip-build" ]]; then
  for fw in $FRAMEWORKS; do
    echo "== building $fw (a first Rust build takes a while)"
    t0=$(now_s)
    bytes=$("build_$fw")
    printf '{"build_seconds": %s, "binary_mb": %s}\n' "$(num "$(now_s) - $t0")" "$(num "$bytes/1048576")" > "results/build-$fw.json"
  done
  python3 - "$FRAMEWORKS" <<'PY'
import json, os, platform, subprocess, sys
def out(cmd, cwd=None):
    try:
        return subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, check=True).stdout.strip()
    except Exception:
        return "?"
meta = {fw: json.load(open(f"results/build-{fw}.json")) for fw in sys.argv[1].split()}
cpu = next((l.split(":", 1)[1].strip() for l in open("/proc/cpuinfo") if l.startswith("model name")), "?")
meta["system"] = {
    "kernel": f"{platform.system()} {platform.release()}",
    "cpu": cpu,
    "session": os.environ.get("XDG_SESSION_TYPE", "unknown"),
    "go": out(["go", "env", "GOVERSION"]),
    "rustc": (out(["rustc", "--version"], cwd="gpui-app").split() + ["?", "?"])[1],
    "node": out(["node", "--version"]),
    "bench_secs": float(os.environ["BENCH_SECS"]), "warmup_secs": float(os.environ["BENCH_WARMUP"]),
    "runs": int(os.environ.get("RUNS", "3")),
}
json.dump(meta, open("results/meta.json", "w"), indent=2)
PY
  rm -f results/build-*.json
  echo "   (build times are only comparable when all caches were cold or all warm)"
else
  # meta.json is only written by a build, so with --skip-build the report
  # repeats the last build's times, sizes and settings.
  if [[ -f results/meta.json ]]; then
    echo "== --skip-build: build time, binary size and system info come from the last build ($(date -r results/meta.json '+%F %T'))"
  else
    echo "== --skip-build: no results/meta.json; build time, binary size and system info will be missing"
  fi
fi

for fw in $FRAMEWORKS; do rm -f results/"$fw"-[0-9]*.json; done
for i in $(seq 1 "$RUNS"); do
  for fw in $FRAMEWORKS; do
    echo "== run $i/$RUNS: $fw"
    BENCH_OUT="results/${fw}-${i}.json" BENCH_T0_NS="$(date +%s%N)" "./bin/uibench-${fw}" >/dev/null 2>results/"${fw}-${i}.log" ||
      { echo "   $fw failed; see results/${fw}-${i}.log"; exit 1; }
    sleep 2
  done
done

python3 compare.py results | tee results/report.md
