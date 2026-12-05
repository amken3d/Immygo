#!/usr/bin/env python3
"""Merge uibench result files into a side-by-side Markdown report.

Each number is the median across runs. Usage: compare.py <results-dir>
"""
import glob
import json
import os
import statistics
import sys

FRAMEWORKS = ("immygo", "gpui")
PHASE_ROWS = [
    ("Frames per second", lambda p: p["fps"], "{:.1f}", "higher"),
    ("Frame interval p50 (ms)", lambda p: p["interval_ms"]["p50"], "{:.2f}", "lower"),
    ("Frame interval p95 (ms)", lambda p: p["interval_ms"]["p95"], "{:.2f}", "lower"),
    ("Frame interval p99 (ms)", lambda p: p["interval_ms"]["p99"], "{:.2f}", "lower"),
    ("Frame interval max (ms)", lambda p: p["interval_ms"]["max"], "{:.2f}", "lower"),
    ("Slow frames (>1.5x p50)", lambda p: p["slow_frames"], "{:.0f}", "lower"),
    ("CPU per frame (ms)", lambda p: p["cpu_ms_per_frame"], "{:.3f}", "lower"),
    ("CPU load (% of one core)", lambda p: p["cpu_pct"], "{:.1f}", "lower"),
    ("RSS at phase end (MB)", lambda p: p["rss_mb"], "{:.1f}", "lower"),
]
# Rows that still mean "lower is better" when almost nothing is drawn.
IDLE_JUDGED = {"CPU load (% of one core)", "RSS at phase end (MB)"}


def load(directory):
    runs = {fw: [] for fw in FRAMEWORKS}
    for fw in FRAMEWORKS:
        for path in sorted(glob.glob(os.path.join(directory, f"{fw}-*.json"))):
            with open(path) as f:
                runs[fw].append(json.load(f))
    return runs


def med(values):
    values = [v for v in values if v is not None]
    return statistics.median(values) if values else None


def cell(value, fmt):
    return "n/a" if value is None else fmt.format(value)


def winner(a, b, better):
    if a is None or b is None or a == b:
        return ""
    lo, hi = min(a, b), max(a, b)
    if hi > 0 and (hi - lo) / hi < 0.03:
        return "~tie"
    a_wins = a > b if better == "higher" else a < b
    return "ImmyGo" if a_wins else "GPUI"


def main():
    directory = sys.argv[1] if len(sys.argv) > 1 else "results"
    runs = load(directory)
    if not all(runs.values()):
        sys.exit(f"need result files for both frameworks in {directory}/")
    out = ["# uibench: ImmyGo vs GPUI", ""]

    meta_path = os.path.join(directory, "meta.json")
    meta = json.load(open(meta_path)) if os.path.exists(meta_path) else {}
    if meta.get("system"):
        s = meta["system"]
        out += [
            f"{s.get('cpu', '?')} | {s.get('kernel', '?')} | session: {s.get('session', '?')} | "
            f"{s.get('go', '?')} | rustc {s.get('rustc', '?')} | "
            f"{len(runs['immygo'])} ImmyGo runs, {len(runs['gpui'])} GPUI runs (medians shown)",
            "",
        ]

    out += ["## Whole process", "", "| Metric | ImmyGo | GPUI | Better |", "|---|---:|---:|---|"]
    rows = [
        ("Startup to first frame (ms)", lambda r: r["startup_ms"], "{:.0f}"),
        ("Peak RSS (MB)", lambda r: r["peak_rss_mb"], "{:.1f}"),
    ]
    for label, get, fmt in rows:
        a, b = (med([get(r) for r in runs[fw]]) for fw in FRAMEWORKS)
        out.append(f"| {label} | {cell(a, fmt)} | {cell(b, fmt)} | {winner(a, b, 'lower')} |")
    for label, key, fmt in (("Binary size (MB)", "binary_mb", "{:.1f}"), ("Build time (s)", "build_seconds", "{:.0f}")):
        a, b = (meta.get(fw, {}).get(key) for fw in FRAMEWORKS)
        out.append(f"| {label} | {cell(a, fmt)} | {cell(b, fmt)} | {winner(a, b, 'lower')} |")
    out.append("")

    names = [p["name"] for p in runs["immygo"][0]["phases"]]
    for name in names:
        out += [f"## Scene: {name}", "", "| Metric | ImmyGo | GPUI | Better |", "|---|---:|---:|---|"]
        for label, get, fmt, better in PHASE_ROWS:
            vals = []
            for fw in FRAMEWORKS:
                per_run = []
                for r in runs[fw]:
                    phase = next((p for p in r["phases"] if p["name"] == name), None)
                    per_run.append(get(phase) if phase and phase["frames"] > 0 else None)
                vals.append(med(per_run))
            a, b = vals
            # In the idle scene fewer frames is the goal, so FPS flips, and
            # the per-frame rows say nothing about which side is better: a
            # framework that draws one frame a second has a 1000 ms interval
            # and pays its whole wake-up cost in that one frame.
            verdict = winner(a, b, better)
            if name == "idle":
                if label == "Frames per second":
                    verdict = winner(a, b, "lower")
                elif label not in IDLE_JUDGED:
                    verdict = ""
            out.append(f"| {label} | {cell(a, fmt)} | {cell(b, fmt)} | {verdict} |")
        out.append("")

    gr = [r.get("go_runtime") for r in runs["immygo"] if r.get("go_runtime")]
    if gr:
        out += ["## Go runtime (ImmyGo only)", "", "| Metric | Median |", "|---|---:|"]
        for key in ("num_gc", "gc_pause_total_ms", "heap_alloc_mb", "total_alloc_mb"):
            out.append(f"| {key} | {med([g[key] for g in gr]):.1f} |")
        out.append("")
    print("\n".join(out))


if __name__ == "__main__":
    main()
