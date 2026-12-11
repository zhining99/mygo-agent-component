package myarc

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonProps describes the look and behavior of an Arc-style button.
// Disabled and Loading are bindings: pass a function that reads the
// signals they depend on, never a value read in the view body.
type ButtonProps struct {
	Variant  Variant
	Size     Size
	Disabled func() bool
	Loading  func() bool
	OnClick  func()
	Icon     func()
	Children func()
}

// Button makes a button with Arc's variants and sizes. It is a MyGo button
// underneath, so it keeps keyboard activation and assistive labels.
func Button[V ui.StringValue](label V, p ButtonProps) ui.Element {
	el := ui.Button("").Label(label)
	if p.OnClick != nil {
		el.OnClick(p.OnClick)
	}
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	if p.Loading != nil {
		el.Disabled(func() bool {
			if p.Disabled != nil && p.Disabled() {
				return true
			}
			return p.Loading()
		})
	}
	el.Style(s.Of(ControlStyle(p.Variant, p.Size), s.Gap(6)))
	el.Children(func() {
		if p.Icon != nil {
			p.Icon()
		}
		if p.Loading == nil {
			ui.Text(label)
		} else {
			ui.Show(p.Loading,
				func() { ui.Spinner().Style(s.Width(13), s.Height(13)) },
				func() { ui.Text(label) },
			)
		}
		if p.Children != nil {
			p.Children()
		}
	})
	return el
}

// IconButton makes a square button whose accessible name is label.
func IconButton[V ui.StringValue](label V, icon func(), p ButtonProps) ui.Element {
	p.Size = SizeIcon
	p.Icon = icon
	return Button(label, p)
}

// SubmitButton is the primary action of a form or dialog.
func SubmitButton[V ui.StringValue](label V, p ButtonProps) ui.Element {
	p.Variant = VariantDefault
	return Button(label, p)
}

// GhostButton is a quiet action, as Arc's ghost button.
func GhostButton[V ui.StringValue](label V, p ButtonProps) ui.Element {
	p.Variant = VariantGhost
	return Button(label, p)
}
