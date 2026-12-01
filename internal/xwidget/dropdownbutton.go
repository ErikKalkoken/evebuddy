package xwidget

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	ttwidget "github.com/dweymouth/fyne-tooltip/widget"
)

// DropDownButton is a button showing a title and a dropdown arrow, which opens a menu of actions.
// It looks like a [widget.Select], but has no selected value.
// Without menu items it behaves like a plain label.
type DropDownButton struct {
	ttwidget.ToolTipWidget

	// Title is the shown text. The tooltip shows the full title in case it is truncated.
	Title string

	background   *canvas.Rectangle
	hovered      bool
	label        *widget.Label
	menu         *fyne.Menu
	trailingIcon *widget.Icon
}

var _ fyne.Tappable = (*DropDownButton)(nil)
var _ desktop.Hoverable = (*DropDownButton)(nil)
var _ desktop.Cursorable = (*DropDownButton)(nil)

// NewDropDownButton returns a new DropDownButton without title and menu.
func NewDropDownButton() *DropDownButton {
	w := &DropDownButton{
		background:   canvas.NewRectangle(color.Transparent),
		label:        widget.NewLabel(""),
		menu:         fyne.NewMenu(""),
		trailingIcon: widget.NewIcon(theme.MenuDropDownIcon()),
	}
	w.ExtendBaseWidget(w)
	w.label.Truncation = fyne.TextTruncateEllipsis
	w.label.TextStyle.Bold = true
	w.trailingIcon.Hide()
	w.updateStyling()
	return w
}

func (w *DropDownButton) CreateRenderer() fyne.WidgetRenderer {
	w.updateStyling()
	return &dropDownButtonRenderer{w: w}
}

func (w *DropDownButton) Refresh() {
	w.label.Text = w.Title
	w.SetToolTip(w.Title) // keep tooltip in sync with title
	w.label.Refresh()
	w.updateStyling()
	w.background.Refresh()
	w.BaseWidget.Refresh()
}

// updateStyling mirrors the colors of [widget.Select].
func (w *DropDownButton) updateStyling() {
	th := w.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	w.background.CornerRadius = th.Size(theme.SizeNameInputRadius)
	if w.hovered && w.hasMenu() {
		w.background.FillColor = th.Color(theme.ColorNameHover, v)
	} else {
		w.background.FillColor = th.Color(theme.ColorNameInputBackground, v)
	}
}

// SetMenu sets the menu items. Without items the dropdown arrow is hidden and taps are ignored.
func (w *DropDownButton) SetMenu(it []*fyne.MenuItem) {
	w.menu.Items = it
	w.menu.Refresh()
	if w.hasMenu() {
		w.trailingIcon.Show()
	} else {
		w.trailingIcon.Hide()
	}
	w.Refresh()
}

// SetTitle sets the shown text.
func (w *DropDownButton) SetTitle(s string) {
	w.Title = s
	w.Refresh()
}

func (w *DropDownButton) Tapped(_ *fyne.PointEvent) {
	if !w.hasMenu() {
		return
	}
	ShowPopUpMenuBelowLeading(w, w.menu)
}

func (w *DropDownButton) Cursor() desktop.Cursor {
	if w.hovered && w.hasMenu() {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

func (w *DropDownButton) MouseIn(me *desktop.MouseEvent) {
	w.ToolTipWidget.MouseIn(me)
	w.setHovered(true)
}

func (w *DropDownButton) MouseMoved(me *desktop.MouseEvent) {
	w.ToolTipWidget.MouseMoved(me)
}

func (w *DropDownButton) MouseOut() {
	w.ToolTipWidget.MouseOut()
	w.setHovered(false)
}

// setHovered updates the hover only when the state changes, since mouse events fire often.
func (w *DropDownButton) setHovered(v bool) {
	if w.hovered == v {
		return
	}
	w.hovered = v
	w.updateStyling()
	w.background.Refresh()
}

func (w *DropDownButton) hasMenu() bool {
	return len(w.menu.Items) > 0
}

// dropDownButtonRenderer mirrors the layout of [widget.Select].
type dropDownButtonRenderer struct {
	w *DropDownButton
}

func (r *dropDownButtonRenderer) Destroy() {}

func (r *dropDownButtonRenderer) Layout(size fyne.Size) {
	th := r.w.Theme()
	p := th.Size(theme.SizeNamePadding)
	innerPad := th.Size(theme.SizeNameInnerPadding)
	iconSize := th.Size(theme.SizeNameInlineIcon)
	r.w.background.Resize(size)
	iconPos := fyne.NewPos(size.Width-iconSize-innerPad, (size.Height-iconSize)/2)
	r.w.trailingIcon.Resize(fyne.NewSquareSize(iconSize))
	r.w.trailingIcon.Move(iconPos)
	// the label's own inner padding of innerPad leaves the same text inset as the select
	labelHeight := r.w.label.MinSize().Height
	r.w.label.Resize(fyne.NewSize(iconPos.X+innerPad-p, labelHeight))
	r.w.label.Move(fyne.NewPos(0, (size.Height-labelHeight)/2))
}

func (r *dropDownButtonRenderer) MinSize() fyne.Size {
	th := r.w.Theme()
	innerPad := th.Size(theme.SizeNameInnerPadding)
	s := r.w.label.MinSize()
	return fyne.NewSize(s.Width+th.Size(theme.SizeNameInlineIcon)+innerPad, s.Height)
}

func (r *dropDownButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.w.background, r.w.label, r.w.trailingIcon}
}

func (r *dropDownButtonRenderer) Refresh() {
	r.Layout(r.w.Size())
	canvas.Refresh(r.w)
}
