package xwidget

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	ttwidget "github.com/dweymouth/fyne-tooltip/widget"
)

// TappableIconLabel is a widget with a label and an optional icon, which can be tapped.
type TappableIconLabel struct {
	ttwidget.ToolTipWidget

	// Importance of the text.
	Importance widget.Importance

	// Leading is an optional icon in front of the text. Nil hides it.
	Leading fyne.Resource

	// The function that is called when the label is tapped.
	OnTapped func()

	// Text of the label.
	Text string

	// Trailing is an optional object after the text. Must be set before the first render.
	Trailing fyne.CanvasObject

	hoover      *canvas.Rectangle
	label       *widget.Label
	leadingIcon *widget.Icon
}

var _ fyne.Tappable = (*TappableIconLabel)(nil)
var _ desktop.Hoverable = (*TappableIconLabel)(nil)

// NewTappableIconLabel returns a new TappableIconLabel. A nil leading hides the icon.
func NewTappableIconLabel(leading fyne.Resource, text string, tapped func()) *TappableIconLabel {
	return NewTappableIconLabelWithTrailing(leading, nil, text, tapped)
}

// NewTappableIconLabelWithTrailing returns a new TappableIconLabel with an object after the text.
func NewTappableIconLabelWithTrailing(leading fyne.Resource, trailing fyne.CanvasObject, text string, tapped func()) *TappableIconLabel {
	w := &TappableIconLabel{
		hoover:      canvas.NewRectangle(color.Transparent),
		label:       widget.NewLabel(""),
		Leading:     leading,
		leadingIcon: widget.NewIcon(iconBlankSvg),
		OnTapped:    tapped,
		Text:        text,
		Trailing:    trailing,
	}
	w.ExtendBaseWidget(w)
	w.hoover.Hide()
	w.updateContent()
	return w
}

func (w *TappableIconLabel) CreateRenderer() fyne.WidgetRenderer {
	w.updateStyle()
	trailing := w.Trailing
	if trailing == nil {
		trailing = canvas.NewRectangle(color.Transparent)
		trailing.Hide()
	}
	p := w.Theme().Size(theme.SizeNamePadding)
	c := container.NewStack(
		w.hoover,
		container.New(layout.NewCustomPaddedLayout(0, 0, 2*p, p),
			container.New(layout.NewCustomPaddedHBoxLayout(0),
				container.NewVBox(layout.NewSpacer(), w.leadingIcon, layout.NewSpacer()),
				container.NewVBox(layout.NewSpacer(), w.label, layout.NewSpacer()),
				container.NewVBox(layout.NewSpacer(), trailing, layout.NewSpacer()),
			)),
	)
	return widget.NewSimpleRenderer(c)
}

func (w *TappableIconLabel) Refresh() {
	w.updateContent()
	w.updateStyle()
	w.hoover.Refresh()
	w.leadingIcon.Refresh()
	w.label.Refresh()
	w.BaseWidget.Refresh()
}

func (w *TappableIconLabel) updateContent() {
	w.label.Text = w.Text
	w.label.Importance = w.Importance
	if w.Leading == nil {
		w.leadingIcon.Hide()
		return
	}
	w.leadingIcon.Resource = w.Leading
	w.leadingIcon.Show()
}

func (w *TappableIconLabel) updateStyle() {
	th := w.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	w.hoover.FillColor = th.Color(theme.ColorNameHover, v)
	w.hoover.CornerRadius = th.Size(theme.SizeNameButtonRadius)
}

// SetLeading updates the leading icon. A nil icon hides it.
func (w *TappableIconLabel) SetLeading(icon fyne.Resource) {
	w.Leading = icon
	w.Refresh()
}

// SetText updates the label's text. And resets its importance to medium.
func (w *TappableIconLabel) SetText(text string) {
	w.SetTextAndImportance(text, widget.MediumImportance)
}

// SetTextAndImportance updates the label's text and importance.
func (w *TappableIconLabel) SetTextAndImportance(text string, importance widget.Importance) {
	w.Text = text
	w.Importance = importance
	w.Refresh()
}

func (w *TappableIconLabel) Tapped(_ *fyne.PointEvent) {
	if w.OnTapped != nil {
		w.OnTapped()
	}
}

func (w *TappableIconLabel) MouseIn(e *desktop.MouseEvent) {
	w.ToolTipWidget.MouseIn(e)
	if w.OnTapped != nil {
		w.hoover.Show()
	}
}

func (w *TappableIconLabel) MouseMoved(e *desktop.MouseEvent) {
	w.ToolTipWidget.MouseMoved(e)
}

func (w *TappableIconLabel) MouseOut() {
	w.ToolTipWidget.MouseOut()
	w.hoover.Hide()
}
