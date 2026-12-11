// Package controls ports Arc's free choice and picker components to MyGo's
// retained UI. Views here run once; changing values are bound through signals
// and reactive functions rather than read while a view is built.
package controls

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// RadioOption is one choice in a RadioGroup. Value is compared with the
// selected signal; Label is what the user sees and what assistive technology
// reads.
type RadioOption[T comparable] struct {
	Value    T
	Label    string
	Disabled func() bool
}

// RadioGroupProps controls a RadioGroup's name and layout.
type RadioGroupProps struct {
	Label      string
	Horizontal bool
	Disabled   func() bool
}

// RadioGroup chooses one of options, using MyGo's radio group so a single Tab
// stop and the arrow keys match Arc's keyboard behavior.
func RadioGroup[T comparable](selected *ui.Signal[T], options []RadioOption[T], p RadioGroupProps) ui.Element {
	dir := s.Vertical
	if p.Horizontal {
		dir = s.Horizontal
	}
	el := ui.RadioGroup(func() {
		for _, opt := range options {
			radio := ui.Radio(selected, opt.Value, opt.Label)
			if opt.Disabled != nil {
				radio.Disabled(opt.Disabled)
			}
		}
	}).Style(s.Of(s.Gap(8), s.Direction(dir)))
	if p.Label != "" {
		el.Label(p.Label)
	}
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	return el
}

// RadioCardOption is one selectable card in RadioCards.
type RadioCardOption[T comparable] struct {
	Value       T
	Title       string
	Description string
	Price       string
	Disabled    func() bool
}

// RadioCardsProps controls the name and orientation of a RadioCards group.
type RadioCardsProps struct {
	Label string
}

// RadioCards renders radio choices as full cards. MyGo has no card-shaped
// radio, so each choice is a RadioBase with card content and a checked style;
// the surrounding RadioGroup keeps one Tab stop and arrow-key selection.
func RadioCards[T comparable](selected *ui.Signal[T], options []RadioCardOption[T], p RadioCardsProps) ui.Element {
	el := ui.RadioGroup(func() {
		for _, opt := range options {
			card := ui.RadioBase(selected, opt.Value).Label(opt.Title)
			card.Style(s.Of(
				myarc.CardStyle,
				s.Gap(4),
				s.MinWidth(180),
				s.Checked(
					s.BorderColor(s.Palette.Accent),
					s.Background(s.Palette.Accent.Alpha(0.08)),
				),
				ui.Animate(myarc.SmoothTransition()),
			))
			if opt.Disabled != nil {
				card.Disabled(opt.Disabled)
			}
			card.Children(func() {
				ui.Text(opt.Title).Style(s.FontWeight(s.Semibold))
				if opt.Description != "" {
					ui.Text(opt.Description).Style(myarc.MutedStyle, s.FontSize(12))
				}
				if opt.Price != "" {
					ui.Text(opt.Price).Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
				}
			})
		}
	}).Style(s.Of(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Stretch)))
	if p.Label != "" {
		el.Label(p.Label)
	}
	return el
}

// ToggleItem is one button in a ToggleGroup, bound to its own pressed state.
type ToggleItem struct {
	Label    string
	On       *ui.Signal[bool]
	Disabled func() bool
}

// ToggleGroupProps controls the name and width of a ToggleGroup.
type ToggleGroupProps struct {
	Label string
	Fill  bool
}

// ToggleGroup is a row of independent toggles, as a formatting toolbar. Arc's
// single-choice variant is a SegmentedControl; MyGo's ToggleGroup supplies the
// joined look and the arrow-key navigation between the buttons here.
func ToggleGroup(items []ToggleItem, p ToggleGroupProps) *ui.ChoiceElement {
	el := ui.ToggleGroup(func() {
		for _, item := range items {
			toggle := ui.Toggle(item.On, item.Label)
			if item.Disabled != nil {
				toggle.Disabled(item.Disabled)
			}
		}
	})
	el.Style(s.Of(
		s.Gap(2),
		s.Padding(3),
		s.Radius(myarc.CornerRadius(myarc.SizeMD)),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	))
	if p.Label != "" {
		el.Label(p.Label)
	}
	if p.Fill {
		el.FillEqually()
	}
	return el
}

// ChipGroupProps controls a ChipGroup's name and change notification.
type ChipGroupProps struct {
	Label    string
	Disabled func() bool
	OnChange func([]string)
}

// ChipGroup selects any number of facet chips. MyGo's toggles hold one bool
// each, so this group keeps a bool signal per chip and derives the shared
// []string selection from them, and back again when the app sets it.
func ChipGroup(selected *ui.Signal[[]string], options []string, p ChipGroupProps) ui.Element {
	states := make([]*ui.Signal[bool], len(options))
	for i := range options {
		states[i] = ui.NewSignal(false)
	}

	updating := false
	ui.WatchFunc(selected.Get, func(v, _ []string) {
		if updating {
			return
		}
		updating = true
		defer func() { updating = false }()
		for i, state := range states {
			want := slices.Contains(v, options[i])
			if state.Peek() != want {
				state.Set(want)
			}
		}
	}, func(a, b []string) bool { return slices.Equal(a, b) })

	if len(states) > 0 {
		first := true
		ui.WatchFunc(func() []bool {
			out := make([]bool, len(states))
			for i, state := range states {
				out[i] = state.Get()
			}
			return out
		}, func(v, _ []bool) {
			if first {
				first = false
				return
			}
			if updating {
				return
			}
			out := make([]string, 0, len(v))
			for i, on := range v {
				if on {
					out = append(out, options[i])
				}
			}
			updating = true
			defer func() { updating = false }()
			if !slices.Equal(out, selected.Peek()) {
				selected.Set(out)
			}
			if p.OnChange != nil {
				p.OnChange(out)
			}
		}, func(a, b []bool) bool { return slices.Equal(a, b) })
	}

	el := ui.ToggleGroup(func() {
		for i, state := range states {
			toggle := ui.Toggle(state, options[i]).Style(s.Of(
				s.Radius(999),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent)),
				ui.Animate(myarc.SmoothTransition()),
			))
			if p.Disabled != nil {
				toggle.Disabled(p.Disabled)
			}
		}
	}).Style(s.Of(s.Gap(6), s.Wrap(true)))
	if p.Label != "" {
		el.Label(p.Label)
	}
	return el
}

// BillingProps describes a monthly/yearly switch and the prices it swaps.
type BillingProps struct {
	Label        string
	MonthlyLabel string
	YearlyLabel  string
	MonthlyPrice string
	YearlyPrice  string
	Savings      string
	OnChange     func(yearly bool)
}

// BillingToggle switches between monthly and yearly billing, showing the
// matching price and a savings badge. The labels come from MyGo's Segmented,
// so the switch keeps its keyboard and assistive behavior; the price and
// badge are bindings, so they roll with the selection without rebuilding it.
func BillingToggle(yearly *ui.Signal[bool], p BillingProps) ui.Element {
	monthly := p.MonthlyLabel
	if monthly == "" {
		monthly = "Monthly"
	}
	yearlyLabel := p.YearlyLabel
	if yearlyLabel == "" {
		yearlyLabel = "Yearly"
	}
	plan := ui.NewSignal(0)
	ui.Watch(yearly.Get, func(v, _ bool) {
		want := 0
		if v {
			want = 1
		}
		if plan.Peek() != want {
			plan.Set(want)
		}
	})
	ui.Watch(plan.Get, func(v, _ int) {
		want := v == 1
		if yearly.Peek() != want {
			yearly.Set(want)
		}
	})
	if p.OnChange != nil {
		first := true
		ui.Watch(yearly.Get, func(v, _ bool) {
			if first {
				first = false
				return
			}
			p.OnChange(v)
		})
	}

	el := ui.Column().Style(s.Of(s.Gap(10), s.Align(s.Center)))
	el.Children(func() {
		switcher := ui.Segmented(plan, monthly, yearlyLabel).Style(s.Of(
			s.Padding(3),
			s.Radius(999),
			s.Background(s.Palette.SurfaceHover),
			ui.Animate(myarc.SmoothTransition()),
		))
		if p.Label != "" {
			switcher.Label(p.Label)
		}
		if p.MonthlyPrice != "" || p.YearlyPrice != "" {
			ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Baseline))).Children(func() {
				ui.Show(func() bool { return !yearly.Get() }, func() {
					ui.Text(p.MonthlyPrice).Style(s.FontSize(20), s.FontWeight(s.Semibold))
				}, func() {
					ui.Text(p.YearlyPrice).Style(s.FontSize(20), s.FontWeight(s.Semibold))
				})
				if p.Savings != "" {
					ui.Show(yearly.Get, func() {
						ui.Box().Style(s.Of(
							s.Padding(2, 8), s.Radius(999),
							s.Background(s.Palette.Accent.Alpha(0.14)),
							s.TextColor(s.Palette.Accent),
						)).Children(func() { ui.Text(p.Savings).Style(s.FontSize(11)) })
					})
				}
			})
		}
	})
	return el
}

// RatingProps describes a star rating.
type RatingProps struct {
	Label     string
	Max       int
	ShowValue bool
	Disabled  func() bool
}

// Rating captures a numeric opinion as stars, using MyGo's accessible Rating
// widget: clicks and arrows set the value, and clicking the chosen star clears
// it.
func Rating(value *ui.Signal[int], p RatingProps) ui.Element {
	max := p.Max
	if max <= 0 {
		max = 5
	}
	el := ui.Column().Style(s.Of(s.Gap(4)))
	el.Children(func() {
		stars := ui.Rating(value, max).Style(s.Gap(2))
		if p.Label != "" {
			stars.Label(p.Label)
		}
		if p.Disabled != nil {
			stars.Disabled(p.Disabled)
		}
		if p.ShowValue {
			ui.Text(func() string { return fmt.Sprintf("%d / %d", value.Get(), max) }).
				Style(myarc.MutedStyle, s.FontSize(12))
		}
	})
	return el
}
