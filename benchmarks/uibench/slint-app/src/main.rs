//! uibench, Slint side. Mirrors gpui-app/src/main.rs scene for scene, with
//! the same telemetry (gpui-app/src/telemetry.rs, included by path).

#[path = "../../gpui-app/src/telemetry.rs"]
#[allow(dead_code)] // Telemetry::new is the GPUI app's
mod telemetry;

use std::cell::RefCell;
use std::fmt::Write as _;
use std::rc::Rc;
use std::time::{Duration, Instant};

use slint::{Color, Model, ModelRc, RenderingState, SharedString, Timer, TimerMode, VecModel};
use telemetry::{IDLE, Telemetry};

slint::include_modules!();

const CHARTS: usize = 8;
const SAMPLES: usize = 600;
const READOUTS: usize = 16;
const ROWS: usize = 100_000;
const ROW_H: f32 = 36.0;
const SCROLL_WRAP: usize = 99_000;
const CHURN_CELLS: usize = 40 * 30;
const CHURN_PER_FRAME: usize = 120;
const PALETTE: [u32; 8] = [
    0x0078d4, 0x107c10, 0xd83b01, 0x5c2d91, 0x008272, 0xb4009e, 0x8e562e, 0x4a5459,
];

/// Deterministic synthetic signal in [-1, 1]; same formula as the Go app.
fn signal(i: usize, t: u64) -> f32 {
    let t = t as f64;
    ((t * 0.05 * (i as f64 + 1.0)).sin() * 0.6 + (t * 0.013 * (i as f64 + 3.0)).sin() * 0.4) as f32
}

fn cell(v: u16) -> Cell {
    Cell { text: v.to_string().into(), color: Color::from_argb_encoded(0xff00_0000 | PALETTE[(v % 8) as usize]) }
}

struct State {
    tel: Telemetry,
    manual: bool,
    tab: usize,
    tick: u64,
    charts: Vec<Vec<f32>>,
    head: usize,
    scroll_row: usize,
    cells: Vec<u16>,
    lcg: u32,
    idle_second: u64,
    paths: Rc<VecModel<SharedString>>,
    readouts: Rc<VecModel<SharedString>>,
    cell_model: Rc<VecModel<Cell>>,
}

impl State {
    fn phase(&self) -> usize {
        if self.manual { self.tab } else { self.tel.phase }
    }

    /// One step of the current scene, as in the GPUI app, then the
    /// properties the scene shows.
    fn step(&mut self, ui: &Bench, phase: usize) {
        self.tick += 1;
        match phase {
            0 => {
                for (i, c) in self.charts.iter_mut().enumerate() {
                    c[self.head] = signal(i, self.tick);
                }
                self.head = (self.head + 1) % SAMPLES;
                // Slint draws a dynamic line as a Path from SVG commands.
                for i in 0..CHARTS {
                    let mut s = String::with_capacity(SAMPLES * 12);
                    for k in 0..SAMPLES {
                        let v = self.charts[i][(self.head + k) % SAMPLES];
                        let _ = write!(s, "{}{} {:.2} ", if k == 0 { "M" } else { "L" }, k, 100.0 * (0.5 - 0.45 * v));
                    }
                    self.paths.set_row_data(i, s.into());
                }
                for k in 0..READOUTS {
                    let v = signal(k % CHARTS, self.tick + k as u64) * 1000.0;
                    self.readouts.set_row_data(k, format!("{v:.3}").into());
                }
            }
            1 => {
                self.scroll_row = (self.scroll_row + 2) % SCROLL_WRAP;
                ui.set_grid_y(-(self.scroll_row as f32) * ROW_H);
            }
            2 => {
                for _ in 0..CHURN_PER_FRAME {
                    self.lcg = self.lcg.wrapping_mul(1664525).wrapping_add(1013904223);
                    let ix = (self.lcg >> 8) as usize % self.cells.len();
                    let v = ((self.lcg >> 16) % 1000) as u16;
                    self.cells[ix] = v;
                    self.cell_model.set_row_data(ix, cell(v));
                }
            }
            _ => {}
        }
    }
}

fn main() {
    let ui = Bench::new().expect("create window");

    let rows: Vec<GridRow> = (0..ROWS)
        .map(|r| GridRow {
            c0: format!("{r}").into(),
            c1: format!("axis-{}", r % 7).into(),
            c2: format!("{:.3}", r as f64 * 0.125).into(),
            c3: format!("{:.2}", (r % 997) as f64 * 0.5).into(),
            c4: format!("{:.1} A", (r % 53) as f64 * 0.1).into(),
            c5: (if r % 5 == 0 { "FAULT" } else { "OK" }).into(),
        })
        .collect();
    ui.set_rows(ModelRc::new(VecModel::from(rows)));
    let cells: Vec<u16> = (0..CHURN_CELLS).map(|i| (i % 1000) as u16).collect();
    let cell_model = Rc::new(VecModel::from(cells.iter().map(|v| cell(*v)).collect::<Vec<_>>()));
    let paths = Rc::new(VecModel::from(vec![SharedString::default(); CHARTS]));
    let readouts = Rc::new(VecModel::from(vec![SharedString::default(); READOUTS]));
    ui.set_cells(cell_model.clone().into());
    ui.set_paths(paths.clone().into());
    ui.set_readouts(readouts.clone().into());

    let state = Rc::new(RefCell::new(State {
        tel: Telemetry::named("slint"),
        manual: std::env::var("BENCH_MANUAL").is_ok(),
        tab: 0,
        tick: 0,
        charts: vec![vec![0.0; SAMPLES]; CHARTS],
        head: 0,
        scroll_row: 0,
        cells,
        lcg: 12345,
        idle_second: 0,
        paths,
        readouts,
        cell_model,
    }));

    {
        let (st, weak) = (state.clone(), ui.as_weak());
        ui.on_tab(move |i| {
            let mut s = st.borrow_mut();
            s.tab = i as usize;
            if let Some(ui) = weak.upgrade() {
                ui.set_phase(i);
                ui.window().request_redraw();
            }
        });
    }

    // A frame is one render: it is recorded before rendering, and the next
    // step runs after it, which asks for another frame (GPUI's
    // request_animation_frame).
    {
        let (st, weak) = (state.clone(), ui.as_weak());
        ui.window()
            .set_rendering_notifier(move |rs, _| {
                let Some(ui) = weak.upgrade() else { return };
                let mut s = st.borrow_mut();
                match rs {
                    RenderingState::BeforeRendering if !s.manual => {
                        s.tel.frame(Instant::now());
                        if s.tel.finished {
                            s.tel.write();
                            std::process::exit(0);
                        }
                    }
                    RenderingState::AfterRendering => {
                        let phase = s.phase();
                        if ui.get_phase() as usize != phase {
                            ui.set_phase(phase as i32);
                        }
                        if phase != IDLE {
                            s.step(&ui, phase);
                            ui.window().request_redraw();
                        }
                    }
                    _ => {}
                }
            })
            .expect("rendering notifier");
    }

    // Timer: ends phases when no frames are drawn and ticks the idle clock.
    let timer = Timer::default();
    {
        let (st, weak) = (state.clone(), ui.as_weak());
        timer.start(TimerMode::Repeated, Duration::from_millis(100), move || {
            let Some(ui) = weak.upgrade() else { return };
            let mut s = st.borrow_mut();
            if s.manual {
                return;
            }
            let now = Instant::now();
            let before = s.tel.phase;
            s.tel.advance(now);
            if s.tel.finished {
                s.tel.write();
                std::process::exit(0);
            }
            if s.tel.phase != before {
                ui.set_phase(s.tel.phase as i32);
                ui.window().request_redraw();
            } else if s.tel.phase == IDLE {
                let sec = s.tel.seconds_in_phase(now);
                if sec != s.idle_second {
                    s.idle_second = sec;
                    ui.set_idle_second(sec as i32);
                }
            }
        });
    }

    ui.run().expect("run");
}
