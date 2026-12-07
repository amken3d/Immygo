// uibench, web side: the front end of the Electron and Tauri apps. It mirrors
// gpui-app/src/main.rs scene for scene and telemetry.rs's phase clock; the
// host (Electron's main process or Tauri's Rust side) adds the CPU time and
// memory of the app's whole process tree and writes the JSON.
'use strict';

const PHASES = ['dashboard', 'grid', 'churn', 'idle'];
const IDLE = 3;
const CHARTS = 8, SAMPLES = 600, READOUTS = 16;
const ROWS = 100000, COLS = 6, ROW_H = 36, SCROLL_WRAP = 99000;
const CHURN_COLS = 40, CHURN_ROWS = 30, CHURN_PER_FRAME = 120;
const PALETTE = ['#0078d4', '#107c10', '#d83b01', '#5c2d91', '#008272', '#b4009e', '#8e562e', '#4a5459'];
const HEADERS = ['ID', 'Axis', 'Position', 'Velocity', 'Current', 'Status'];

// The host's interface: config() resolves to {secs, warmup, manual};
// send(event, payload) resolves once the host has handled the event.
const host = window.electronHost ?? (window.__TAURI__ && {
  config: () => window.__TAURI__.core.invoke('config'),
  send: (event, payload) => window.__TAURI__.core.invoke('event', { event, payload: payload ?? null }),
}) ?? { config: async () => ({ secs: 12, warmup: 2, manual: true }), send: async () => {} };

/** Deterministic synthetic signal in [-1, 1]; same formula as the Go and Rust apps. */
function signal(i, t) {
  return Math.fround(Math.sin(t * 0.05 * (i + 1)) * 0.6 + Math.sin(t * 0.013 * (i + 3)) * 0.4);
}

// Frame-interval statistics, computed as telemetry.rs computes them.
function summarize(name, v, wall) {
  v.sort((a, b) => a - b);
  const pct = (q) => (v.length ? v[Math.round((v.length - 1) * q)] : 0);
  const frames = v.length + (v.length ? 1 : 0);
  const mean = v.length ? v.reduce((s, x) => s + x, 0) / v.length : 0;
  const p50 = pct(0.5);
  return {
    name, frames, seconds: wall, fps: frames / Math.max(wall, 1e-9),
    interval_ms: { mean, p50, p95: pct(0.95), p99: pct(0.99), max: v.length ? v[v.length - 1] : 0 },
    slow_frames: v.filter((x) => x > 1.5 * p50).length,
  };
}

// The phase clock of telemetry.rs. Events go to the host in order.
class Telemetry {
  constructor(secs, warmup) {
    this.secs = secs * 1000;
    this.warmup = warmup * 1000;
    this.phase = 0;
    this.phaseStart = performance.now();
    this.measuring = false;
    this.measureStart = 0;
    this.lastFrame = null;
    this.cur = [];
    this.finished = false;
    this.started = false;
    this.queue = Promise.resolve();
  }
  send(event, payload) { this.queue = this.queue.then(() => host.send(event, payload)); }
  closePhase(now) {
    if (this.measuring) this.send('phase_end', summarize(PHASES[this.phase], this.cur, (now - this.measureStart) / 1000));
    this.measuring = false;
    this.lastFrame = null;
    this.cur = [];
    this.phase++;
    this.phaseStart = now;
    if (this.phase >= PHASES.length) {
      this.finished = true;
      this.send('finished');
    }
  }
  // Moves the phase clock forward; called by the timer as well as by
  // render, so the idle phase ends even when no frames are drawn.
  advance(now) {
    if (this.finished) return;
    const elapsed = now - this.phaseStart;
    if (elapsed >= this.secs) {
      this.closePhase(now);
      return;
    }
    if (!this.measuring && elapsed >= this.warmup) {
      this.measuring = true;
      this.measureStart = now;
      this.lastFrame = null;
      this.send('measure_start');
    }
  }
  // Records one frame. Called once per render.
  frame(now) {
    if (!this.started) {
      this.started = true;
      this.send('first_frame');
    }
    this.advance(now);
    if (this.finished || !this.measuring) return;
    if (this.lastFrame !== null) this.cur.push(now - this.lastFrame);
    this.lastFrame = now;
  }
  secondsInPhase(now) { return Math.floor((now - this.phaseStart) / 1000); }
}

const $ = (sel) => document.querySelector(sel);
const el = (tag, cls, text) => {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
};

let tel, manual = false, tab = 0, shown = -1, tick = 0, idleSecond = 0, pending = false;

// Dashboard: eight ring buffers drawn as stroked paths, sixteen readouts.
const charts = Array.from({ length: CHARTS }, () => new Float32Array(SAMPLES));
let head = 0;
const canvases = [], readouts = [];

// Grid: a virtualized list. Rows are recycled by index (row i always uses
// element i mod pool size), so scrolling two rows rewrites two rows.
let rows, gridBody, pool = [];
let scrollRow = 0;

// Churn: 1,200 cells; the 120 that change each frame are rewritten.
let cells, cellEls = [], lcg = 12345;

function buildDom() {
  PHASES.forEach((name, i) => {
    const b = el('button', '', name);
    b.onclick = () => { tab = i; request(); };
    $('#tabs').append(b);
  });

  const [c1, c2, r1, r2] = document.querySelectorAll('#dashboard .row');
  for (let i = 0; i < CHARTS; i++) {
    const card = el('div', 'card');
    const cv = el('canvas');
    card.append(el('div', 'label', `Channel ${i + 1}`), cv);
    (i < 4 ? c1 : c2).append(card);
    canvases.push(cv);
  }
  for (let k = 0; k < READOUTS; k++) {
    const card = el('div', 'card');
    const v = el('div', 'value');
    card.append(el('div', 'label', `R${String(k + 1).padStart(2, '0')}`), v);
    (k < 8 ? r1 : r2).append(card);
    readouts.push(v);
  }

  rows = Array.from({ length: ROWS }, (_, r) => [
    String(r), `axis-${r % 7}`, (r * 0.125).toFixed(3), ((r % 997) * 0.5).toFixed(2),
    `${((r % 53) * 0.1).toFixed(1)} A`, r % 5 === 0 ? 'FAULT' : 'OK',
  ]);
  for (const h of HEADERS) $('#grid .grid-head').append(el('div', '', h));
  gridBody = $('#grid .grid-body');
  $('#grid .grid-space').style.height = `${ROWS * ROW_H}px`;
  gridBody.addEventListener('scroll', () => drawGrid());

  cells = Uint16Array.from({ length: CHURN_COLS * CHURN_ROWS }, (_, i) => i % 1000);
  for (let r = 0; r < CHURN_ROWS; r++) {
    const row = el('div', 'churn-row');
    for (let c = 0; c < CHURN_COLS; c++) {
      const v = cells[r * CHURN_COLS + c];
      const cell = el('div', 'cell', String(v));
      cell.style.background = PALETTE[v % 8];
      row.append(cell);
      cellEls.push(cell);
    }
    $('#churn').append(row);
  }

  for (let i = 0; i < 12; i++) $('#idle').append(el('div', '', `Static status line ${i + 1}`));
  window.addEventListener('resize', () => { sizeCanvases(); pool.forEach((e) => e.remove()); pool = []; });
}

function sizeCanvases() {
  const dpr = window.devicePixelRatio || 1;
  for (const cv of canvases) {
    cv.width = Math.round(cv.clientWidth * dpr);
    cv.height = Math.round(cv.clientHeight * dpr);
  }
}

function step(phase) {
  tick++;
  if (phase === 0) {
    for (let i = 0; i < CHARTS; i++) charts[i][head] = signal(i, tick);
    head = (head + 1) % SAMPLES;
  } else if (phase === 1) {
    scrollRow = (scrollRow + 2) % SCROLL_WRAP;
    gridBody.scrollTop = scrollRow * ROW_H;
  } else if (phase === 2) {
    for (let n = 0; n < CHURN_PER_FRAME; n++) {
      lcg = (Math.imul(lcg, 1664525) + 1013904223) >>> 0;
      const ix = (lcg >>> 8) % cells.length;
      const v = (lcg >>> 16) % 1000;
      cells[ix] = v;
      cellEls[ix].textContent = String(v);
      cellEls[ix].style.background = PALETTE[v % 8];
    }
  }
}

function drawDashboard() {
  for (let i = 0; i < CHARTS; i++) {
    const cv = canvases[i], g = cv.getContext('2d'), w = cv.width, h = cv.height;
    const dpr = window.devicePixelRatio || 1;
    g.clearRect(0, 0, w, h);
    g.beginPath();
    for (let k = 0; k < SAMPLES; k++) {
      const v = charts[i][(head + k) % SAMPLES];
      const x = (w * k) / (SAMPLES - 1), y = h * (0.5 - 0.45 * v);
      if (k === 0) g.moveTo(x, y); else g.lineTo(x, y);
    }
    g.lineWidth = 1.5 * dpr;
    g.strokeStyle = PALETTE[i % 8];
    g.stroke();
  }
  for (let k = 0; k < READOUTS; k++) readouts[k].textContent = (signal(k % CHARTS, tick + k) * 1000).toFixed(3);
}

function drawGrid() {
  const height = gridBody.clientHeight;
  const need = Math.ceil(height / ROW_H) + 2;
  while (pool.length < need) {
    const r = el('div', 'grid-row');
    for (let c = 0; c < COLS; c++) r.append(el('div'));
    r.ix = -1;
    gridBody.append(r);
    pool.push(r);
  }
  const first = Math.floor(gridBody.scrollTop / ROW_H);
  for (let k = 0; k < need; k++) {
    const ix = first + k;
    const r = pool[ix % need];
    if (ix >= ROWS) { r.style.display = 'none'; r.ix = -1; continue; }
    if (r.ix === ix) continue;
    r.ix = ix;
    r.style.display = '';
    r.style.top = `${ix * ROW_H}px`;
    r.className = ix % 2 ? 'grid-row odd' : 'grid-row';
    for (let c = 0; c < COLS; c++) r.children[c].textContent = rows[ix][c];
  }
}

function show(phase) {
  if (phase === shown) return;
  shown = phase;
  document.querySelectorAll('.scene').forEach((s, i) => s.classList.toggle('on', i === phase));
  document.querySelectorAll('#tabs button').forEach((b, i) => b.classList.toggle('on', i === phase));
  if (phase === 0) sizeCanvases();
}

function request() {
  if (pending) return;
  pending = true;
  requestAnimationFrame(render);
}

function render() {
  pending = false;
  const now = performance.now();
  let phase;
  if (manual) {
    phase = tab;
  } else {
    tel.frame(now);
    if (tel.finished) return;
    phase = tel.phase;
  }
  show(phase);
  if (phase !== IDLE) {
    step(phase);
    request();
  }
  if (phase === 0) drawDashboard();
  else if (phase === 1) drawGrid();
  else if (phase === IDLE) $('#idle-seconds').textContent = `Seconds in phase: ${idleSecond}`;
}

async function main() {
  const cfg = await host.config();
  manual = cfg.manual;
  tel = new Telemetry(cfg.secs, cfg.warmup);
  buildDom();
  // The timer ends phases when no frames are drawn and ticks the idle clock.
  setInterval(() => {
    if (manual || tel.finished) return;
    const now = performance.now();
    const before = tel.phase;
    tel.advance(now);
    if (tel.finished) return;
    if (tel.phase !== before) {
      request();
    } else if (tel.phase === IDLE) {
      const s = tel.secondsInPhase(now);
      if (s !== idleSecond) {
        idleSecond = s;
        request();
      }
    }
  }, 100);
  request();
}

main();
