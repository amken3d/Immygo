# ImmyGo ui API index

Generated from github.com/amken3d/immygo/ui by go generate ./skills. Do not edit. Details: go doc github.com/amken3d/immygo/ui <Name>

## Constants and variables

- `const CursorDefault, CursorPointer, CursorText, CursorCrosshair, CursorGrab, CursorGrabbing, CursorNotAllowed, CursorColResize, CursorRowResize, CursorNone` — Cursor constants.
- `const DialogNone, DialogOK, DialogCancel, DialogYes, DialogNo, DialogCustom` — Re-export dialog result constants.
- `const ElevationLow, ElevationMed, ElevationHigh` — Elevation tokens — semantic levels for Card.Elevation.
- `var GridAuto, GridStar, GridFixed` — Re-export grid sizing helpers.
- `const IconNone, IconHome, IconSettings, IconSearch, IconClose, IconAdd, IconRemove, IconEdit, IconDelete, IconCheck, IconChevronLeft, IconChevronRight, IconChevronUp, IconChevronDown, IconMenu, IconUser, IconStar, IconHeart, IconInfo, IconWarning, IconError, IconFolder, IconFile, IconDownload, IconUpload, IconRefresh, IconSend, IconNotification, IconLock, IconUnlock, IconEye, IconEyeOff` — Re-export icon names so users don't need to import widget.
- `const RadiusSm, RadiusMd, RadiusLg` — Radius tokens — apply to Cards, Dialogs, and other rounded surfaces.
- `const SpaceXS, SpaceSm, SpaceMd, SpaceLg, SpaceXL, SpaceXXL` — Spacing tokens — use these for VStack/HStack Spacing and Padding so apps share a consistent rhythm.
- `var TextSpan, BoldSpan, ColorSpan, ItalicSpan, SizedSpan` — Re-export span helpers.
- `const TransitionSlide, TransitionFade, TransitionSlideUp, TransitionNone` — Re-export transition constants.
- `const ZCenter, ZTopLeft, ZTopCenter, ZTopRight, ZCenterLeft, ZCenterRight, ZBottomLeft, ZBottomCenter, ZBottomRight`

## Functions

- `func AlphaColor(c color.NRGBA, alpha uint8) color.NRGBA` — AlphaColor creates a color with the given alpha applied.
- `func CheckView(th *theme.Theme, size image.Point, frames int, build func() View) []string` — CheckView lays out the view that build returns for a number of frames, with the IMMYGO_DEBUG checks switched on, and returns the warnings they print: a stateful widget (an Input, Toggle, Slider, Dropdown, DataGrid, Dialog and the like; not Navigator or Confirm) created inside build, or build changing a State on every frame.
- `func Col(header string) widget.Column` — Col creates a data grid column.
- `func ColFixed(header string, width unit.Dp) widget.Column` — ColFixed creates a fixed-width column.
- `func EnableDebug()` — EnableDebug activates layout debugging.
- `func Hex(s string) color.NRGBA` — Hex creates a color from a hex string: "#FF0000", "FF0000", "#F00".
- `func Invalidate()` — Invalidate requests a new frame.
- `func Layout(gtx layout.Context, th *theme.Theme, v View) layout.Dimensions` — Layout lays out v with theme th into gtx.
- `func MenuDivider() widget.MenuItem` — MenuDivider creates a separator.
- `func MenuEntry(label string, onClick func()) widget.MenuItem` — MenuEntry creates a menu item.
- `func MenuEntryIcon(label string, icon widget.IconName, onClick func()) widget.MenuItem` — MenuEntryIcon creates a menu item with an icon.
- `func NavItem(label, icon string) widget.NavItem` — NavItem creates a navigation item for use with SideNav.
- `func NodeBody(build func() View) widget.NodeBody` — NodeBody adapts an ImmyGo View as a node body for widget.Node.Body.
- `func Post(fn func())` — Post runs fn on the UI goroutine at the start of the next frame, before the build function, and requests that frame.
- `func RGB(r, g, b uint8) color.NRGBA` — RGB creates an opaque color from 0-255 RGB values.
- `func RGBA(r, g, b, a uint8) color.NRGBA` — RGBA creates a color from 0-255 RGBA values.
- `func ReadClipboard(gtx layout.Context, tag event.Tag)` — ReadClipboard requests clipboard content.
- `func Run(title string, build func() View, opts ...Option)` — Run starts an ImmyGo application.
- `func RunWith(title string, build func(th *theme.Theme) View, opts ...Option)` — RunWith starts an application with access to the theme for dynamic styling.
- `func WriteClipboard(gtx layout.Context, text string)` — WriteClipboard writes text to the system clipboard.

## Types

### type AccordionView

AccordionView wraps collapsible sections.

- `func Accordion() *AccordionView` — Accordion creates a vertically stacked set of collapsible sections.
- `func (a *AccordionView) Background(c color.NRGBA) *Styled`
- `func (a *AccordionView) OnToggle(fn func(int, bool)) *AccordionView` — OnToggle sets the toggle callback.
- `func (a *AccordionView) Padding(dp unit.Dp) *Styled`
- `func (a *AccordionView) Section(title string, content View) *AccordionView` — Section adds a collapsible section with a View as content.
- `func (a *AccordionView) SectionExpanded(title string, content View) *AccordionView` — SectionExpanded adds an initially expanded section.
- `func (a *AccordionView) SingleOpen(b bool) *AccordionView` — SingleOpen ensures only one section is open at a time.

### type AppBarView

AppBarView wraps a top application bar.

- `func AppBar(title string) *AppBarView` — AppBar creates a top application bar with a title.
- `func (a *AppBarView) Actions(views ...View) *AppBarView` — Actions adds action views to the right side of the bar.
- `func (a *AppBarView) Background(c color.NRGBA) *Styled`
- `func (a *AppBarView) Padding(dp unit.Dp) *Styled`

### type BadgeView

BadgeView wraps a Badge/Chip.

- `func Badge(text string) *BadgeView` — Badge creates a small label badge.
- `func (b *BadgeView) Background(c color.NRGBA) *Styled`
- `func (b *BadgeView) Danger() *BadgeView` — Danger sets the badge to danger/error variant.
- `func (b *BadgeView) OnClick(fn func()) *BadgeView` — OnClick makes the badge clickable.
- `func (b *BadgeView) OnDismiss(fn func()) *BadgeView` — OnDismiss adds a dismiss (X) button to the badge.
- `func (b *BadgeView) Padding(dp unit.Dp) *Styled`
- `func (b *BadgeView) Secondary() *BadgeView` — Secondary sets the badge to secondary variant.
- `func (b *BadgeView) Success() *BadgeView` — Success sets the badge to success variant.
- `func (b *BadgeView) Warning() *BadgeView` — Warning sets the badge to warning variant.

### type Breakpoint

Breakpoint defines a minimum width threshold for a layout.

- `func At(minWidthDp int, build func() View) Breakpoint` — At creates a breakpoint at the given minimum width (in dp).

### type ButtonView

ButtonView renders a clickable button.

- `func Button(label string) *ButtonView` — Button creates a primary button.
- `func (b *ButtonView) Background(c color.NRGBA) *Styled`
- `func (b *ButtonView) Disabled() *ButtonView` — Disabled disables the button.
- `func (b *ButtonView) Height(dp unit.Dp) *Styled`
- `func (b *ButtonView) MinWidth(dp unit.Dp) *Styled`
- `func (b *ButtonView) OnClick(fn func()) *ButtonView` — OnClick sets the click handler.
- `func (b *ButtonView) Outline() *ButtonView` — Outline sets the button to outline style.
- `func (b *ButtonView) Padding(dp unit.Dp) *Styled`
- `func (b *ButtonView) Secondary() *ButtonView` — Secondary sets the button to secondary style.
- `func (b *ButtonView) TextButton() *ButtonView` — TextButton sets the button to text-only style.
- `func (b *ButtonView) Width(dp unit.Dp) *Styled`

### type CanvasView

CanvasView wraps a flow-graph canvas.

- `func Canvas(graph *widget.Graph) *CanvasView` — Canvas creates a flow-graph canvas bound to the given graph.
- `func (c *CanvasView) Background(cc color.NRGBA) *Styled`
- `func (c *CanvasView) Height(dp unit.Dp) *Styled`
- `func (c *CanvasView) Padding(dp unit.Dp) *Styled`
- `func (c *CanvasView) Reset()` — Reset clears the canvas's selection, drag, and hover state.
- `func (c *CanvasView) Selected() []widget.NodeID` — Selected returns a snapshot of the currently-selected node IDs in unspecified order.
- `func (c *CanvasView) Width(dp unit.Dp) *Styled`
- `func (c *CanvasView) WithCatalog(cat *widget.Catalog) *CanvasView` — WithCatalog associates a catalog with the canvas.

### type CardView

CardView wraps a Card surface container.

- `func Card(child View) *CardView` — Card creates a surface container with elevation and rounded corners.
- `func (c *CardView) Background(cc color.NRGBA) *Styled`
- `func (c *CardView) CardPadding(dp unit.Dp) *CardView` — CardPadding sets the inner padding (named to avoid conflict with Styled.Padding).
- `func (c *CardView) CornerRadius(r unit.Dp) *CardView` — CornerRadius sets the corner radius.
- `func (c *CardView) Elevation(e int) *CardView` — Elevation sets the shadow depth (0-4).
- `func (c *CardView) MaxWidth(dp unit.Dp) *Styled`
- `func (c *CardView) OnTap(fn func()) *Styled`
- `func (c *CardView) Padding(dp unit.Dp) *Styled`
- `func (c *CardView) Width(dp unit.Dp) *Styled`

### type CheckboxView

CheckboxView wraps a Checkbox.

- `func Checkbox(label string, value bool) *CheckboxView` — Checkbox creates a labeled checkbox.
- `func (c *CheckboxView) OnChange(fn func(bool)) *CheckboxView` — OnChange sets the change handler.
- `func (c *CheckboxView) Padding(dp unit.Dp) *Styled`
- `func (c *CheckboxView) SetValue(v bool)` — SetValue sets the checked state.
- `func (c *CheckboxView) Value() bool` — Value returns the current checked state.

### type ComputedValue

Computed provides a derived value that recomputes when its dependency changes.

- `func Computed[S any, T any](source *State[S], compute func(S) T) *ComputedValue[S, T]` — Computed creates a derived value from a State and a transform function.
- `func (c *ComputedValue[S, T]) Get() T` — Get returns the computed value, recomputing if the source has changed.

### type ContextMenuView

ContextMenuView wraps a right-click context menu.

- `func ContextMenu(child View, items ...widget.MenuItem) *ContextMenuView` — ContextMenu wraps a child view with a right-click context menu.

### type CursorStyle

CursorStyle specifies the mouse cursor appearance.


### type DataGridView

DataGridView wraps a sortable, scrollable data table.

- `func DataGrid(cols ...widget.Column) *DataGridView` — DataGrid creates a data table with columns.
- `func (dg *DataGridView) AddRow(cells ...string) *DataGridView` — AddRow adds a single row.
- `func (dg *DataGridView) Empty(v View) *DataGridView` — Empty sets a view to render below the header when there are no rows.
- `func (dg *DataGridView) FirstVisibleRow() int` — FirstVisibleRow returns the index of the first row in the viewport, as of the last frame drawn.
- `func (dg *DataGridView) Height(dp unit.Dp) *Styled`
- `func (dg *DataGridView) OnRowSelect(fn func(int)) *DataGridView` — OnRowSelect sets the row selection callback.
- `func (dg *DataGridView) OnSort(fn func(int, widget.SortDirection)) *DataGridView` — OnSort sets the sort callback.
- `func (dg *DataGridView) Padding(dp unit.Dp) *Styled`
- `func (dg *DataGridView) Rows(rows [][]string) *DataGridView` — Rows sets the data rows.
- `func (dg *DataGridView) ScrollToRow(i int)` — ScrollToRow scrolls so that row i is the first visible row and requests a redraw.
- `func (dg *DataGridView) SelectedRow() int` — SelectedRow returns the selected row index.
- `func (dg *DataGridView) Striped(b bool) *DataGridView` — Striped enables/disables alternating row colors.
- `func (dg *DataGridView) VisibleRows() (first, count int)` — VisibleRows returns the first row in the viewport and how many rows are laid out in it, as of the last frame drawn.
- `func (dg *DataGridView) Width(dp unit.Dp) *Styled`

### type DatePickerView

DatePickerView wraps a date picker with calendar popup.

- `func DatePicker(initial time.Time) *DatePickerView` — DatePicker creates a date picker.
- `func (d *DatePickerView) OnChange(fn func(time.Time)) *DatePickerView` — OnChange sets the date change callback.
- `func (d *DatePickerView) Padding(dp unit.Dp) *Styled`
- `func (d *DatePickerView) Placeholder(p string) *DatePickerView` — Placeholder sets placeholder text.
- `func (d *DatePickerView) Value() time.Time` — Value returns the selected date.

### type DebugCollector

DebugCollector builds a tree of DebugInfo during a frame.

- `func (dc *DebugCollector) FlushFrame()` — FlushFrame prints the debug tree and optionally gets AI analysis.

### type DebugInfo

DebugInfo holds the layout tree for a single widget.


### type DialogView

DialogView wraps a modal dialog overlay.

- `func Alert(title string) *DialogView` — Alert creates a simple alert dialog with just an OK button.
- `func Confirm(title string) *DialogView` — Confirm creates a confirmation dialog with Yes/No buttons.
- `func Dialog(title string) *DialogView` — Dialog creates a modal dialog with OK/Cancel buttons.
- `func (d *DialogView) CancelText(text string) *DialogView` — CancelText sets the Cancel button label.
- `func (d *DialogView) Content(view View) *DialogView` — Content sets the dialog body as a View.
- `func (d *DialogView) ContentWidget(w layout.Widget) *DialogView` — ContentWidget sets the dialog body using a raw Gio widget function.
- `func (d *DialogView) DialogWidth(w unit.Dp) *DialogView` — DialogWidth sets the dialog width.
- `func (d *DialogView) Hide()` — Hide closes the dialog.
- `func (d *DialogView) OKText(text string) *DialogView` — OKText sets the OK button label.
- `func (d *DialogView) OnResult(fn func(widget.DialogResult)) *DialogView` — OnResult sets the result callback.
- `func (d *DialogView) Show()` — Show makes the dialog visible.
- `func (d *DialogView) Visible() bool` — Visible returns whether the dialog is currently showing.

### type DrawerView

DrawerView wraps a slide-out panel overlay.

- `func Drawer(content View) *DrawerView` — Drawer creates a slide-out drawer.
- `func (d *DrawerView) Close()` — Close slides the drawer closed.
- `func (d *DrawerView) IsOpen() bool` — IsOpen returns whether the drawer is open.
- `func (d *DrawerView) Open()` — Open slides the drawer open.
- `func (d *DrawerView) RightSide() *DrawerView` — RightSide makes the drawer slide from the right.
- `func (d *DrawerView) Toggle()` — Toggle opens or closes.
- `func (d *DrawerView) Width(dp unit.Dp) *DrawerView` — Width sets the drawer width.

### type DropdownView

DropdownView wraps a DropDown.

- `func Dropdown(items ...string) *DropdownView` — Dropdown creates a selection dropdown with the given options.
- `func (d *DropdownView) DDWidth(w unit.Dp) *DropdownView` — DDWidth sets the dropdown width.
- `func (d *DropdownView) Disabled() *DropdownView` — Disabled disables the dropdown.
- `func (d *DropdownView) OnSelect(fn func(index int, item string)) *DropdownView` — OnSelect sets the selection handler.
- `func (d *DropdownView) Padding(dp unit.Dp) *Styled`
- `func (d *DropdownView) Placeholder(text string) *DropdownView` — Placeholder sets the placeholder text.
- `func (d *DropdownView) Selected() int` — Selected returns the index of the selected item (-1 if none).
- `func (d *DropdownView) SelectedText() string` — SelectedText returns the text of the selected item ("" if none).
- `func (d *DropdownView) SetItems(items []string) *DropdownView` — SetItems replaces the dropdown items at runtime (e.g.
- `func (d *DropdownView) SetSelected(index int) *DropdownView` — SetSelected sets the selected index programmatically.
- `func (d *DropdownView) Width(dp unit.Dp) *Styled`

### type IconView

IconView renders a vector icon.

- `func Icon(name widget.IconName) *IconView` — Icon creates a vector icon view.
- `func (i *IconView) Background(c color.NRGBA) *Styled`
- `func (i *IconView) Color(c color.NRGBA) *IconView` — Color sets the icon color.
- `func (i *IconView) OnTap(fn func()) *Styled`
- `func (i *IconView) Padding(dp unit.Dp) *Styled`
- `func (i *IconView) Size(dp unit.Dp) *IconView` — Size sets the icon size in Dp (default 24).
- `func (i *IconView) Width(dp unit.Dp) *Styled`

### type ImageView

ImageView renders an image.Image scaled to the specified dimensions.

- `func Image(src image.Image) *ImageView` — Image creates an image view from a Go image.Image.
- `func (i *ImageView) Background(c color.NRGBA) *Styled`
- `func (i *ImageView) Height(dp unit.Dp) *Styled`
- `func (i *ImageView) OnTap(fn func()) *Styled`
- `func (i *ImageView) Padding(dp unit.Dp) *Styled`
- `func (i *ImageView) Rounded(r unit.Dp) *ImageView` — Rounded clips the image to rounded corners.
- `func (i *ImageView) Size(w, h unit.Dp) *ImageView` — Size sets the display dimensions.
- `func (i *ImageView) Width(dp unit.Dp) *Styled`

### type InputView

InputView wraps a TextField.

- `func Input() *InputView` — Input creates a text input field.
- `func Password() *InputView` — Password creates a masked password input.
- `func Search() *InputView` — Search creates a search-styled input.
- `func (i *InputView) Background(c color.NRGBA) *Styled`
- `func (i *InputView) Compact() *InputView` — Compact selects the dense variant: ~4dp inset, hairline border, smaller corner radius.
- `func (i *InputView) Disabled() *InputView` — Disabled disables the input.
- `func (i *InputView) Error(msg string) *InputView` — Error sets error text rendered below the field in the error color and turns the border red.
- `func (i *InputView) Height(dp unit.Dp) *Styled`
- `func (i *InputView) Helper(msg string) *InputView` — Helper sets helper text rendered below the field in muted color.
- `func (i *InputView) Label(text string) *InputView` — Label names the input for accessibility services and ui/uitest, which find it by this text.
- `func (i *InputView) MinWidth(dp unit.Dp) *Styled`
- `func (i *InputView) MultiLine() *InputView` — MultiLine enables multi-line editing.
- `func (i *InputView) OnChange(fn func(string)) *InputView` — OnChange sets a callback invoked when the text changes.
- `func (i *InputView) OnSubmit(fn func(string)) *InputView` — OnSubmit sets a callback invoked when Enter is pressed (single-line mode).
- `func (i *InputView) Padding(dp unit.Dp) *Styled`
- `func (i *InputView) Placeholder(p string) *InputView` — Placeholder sets placeholder text.
- `func (i *InputView) SetValue(s string)` — SetValue sets the text content.
- `func (i *InputView) Value() string` — Value returns the current text.
- `func (i *InputView) Width(dp unit.Dp) *Styled`

### type ListViewView

ListViewView wraps a scrollable list of selectable items.

- `func ListView() *ListViewView` — ListView creates a scrollable list.
- `func (l *ListViewView) Background(c color.NRGBA) *Styled`
- `func (l *ListViewView) Empty(v View) *ListViewView` — Empty sets a view to render when the list has no items.
- `func (l *ListViewView) Height(dp unit.Dp) *Styled`
- `func (l *ListViewView) ItemWithSub(title, subtitle string) *ListViewView` — ItemWithSub adds an item with a subtitle.
- `func (l *ListViewView) Items(titles ...string) *ListViewView` — Items adds simple string items to the list.
- `func (l *ListViewView) OnSelect(fn func(int)) *ListViewView` — OnSelect sets the selection handler.
- `func (l *ListViewView) Padding(dp unit.Dp) *Styled`
- `func (l *ListViewView) Selected() int` — Selected returns the currently selected index (-1 if none).
- `func (l *ListViewView) Width(dp unit.Dp) *Styled`

### type NavigatorView

NavigatorView wraps the stack-based page navigator.

- `func Navigator() *NavigatorView` — Navigator creates a stack-based page navigator with animated transitions.
- `func (n *NavigatorView) Background(c color.NRGBA) *Styled`
- `func (n *NavigatorView) CanPop() bool` — CanPop returns true if there's a page to go back to.
- `func (n *NavigatorView) Current() string` — Current returns the current route name.
- `func (n *NavigatorView) Duration(d time.Duration) *NavigatorView` — Duration sets the transition duration.
- `func (n *NavigatorView) Padding(dp unit.Dp) *Styled`
- `func (n *NavigatorView) Pop()` — Pop goes back one page.
- `func (n *NavigatorView) Push(name string)` — Push navigates to a named route.
- `func (n *NavigatorView) Replace(name string)` — Replace replaces the current page without animation.
- `func (n *NavigatorView) Route(name string, build func() View) *NavigatorView` — Route adds a named route with a View builder.
- `func (n *NavigatorView) RouteWidget(name string, fn func(gtx layout.Context, th *theme.Theme) layout.Dimensions) *NavigatorView` — RouteWidget adds a named route with a raw Gio layout function.
- `func (n *NavigatorView) Transition(t widget.TransitionType) *NavigatorView` — Transition sets the animation style.

### type NodePaletteView

NodePaletteView is a sidebar showing the registered node types.

- `func NodePalette(catalog *widget.Catalog, onAdd func(typ string)) *NodePaletteView` — NodePalette returns a vertical sidebar listing every NodeDef in the catalog.
- `func (p *NodePaletteView) Background(cc color.NRGBA) *Styled`
- `func (p *NodePaletteView) Padding(dp unit.Dp) *Styled`
- `func (p *NodePaletteView) Width(dp unit.Dp) *Styled`

### type Option

Option configures the application.

- `func ContinuousRedraw() Option` — ContinuousRedraw makes Run draw a frame on every display refresh, as ImmyGo did before redraw-on-demand.
- `func Dark() Option` — Dark uses the dark Fluent theme.
- `func Maximized() Option` — Maximized opens the window in the host's maximized state.
- `func OnInit(fn func()) Option` — OnInit sets a function called once at startup.
- `func Size(w, h unit.Dp) Option` — Size sets the initial window dimensions.
- `func Theme(th *theme.Theme) Option` — Theme sets a custom theme.
- `func WithThemeRef(ref *ThemeRefValue) Option` — WithThemeRef enables runtime theme switching via a ThemeRefValue.

### type PolylineView

PolylineView draws a line through a series of points.

- `func Polyline(n int, at func(i int) (x, y float32)) *PolylineView` — Polyline draws a line through n points.
- `func (p *PolylineView) Background(c color.NRGBA) *Styled`
- `func (p *PolylineView) Color(c color.NRGBA) *PolylineView` — Color sets the line colour.
- `func (p *PolylineView) Height(dp unit.Dp) *Styled`
- `func (p *PolylineView) Padding(dp unit.Dp) *Styled`
- `func (p *PolylineView) StrokeWidth(dp unit.Dp) *PolylineView` — StrokeWidth sets the line width.
- `func (p *PolylineView) Width(dp unit.Dp) *Styled`

### type PortLegendView

PortLegendView lists the registered port types with their colors, useful as a small key in the sidebar so users know what each wire color means.

- `func PortLegend(cat *widget.Catalog) *PortLegendView` — PortLegend creates a port-type legend bound to the catalog.
- `func (p *PortLegendView) Background(cc color.NRGBA) *Styled`
- `func (p *PortLegendView) Padding(dp unit.Dp) *Styled`
- `func (p *PortLegendView) Width(dp unit.Dp) *Styled`

### type ProgressView

ProgressView wraps a ProgressBar.

- `func Progress(value float32) *ProgressView` — Progress creates a horizontal progress bar.
- `func (p *ProgressView) BarHeight(dp unit.Dp) *ProgressView` — BarHeight sets the bar height.
- `func (p *ProgressView) Padding(dp unit.Dp) *Styled`
- `func (p *ProgressView) SetValue(v float32)` — SetValue updates the progress (0.0 to 1.0).
- `func (p *ProgressView) Width(dp unit.Dp) *Styled`

### type PrototypeView

PrototypeView generates UI from a natural language description using AI.

- `func Prototype(description string) *PrototypeView` — Prototype creates a view from a natural language description.
- `func (p *PrototypeView) Background(c color.NRGBA) *Styled`
- `func (p *PrototypeView) Eject()` — Eject prints the generated Go source code to stdout.
- `func (p *PrototypeView) Height(dp unit.Dp) *Styled`
- `func (p *PrototypeView) Padding(dp unit.Dp) *Styled`
- `func (p *PrototypeView) Width(dp unit.Dp) *Styled`

### type RadioGroupView

RadioGroupView wraps a radio button group.

- `func RadioGroup(options ...string) *RadioGroupView` — RadioGroup creates a group of mutually exclusive radio buttons.
- `func (r *RadioGroupView) Background(c color.NRGBA) *Styled`
- `func (r *RadioGroupView) OnChange(fn func(int)) *RadioGroupView` — OnChange sets the change handler.
- `func (r *RadioGroupView) Padding(dp unit.Dp) *Styled`
- `func (r *RadioGroupView) Selected(index int) *RadioGroupView` — Selected sets the initial selection.
- `func (r *RadioGroupView) SelectedIndex() int` — SelectedIndex returns the currently selected option index (-1 if none).
- `func (r *RadioGroupView) SelectedText() string` — SelectedText returns the text of the selected option ("" if none).
- `func (r *RadioGroupView) Width(dp unit.Dp) *Styled`

### type RichTextView

RichTextView wraps styled text spans.

- `func RichText(spans ...widget.TextSpan) *RichTextView` — RichText creates rich text from styled spans.
- `func (r *RichTextView) Background(c color.NRGBA) *Styled`
- `func (r *RichTextView) Padding(dp unit.Dp) *Styled`

### type SideNavView

SideNavView wraps a sidebar navigation panel.

- `func SideNav(items ...widget.NavItem) *SideNavView` — SideNav creates a sidebar navigation.
- `func (n *SideNavView) Background(c color.NRGBA) *Styled`
- `func (n *SideNavView) Collapsed(c bool) *SideNavView` — Collapsed sets the collapsed state.
- `func (n *SideNavView) Height(dp unit.Dp) *Styled`
- `func (n *SideNavView) NavWidth(w unit.Dp) *SideNavView` — NavWidth sets the nav panel width.
- `func (n *SideNavView) OnSelect(fn func(int)) *SideNavView` — OnSelect sets the selection handler.
- `func (n *SideNavView) Padding(dp unit.Dp) *Styled`
- `func (n *SideNavView) Selected() int` — Selected returns the currently selected index.
- `func (n *SideNavView) Width(dp unit.Dp) *Styled`

### type SliderView

SliderView wraps a Slider range control.

- `func Slider(min, max, value float32) *SliderView` — Slider creates a horizontal slider with a value range.
- `func (s *SliderView) Background(c color.NRGBA) *Styled`
- `func (s *SliderView) Label(text string) *SliderView` — Label names the slider for accessibility services and ui/uitest, which find it by this text.
- `func (s *SliderView) OnChange(fn func(float32)) *SliderView` — OnChange sets the change handler.
- `func (s *SliderView) Padding(dp unit.Dp) *Styled`
- `func (s *SliderView) SetValue(v float32)` — SetValue sets the slider value (between min and max).
- `func (s *SliderView) Value() float32` — Value returns the current slider value (between min and max).
- `func (s *SliderView) Width(dp unit.Dp) *Styled`

### type SnackbarView

SnackbarView wraps the toast notification manager.

- `func SnackbarManager() *SnackbarView` — Snackbar creates a toast notification manager.
- `func (s *SnackbarView) Show(msg string)` — Show displays an info message.
- `func (s *SnackbarView) ShowError(msg string)` — ShowError displays an error message.
- `func (s *SnackbarView) ShowSuccess(msg string)` — ShowSuccess displays a success message.
- `func (s *SnackbarView) ShowWarning(msg string)` — ShowWarning displays a warning message.
- `func (s *SnackbarView) ShowWithAction(msg, action string, fn func())` — ShowWithAction displays a message with an action button.

### type State

State holds a reactive value.

- `func NewState[T any](initial T) *State[T]` — NewState creates a new reactive state with an initial value.
- `func (s *State[T]) Get() T` — Get returns the current value.
- `func (s *State[T]) Set(v T)` — Set updates the value and requests a frame to show it.
- `func (s *State[T]) Update(fn func(T) T)` — Update applies a function to the current value.
- `func (s *State[T]) Version() uint64` — Version returns the current version counter.

### type Styled

Styled wraps any View with modifiers.

- `func Frame(borderWidth float32, borderColor color.NRGBA, radius unit.Dp, child View) *Styled` — Frame wraps any view with a border and optional rounded corners.
- `func Pad(dp unit.Dp, child View) *Styled` — Pad wraps any view with padding.
- `func Style(v View) *Styled` — Style wraps any View so you can apply modifiers to it:
- `func Translate(x, y unit.Dp, child View) *Styled` — Translate draws a view moved by x and y, without changing the space it takes in its parent.
- `func (s *Styled) Background(c color.NRGBA) *Styled` — Background sets a background color.
- `func (s *Styled) Border(width float32, c color.NRGBA) *Styled` — Border adds a border around the view.
- `func (s *Styled) BorderRadius(width float32, c color.NRGBA, radius unit.Dp) *Styled` — BorderRadius adds a border with rounded corners.
- `func (s *Styled) Cursor(c pointer.Cursor) *Styled` — Cursor sets the mouse cursor when hovering over this view.
- `func (s *Styled) Focusable(tag event.Tag) *Styled` — Focusable makes a view focusable via Tab key navigation.
- `func (s *Styled) Height(dp unit.Dp) *Styled` — Height sets a fixed height.
- `func (s *Styled) Label(text string) *Styled` — Label names the view for accessibility services and ui/uitest, which find it by this text.
- `func (s *Styled) MaxHeight(dp unit.Dp) *Styled` — MaxHeight sets a maximum height.
- `func (s *Styled) MaxWidth(dp unit.Dp) *Styled` — MaxWidth sets a maximum width.
- `func (s *Styled) MinHeight(dp unit.Dp) *Styled` — MinHeight sets a minimum height.
- `func (s *Styled) MinWidth(dp unit.Dp) *Styled` — MinWidth sets a minimum width.
- `func (s *Styled) OnFocus(tag event.Tag, fn func(focused bool)) *Styled` — OnFocus adds a focus change handler.
- `func (s *Styled) OnTap(fn func()) *Styled` — OnTap makes any view tappable/clickable.
- `func (s *Styled) Opacity(alpha uint8) *Styled` — Opacity sets the view's transparency (0 = invisible, 255 = fully opaque).
- `func (s *Styled) Padding(dp unit.Dp) *Styled` — Padding adds equal padding on all sides.
- `func (s *Styled) PaddingAll(top, right, bottom, left unit.Dp) *Styled` — PaddingAll adds individual padding per side.
- `func (s *Styled) PaddingXY(h, v unit.Dp) *Styled` — PaddingXY adds horizontal and vertical padding.
- `func (s *Styled) Rounded(radius unit.Dp) *Styled` — Rounded clips the view to rounded corners.
- `func (s *Styled) Size(w, h unit.Dp) *Styled` — Size sets fixed width and height.
- `func (s *Styled) Width(dp unit.Dp) *Styled` — Width sets a fixed width.

### type TabBarView

TabBarView wraps a tab bar for tabbed navigation.

- `func TabBar(tabs ...string) *TabBarView` — TabBar creates a horizontal tab bar.
- `func (t *TabBarView) Background(c color.NRGBA) *Styled`
- `func (t *TabBarView) OnSelect(fn func(int)) *TabBarView` — OnSelect sets the tab selection handler.
- `func (t *TabBarView) Padding(dp unit.Dp) *Styled`
- `func (t *TabBarView) Selected() int` — Selected returns the currently selected tab index.
- `func (t *TabBarView) SetSelected(index int) *TabBarView` — SetSelected sets the active tab.
- `func (t *TabBarView) Width(dp unit.Dp) *Styled`

### type TextView

TextView renders text.

- `func Text(s string) *TextView` — Text creates a body text view.
- `func (t *TextView) Background(c color.NRGBA) *Styled` — Background sets a background color.
- `func (t *TextView) Bold() *TextView` — Bold sets title medium style (medium weight).
- `func (t *TextView) Caption() *TextView` — Caption sets small caption style.
- `func (t *TextView) Center() *TextView` — Center aligns text to center.
- `func (t *TextView) Color(c color.NRGBA) *TextView` — Color sets the text color.
- `func (t *TextView) Display() *TextView` — Display sets display style (largest).
- `func (t *TextView) End() *TextView` — End aligns text to end.
- `func (t *TextView) Headline() *TextView` — Headline sets large headline style.
- `func (t *TextView) Height(dp unit.Dp) *Styled` — Height sets a fixed height.
- `func (t *TextView) MaxLines(n int) *TextView` — MaxLines limits displayed lines.
- `func (t *TextView) OnTap(fn func()) *Styled` — OnTap makes the text tappable.
- `func (t *TextView) Padding(dp unit.Dp) *Styled` — Padding wraps with padding.
- `func (t *TextView) Small() *TextView` — Small sets small body style.
- `func (t *TextView) Subtitle() *TextView` — Subtitle sets the section-heading style — the tier between Headline and Bold.
- `func (t *TextView) TextStyle(s widget.LabelStyle) *TextView` — TextStyle sets an explicit label style.
- `func (t *TextView) Title() *TextView` — Title sets headline style.
- `func (t *TextView) Width(dp unit.Dp) *Styled` — Width sets a fixed width.

### type ThemeRefValue

ThemeRef provides a pointer that allows runtime theme switching.

- `func NewThemeRef(initial *theme.Theme) *ThemeRefValue` — NewThemeRef creates a switchable theme reference.
- `func (r *ThemeRefValue) Get() *theme.Theme` — Get returns the current theme.
- `func (r *ThemeRefValue) Set(th *theme.Theme)` — Set switches the active theme and requests a frame to show it.

### type ToggleView

ToggleView wraps a Toggle.

- `func Toggle(value bool) *ToggleView` — Toggle creates a toggle switch.
- `func (t *ToggleView) Background(c color.NRGBA) *Styled`
- `func (t *ToggleView) Label(text string) *ToggleView` — Label names the toggle for accessibility services and ui/uitest, which find it by this text.
- `func (t *ToggleView) OnChange(fn func(bool)) *ToggleView` — OnChange sets the change handler.
- `func (t *ToggleView) Padding(dp unit.Dp) *Styled`
- `func (t *ToggleView) SetValue(on bool)` — SetValue sets the toggle state.
- `func (t *ToggleView) Slim() *ToggleView` — Slim selects the dense variant: 28x14dp, 10dp knob.
- `func (t *ToggleView) Value() bool` — Value returns the current toggle state.

### type TooltipView

TooltipView wraps a child view with a hover tooltip.

- `func Tooltip(text string, child View) *TooltipView` — Tooltip wraps a view with a hover tooltip.
- `func (t *TooltipView) Padding(dp unit.Dp) *Styled`

### type TreeNodeView

TreeNodeView wraps a tree node for the declarative API.

- `func TreeNode(label string) *TreeNodeView` — TreeNode creates a tree node.

### type TreeViewView

TreeViewView wraps a hierarchical tree view.

- `func Tree(roots ...*widget.TreeNode) *TreeViewView` — TreeView creates a tree view with root nodes.
- `func (t *TreeViewView) Background(c color.NRGBA) *Styled`
- `func (t *TreeViewView) Empty(v View) *TreeViewView` — IndentSize sets the indentation per level.
- `func (t *TreeViewView) Height(dp unit.Dp) *Styled`
- `func (t *TreeViewView) IndentSize(dp unit.Dp) *TreeViewView`
- `func (t *TreeViewView) OnSelect(fn func(*widget.TreeNode)) *TreeViewView` — OnSelect sets the selection callback.
- `func (t *TreeViewView) Padding(dp unit.Dp) *Styled`
- `func (t *TreeViewView) Width(dp unit.Dp) *Styled`

### type View

View is anything that can be rendered.

- `func AspectRatio(ratio float32, child View) View` — AspectRatio constrains a child view to a specific width/height ratio.
- `func Empty() View` — Empty returns an invisible zero-size view.
- `func ForEach[T any](items []T, builder func(index int, item T) View) View` — ForEach creates views from a slice of data using a builder function.
- `func Group(views ...View) View` — Group composes multiple views without adding layout.
- `func If(cond bool, view View) View` — If renders the view only when the condition is true.
- `func IfElse(cond bool, ifTrue, ifFalse View) View` — IfElse renders one of two views based on a condition.
- `func Responsive(breakpoints ...Breakpoint) View` — Responsive renders different views based on the available width.
- `func Switch(index int, views ...View) View` — Switch renders a view based on an integer index.
- `func Themed(build func(th *theme.Theme) View) View` — Themed creates a view that has access to the current theme.
- `func Visible(visible bool, view View) View` — Visible renders the view normally if visible, or as an invisible spacer (still occupying space) if hidden.
- `func WithTooltip(text string, child View) View` — WithTooltip wraps a view with a hover tooltip.

### type ViewFunc

ViewFunc adapts a raw Gio layout function into a View.

- `func ScrollPersistent(list *giowidget.List, child View) ViewFunc` — ScrollPersistent creates a vertical scrollable container using the provided list widget.

### type ZAlignment

ZAlignment specifies where a child is positioned within the ZStack.


### type centeredView

Unexported; reached through the API above.

- `func Centered(child View) *centeredView` — Centered centers a view in the available space.
- `func (c *centeredView) Background(cc color.NRGBA) *Styled`
- `func (c *centeredView) Padding(dp unit.Dp) *Styled`

### type dividerView

Unexported; reached through the API above.

- `func Divider() *dividerView` — Divider creates a horizontal line separator.

### type expandedView

Unexported; reached through the API above.

- `func Expanded(child View) *expandedView` — Expanded makes a child fill all available space.

### type flexView

Unexported; reached through the API above.

- `func Flex(weight float32, child View) *flexView` — Flex wraps a child so it receives a weighted share of remaining space inside a VStack or HStack.

### type gridView

Unexported; reached through the API above.

- `func Grid(columns ...immylayout.GridLength) *gridView` — Grid creates a grid layout with column definitions.
- `func (g *gridView) Background(c color.NRGBA) *Styled`
- `func (g *gridView) Cell(row, col int, view View) *gridView` — Cell places a view at the given row and column.
- `func (g *gridView) Padding(dp unit.Dp) *Styled`
- `func (g *gridView) Rows(rows ...immylayout.GridLength) *gridView` — Rows sets the row definitions.
- `func (g *gridView) Spacing(dp unit.Dp) *gridView` — Spacing sets the gap between cells.
- `func (g *gridView) SpanCell(row, col, rowSpan, colSpan int, view View) *gridView` — SpanCell places a view spanning multiple rows/columns.

### type hstackView

Unexported; reached through the API above.

- `func HStack(children ...View) *hstackView` — HStack creates a horizontal layout of children.
- `func (h *hstackView) Background(c color.NRGBA) *Styled`
- `func (h *hstackView) Border(w float32, c color.NRGBA) *Styled`
- `func (h *hstackView) Center() *hstackView` — Center aligns children to center on the cross axis.
- `func (h *hstackView) End() *hstackView` — End aligns children to end on the cross axis.
- `func (h *hstackView) Height(dp unit.Dp) *Styled`
- `func (h *hstackView) OnTap(fn func()) *Styled`
- `func (h *hstackView) Padding(dp unit.Dp) *Styled`
- `func (h *hstackView) PaddingXY(hh, v unit.Dp) *Styled`
- `func (h *hstackView) Rounded(r unit.Dp) *Styled`
- `func (h *hstackView) Spacing(dp unit.Dp) *hstackView` — Spacing sets the gap between children (in Dp).
- `func (h *hstackView) Width(dp unit.Dp) *Styled`

### type scrollListView

Unexported; reached through the API above.

- `func ScrollList(children ...View) *scrollListView` — ScrollList creates a scrollable list from a slice of views.
- `func (s *scrollListView) Background(c color.NRGBA) *Styled`
- `func (s *scrollListView) Height(dp unit.Dp) *Styled`
- `func (s *scrollListView) Padding(dp unit.Dp) *Styled`
- `func (s *scrollListView) Spacing(dp unit.Dp) *scrollListView` — Spacing sets the gap between items.
- `func (s *scrollListView) Width(dp unit.Dp) *Styled`

### type scrollView

Unexported; reached through the API above.

- `func Scroll(child View) *scrollView` — Scroll creates a vertical scrollable container.
- `func ScrollH(child View) *scrollView` — ScrollH creates a horizontal scrollable container.
- `func (s *scrollView) Background(c color.NRGBA) *Styled`
- `func (s *scrollView) Height(dp unit.Dp) *Styled`
- `func (s *scrollView) Padding(dp unit.Dp) *Styled`
- `func (s *scrollView) Width(dp unit.Dp) *Styled`

### type spacerView

Unexported; reached through the API above.

- `func FixedSpacer(w, h unit.Dp) *spacerView` — FixedSpacer creates a spacer with a fixed size.
- `func Spacer() *spacerView` — Spacer creates a flexible space that expands to fill available room.

### type vstackView

Unexported; reached through the API above.

- `func ForEachSpaced[T any](items []T, spacing unit.Dp, builder func(index int, item T) View) *vstackView` — ForEachSpaced is like ForEach but with spacing between items.
- `func VStack(children ...View) *vstackView` — VStack creates a vertical layout of children.
- `func (v *vstackView) Background(c color.NRGBA) *Styled`
- `func (v *vstackView) Border(w float32, c color.NRGBA) *Styled`
- `func (v *vstackView) Center() *vstackView` — Center aligns children to center on the cross axis.
- `func (v *vstackView) End() *vstackView` — End aligns children to end on the cross axis.
- `func (v *vstackView) Height(dp unit.Dp) *Styled`
- `func (v *vstackView) OnTap(fn func()) *Styled`
- `func (v *vstackView) Padding(dp unit.Dp) *Styled`
- `func (v *vstackView) PaddingXY(h, v2 unit.Dp) *Styled`
- `func (v *vstackView) Rounded(r unit.Dp) *Styled`
- `func (v *vstackView) Spacing(dp unit.Dp) *vstackView` — Spacing sets the gap between children (in Dp).
- `func (v *vstackView) Width(dp unit.Dp) *Styled`

### type zstackView

Unexported; reached through the API above.

- `func ZStack() *zstackView` — ZStack overlays multiple views on top of each other with alignment control.
- `func (z *zstackView) Child(alignment ZAlignment, view View) *zstackView` — Child adds a child at the specified alignment.
- `func (z *zstackView) Padding(dp unit.Dp) *Styled` — Padding modifier bridge.
