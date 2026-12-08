#!/usr/bin/env python3
"""Merge uibench result files into a side-by-side Markdown report, one
column per framework that has results.

Each number is the median across runs. Usage: compare.py <results-dir>
"""
import glob
import json
import os
import statistics
import sys

# Column order; only frameworks with result files are shown.
FRAMEWORKS = ("immygo", "gio", "fyne", "gogui", "shirei", "gpui", "slint", "tauri", "electron")
NAMES = {"immygo": "ImmyGo", "gio": "Gio", "fyne": "Fyne", "gogui": "go-gui", "shirei": "Shirei", "gpui": "GPUI", "slint": "Slint", "tauri": "Tauri", "electron": "Electron"}
GO_APPS = ("immygo", "gio", "fyne", "gogui", "shirei")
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
    ("PSS at phase end (MB)", lambda p: p.get("pss_mb"), "{:.1f}", "lower"),
]
# Rows that still mean "lower is better" when almost nothing is drawn.
IDLE_JUDGED = {"CPU load (% of one core)", "RSS at phase end (MB)", "PSS at phase end (MB)"}


def load(directory):
    runs = {}
    for fw in FRAMEWORKS:
        files = sorted(glob.glob(os.path.join(directory, f"{fw}-[0-9]*.json")))
        if files:
            runs[fw] = [json.load(open(path)) for path in files]
    return runs


def med(values):
    values = [v for v in values if v is not None]
    return statistics.median(values) if values else None


def cell(value, fmt):
    return "n/a" if value is None else fmt.format(value)


def best(values, better):
    """The best framework's name, "~tie" when the runner-up is within 3%."""
    known = [(v, fw) for fw, v in values.items() if v is not None]
    if len(known) < 2:
        return ""
    known.sort(reverse=(better == "higher"))
    (v1, fw1), (v2, _) = known[0], known[1]
    hi = max(abs(v1), abs(v2))
    if v1 == v2 or (hi > 0 and abs(v1 - v2) / hi < 0.03):
        return "~tie"
    return NAMES[fw1]


def table(label_header, fws):
    return [
        "| " + " | ".join([label_header] + [NAMES[fw] for fw in fws] + ["Best"]) + " |",
        "|---|" + "---:|" * len(fws) + "---|",
    ]


def row(label, values, fmt, verdict):
    return "| " + " | ".join([label] + [cell(v, fmt) for v in values.values()] + [verdict]) + " |"


def main():
    directory = sys.argv[1] if len(sys.argv) > 1 else "results"
    runs = load(directory)
    if len(runs) < 2:
        sys.exit(f"need result files for at least two frameworks in {directory}/")
    fws = list(runs)
    out = ["# uibench: " + " vs ".join(NAMES[fw] for fw in fws), ""]

    meta_path = os.path.join(directory, "meta.json")
    meta = json.load(open(meta_path)) if os.path.exists(meta_path) else {}
    if meta.get("system"):
        s = meta["system"]
        out += [
            f"{s.get('cpu', '?')} | {s.get('kernel', '?')} | session: {s.get('session', '?')} | "
            f"{s.get('go', '?')} | rustc {s.get('rustc', '?')} | Node.js {s.get('node', '?')} | "
            + ", ".join(f"{len(runs[fw])} {NAMES[fw]} runs" for fw in fws)
            + " (medians shown)",
            "",
        ]

    out += ["## Whole app", ""] + table("Metric", fws)
    rows = [
        ("Startup to first frame (ms)", lambda r: r["startup_ms"], "{:.0f}"),
        ("Peak RSS (MB)", lambda r: r["peak_rss_mb"], "{:.1f}"),
        ("Processes", lambda r: r["phases"][0].get("processes", 1), "{:.0f}"),
    ]
    for label, get, fmt in rows:
        values = {fw: med([get(r) for r in runs[fw]]) for fw in fws}
        out.append(row(label, values, fmt, best(values, "lower") if label != "Processes" else ""))
    for label, key, fmt in (("Size on disk (MB)", "binary_mb", "{:.1f}"), ("Build time (s)", "build_seconds", "{:.0f}")):
        values = {fw: meta.get(fw, {}).get(key) for fw in fws}
        # Build times depend on what each toolchain had cached, and Electron
        # compiles nothing, so they get no verdict.
        out.append(row(label, values, fmt, best(values, "lower") if key == "binary_mb" else ""))
    out.append("")
    notes = []
    if "tauri" in fws:
        notes.append("Tauri's size leaves out WebKitGTK, which it loads from the system. "
                     "WebKitGTK rounds the page's clock to whole milliseconds, so Tauri's frame intervals are coarse.")
    if any(fw in fws for fw in ("tauri", "electron")):
        notes.append("Tauri and Electron run several processes; their CPU, RSS and PSS are summed over all of them. "
                     "Summed RSS counts shared libraries once per process; compare PSS.")
    notes.append("Build times depend on what each toolchain had cached, so they get no verdict.")
    out += [f"- {n}" for n in notes] + [""]

    names = [p["name"] for p in runs[fws[0]][0]["phases"]]
    for name in names:
        out += [f"## Scene: {name}", ""] + table("Metric", fws)
        for label, get, fmt, better in PHASE_ROWS:
            values = {}
            for fw in fws:
                per_run = []
                for r in runs[fw]:
                    phase = next((p for p in r["phases"] if p["name"] == name), None)
                    per_run.append(get(phase) if phase and phase["frames"] > 0 else None)
                values[fw] = med(per_run)
            # In the idle scene fewer frames is the goal, so FPS flips, and
            # the per-frame rows say nothing about which side is better: a
            # framework that draws one frame a second has a 1000 ms interval
            # and pays its whole wake-up cost in that one frame.
            verdict = best(values, better)
            if name == "idle":
                if label == "Frames per second":
                    verdict = best(values, "lower")
                elif label not in IDLE_JUDGED:
                    verdict = ""
            out.append(row(label, values, fmt, verdict))
        out.append("")

    go_fws = [fw for fw in fws if fw in GO_APPS and any(r.get("go_runtime") for r in runs[fw])]
    if go_fws:
        out += ["## Go runtime (the Go apps)", "", "| Metric | " + " | ".join(NAMES[fw] for fw in go_fws) + " |",
                "|---|" + "---:|" * len(go_fws)]
        for key in ("num_gc", "gc_pause_total_ms", "heap_alloc_mb", "total_alloc_mb"):
            cells = [med([r["go_runtime"][key] for r in runs[fw] if r.get("go_runtime")]) for fw in go_fws]
            out.append(f"| {key} | " + " | ".join(cell(v, "{:.1f}") for v in cells) + " |")
        out.append("")
    print("\n".join(out))


if __name__ == "__main__":
    main()
