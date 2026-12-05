//! uibench — GPUI side. Mirrors immygo-app/main.go scene for scene.

mod telemetry;

use std::ops::Range;
use std::rc::Rc;
use std::time::{Duration, Instant};

use gpui::{
    App, Bounds, Context, PathBuilder, ScrollStrategy, SharedString, UniformListScrollHandle,
    Window, WindowBounds, WindowOptions, canvas, div, point, prelude::*, px, rgb, size,
    uniform_list,
};
use gpui_platform::application;
use telemetry::{IDLE, PHASES, Telemetry};

const CHARTS: usize = 8;
const SAMPLES: usize = 600;
const READOUTS: usize = 16;
const ROWS: usize = 100_000;
const COLS: usize = 6;
const SCROLL_WRAP: usize = 99_000;
const CHURN_COLS: usize = 40;
const CHURN_ROWS: usize = 30;
const CHURN_PER_FRAME: usize = 120;
const PALETTE: [u32; 8] = [
    0x0078d4, 0x107c10, 0xd83b01, 0x5c2d91, 0x008272, 0xb4009e, 0x8e562e, 0x4a5459,
];
const HEADERS: [&str; COLS] = ["ID", "Axis", "Position", "Velocity", "Current", "Status"];

/// Deterministic synthetic signal in [-1, 1]; same formula as the Go app.
fn signal(i: usize, t: u64) -> f32 {
    let t = t as f64;
    ((t * 0.05 * (i as f64 + 1.0)).sin() * 0.6 + (t * 0.013 * (i as f64 + 3.0)).sin() * 0.4) as f32
}

struct Bench {
    tel: Telemetry,
    manual: bool,
    tab: usize,
    tick: u64,
    charts: Vec<Vec<f32>>, // ring buffers, oldest first after rotation
    head: usize,
    rows: Rc<Vec<[SharedString; COLS]>>,
    scroll: UniformListScrollHandle,
    scroll_row: usize,
    cells: Vec<u16>,
    lcg: u32,
    idle_second: u64,
}

impl Bench {
    fn new(cx: &mut Context<Self>) -> Self {
        let rows: Vec<[SharedString; COLS]> = (0..ROWS)
            .map(|r| {
                [
                    format!("{r}").into(),
                    format!("axis-{}", r % 7).into(),
                    format!("{:.3}", r as f64 * 0.125).into(),
                    format!("{:.2}", (r % 997) as f64 * 0.5).into(),
                    format!("{:.1} A", (r % 53) as f64 * 0.1).into(),
                    (if r % 5 == 0 { "FAULT" } else { "OK" }).into(),
                ]
            })
            .collect();
        let manual = std::env::var("BENCH_MANUAL").is_ok();

        // Timer: ends phases when no frames are drawn and ticks the idle clock.
        cx.spawn(async move |this, cx| {
            loop {
                cx.background_executor().timer(Duration::from_millis(100)).await;
                let alive = this.update(cx, |this, cx| {
                    if this.manual {
                        return;
                    }
                    let now = Instant::now();
                    let before = this.tel.phase;
                    this.tel.advance(now);
                    if this.tel.finished {
                        this.tel.write();
                        std::process::exit(0);
                    }
                    if this.tel.phase != before {
                        cx.notify();
                    } else if this.tel.phase == IDLE {
                        let s = this.tel.seconds_in_phase(now);
                        if s != this.idle_second {
                            this.idle_second = s;
                            cx.notify();
                        }
                    }
                });
                if alive.is_err() {
                    break;
                }
            }
        })
        .detach();

        Bench {
            tel: Telemetry::new(),
            manual,
            tab: 0,
            tick: 0,
            charts: vec![vec![0.0; SAMPLES]; CHARTS],
            head: 0,
            rows: Rc::new(rows),
            scroll: UniformListScrollHandle::new(),
            scroll_row: 0,
            cells: (0..CHURN_COLS * CHURN_ROWS).map(|i| (i % 1000) as u16).collect(),
            lcg: 12345,
            idle_second: 0,
        }
    }

    fn step(&mut self, phase: usize) {
        self.tick += 1;
        match phase {
            0 => {
                for (i, c) in self.charts.iter_mut().enumerate() {
                    c[self.head] = signal(i, self.tick);
                }
                self.head = (self.head + 1) % SAMPLES;
            }
            1 => {
                self.scroll_row = (self.scroll_row + 2) % SCROLL_WRAP;
                self.scroll.scroll_to_item_strict(self.scroll_row, ScrollStrategy::Top);
            }
            2 => {
                for _ in 0..CHURN_PER_FRAME {
                    self.lcg = self.lcg.wrapping_mul(1664525).wrapping_add(1013904223);
                    let ix = (self.lcg >> 8) as usize % self.cells.len();
                    self.cells[ix] = ((self.lcg >> 16) % 1000) as u16;
                }
            }
            _ => {}
        }
    }

    fn dashboard(&self) -> impl IntoElement {
        let chart = |i: usize| {
            // Unroll the ring buffer so the newest sample is on the right.
            let mut data = Vec::with_capacity(SAMPLES);
            data.extend_from_slice(&self.charts[i][self.head..]);
            data.extend_from_slice(&self.charts[i][..self.head]);
            div()
                .flex_1()
                .flex()
                .flex_col()
                .gap_1()
                .p_3()
                .rounded_md()
                .border_1()
                .border_color(rgb(0xe0e0e0))
                .bg(rgb(0xffffff))
                .child(div().text_xs().child(format!("Channel {}", i + 1)))
                .child(
                    canvas(
                        |_, _, _| {},
                        move |bounds, _, window, _| {
                            let mut b = PathBuilder::stroke(px(1.5));
                            let n = (data.len() - 1) as f32;
                            for (k, v) in data.iter().enumerate() {
                                let p = point(
                                    bounds.origin.x + bounds.size.width * (k as f32 / n),
                                    bounds.origin.y + bounds.size.height * (0.5 - 0.45 * v),
                                );
                                if k == 0 { b.move_to(p) } else { b.line_to(p) }
                            }
                            if let Ok(path) = b.build() {
                                window.paint_path(path, rgb(PALETTE[i % 8]));
                            }
                        },
                    )
                    .w_full()
                    .h(px(150.)),
                )
        };
        let readout = |k: usize| {
            div()
                .flex_1()
                .flex()
                .flex_col()
                .p_3()
                .rounded_md()
                .border_1()
                .border_color(rgb(0xe0e0e0))
                .bg(rgb(0xffffff))
                .child(div().text_xs().child(format!("R{:02}", k + 1)))
                .child(div().text_lg().child(format!(
                    "{:.3}",
                    signal(k % CHARTS, self.tick + k as u64) * 1000.0
                )))
        };
        div()
            .flex()
            .flex_col()
            .gap_3()
            .p_3()
            .child(div().flex().gap_3().children((0..4).map(chart)))
            .child(div().flex().gap_3().children((4..8).map(chart)))
            .child(div().flex().gap_3().children((0..8).map(readout)))
            .child(div().flex().gap_3().children((8..READOUTS).map(readout)))
    }

    fn grid(&self, cx: &mut Context<Self>) -> impl IntoElement {
        div()
            .flex()
            .flex_col()
            .size_full()
            .child(
                div()
                    .flex()
                    .h(px(40.))
                    .items_center()
                    .bg(rgb(0xf0f0f0))
                    .border_b_1()
                    .border_color(rgb(0xc0c0c0))
                    .font_weight(gpui::FontWeight::SEMIBOLD)
                    .children(HEADERS.iter().map(|h| div().flex_1().px_2().child(*h))),
            )
            .child(
                uniform_list(
                    "rows",
                    ROWS,
                    cx.processor(|this, range: Range<usize>, _window, _cx| {
                        range
                            .map(|ix| {
                                let row = &this.rows[ix];
                                div()
                                    .id(ix)
                                    .flex()
                                    .h(px(36.))
                                    .w_full()
                                    .items_center()
                                    .border_b_1()
                                    .border_color(rgb(0xe8e8e8))
                                    .when(ix % 2 == 1, |d| d.bg(rgb(0xf7f7f7)))
                                    .hover(|s| s.bg(rgb(0xe5f1fb)))
                                    .children(
                                        row.iter().map(|c| div().flex_1().px_2().child(c.clone())),
                                    )
                            })
                            .collect::<Vec<_>>()
                    }),
                )
                .track_scroll(&self.scroll)
                .flex_1(),
            )
    }

    fn churn(&self) -> impl IntoElement {
        div().flex().flex_col().gap(px(2.)).p_3().children((0..CHURN_ROWS).map(|r| {
            div().flex().gap(px(2.)).children((0..CHURN_COLS).map(move |c| {
                let v = self.cells[r * CHURN_COLS + c];
                div()
                    .w(px(28.))
                    .h(px(18.))
                    .bg(rgb(PALETTE[(v % 8) as usize]))
                    .text_color(rgb(0xffffff))
                    .text_size(px(11.))
                    .child(v.to_string())
            }))
        }))
    }

    fn idle(&self) -> impl IntoElement {
        div()
            .flex()
            .flex_col()
            .gap_3()
            .p_3()
            .child(div().text_xl().child("Idle"))
            .child(format!("Seconds in phase: {}", self.idle_second))
            .children((0..12).map(|i| format!("Static status line {}", i + 1)))
    }
}

impl Render for Bench {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let now = Instant::now();
        let phase = if self.manual {
            self.tab
        } else {
            self.tel.frame(now);
            if self.tel.finished {
                self.tel.write();
                std::process::exit(0);
            }
            self.tel.phase
        };
        if phase != IDLE {
            self.step(phase);
            window.request_animation_frame();
        }

        let tabs = div()
            .flex()
            .gap_1()
            .px_3()
            .h(px(40.))
            .items_center()
            .border_b_1()
            .border_color(rgb(0xd0d0d0))
            .children(PHASES.iter().enumerate().map(|(i, name)| {
                div()
                    .id(i)
                    .px_3()
                    .py_1()
                    .rounded_md()
                    .cursor_pointer()
                    .when(i == phase, |d| d.bg(rgb(0x0078d4)).text_color(rgb(0xffffff)))
                    .on_click(cx.listener(move |this, _, _, cx| {
                        this.tab = i;
                        cx.notify();
                    }))
                    .child(*name)
            }));

        let body = div().flex_1().min_h_0().overflow_hidden();
        let body = match phase {
            0 => body.child(self.dashboard()),
            1 => body.child(self.grid(cx)),
            2 => body.child(self.churn()),
            _ => body.child(self.idle()),
        };

        div()
            .size_full()
            .flex()
            .flex_col()
            .bg(rgb(0xfafafa))
            .text_color(rgb(0x1a1a1a))
            .text_sm()
            .child(tabs)
            .child(body)
    }
}

fn main() {
    application().run(|cx: &mut App| {
        let bounds = Bounds::centered(None, size(px(1280.), px(800.)), cx);
        cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                ..Default::default()
            },
            |_, cx| cx.new(Bench::new),
        )
        .unwrap();
        cx.activate(true);
    });
}
