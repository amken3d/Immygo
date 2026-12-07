//! CPU time and memory of a process and all its descendants, from /proc.
//! Tauri on Linux runs the app and WebKitGTK's web and network processes;
//! the benchmark counts them all. Same method as electron-app/proctree.js.

use std::fs;

fn read(path: &str) -> String {
    fs::read_to_string(path).unwrap_or_default()
}

/// Children are listed per thread, so every thread's list is read.
fn children(pid: u32) -> Vec<u32> {
    let Ok(tasks) = fs::read_dir(format!("/proc/{pid}/task")) else { return Vec::new() };
    let mut out = Vec::new();
    for t in tasks.flatten() {
        let tid = t.file_name().to_string_lossy().into_owned();
        out.extend(read(&format!("/proc/{pid}/task/{tid}/children")).split_whitespace().filter_map(|s| s.parse::<u32>().ok()));
    }
    out
}

pub fn pids(root: u32) -> Vec<u32> {
    let mut all = vec![root];
    let mut i = 0;
    while i < all.len() {
        let c = children(all[i]);
        all.extend(c);
        i += 1;
    }
    all
}

/// User and system CPU time of the tree so far, in milliseconds.
pub fn cpu_ms(root: u32) -> f64 {
    let hz = unsafe { libc::sysconf(libc::_SC_CLK_TCK) } as f64;
    let mut ticks = 0.0;
    for pid in pids(root) {
        let stat = read(&format!("/proc/{pid}/stat"));
        let Some(end) = stat.rfind(')') else { continue };
        let f: Vec<&str> = stat[end + 2..].split(' ').collect();
        if f.len() > 12 {
            ticks += f[11].parse::<f64>().unwrap_or(0.0) + f[12].parse::<f64>().unwrap_or(0.0);
        }
    }
    ticks * 1000.0 / hz
}

fn field_kb(text: &str, name: &str) -> f64 {
    for line in text.lines() {
        if let Some(rest) = line.strip_prefix(name).and_then(|r| r.strip_prefix(':')) {
            return rest.trim().trim_end_matches("kB").trim().parse().unwrap_or(0.0);
        }
    }
    0.0
}

/// Sum of the tree's resident sets.
pub fn rss_mb(root: u32) -> f64 {
    pids(root).iter().map(|p| field_kb(&read(&format!("/proc/{p}/status")), "VmRSS")).sum::<f64>() / 1024.0
}

/// Proportional set size: each shared page is shared out among the
/// processes that map it, so nothing is counted twice.
pub fn pss_mb(root: u32) -> f64 {
    pids(root).iter().map(|p| field_kb(&read(&format!("/proc/{p}/smaps_rollup")), "Pss")).sum::<f64>() / 1024.0
}
