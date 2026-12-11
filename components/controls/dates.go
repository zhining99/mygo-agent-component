package controls

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// CalendarProps describes an inline month calendar.
type CalendarProps struct {
	Label    string
	Browse   bool
	OnChoose func(time.Time)
	Disabled func() bool
}

// Calendar is a compact month view using MyGo's Calendar: a click or arrow key
// chooses a day, Page Up and Page Down turn months, and the selected day keeps
// its time of day. Browse makes the keys move the cursor without choosing.
func Calendar(date *ui.Signal[time.Time], p CalendarProps) *ui.CalendarElement {
	el := ui.Calendar(date)
	if p.Browse {
		el.Browse()
	}
	if p.OnChoose != nil {
		el.OnChoose(p.OnChoose)
	}
	if p.Label != "" {
		el.Label(p.Label)
	}
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	el.Style(s.Of(
		myarc.CardStyle,
		s.MaxWidth(320),
		ui.Animate(myarc.SmoothTransition()),
	))
	return el
}

// DatePickerProps describes a date field.
type DatePickerProps struct {
	Label       string
	Description string
	Error       func() string
	Disabled    func() bool
}

// DatePicker chooses a date without leaving the surrounding form. MyGo's
// DateInput is a field that opens its own calendar below it, so the field
// keeps its context while the calendar supplies the keyboard behavior.
func DatePicker(date *ui.Signal[time.Time], p DatePickerProps) ui.Element {
	makeInput := func() {
		input := ui.DateInput(date).Style(myarc.ControlStyle(myarc.VariantOutline, myarc.SizeMD))
		if p.Disabled != nil {
			input.Disabled(p.Disabled)
		}
	}
	if p.Label == "" {
		return ui.DateInput(date).Style(myarc.ControlStyle(myarc.VariantOutline, myarc.SizeMD))
	}
	field := ui.Field(p.Label, makeInput)
	if p.Description != "" {
		field.Description(p.Description)
	}
	if p.Error != nil {
		field.Error(p.Error)
	}
	return field.Element
}

// DateRangePreset is a named range computed when the user picks it.
type DateRangePreset struct {
	Label string
	Range func() ui.DateRange
}

// DateRangePickerProps describes a range field.
type DateRangePickerProps struct {
	Label    string
	Months   int
	Presets  []DateRangePreset
	Disabled func() bool
	OnChoose func(ui.DateRange)
}

// DateRangePicker picks a start and end day. MyGo's DateRangeInput grows a
// two-month RangeCalendar from its field; the optional presets are buttons
// that set the same signal, so both routes stay in sync.
func DateRangePicker(r *ui.Signal[ui.DateRange], p DateRangePickerProps) ui.Element {
	col := ui.Column().Style(s.Of(s.Gap(10), s.Align(s.Stretch)))
	col.Children(func() {
		if len(p.Presets) > 0 {
			ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true))).Children(func() {
				for _, preset := range p.Presets {
					chosen := preset.Range
					myarc.Button(preset.Label, myarc.ButtonProps{
						Variant: myarc.VariantOutline,
						Size:    myarc.SizeSM,
						OnClick: func() {
							if chosen != nil {
								r.Set(chosen())
							}
						},
					})
				}
			})
		}
		makeInput := func() {
			input := ui.DateRangeInput(r).Style(myarc.ControlStyle(myarc.VariantOutline, myarc.SizeMD))
			if p.Disabled != nil {
				input.Disabled(p.Disabled)
			}
		}
		if p.Label != "" {
			ui.Field(p.Label, makeInput)
		} else {
			makeInput()
		}
	})
	if p.OnChoose != nil {
		first := true
		ui.Watch(r.Get, func(v, prev ui.DateRange) {
			if first {
				first = false
				return
			}
			if v == prev {
				return
			}
			p.OnChoose(v)
		})
	}
	return col
}

// TimePickerProps describes a time field.
type TimePickerProps struct {
	Label       string
	Description string
	Error       func() string
	Disabled    func() bool
}

// TimePicker chooses a time of day. MyGo's TimeInput gives each segment its
// own focus, arrow keys that step the clock and typing that moves from hours
// to minutes, which is the sensible keyboard behavior Arc's picker asks for.
func TimePicker(tm *ui.Signal[time.Time], p TimePickerProps) ui.Element {
	makeInput := func() {
		input := ui.TimeInput(tm).Style(myarc.ControlStyle(myarc.VariantOutline, myarc.SizeMD))
		if p.Disabled != nil {
			input.Disabled(p.Disabled)
		}
	}
	if p.Label == "" {
		return ui.TimeInput(tm).Style(myarc.ControlStyle(myarc.VariantOutline, myarc.SizeMD))
	}
	field := ui.Field(p.Label, makeInput)
	if p.Description != "" {
		field.Description(p.Description)
	}
	if p.Error != nil {
		field.Error(p.Error)
	}
	return field.Element
}
