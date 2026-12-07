//! Telemetry shared in spirit with immygo-app/telemetry.go: identical
//! phases, identical metrics, identical JSON schema. The Slint app uses
//! this file too (slint-app/src/main.rs includes it by path).

use std::fmt::Write as _;
use std::time::{Duration, Instant, SystemTime, UNIX_EPOCH};

pub const PHASES: [&str; 4] = ["dashboard", "grid", "churn", "idle"];
pub const IDLE: usize = 3;

struct PhaseRec {
    name: &'static str,
    intervals_ms: Vec<f64>,
    wall: f64,
    cpu_ms: f64,
    rss_mb: f64,
    pss_mb: f64,
}

pub struct Telemetry {
    framework: &'static str,
    secs: Duration,
    warmup: Duration,
    pub phase: usize,
    phase_start: Instant,
    measuring: bool,
    measure_start: Instant,
    cpu_start: f64,
    last_frame: Option<Instant>,
    cur: Vec<f64>,
    done: Vec<PhaseRec>,
    startup_ms: Option<f64>,
    proc_start: Instant,
    pub finished: bool,
}

fn env_f64(key: &str, default: f64) -> f64 {
    std::env::var(key).ok().and_then(|v| v.parse().ok()).unwrap_or(default)
}

/// Process CPU time (user + system, all threads) in milliseconds.
fn cpu_ms() -> f64 {
    unsafe {
        let mut ru: libc::rusage = std::mem::zeroed();
        libc::getrusage(libc::RUSAGE_SELF, &mut ru);
        let tv = |t: libc::timeval| t.tv_sec as f64 * 1000.0 + t.tv_usec as f64 / 1000.0;
        tv(ru.ru_utime) + tv(ru.ru_stime)
    }
}

fn status_mb(field: &str) -> f64 {
    proc_mb("/proc/self/status", field)
}

/// Proportional set size: shared pages are shared out among the processes
/// that map them. The multi-process apps report the same.
fn pss_mb() -> f64 {
    proc_mb("/proc/self/smaps_rollup", "Pss")
}

fn proc_mb(path: &str, field: &str) -> f64 {
    let Ok(s) = std::fs::read_to_string(path) else { return 0.0 };
    for line in s.lines() {
        if let Some(rest) = line.strip_prefix(field).and_then(|r| r.strip_prefix(':')) {
            let kb: f64 = rest.trim().trim_end_matches("kB").trim().parse().unwrap_or(0.0);
            return kb / 1024.0;
        }
    }
    0.0
}

impl Telemetry {
    pub fn new() -> Self {
        Self::named("gpui")
    }

    /// A telemetry that writes `framework` in its JSON.
    pub fn named(framework: &'static str) -> Self {
        let now = Instant::now();
        Telemetry {
            framework,
            secs: Duration::from_secs_f64(env_f64("BENCH_SECS", 12.0)),
            warmup: Duration::from_secs_f64(env_f64("BENCH_WARMUP", 2.0)),
            phase: 0,
            phase_start: now,
            measuring: false,
            measure_start: now,
            cpu_start: 0.0,
            last_frame: None,
            cur: Vec::new(),
            done: Vec::new(),
            startup_ms: None,
            proc_start: now,
            finished: false,
        }
    }

    fn close_phase(&mut self, now: Instant) {
        if self.measuring {
            self.done.push(PhaseRec {
                name: PHASES[self.phase],
                intervals_ms: std::mem::take(&mut self.cur),
                wall: now.duration_since(self.measure_start).as_secs_f64(),
                cpu_ms: cpu_ms() - self.cpu_start,
                rss_mb: status_mb("VmRSS"),
                pss_mb: pss_mb(),
            });
        }
        self.measuring = false;
        self.last_frame = None;
        self.phase += 1;
        self.phase_start = now;
        if self.phase >= PHASES.len() {
            self.finished = true;
        }
    }

    /// Moves the phase clock forward. Safe to call from a timer as well as
    /// from render, so the idle phase ends even when no frames are drawn.
    pub fn advance(&mut self, now: Instant) {
        if self.finished {
            return;
        }
        let elapsed = now.duration_since(self.phase_start);
        if elapsed >= self.secs {
            self.close_phase(now);
            return;
        }
        if !self.measuring && elapsed >= self.warmup {
            self.measuring = true;
            self.measure_start = now;
            self.cpu_start = cpu_ms();
            self.last_frame = None;
        }
    }

    /// Records one frame. Call once per root render.
    pub fn frame(&mut self, now: Instant) {
        if self.startup_ms.is_none() {
            let t0 = std::env::var("BENCH_T0_NS").ok().and_then(|v| v.parse::<u128>().ok());
            self.startup_ms = Some(match t0 {
                Some(t0) => {
                    let n = SystemTime::now().duration_since(UNIX_EPOCH).unwrap().as_nanos();
                    n.saturating_sub(t0) as f64 / 1e6
                }
                None => now.duration_since(self.proc_start).as_secs_f64() * 1000.0,
            });
        }
        self.advance(now);
        if self.finished || !self.measuring {
            return;
        }
        if let Some(last) = self.last_frame {
            self.cur.push(now.duration_since(last).as_secs_f64() * 1000.0);
        }
        self.last_frame = Some(now);
    }

    pub fn seconds_in_phase(&self, now: Instant) -> u64 {
        now.duration_since(self.phase_start).as_secs()
    }

    pub fn write(&self) {
        let mut out = String::new();
        let _ = write!(
            out,
            "{{\n  \"framework\": \"{}\",\n  \"startup_ms\": {:.2},\n  \"peak_rss_mb\": {:.2},\n  \"phases\": [\n",
            self.framework,
            self.startup_ms.unwrap_or(0.0),
            status_mb("VmHWM")
        );
        for (i, p) in self.done.iter().enumerate() {
            let mut v = p.intervals_ms.clone();
            v.sort_by(|a, b| a.partial_cmp(b).unwrap());
            let pct = |q: f64| -> f64 {
                if v.is_empty() { 0.0 } else { v[((v.len() - 1) as f64 * q).round() as usize] }
            };
            let frames = v.len() + if v.is_empty() { 0 } else { 1 };
            let mean = if v.is_empty() { 0.0 } else { v.iter().sum::<f64>() / v.len() as f64 };
            let p50 = pct(0.5);
            let slow = v.iter().filter(|x| **x > 1.5 * p50).count();
            let _ = write!(
                out,
                "    {{\"name\": \"{}\", \"frames\": {}, \"seconds\": {:.3}, \"fps\": {:.2}, \
                 \"interval_ms\": {{\"mean\": {:.3}, \"p50\": {:.3}, \"p95\": {:.3}, \"p99\": {:.3}, \"max\": {:.3}}}, \
                 \"slow_frames\": {}, \"cpu_ms_total\": {:.1}, \"cpu_ms_per_frame\": {:.3}, \"cpu_pct\": {:.1}, \"rss_mb\": {:.1}, \"pss_mb\": {:.1}}}{}\n",
                p.name,
                frames,
                p.wall,
                frames as f64 / p.wall.max(1e-9),
                mean,
                p50,
                pct(0.95),
                pct(0.99),
                v.last().copied().unwrap_or(0.0),
                slow,
                p.cpu_ms,
                p.cpu_ms / (frames.max(1) as f64),
                p.cpu_ms / (p.wall.max(1e-9) * 10.0),
                p.rss_mb,
                p.pss_mb,
                if i + 1 < self.done.len() { "," } else { "" }
            );
        }
        out.push_str("  ]\n}\n");
        match std::env::var("BENCH_OUT") {
            Ok(path) => std::fs::write(path, out).expect("write BENCH_OUT"),
            Err(_) => print!("{out}"),
        }
    }
}
