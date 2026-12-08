# ImmyGo recipes

Complete programs. Each follows the rules in SKILL.md: stateful widgets are
made once in `New()`, the build function only reads, and `main` calls
`ui.Run`. Copy one, then change it.

## Form with validation

`Error` shows a message under a field and turns its border red; `Error("")`
clears it. Validate in the click handler, not in build.

```go
package main

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentLight())
	name := ui.Input().Placeholder("Your name")
	email := ui.Input().Placeholder("you@example.com")
	terms := ui.Checkbox("I accept the terms", false)
	status := ui.NewState("")

	submit := func() {
		name.Error("")
		email.Error("")
		ok := true
		if strings.TrimSpace(name.Value()) == "" {
			name.Error("Enter your name")
			ok = false
		}
		if _, err := mail.ParseAddress(email.Value()); err != nil {
			email.Error("Enter an email address like you@example.com")
			ok = false
		}
		switch {
		case !ok:
			status.Set("")
		case !terms.Value():
			status.Set("Accept the terms to continue.")
		default:
			status.Set(fmt.Sprintf("Thanks, %s!", strings.TrimSpace(name.Value())))
		}
	}
	email.OnSubmit(func(string) { submit() })

	build = func() ui.View {
		return ui.VStack(
			ui.Text("Sign up").Title(),
			field("Name", name),
			field("Email", email),
			terms,
			ui.Button("Submit").OnClick(submit),
			ui.Text(status.Get()),
		).Spacing(ui.SpaceMd).Padding(ui.SpaceLg)
	}
	return build, themeRef
}

func field(label string, input *ui.InputView) ui.View {
	return ui.HStack(ui.Text(label).Width(80), ui.Flex(1, input)).Spacing(ui.SpaceSm).Center()
}

func main() {
	build, ref := New()
	ui.Run("Sign up", build, ui.WithThemeRef(ref), ui.Size(480, 360))
}
```

## List and data grid

A `ListView` for picking, a `DataGrid` for columns; both report the
selected index. Fill them once; call `Rows` again when the data changes.

```go
package main

import (
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

var people = [][]string{
	{"Ada Lovelace", "Analyst", "London"},
	{"Grace Hopper", "Admiral", "New York"},
	{"Alan Turing", "Mathematician", "Manchester"},
	{"Katherine Johnson", "Mathematician", "Hampton"},
}

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentLight())
	selected := ui.NewState(-1)

	list := ui.ListView().OnSelect(func(i int) { selected.Set(i) })
	for _, p := range people {
		list.ItemWithSub(p[0], p[1])
	}
	grid := ui.DataGrid(ui.Col("Name"), ui.Col("Role"), ui.ColFixed("City", 140)).
		Rows(people).Striped(true).
		OnRowSelect(func(i int) { selected.Set(i) })

	build = func() ui.View {
		detail := "Select someone."
		if i := selected.Get(); i >= 0 {
			detail = people[i][0] + " lives in " + people[i][2] + "."
		}
		return ui.HStack(
			ui.Card(list).Width(240),
			ui.Flex(1, ui.VStack(ui.Flex(1, grid), ui.Text(detail)).Spacing(ui.SpaceMd)),
		).Spacing(ui.SpaceMd).Padding(ui.SpaceLg)
	}
	return build, themeRef
}

func main() {
	build, ref := New()
	ui.Run("People", build, ui.WithThemeRef(ref), ui.Size(900, 500))
}
```

## Live data from a goroutine

A `ui.State` can be set from any goroutine and asks for a frame itself. A
plain variable must be changed inside `ui.Post`. Replace slices, never
append to one that build may be reading.

```go
package main

import (
	"fmt"
	"math"
	"time"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

const keep = 120 // samples on screen

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentDark())
	samples := ui.NewState([]float32(nil))
	var connectedAt time.Time // plain variable: written only inside ui.Post

	go func() {
		ui.Post(func() { connectedAt = time.Now() })
		tick := time.NewTicker(50 * time.Millisecond)
		defer tick.Stop()
		for t := 0.0; ; t += 0.15 {
			<-tick.C
			v := float32(0.5 + 0.4*math.Sin(t)*math.Cos(t/7))
			samples.Update(func(old []float32) []float32 {
				next := append(append(make([]float32, 0, keep), old...), v) // a new slice
				if len(next) > keep {
					next = next[len(next)-keep:]
				}
				return next
			})
		}
	}()

	build = func() ui.View {
		s := samples.Get()
		status := "connecting…"
		if !connectedAt.IsZero() {
			status = fmt.Sprintf("%d samples since %s", len(s), connectedAt.Format(time.TimeOnly))
		}
		return ui.VStack(
			ui.Text("Sensor").Title(),
			ui.Text(status).Caption(),
			ui.Flex(1, ui.Card(ui.Expanded(ui.Polyline(len(s), func(i int) (x, y float32) {
				return float32(i) / (keep - 1), 1 - s[i]
			}).StrokeWidth(2)))),
		).Spacing(ui.SpaceMd).Padding(ui.SpaceLg)
	}
	return build, themeRef
}

func main() {
	build, ref := New()
	ui.Run("Sensor", build, ui.WithThemeRef(ref))
}
```

## Dialog

Make the dialog once and put it anywhere in the tree (here a `ZStack`);
it is drawn over the whole window, and `Show` opens it. Per-row actions use `OnTap`, which keeps separate state for each
row, as buttons do.

```go
package main

import (
	"slices"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/widget"
)

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentLight())
	files := ui.NewState([]string{"notes.txt", "photo.png", "report.pdf"})
	var pending string // the file the open dialog is about

	confirm := ui.Confirm("Delete file?").OnResult(func(r widget.DialogResult) {
		if r == ui.DialogOK { // the "Yes" button
			files.Update(func(fs []string) []string {
				return slices.DeleteFunc(slices.Clone(fs), func(f string) bool { return f == pending })
			})
		}
	})

	build = func() ui.View {
		rows := []ui.View{ui.Text("Files").Title()}
		for _, f := range files.Get() {
			rows = append(rows, ui.HStack(
				ui.Text(f), ui.Spacer(),
				ui.Icon(ui.IconDelete).Size(20).OnTap(func() {
					pending = f
					confirm.Content(ui.Text(f + " will be deleted. This cannot be undone."))
					confirm.Show()
				}),
			).Center())
		}
		return ui.ZStack().
			Child(ui.ZTopLeft, ui.VStack(rows...).Spacing(ui.SpaceSm).Padding(ui.SpaceLg).Width(360)).
			Child(ui.ZCenter, confirm)
	}
	return build, themeRef
}

func main() {
	build, ref := New()
	ui.Run("Files", build, ui.WithThemeRef(ref), ui.Size(480, 360))
}
```

## Page navigation

A `Navigator` holds a stack of named pages with animated transitions. It
starts empty: open the first page with `Replace`.

```go
package main

import (
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentLight())
	notifications := ui.Toggle(true)
	nav := ui.Navigator()
	nav.Route("home", func() ui.View {
		return ui.VStack(
			ui.Text("Home").Title(),
			ui.Text("Nothing new today."),
			ui.Button("Settings").OnClick(func() { nav.Push("settings") }),
		).Spacing(ui.SpaceMd).Padding(ui.SpaceLg)
	}).Route("settings", func() ui.View {
		return ui.VStack(
			ui.Text("Settings").Title(),
			ui.HStack(ui.Text("Notifications"), ui.Spacer(), notifications).Center(),
			ui.Button("Back").Outline().OnClick(nav.Pop),
		).Spacing(ui.SpaceMd).Padding(ui.SpaceLg)
	})
	nav.Replace("home")

	build = func() ui.View { return nav }
	return build, themeRef
}

func main() {
	build, ref := New()
	ui.Run("Pages", build, ui.WithThemeRef(ref), ui.Size(480, 360))
}
```

## Theme switching

Pass the `ThemeRefValue` to `ui.Run` with `ui.WithThemeRef`; `Set` switches
every view at once. Built-in themes: `theme.FluentLight`, `FluentDark`,
`MaterialLight`, `MaterialDark`, `NordLight`, `NordDark`, `CatppuccinLatte`,
`CatppuccinMocha`, `SolarizedLight`, `SolarizedDark`.

```go
package main

import (
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

var themes = []struct {
	name string
	new  func() *theme.Theme
}{
	{"Fluent light", theme.FluentLight},
	{"Fluent dark", theme.FluentDark},
	{"Nord dark", theme.NordDark},
	{"Catppuccin Mocha", theme.CatppuccinMocha},
}

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(themes[0].new())
	names := make([]string, len(themes))
	for i, t := range themes {
		names[i] = t.name
	}
	picker := ui.Dropdown(names...).SetSelected(0).
		OnSelect(func(i int, _ string) { themeRef.Set(themes[i].new()) })

	build = func() ui.View {
		return ui.VStack(
			ui.HStack(ui.Text("Theme"), picker).Spacing(ui.SpaceSm).Center(),
			ui.Card(ui.VStack(
				ui.Text("A card").Subtitle(),
				ui.Text("Surfaces, text and buttons follow the theme."),
				ui.Button("Primary"),
			).Spacing(ui.SpaceSm)),
			ui.Themed(func(th *theme.Theme) ui.View {
				return ui.Text("Errors use the palette's error colour.").Color(th.Palette.Error)
			}),
		).Spacing(ui.SpaceMd).Padding(ui.SpaceLg)
	}
	return build, themeRef
}

func main() {
	build, ref := New()
	ui.Run("Themes", build, ui.WithThemeRef(ref), ui.Size(520, 380))
}
```
