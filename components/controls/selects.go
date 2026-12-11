package controls

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// MorphSelectProps describes a MorphSelect trigger.
type MorphSelectProps struct {
	Label       string
	Placeholder string
	Disabled    func() bool
}

// MorphSelect is a select whose trigger turns into its filtered list: MyGo's
// Combobox keeps the focus in the field while the user types, filters the
// options as they type and moves a highlight through them with the arrows.
// The control animates its style changes so the morph follows Arc's pace.
func MorphSelect(selected *ui.Signal[string], options []string, p MorphSelectProps) *ui.TextInputElement {
	el := ui.Combobox(selected, options)
	if p.Label != "" {
		el.Label(p.Label)
	}
	if p.Placeholder != "" {
		el.Placeholder(p.Placeholder)
	}
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	el.Style(s.Of(
		myarc.ControlStyle(myarc.VariantOutline, myarc.SizeMD),
		s.MinWidth(180),
		ui.Animate(myarc.SmoothTransition()),
	))
	return el
}
