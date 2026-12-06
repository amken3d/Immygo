package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

// sceneConfig describes one GIF.
type sceneConfig struct {
	name     string
	size     image.Point // window size in dp
	scale    float32     // pixels per dp while rendering
	fps      int
	outWidth int // width of the GIF in pixels; height keeps the aspect ratio
	colors   int // palette size, at most 256; 0 means 256
}

// recorder renders a view tree offscreen in real time, feeds it scripted
// input, and streams the frames to ffmpeg, which writes the GIF.
//
// Frames are paced against the wall clock because widget animations
// (toggles sliding, dropdowns opening) are timed with time.Now: rendering
// faster than real time would make them look instant.
type recorder struct {
	cfg   sceneConfig
	build func() ui.View
	theme func() *theme.Theme

	win    *headless.Window
	router input.Router
	ops    op.Ops
	img    *image.RGBA
	px     image.Point

	start   time.Time
	frame   int
	pending []event.Event

	cursor  f32.Point // dp
	buttons pointer.Buttons
	ripples []ripple

	ff      *exec.Cmd
	ffIn    io.WriteCloser
	outPath string

	// keyframes, when > 0, also writes every keyframes-th frame as a PNG
	// to keyDir, for checking coordinates while writing a script.
	keyframes int
	keyDir    string
}

type ripple struct {
	at    f32.Point // dp
	start time.Time
}

func newRecorder(cfg sceneConfig, outDir string, build func() ui.View, th func() *theme.Theme) (*recorder, error) {
	px := image.Pt(int(float32(cfg.size.X)*cfg.scale), int(float32(cfg.size.Y)*cfg.scale))
	win, err := headless.NewWindow(px.X, px.Y)
	if err != nil {
		return nil, fmt.Errorf("headless window: %w", err)
	}
	r := &recorder{
		cfg:     cfg,
		build:   build,
		theme:   th,
		win:     win,
		img:     image.NewRGBA(image.Rectangle{Max: px}),
		px:      px,
		outPath: filepath.Join(outDir, cfg.name+".gif"),
		cursor:  f32.Pt(float32(cfg.size.X)*0.55, float32(cfg.size.Y)*0.6),
	}
	return r, nil
}

// startEncoder launches ffmpeg reading raw RGBA frames from a pipe. The
// palette is computed over the whole clip (palettegen in the same filter
// graph), and only the rectangle that changed is re-dithered from one
// frame to the next, which keeps UI recordings small. That rectangle spans
// everything that changed, so a scene that animates in two far-apart
// places (or moves the cursor far from an animation) encodes nearly whole
// frames: such scenes need fewer colours or frames to stay small.
func (r *recorder) startEncoder() error {
	colors := r.cfg.colors
	if colors <= 0 || colors > 256 {
		colors = 256
	}
	filter := fmt.Sprintf(
		"scale=%d:-2:flags=lanczos,split[a][b];"+
			"[a]palettegen=max_colors=%d:stats_mode=full[p];"+
			"[b][p]paletteuse=dither=sierra2_4a:diff_mode=rectangle",
		r.cfg.outWidth, colors)
	r.ff = exec.Command("ffmpeg", "-y", "-loglevel", "error",
		"-f", "rawvideo", "-pix_fmt", "rgba",
		"-s", fmt.Sprintf("%dx%d", r.px.X, r.px.Y),
		"-framerate", strconv.Itoa(r.cfg.fps),
		"-i", "-",
		"-filter_complex", filter,
		"-loop", "0",
		r.outPath)
	r.ff.Stderr = os.Stderr
	in, err := r.ff.StdinPipe()
	if err != nil {
		return err
	}
	r.ffIn = in
	if err := r.ff.Start(); err != nil {
		return fmt.Errorf("ffmpeg: %w", err)
	}
	r.start = time.Now()
	return nil
}

// finish closes the encoder and reports the GIF's size.
func (r *recorder) finish() error {
	if r.keyframes > 0 {
		r.writePNG(filepath.Join(r.keyDir, r.cfg.name+"-last.png"))
	}
	r.ffIn.Close()
	if err := r.ff.Wait(); err != nil {
		return fmt.Errorf("ffmpeg: %w", err)
	}
	r.win.Release()
	st, err := os.Stat(r.outPath)
	if err != nil {
		return err
	}
	secs := float64(r.frame) / float64(r.cfg.fps)
	fmt.Printf("%s: %d frames, %.1f s, %.2f MB\n", r.outPath, r.frame, secs, float64(st.Size())/(1<<20))
	return nil
}

func (r *recorder) frameDur() time.Duration { return time.Second / time.Duration(r.cfg.fps) }

func (r *recorder) frames(d time.Duration) int {
	n := int(math.Round(float64(d) / float64(r.frameDur())))
	return max(n, 1)
}

func (r *recorder) dpToPx(p f32.Point) f32.Point { return p.Mul(r.cfg.scale) }

func (r *recorder) since() time.Duration { return time.Since(r.start) }

// queue adds an input event, delivered before the next frame is laid out.
func (r *recorder) queue(e event.Event) { r.pending = append(r.pending, e) }

func (r *recorder) pointer(kind pointer.Kind) pointer.Event {
	return pointer.Event{
		Kind:     kind,
		Source:   pointer.Mouse,
		Position: r.dpToPx(r.cursor),
		Buttons:  r.buttons,
		Time:     r.since(),
	}
}

// step draws one frame: deliver queued input, lay out the view, draw the
// cursor on top, and hand the pixels to the encoder.
func (r *recorder) step() {
	// Wait for this frame's slot so animations run at real speed.
	due := r.start.Add(time.Duration(r.frame) * r.frameDur())
	if d := time.Until(due); d > 0 {
		time.Sleep(d)
	}
	if len(r.pending) > 0 {
		r.router.Queue(r.pending...)
		r.pending = r.pending[:0]
	}

	th := r.theme()
	r.ops.Reset()
	gtx := layout.Context{
		Ops:         &r.ops,
		Now:         time.Now(),
		Metric:      unit.Metric{PxPerDp: r.cfg.scale, PxPerSp: r.cfg.scale},
		Constraints: layout.Exact(r.px),
		Source:      r.router.Source(),
	}
	paint.FillShape(gtx.Ops, th.Palette.Background, clip.Rect{Max: r.px}.Op())
	ui.Layout(gtx, th, r.build())
	r.drawOverlay(gtx)
	r.router.Frame(gtx.Ops)

	if err := r.win.Frame(gtx.Ops); err != nil {
		fail(err)
	}
	if err := r.win.Screenshot(r.img); err != nil {
		fail(err)
	}
	if _, err := r.ffIn.Write(r.img.Pix); err != nil {
		fail(fmt.Errorf("writing frame: %w", err))
	}
	if r.keyframes > 0 && r.frame%r.keyframes == 0 {
		r.writePNG(filepath.Join(r.keyDir, fmt.Sprintf("%s-%04d.png", r.cfg.name, r.frame)))
	}
	r.frame++
}

func (r *recorder) writePNG(path string) {
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := png.Encode(f, r.img); err != nil {
		fail(err)
	}
}

// --- Script actions ---------------------------------------------------

// wait draws frames for d with no input.
func (r *recorder) wait(d time.Duration) {
	for range r.frames(d) {
		r.step()
	}
}

// moveTo glides the cursor to p (dp) over d, easing in and out, and sends
// the pointer moves. While a button is held the router turns them into
// drags, as it does for a platform backend's moves.
func (r *recorder) moveTo(p f32.Point, d time.Duration) {
	from := r.cursor
	n := r.frames(d)
	for i := 1; i <= n; i++ {
		t := ease(float32(i) / float32(n))
		r.cursor = from.Add(p.Sub(from).Mul(t))
		r.queue(r.pointer(pointer.Move))
		r.step()
	}
}

func (r *recorder) press() {
	r.buttons = pointer.ButtonPrimary
	r.queue(r.pointer(pointer.Press))
	r.ripples = append(r.ripples, ripple{at: r.cursor, start: time.Now()})
	r.step()
}

func (r *recorder) release() {
	r.buttons = 0
	r.queue(r.pointer(pointer.Release))
	r.step()
}

// click moves to p and clicks it.
func (r *recorder) click(p f32.Point, d time.Duration) {
	r.moveTo(p, d)
	r.wait(120 * time.Millisecond)
	r.press()
	r.wait(60 * time.Millisecond)
	r.release()
}

// drag presses at the cursor, moves to p over d and releases.
func (r *recorder) drag(p f32.Point, d time.Duration) {
	r.press()
	r.wait(80 * time.Millisecond)
	r.moveTo(p, d)
	r.wait(80 * time.Millisecond)
	r.release()
}

// typeText types s into the focused editor, one character per perChar.
// caret is the editor's caret position (in runes) before typing; Gio's
// editor inserts each edit at the range it is given.
func (r *recorder) typeText(s string, caret int, perChar time.Duration) {
	for _, c := range s {
		r.queue(key.EditEvent{Range: key.Range{Start: caret, End: caret}, Text: string(c)})
		caret++
		// An input method moves the caret with a separate selection
		// update; without it the caret stays where it was.
		r.queue(key.SelectionEvent{Start: caret, End: caret})
		r.wait(perChar)
	}
}

// scroll sends wheel scrolling of dy dp at the cursor, spread over d.
func (r *recorder) scroll(dy float32, d time.Duration) {
	n := r.frames(d)
	per := dy * r.cfg.scale / float32(n)
	for range n {
		e := r.pointer(pointer.Scroll)
		e.Scroll = f32.Pt(0, per)
		r.queue(e)
		r.step()
	}
}

func ease(t float32) float32 {
	// Smoothstep: slow start and end, like a hand on a mouse.
	return t * t * (3 - 2*t)
}

// --- Cursor overlay ---------------------------------------------------

// arrow is a mouse pointer outline in dp, tip at the origin.
var arrow = []f32.Point{
	{X: 0, Y: 0}, {X: 0, Y: 17}, {X: 4.2, Y: 13.2}, {X: 7, Y: 19.5},
	{X: 9.6, Y: 18.4}, {X: 6.9, Y: 12.2}, {X: 12.3, Y: 12.2},
}

func (r *recorder) drawOverlay(gtx layout.Context) {
	now := time.Now()
	s := r.cfg.scale

	// Click ripples: a ring that grows and fades, so clicks read in a GIF.
	const rippleDur = 450 * time.Millisecond
	live := r.ripples[:0]
	for _, rp := range r.ripples {
		age := now.Sub(rp.start)
		if age >= rippleDur {
			continue
		}
		live = append(live, rp)
		t := float32(age) / float32(rippleDur)
		rad := (6 + 16*t) * s
		c := r.dpToPx(rp.at)
		alpha := uint8(150 * (1 - t))
		circle := clip.Ellipse{Min: image.Pt(int(c.X-rad), int(c.Y-rad)), Max: image.Pt(int(c.X+rad), int(c.Y+rad))}
		paint.FillShape(gtx.Ops, color.NRGBA{R: 0x00, G: 0x78, B: 0xD4, A: alpha / 2}, circle.Op(gtx.Ops))
	}
	r.ripples = live

	// The pointer: black with a white outline, readable on any theme.
	var p clip.Path
	p.Begin(gtx.Ops)
	tip := r.dpToPx(r.cursor)
	for i, pt := range arrow {
		q := tip.Add(pt.Mul(s))
		if i == 0 {
			p.MoveTo(q)
		} else {
			p.LineTo(q)
		}
	}
	p.Close()
	spec := p.End()
	paint.FillShape(gtx.Ops, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xFF}, clip.Outline{Path: spec}.Op())
	paint.FillShape(gtx.Ops, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, clip.Stroke{Path: spec, Width: 1.3 * s}.Op())
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "readme-gifs:", err)
	os.Exit(1)
}
