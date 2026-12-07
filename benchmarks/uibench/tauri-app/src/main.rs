//! uibench, Tauri side: hosts the shared web front end (../web-app) in
//! WebKitGTK and measures the whole process tree. Mirrors electron-app/main.js.

mod proctree;

use std::sync::{Arc, Mutex};
use std::time::{Duration, SystemTime, UNIX_EPOCH};

use serde_json::{Value, json};

#[derive(Default)]
struct Bench {
    startup_ms: Option<f64>,
    cpu_start: f64,
    phases: Vec<Value>,
}

struct Shared {
    bench: Mutex<Bench>,
    peak_rss: Arc<Mutex<f64>>,
}

fn env_f64(key: &str, default: f64) -> f64 {
    std::env::var(key).ok().and_then(|v| v.parse().ok()).unwrap_or(default)
}

fn now_ms() -> f64 {
    SystemTime::now().duration_since(UNIX_EPOCH).unwrap().as_secs_f64() * 1000.0
}

fn root() -> u32 {
    std::process::id()
}

#[tauri::command]
fn config() -> Value {
    json!({
        "secs": env_f64("BENCH_SECS", 12.0),
        "warmup": env_f64("BENCH_WARMUP", 2.0),
        "manual": std::env::var("BENCH_MANUAL").is_ok(),
    })
}

#[tauri::command]
fn event(app: tauri::AppHandle, state: tauri::State<Shared>, event: String, payload: Option<Value>) {
    let mut b = state.bench.lock().unwrap();
    match event.as_str() {
        "first_frame" => {
            let t0 = std::env::var("BENCH_T0_NS").ok().and_then(|v| v.parse::<f64>().ok());
            b.startup_ms = Some(match t0 {
                Some(t0) => now_ms() - t0 / 1e6,
                None => 0.0,
            });
        }
        "measure_start" => b.cpu_start = proctree::cpu_ms(root()),
        "phase_end" => {
            let cpu = proctree::cpu_ms(root()) - b.cpu_start;
            let rss = proctree::rss_mb(root());
            let mut peak = state.peak_rss.lock().unwrap();
            *peak = peak.max(rss);
            let mut p = payload.unwrap_or_else(|| json!({}));
            let frames = p["frames"].as_f64().unwrap_or(0.0);
            let secs = p["seconds"].as_f64().unwrap_or(0.0);
            p["cpu_ms_total"] = json!(cpu);
            p["cpu_ms_per_frame"] = json!(cpu / frames.max(1.0));
            p["cpu_pct"] = json!(cpu / (secs.max(1e-9) * 10.0));
            p["rss_mb"] = json!(rss);
            p["pss_mb"] = json!(proctree::pss_mb(root()));
            p["processes"] = json!(proctree::pids(root()).len());
            b.phases.push(p);
        }
        "finished" => {
            let peak = state.peak_rss.lock().unwrap().max(proctree::rss_mb(root()));
            let out = serde_json::to_string_pretty(&json!({
                "framework": "tauri",
                "startup_ms": b.startup_ms.unwrap_or(0.0),
                "peak_rss_mb": peak,
                "phases": b.phases,
            }))
            .unwrap()
                + "\n";
            match std::env::var("BENCH_OUT") {
                Ok(path) => std::fs::write(path, out).expect("write BENCH_OUT"),
                Err(_) => print!("{out}"),
            }
            app.exit(0);
        }
        _ => {}
    }
}

fn main() {
    // The peak of the tree's summed RSS, sampled; each process's own peak
    // (VmHWM) cannot be summed, since the processes peak at different times.
    let peak = Arc::new(Mutex::new(0.0f64));
    let sampler = peak.clone();
    std::thread::spawn(move || loop {
        let rss = proctree::rss_mb(root());
        let mut p = sampler.lock().unwrap();
        *p = p.max(rss);
        drop(p);
        std::thread::sleep(Duration::from_millis(250));
    });
    tauri::Builder::default()
        .manage(Shared { bench: Mutex::new(Bench::default()), peak_rss: peak })
        .invoke_handler(tauri::generate_handler![config, event])
        .run(tauri::generate_context!())
        .expect("run Tauri");
}
