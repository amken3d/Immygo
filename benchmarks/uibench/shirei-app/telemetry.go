package main

// Telemetry copied from immygo-app/telemetry.go, with the framework name
// changed; shared in spirit with gpui-app/src/telemetry.rs: identical
// phases, identical metrics, identical JSON schema.

import (
	"encoding/json"
	"os"
	"runtime"
	"runtime/pprof"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const framework = "shirei"

var phases = []string{"dashboard", "grid", "churn", "idle"}

const idlePhase = 3

type intervalStats struct {
	Mean float64 `json:"mean"`
	P50  float64 `json:"p50"`
	P95  float64 `json:"p95"`
	P99  float64 `json:"p99"`
	Max  float64 `json:"max"`
}

type phaseOut struct {
	Name          string        `json:"name"`
	Frames        int           `json:"frames"`
	Seconds       float64       `json:"seconds"`
	FPS           float64       `json:"fps"`
	Interval      intervalStats `json:"interval_ms"`
	SlowFrames    int           `json:"slow_frames"`
	CPUMsTotal    float64       `json:"cpu_ms_total"`
	CPUMsPerFrame float64       `json:"cpu_ms_per_frame"`
	CPUPct        float64       `json:"cpu_pct"`
	RSSMb         float64       `json:"rss_mb"`
	PSSMb         float64       `json:"pss_mb"`
}

type report struct {
	Framework string             `json:"framework"`
	StartupMs float64            `json:"startup_ms"`
	PeakRSSMb float64            `json:"peak_rss_mb"`
	Phases    []phaseOut         `json:"phases"`
	GoRuntime map[string]float64 `json:"go_runtime"`
}

type telemetry struct {
	secs, warmup time.Duration
	phase        int
	phaseStart   time.Time
	measuring    bool
	measureStart time.Time
	cpuStart     float64
	lastFrame    time.Time
	cur          []float64
	done         []phaseOut
	startupMs    float64
	started      bool
	procStart    time.Time
	finished     bool
	cpuProfile   *os.File // open while a phase is being profiled
}

// secondsInPhase is the whole seconds since the current phase began.
func (t *telemetry) secondsInPhase(now time.Time) int {
	return int(now.Sub(t.phaseStart).Seconds())
}

// BENCH_PPROF=<prefix> writes <prefix>-<scene>.cpu for the measured part of
// each scene, and <prefix>-<scene>.allocs (cumulative since start; compare
// two with "go tool pprof -base") when the scene ends.
func (t *telemetry) startProfile() {
	prefix := os.Getenv("BENCH_PPROF")
	if prefix == "" {
		return
	}
	f, err := os.Create(prefix + "-" + phases[t.phase] + ".cpu")
	if err != nil {
		panic(err)
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		panic(err)
	}
	t.cpuProfile = f
}

func (t *telemetry) stopProfile() {
	if t.cpuProfile == nil {
		return
	}
	pprof.StopCPUProfile()
	t.cpuProfile.Close()
	t.cpuProfile = nil
	if f, err := os.Create(os.Getenv("BENCH_PPROF") + "-" + phases[t.phase] + ".allocs"); err == nil {
		pprof.Lookup("allocs").WriteTo(f, 0)
		f.Close()
	}
}

func envSecs(key string, def float64) time.Duration {
	if v, err := strconv.ParseFloat(os.Getenv(key), 64); err == nil {
		return time.Duration(v * float64(time.Second))
	}
	return time.Duration(def * float64(time.Second))
}

// cpuMs is process CPU time (user + system, all threads) in milliseconds.
func cpuMs() float64 {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	tv := func(t syscall.Timeval) float64 { return float64(t.Sec)*1000 + float64(t.Usec)/1000 }
	return tv(ru.Utime) + tv(ru.Stime)
}

func statusMb(field string) float64 { return procMb("/proc/self/status", field) }

// pssMb is the proportional set size: shared pages are shared out among
// the processes that map them. The multi-process apps report the same.
func pssMb() float64 { return procMb("/proc/self/smaps_rollup", "Pss") }

func procMb(path, field string) float64 {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(line, field+":"); ok {
			kb, _ := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), "kB")), 64)
			return kb / 1024
		}
	}
	return 0
}

func newTelemetry() *telemetry {
	now := time.Now()
	return &telemetry{
		secs:       envSecs("BENCH_SECS", 12),
		warmup:     envSecs("BENCH_WARMUP", 2),
		phaseStart: now,
		procStart:  now,
	}
}

func (t *telemetry) closePhase(now time.Time) {
	if t.measuring {
		v := append([]float64(nil), t.cur...)
		sort.Float64s(v)
		pct := func(q float64) float64 {
			if len(v) == 0 {
				return 0
			}
			return v[int(float64(len(v)-1)*q+0.5)]
		}
		frames := len(v)
		if frames > 0 {
			frames++
		}
		var sum float64
		for _, x := range v {
			sum += x
		}
		p50 := pct(0.5)
		slow := 0
		for _, x := range v {
			if x > 1.5*p50 {
				slow++
			}
		}
		wall := now.Sub(t.measureStart).Seconds()
		cpu := cpuMs() - t.cpuStart
		t.stopProfile() // after the CPU reading, so its cost is not counted
		out := phaseOut{
			Name: phases[t.phase], Frames: frames, Seconds: wall,
			FPS:        float64(frames) / max(wall, 1e-9),
			SlowFrames: slow, CPUMsTotal: cpu,
			CPUMsPerFrame: cpu / float64(max(frames, 1)),
			CPUPct:        cpu / (max(wall, 1e-9) * 10),
			RSSMb:         statusMb("VmRSS"),
			PSSMb:         pssMb(),
		}
		if len(v) > 0 {
			out.Interval = intervalStats{Mean: sum / float64(len(v)), P50: p50, P95: pct(0.95), P99: pct(0.99), Max: v[len(v)-1]}
		}
		t.done = append(t.done, out)
		t.cur = t.cur[:0]
	}
	t.measuring = false
	t.lastFrame = time.Time{}
	t.phase++
	t.phaseStart = now
	if t.phase >= len(phases) {
		t.finished = true
	}
}

func (t *telemetry) advance(now time.Time) {
	if t.finished {
		return
	}
	elapsed := now.Sub(t.phaseStart)
	if elapsed >= t.secs {
		t.closePhase(now)
		return
	}
	if !t.measuring && elapsed >= t.warmup {
		t.measuring = true
		t.measureStart = now
		t.cpuStart = cpuMs()
		t.lastFrame = time.Time{}
		t.startProfile()
	}
}

// frame records one frame. Called once per root build.
func (t *telemetry) frame(now time.Time) {
	if !t.started {
		t.started = true
		if t0, err := strconv.ParseInt(os.Getenv("BENCH_T0_NS"), 10, 64); err == nil {
			t.startupMs = float64(now.UnixNano()-t0) / 1e6
		} else {
			t.startupMs = now.Sub(t.procStart).Seconds() * 1000
		}
	}
	t.advance(now)
	if t.finished || !t.measuring {
		return
	}
	if !t.lastFrame.IsZero() {
		t.cur = append(t.cur, now.Sub(t.lastFrame).Seconds()*1000)
	}
	t.lastFrame = now
}

func (t *telemetry) write() {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	r := report{
		Framework: framework, StartupMs: t.startupMs, PeakRSSMb: statusMb("VmHWM"), Phases: t.done,
		GoRuntime: map[string]float64{
			"num_gc":            float64(ms.NumGC),
			"gc_pause_total_ms": float64(ms.PauseTotalNs) / 1e6,
			"heap_alloc_mb":     float64(ms.HeapAlloc) / (1 << 20),
			"total_alloc_mb":    float64(ms.TotalAlloc) / (1 << 20),
		},
	}
	b, _ := json.MarshalIndent(r, "", "  ")
	b = append(b, '\n')
	if p := os.Getenv("BENCH_OUT"); p != "" {
		if err := os.WriteFile(p, b, 0o644); err != nil {
			panic(err)
		}
		return
	}
	os.Stdout.Write(b)
}
