package myarc

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputProps is shared by Input, Textarea and SearchField. Invalid and
// Disabled are bindings: pass functions that read the signals they depend on.
type InputProps struct {
	Placeholder string
	Label       string
	Size        Size
	Invalid     func() bool
	Disabled    func() bool
	Prefix      func()
	Suffix      func()
	OnSubmit    func()
}

func fieldStyle(p InputProps) s.Attr {
	attrs := []s.Attr{
		s.Padding(PaddingY(p.Size)-1, PaddingX(p.Size)),
		s.Radius(CornerRadius(p.Size)),
		s.FontSize(FontSize(p.Size)),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderWidth(2), s.BorderColor(s.Palette.Focus)),
		FocusRing,
		DisabledStyle,
	}
	if p.Invalid != nil {
		attrs = append(attrs, s.When(p.Invalid, s.BorderColor(s.Palette.Danger)))
	}
	return s.Of(attrs...)
}

// Input binds a single-line text field to value.
func Input(value *ui.Signal[string], p InputProps) *ui.TextInputElement {
	el := ui.TextInput(value).Placeholder(p.Placeholder)
	if p.Label != "" {
		el.Label(p.Label)
	}
	if p.OnSubmit != nil {
		el.OnSubmit(p.OnSubmit)
	}
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	el.Style(fieldStyle(p))
	return el
}

// Textarea binds a multi-line text field to value.
func Textarea(value *ui.Signal[string], p InputProps) *ui.TextAreaElement {
	el := ui.TextArea(value).Placeholder(p.Placeholder)
	if p.Label != "" {
		el.Label(p.Label)
	}
	el.Style(s.Of(fieldStyle(p), s.MinHeight(88)))
	return el
}

// SearchField is an input with a clear action while it holds text.
func SearchField(value *ui.Signal[string], p InputProps) ui.Element {
	box := ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center)))
	box.Children(func() {
		if p.Prefix != nil {
			p.Prefix()
		}
		Input(value, p)
		ui.Show(func() bool { return value.Get() != "" }, func() {
			IconButton("Clear search", func() { ui.Text("×") }, ButtonProps{
				Variant: VariantGhost,
				Size:    SizeSM,
				OnClick: func() { value.Set("") },
			})
		})
		if p.Suffix != nil {
			p.Suffix()
		}
	})
	return box
}
