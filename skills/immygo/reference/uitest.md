# ImmyGo uitest API index

Generated from github.com/amken3d/immygo/ui/uitest by go generate ./skills. Do not edit. Details: go doc github.com/amken3d/immygo/ui/uitest <Name>

## Constants and variables

- `const RoleOther, RoleButton, RoleCheckBox, RoleEditor, RoleRadioButton, RoleSwitch` — The roles a Node can have: the kind of control, or RoleOther for text in no control and for controls of other kinds (a Slider).

## Types

### type App

App is a view under test.

- `func New(tb testing.TB, build func() ui.View, opts ...Option) *App` — New lays out the view that build returns, the way ui.Run would, and returns it ready for actions.
- `func (a *App) Advance(d time.Duration)` — Advance moves the frame clock forward by d, running frames as an app would while something animates, then runs frames until the app is idle.
- `func (a *App) Clear(label string)` — Clear deletes all the text in the text input labelled label.
- `func (a *App) Click(label string)` — Click clicks the control labelled label with the primary button.
- `func (a *App) ClickAt(x, y int)` — ClickAt clicks the primary button at x, y in the window, in dp, for things with no label.
- `func (a *App) Drag(label string, dx, dy int)` — Drag presses the primary button on what is labelled label, moves the pointer by dx, dy dp in steps, and releases it.
- `func (a *App) Find(label string) Node` — Find returns the one Node on screen with this label, failing the test if there is none or more than one.
- `func (a *App) FindAll(label string) []Node` — FindAll returns every Node on screen with this label.
- `func (a *App) Frame()` — Frame runs exactly one frame at the current time, without settling.
- `func (a *App) Has(label string) bool` — Has reports whether a Node with this label is on screen.
- `func (a *App) Hover(label string)` — Hover moves the pointer over what is labelled label and leaves it there.
- `func (a *App) Now() time.Time` — Now returns the frame clock's time.
- `func (a *App) Press(name key.Name, mods ...key.Modifiers)` — Press presses and releases a key, with modifiers held, in the widget that has the keyboard focus (the last input clicked or typed into).
- `func (a *App) RightClick(label string)` — RightClick clicks what is labelled label with the secondary button, as a context menu expects.
- `func (a *App) Scroll(label string, dx, dy int)` — Scroll scrolls whatever scrolls under what is labelled label by dx, dy dp; positive dy scrolls down, showing what is below.
- `func (a *App) Type(label, text string)` — Type types text at the end of what the text input labelled label holds, wherever its caret was.

### type Node

Node is something on screen that a label leads to: the control around the labelled text (a button, checkbox, editor, ...) or, for text in no control, the text itself.

- `func (n Node) String() string`

### type Option

An Option configures New.

- `func AllowWarnings() Option` — AllowWarnings stops IMMYGO_DEBUG warnings from failing the test.
- `func Size(w, h int) Option` — Size sets the window size, in dp (one pixel per dp).
- `func Start(t0 time.Time) Option` — Start sets the frame clock's start.
- `func Theme(th *theme.Theme) Option` — Theme sets the theme.

### type Role

Role is what kind of control a Node is.

- `func (r Role) String() string` — String returns the role's name, as failure messages show it: "Button", "CheckBox", "Editor", "RadioButton", "Switch" or "Other".
