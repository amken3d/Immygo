// uibench, Electron side: hosts the shared web front end (web/, copied from
// ../web-app by run.sh) and measures the whole process tree.
const { app, BrowserWindow, ipcMain, Menu } = require('electron');
const fs = require('fs');
const path = require('path');
const tree = require('./proctree');

const envNum = (key, d) => (process.env[key] && !Number.isNaN(Number(process.env[key])) ? Number(process.env[key]) : d);
const nowMs = () => performance.timeOrigin + performance.now();
const root = process.pid;

let startupMs = null;
let cpuStart = 0;
let peakRss = 0;
const phases = [];

function samplePeak() {
  peakRss = Math.max(peakRss, tree.rssMb(root));
}

ipcMain.handle('config', () => ({
  secs: envNum('BENCH_SECS', 12),
  warmup: envNum('BENCH_WARMUP', 2),
  manual: Boolean(process.env.BENCH_MANUAL),
}));

ipcMain.on('event', (_e, event, payload) => {
  switch (event) {
    case 'first_frame': {
      const t0 = process.env.BENCH_T0_NS;
      startupMs = t0 ? nowMs() - Number(BigInt(t0) / 1000n) / 1000 : performance.now();
      break;
    }
    case 'measure_start':
      cpuStart = tree.cpuMs(root);
      break;
    case 'phase_end': {
      const cpu = tree.cpuMs(root) - cpuStart;
      const rss = tree.rssMb(root);
      peakRss = Math.max(peakRss, rss);
      phases.push({
        ...payload,
        cpu_ms_total: cpu,
        cpu_ms_per_frame: cpu / Math.max(payload.frames, 1),
        cpu_pct: cpu / (Math.max(payload.seconds, 1e-9) * 10),
        rss_mb: rss,
        pss_mb: tree.pssMb(root),
        processes: tree.pids(root).length,
      });
      break;
    }
    case 'finished': {
      samplePeak();
      const out = JSON.stringify({ framework: 'electron', startup_ms: startupMs ?? 0, peak_rss_mb: peakRss, phases }, null, 2) + '\n';
      if (process.env.BENCH_OUT) fs.writeFileSync(process.env.BENCH_OUT, out);
      else process.stdout.write(out);
      app.exit(0);
      break;
    }
  }
});

app.whenReady().then(() => {
  Menu.setApplicationMenu(null);
  const win = new BrowserWindow({
    width: 1280,
    height: 800,
    title: 'uibench-electron',
    webPreferences: { preload: path.join(__dirname, 'preload.js'), backgroundThrottling: false },
  });
  win.loadFile(path.join(__dirname, 'web', 'index.html'));
  // The peak of the tree's summed RSS, sampled; each process's own peak
  // (VmHWM) cannot be summed, since the processes peak at different times.
  setInterval(samplePeak, 250);
});

app.on('window-all-closed', () => app.quit());
