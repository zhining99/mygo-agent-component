// Package fields implements Arc's free-text and special inputs with MyGo's
// retained UI. Values are bound with *ui.Signal values; validation and other
// changing properties are passed as functions so views never read a signal
// while they are built.
package fields

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// FieldProps holds the appearance and validation shared by the inputs in
// this package. Invalid and Message are bindings: a function may read the
// signals it depends on, but the view itself does not.
type FieldProps struct {
	Label       string
	Placeholder string
	Size        myarc.Size
	Invalid     func() bool
	Message     func() string
	Disabled    func() bool
}

// fieldStyle is the Arc field surface: a calm editable border that follows
// Invalid and dims when Disabled.
func fieldStyle(p FieldProps) s.Attr {
	attrs := []s.Attr{
		s.Padding(myarc.PaddingY(p.Size)-1, myarc.PaddingX(p.Size)),
		s.Radius(myarc.CornerRadius(p.Size)),
		s.FontSize(myarc.FontSize(p.Size)),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderWidth(2), s.BorderColor(s.Palette.Focus)),
		myarc.FocusRing,
		myarc.DisabledStyle,
	}
	if p.Invalid != nil {
		attrs = append(attrs, s.When(p.Invalid, s.BorderColor(s.Palette.Danger)))
	}
	return s.Of(attrs...)
}

// fieldShell adds the visible label and validation message around a control.
func fieldShell(p FieldProps, control func()) ui.Element {
	col := ui.Column().Style(s.Of(s.Gap(4)))
	col.Children(func() {
		if p.Label != "" {
			ui.Text(p.Label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
		}
		control()
		if p.Invalid != nil && p.Message != nil {
			ui.Show(func() bool { return p.Invalid() }, func() {
				ui.Text(p.Message).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
		}
	})
	return col
}

// invalidBinding combines an explicit validation binding with a local one.
func invalidBinding(p FieldProps, local func() bool) func() bool {
	return func() bool {
		if local != nil && local() {
			return true
		}
		return p.Invalid != nil && p.Invalid()
	}
}
