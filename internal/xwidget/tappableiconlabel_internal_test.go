package xwidget

import (
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/stretchr/testify/assert"

	"github.com/ErikKalkoken/evebuddy/internal/xassert"
)

func TestTappableIconLabel_Tapped(t *testing.T) {
	test.NewTempApp(t)
	t.Run("should call OnTapped when tapped", func(t *testing.T) {
		// given
		var called bool
		w := NewTappableIconLabel(theme.InfoIcon(), "text", func() {
			called = true
		})
		// when
		test.Tap(w)
		// then
		assert.True(t, called)
	})
	t.Run("should do nothing when tapped without OnTapped", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(theme.InfoIcon(), "text", nil)
		// when
		test.Tap(w)
	})
}

func TestTappableIconLabel_Hover(t *testing.T) {
	test.NewTempApp(t)
	t.Run("should show hover background when tappable", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(theme.InfoIcon(), "text", func() {})
		// when
		w.MouseIn(&desktop.MouseEvent{})
		// then
		assert.True(t, w.hoover.Visible())
	})
	t.Run("should not show hover background when not tappable", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(theme.InfoIcon(), "text", nil)
		// when
		w.MouseIn(&desktop.MouseEvent{})
		// then
		assert.False(t, w.hoover.Visible())
	})
	t.Run("should hide hover background when mouse leaves", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(theme.InfoIcon(), "text", func() {})
		w.MouseIn(&desktop.MouseEvent{})
		// when
		w.MouseOut()
		// then
		assert.False(t, w.hoover.Visible())
	})
}

func TestTappableIconLabel_SetLeading(t *testing.T) {
	test.NewTempApp(t)
	t.Run("should show new icon", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(nil, "text", nil)
		// when
		w.SetLeading(theme.InfoIcon())
		// then
		assert.True(t, w.leadingIcon.Visible())
		xassert.Equal(t, theme.InfoIcon(), w.leadingIcon.Resource)
	})
	t.Run("should hide icon when nil", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(theme.InfoIcon(), "text", nil)
		// when
		w.SetLeading(nil)
		// then
		assert.False(t, w.leadingIcon.Visible())
	})
	t.Run("should hide icon when created without one", func(t *testing.T) {
		// when
		w := NewTappableIconLabel(nil, "text", nil)
		// then
		assert.False(t, w.leadingIcon.Visible())
	})
}

func TestTappableIconLabel_SetText(t *testing.T) {
	test.NewTempApp(t)
	t.Run("should set text and importance", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(nil, "old", nil)
		// when
		w.SetTextAndImportance("new", widget.DangerImportance)
		// then
		xassert.Equal(t, "new", w.label.Text)
		xassert.Equal(t, widget.DangerImportance, w.label.Importance)
	})
	t.Run("should reset importance to medium when setting text", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(nil, "old", nil)
		w.SetTextAndImportance("old", widget.DangerImportance)
		// when
		w.SetText("new")
		// then
		xassert.Equal(t, "new", w.label.Text)
		xassert.Equal(t, widget.MediumImportance, w.label.Importance)
	})
}

func TestTappableIconLabel_Trailing(t *testing.T) {
	test.NewTempApp(t)
	t.Run("should show trailing object", func(t *testing.T) {
		// given
		trailing := widget.NewLabel("trailing")
		w := NewTappableIconLabelWithTrailing(nil, trailing, "text", nil)
		// when
		objects := test.LaidOutObjects(w)
		// then
		assert.Contains(t, objects, trailing)
		assert.True(t, trailing.Visible())
	})
	t.Run("should render without trailing object", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(nil, "text", nil)
		// when
		objects := test.LaidOutObjects(w)
		// then
		var placeholders []*canvas.Rectangle
		for _, o := range objects {
			if r, ok := o.(*canvas.Rectangle); ok && r != w.hoover {
				placeholders = append(placeholders, r)
			}
		}
		if assert.Len(t, placeholders, 1) {
			assert.False(t, placeholders[0].Visible())
		}
	})
}

func TestTappableIconLabel_Refresh(t *testing.T) {
	test.NewTempApp(t)
	t.Run("should apply changed fields", func(t *testing.T) {
		// given
		w := NewTappableIconLabel(nil, "old", nil)
		w.Text = "new"
		w.Importance = widget.DangerImportance
		w.Leading = theme.InfoIcon()
		// when
		w.Refresh()
		// then
		xassert.Equal(t, "new", w.label.Text)
		xassert.Equal(t, widget.DangerImportance, w.label.Importance)
		assert.True(t, w.leadingIcon.Visible())
		xassert.Equal(t, theme.InfoIcon(), w.leadingIcon.Resource)
	})
}
