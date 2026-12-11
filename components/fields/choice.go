package fields

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// SelectProps configures Select.
type SelectProps struct {
	FieldProps
	// Options is a binding so a select can follow a changing list.
	Options func() []string
	// OnChange runs when the choice changes, not as the view is built.
	OnChange func(string)
}

// Select is a compact single-choice field. MyGo's Select supplies the
// keyboard-driven popup; this wrapper adds Arc's label, field surface and
// validation message.
func Select(value *ui.Signal[string], p SelectProps) ui.Element {
	options := p.Options
	if options == nil {
		options = func() []string { return nil }
	}
	notify(value, p.OnChange)
	return fieldShell(p.FieldProps, func() {
		sel := ui.Select(value, options).Label(p.Label).Style(fieldStyle(p.FieldProps))
		if p.Disabled != nil {
			sel.Disabled(p.Disabled)
		}
	})
}

// ComboBoxProps configures ComboBox.
type ComboBoxProps struct {
	FieldProps
	Options  func() []string
	OnChange func(string)
}

// ComboBox is a text field that filters and chooses from a list without
// leaving the field. It is MyGo's Combobox with Arc's field treatment.
func ComboBox(value *ui.Signal[string], p ComboBoxProps) ui.Element {
	options := p.Options
	if options == nil {
		options = func() []string { return nil }
	}
	notify(value, p.OnChange)
	return fieldShell(p.FieldProps, func() {
		in := ui.Combobox(value, options)
		in.Placeholder(p.Placeholder).Style(fieldStyle(p.FieldProps)).Label(p.Label)
		if p.Disabled != nil {
			in.Disabled(p.Disabled)
		}
	})
}

// MultiSelectProps configures MultiSelect.
type MultiSelectProps struct {
	FieldProps
	Options  func() []string
	OnChange func([]string)
}

// MultiSelect keeps several choices readable in one field. MyGo's
// MultiSelect manages the popup and writes selected in option order.
func MultiSelect(value *ui.Signal[[]string], p MultiSelectProps) ui.Element {
	options := p.Options
	if options == nil {
		options = func() []string { return nil }
	}
	if p.OnChange != nil {
		first := true
		ui.WatchFunc(value.Get, func(v, prev []string) {
			if first {
				first = false
				return
			}
			p.OnChange(v)
		}, func(a, b []string) bool { return len(a) == len(b) && sameStrings(a, b) })
	}
	return fieldShell(p.FieldProps, func() {
		sel := ui.MultiSelect(value, options).Placeholder(p.Placeholder).Label(p.Label).Style(fieldStyle(p.FieldProps))
		if p.Disabled != nil {
			sel.Disabled(p.Disabled)
		}
	})
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SkipInputProps configures SkipInput. Max reports the last valid one-based
// position; OnSkip receives the zero-based index the user jumped to.
type SkipInputProps struct {
	FieldProps
	Max    func() int
	OnSkip func(index int)
}

// SkipInput is the free-text adaptation of Arc's skip control: type a
// position and press Enter (or press Skip) to jump there without scrolling
// a long list. current holds the zero-based index.
func SkipInput(current *ui.Signal[int], p SkipInputProps) ui.Element {
	draft := ui.NewSignal("")
	ui.Watch(current.Get, func(v, _ int) { draft.Set(strconv.Itoa(v + 1)) })

	position := func() (int, bool) {
		n, err := strconv.Atoi(strings.TrimSpace(draft.Peek()))
		return n, err == nil && n >= 1 && (p.Max == nil || n <= p.Max())
	}
	outOfRange := func() bool {
		text := strings.TrimSpace(draft.Get())
		if text == "" {
			return false
		}
		n, err := strconv.Atoi(text)
		if err != nil {
			return true
		}
		return n < 1 || (p.Max != nil && n > p.Max())
	}
	commit := func() {
		n, ok := position()
		if !ok {
			return
		}
		index := n - 1
		current.Set(index)
		if p.OnSkip != nil {
			p.OnSkip(index)
		}
	}
	invalid := invalidBinding(p.FieldProps, outOfRange)
	props := p.FieldProps
	props.Invalid = invalid

	return fieldShell(props, func() {
		row := ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center)))
		row.Children(func() {
			in := ui.TextInput(draft).Placeholder(p.Placeholder).OnSubmit(commit).Label(p.Label).
				Style(s.Of(fieldStyle(props), s.MinWidth(72)))
			if p.Disabled != nil {
				in.Disabled(p.Disabled)
			}
			ui.Button("Skip").Label("Skip to position").OnClick(commit).Style(s.Of(
				s.Padding(myarc.PaddingY(props.Size), myarc.PaddingX(props.Size)),
				s.Radius(myarc.CornerRadius(props.Size)), s.Background(s.Palette.Accent),
				s.TextColor(s.Palette.AccentText), myarc.FocusRing, myarc.DisabledStyle,
			))
		})
	})
}

// notify runs fn after the first value of a comparable signal, so a view
// does not report its initial state as a user change.
func notify[T comparable](value *ui.Signal[T], fn func(T)) {
	if fn == nil {
		return
	}
	first := true
	ui.Watch(value.Get, func(v, prev T) {
		if first {
			first = false
			return
		}
		if v != prev {
			fn(v)
		}
	})
}
