package myarc

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChoiceProps is shared by the boolean controls. Disabled is a binding.
type ChoiceProps struct {
	Disabled func() bool
}

// Checkbox binds a check box to checked and shows text beside it.
func Checkbox(checked *ui.Signal[bool], text string, p ChoiceProps) ui.Element {
	el := ui.Checkbox(checked, text).Style(s.Of(s.Gap(8), s.Radius(CornerRadius(SizeSM))))
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	return el
}

// Switch binds a switch to on and shows text beside it.
func Switch(on *ui.Signal[bool], text string, p ChoiceProps) ui.Element {
	el := ui.Switch(on, text).Style(s.Of(s.Gap(8), s.Radius(999)))
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	return el
}

// SegmentedControl is an Arc-styled segmented control bound to an index.
func SegmentedControl(selected *ui.Signal[int], labels ...string) *ui.ChoiceElement {
	el := ui.Segmented(selected, labels...)
	el.Style(s.Of(
		s.Padding(3),
		s.Radius(CornerRadius(SizeMD)),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Gap(2),
	))
	return el
}

// Tabs is an Arc-styled tab strip bound to an index.
func Tabs(selected *ui.Signal[int], labels ...string) *ui.ChoiceElement {
	el := ui.Tabs(selected, labels...)
	el.Style(s.Of(s.Gap(4), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)))
	return el
}
