package ui

import (
	"image"
	"image/color"
	"os"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

// Option configures the application.
type Option func(*appConfig)

type appConfig struct {
	width, height unit.Dp
	theme         *theme.Theme
	themeRef      **theme.Theme // allows runtime theme switching
	onInit        func()
	maximized     bool
	continuous    bool // redraw every frame instead of on demand
}

// Size sets the initial window dimensions.
func Size(w, h unit.Dp) Option {
	return func(c *appConfig) { c.width = w; c.height = h }
}

// Maximized opens the window in the host's maximized state. Useful for
// app-shell experiences where the user expects the full desktop area
// (canvas editors, IDEs, dashboards) rather than a default-size dialog.
//
// Combine with Size to set the restored (un-maximized) dimensions:
//
//	ui.Run("App", build, ui.Size(1280, 800), ui.Maximized())
//
// When the user un-maximizes, the window snaps back to Size.
func Maximized() Option {
	return func(c *appConfig) { c.maximized = true }
}

// Dark uses the dark Fluent theme.
func Dark() Option {
	return func(c *appConfig) { c.theme = theme.FluentDark() }
}

// Theme sets a custom theme.
func Theme(th *theme.Theme) Option {
	return func(c *appConfig) { c.theme = th }
}

// ThemeRef provides a pointer that allows runtime theme switching.
// Pass the returned *ThemeRef to your toggle handler:
//
//	themeRef := ui.ThemeRef(nil) // will use FluentLight by default
//	darkMode := ui.Toggle(false).OnChange(func(on bool) {
//	    if on {
//	        themeRef.Set(theme.FluentDark())
//	    } else {
//	        themeRef.Set(theme.FluentLight())
//	    }
//	})
//	ui.Run("App", build, ui.WithThemeRef(themeRef))
type ThemeRefValue struct {
	th *theme.Theme
}

// NewThemeRef creates a switchable theme reference.
func NewThemeRef(initial *theme.Theme) *ThemeRefValue {
	return &ThemeRefValue{th: initial}
}

// Set switches the active theme and requests a frame to show it.
func (r *ThemeRefValue) Set(th *theme.Theme) {
	r.th = th
	Invalidate()
}

// Get returns the current theme.
func (r *ThemeRefValue) Get() *theme.Theme {
	return r.th
}

// WithThemeRef enables runtime theme switching via a ThemeRefValue.
func WithThemeRef(ref *ThemeRefValue) Option {
	return func(c *appConfig) { c.themeRef = &ref.th }
}

// OnInit sets a function called once at startup.
func OnInit(fn func()) Option {
	return func(c *appConfig) { c.onInit = fn }
}

// Run starts an ImmyGo application. The build function is called for
// every frame drawn to produce the view tree. This is the simplest way to
// create an ImmyGo app — no Gio knowledge required.
//
//	func main() {
//	    count := ui.NewState(0)
//
//	    ui.Run("My App", func() ui.View {
//	        return ui.Centered(
//	            ui.VStack(
//	                ui.Text(fmt.Sprintf("Count: %d", count.Get())).Title(),
//	                ui.Button("+1").OnClick(func() {
//	                    count.Update(func(n int) int { return n + 1 })
//	                }),
//	            ).Spacing(12),
//	        )
//	    })
//	}
//
// # Stateful widget lifecycle
//
// Stateful widgets — Dropdown, ContextMenu, Toggle, Slider, Input, Password,
// Search, Checkbox, RadioGroup, DatePicker, Accordion, DataGrid, Tree,
// Drawer, Dialog, Alert, SnackbarManager — must be constructed ONCE outside
// the build closure and captured by closure. They retain internal state
// (cursor position, popup open flag, scroll offset, animation progress)
// across frames. Constructing them inside the build closure resets that
// state every frame and they will appear non-functional.
//
//	// ✓ Correct
//	name := ui.Input().Placeholder("Name")
//	ui.Run("App", func() ui.View {
//	    return ui.VStack(name, ui.Button("Submit"))
//	})
//
//	// ✗ Wrong — Input state resets every frame
//	ui.Run("App", func() ui.View {
//	    return ui.VStack(ui.Input().Placeholder("Name"), ui.Button("Submit"))
//	})
//
// Stateless views (Text, Button, layout containers, Card, Divider, Icon,
// Spacer, Flex, ZStack) can be constructed inside the closure freely.
//
// Set IMMYGO_DEBUG=1 to log a warning when a stateful widget is constructed
// inside the build closure.
//
// # Redraw on demand
//
// Run draws a frame only when something changes: user input, a widget
// animation, State.Set or State.Update, ThemeRefValue.Set, or a call to
// Invalidate. An idle app draws nothing and uses no CPU.
//
// Changes made inside ImmyGo's event handlers (OnClick, OnChange, ...) are
// picked up, including changes to plain variables. A goroutine or timer
// should change state through State, or hand its result over with Post,
// which runs a function on the UI goroutine before the next frame:
//
//	go func() {
//	    r := fetch()
//	    ui.Post(func() { result = r }) // plain variable read by the build function
//	}()
//
// Views and widgets are not safe to use from other goroutines; call their
// methods (SetValue, ScrollToRow, Show, ...) inside Post too.
//
// Pass ContinuousRedraw to draw on every display refresh instead.
func Run(title string, build func() View, opts ...Option) {
	initDebugFromEnv()

	cfg := &appConfig{
		width:  1024,
		height: 768,
		theme:  theme.FluentLight(),
	}
	for _, opt := range opts {
		opt(cfg)
	}

	go func() {
		w := new(app.Window)
		opts := []app.Option{
			app.Title(title),
			app.Size(cfg.width, cfg.height),
			app.MinSize(unit.Dp(400), unit.Dp(300)),
		}
		if cfg.maximized {
			opts = append(opts, app.Maximized.Option())
		}
		w.Option(opts...)

		if cfg.onInit != nil {
			cfg.onInit()
		}

		defaultTh := cfg.theme
		themePtr := cfg.themeRef // may be nil if no WithThemeRef
		var ops op.Ops
		sched := frameScheduler{continuous: cfg.continuous}
		redraw.window.Store(w)
		startFrameStats()

		for {
			ev := w.Event()
			switch e := ev.(type) {
			case app.DestroyEvent:
				if e.Err != nil {
					os.Stderr.WriteString("ImmyGo error: " + e.Err.Error() + "\n")
				}
				os.Exit(0)
			case app.FrameEvent:
				// Start the frame before reading any app state, the theme
				// included: begin consumes pending redraw requests, so a
				// change made after it is guaranteed another frame.
				sched.begin()

				// Resolve active theme: themeRef (dynamic) > config (static).
				th := defaultTh
				if themePtr != nil && *themePtr != nil {
					th = *themePtr
				}

				gtx := app.NewContext(&ops, e)

				// Fill background.
				rect := clip.Rect(image.Rectangle{Max: gtx.Constraints.Max})
				bg := rect.Push(gtx.Ops)
				paint.ColorOp{Color: th.Palette.Background}.Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				bg.Pop()

				// Build and render the view tree.
				beginBuild()
				view := build()
				endBuild()
				if view != nil {
					view.layout(gtx, th)
				}

				debugFlushFrame()
				debugCheckLifecycle()

				// Request another frame only if something needs one.
				sched.end(gtx)
				e.Frame(gtx.Ops)
			}
		}
	}()

	app.Main()
}

// RunWith starts an application with access to the theme for dynamic styling.
// Use this when you need theme colors in your view logic.
//
//	ui.RunWith("App", func(th *theme.Theme) ui.View {
//	    return ui.Text("Primary colored").Color(th.Palette.Primary)
//	})
func RunWith(title string, build func(th *theme.Theme) View, opts ...Option) {
	cfg := &appConfig{
		width:  1024,
		height: 768,
		theme:  theme.FluentLight(),
	}
	for _, opt := range opts {
		opt(cfg)
	}

	// Use Themed so the build function always gets the current theme,
	// including after runtime switches via ThemeRef.
	Run(title, func() View {
		return Themed(func(th *theme.Theme) View {
			return build(th)
		})
	}, opts...)
}

// Themed creates a view that has access to the current theme.
// Use this anywhere you need theme colors without passing the theme manually:
//
//	ui.Themed(func(th *theme.Theme) ui.View {
//	    return ui.Text("Accent").Color(th.Palette.Primary)
//	})
//
// This works inside any view tree, not just at the top level.
func Themed(build func(th *theme.Theme) View) View {
	return ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		return build(th).layout(gtx, th)
	})
}

// RGBA creates a color from 0-255 RGBA values.
// Convenience so users don't need to import image/color:
//
//	ui.Text("Red text").Color(ui.RGBA(255, 0, 0, 255))
func RGBA(r, g, b, a uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: a}
}

// RGB creates an opaque color from 0-255 RGB values.
//
//	ui.Text("Blue").Color(ui.RGB(0, 0, 255))
func RGB(r, g, b uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

// Hex creates a color from a hex string: "#FF0000", "FF0000", "#F00".
func Hex(s string) color.NRGBA {
	if len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	var r, g, b uint8
	switch len(s) {
	case 3:
		r = hexVal(s[0]) * 17
		g = hexVal(s[1]) * 17
		b = hexVal(s[2]) * 17
	case 6:
		r = hexVal(s[0])<<4 | hexVal(s[1])
		g = hexVal(s[2])<<4 | hexVal(s[3])
		b = hexVal(s[4])<<4 | hexVal(s[5])
	}
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

func hexVal(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	default:
		return 0
	}
}
