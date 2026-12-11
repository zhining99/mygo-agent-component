package feedback

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// UsageSegment is one measured share of an allowance.
type UsageSegment struct {
	ID    string
	Label string
	Value float64
	// Color is optional; segments without one take a palette color by
	// position.
	Color s.Color
}

// UsageMeterProps describes a quota bar. Limit and Segments are bindings:
// pass functions that read the signals they depend on.
type UsageMeterProps struct {
	Label    string
	Limit    func() float64
	Segments func() []UsageSegment
	Unit     string
	Decimals int
	WarnAt   float64
}

// UsageMeter adapts Arc's segmented allowance meter to MyGo's meter role.
// The segments and limit are bindings, so values reflow without rebuilding
// the card; the legend pins a category to explain its share of the bar.
func UsageMeter(p UsageMeterProps) ui.Element {
	limit := p.Limit
	if limit == nil {
		limit = func() float64 { return 1 }
	}
	segments := p.Segments
	if segments == nil {
		segments = func() []UsageSegment { return nil }
	}
	decimals := p.Decimals
	if decimals < 0 {
		decimals = 0
	}
	warnAt := p.WarnAt
	if warnAt <= 0 {
		warnAt = 0.9
	}

	total := func() float64 {
		var sum float64
		for _, seg := range segments() {
			sum += max(seg.Value, 0)
		}
		return sum
	}
	limitValue := func() float64 { return max(limit(), 0) }
	ratio := func() float64 {
		l := limitValue()
		if l <= 0 {
			return 0
		}
		return clamp(total()/l, 0, 1)
	}
	near := func() bool { return limitValue() > 0 && ratio() >= warnAt }
	over := func() bool { return limitValue() > 0 && total() > limitValue() }
	pinned := ui.NewSignal("")

	card := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(12))).Children(func() {
		ui.Text(p.Label).Style(s.FontSize(15), s.FontWeight(s.Semibold))
		ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
			ui.Text(func() string { return formatNumber(total(), decimals) }).
				Style(s.FontSize(22), s.FontWeight(s.Semibold)).
				ContentTransition(ui.ContentTransition{Numeric: true, Animation: ui.Animation{Duration: myarc.DurationFast}})
			ui.Text(p.Unit).Style(myarc.MutedStyle)
			ui.Box().Style(s.Grow(1))
			status := ui.Box().Style(s.Of(
				s.Padding(2, 8), s.Radius(999), s.Background(s.Palette.SurfaceHover),
				s.FontSize(11),
				s.When(near, s.Background(s.Palette.Warning.Alpha(0.15)), s.TextColor(s.Palette.Warning)),
				s.When(over, s.Background(s.Palette.Danger.Alpha(0.14)), s.TextColor(s.Palette.Danger)),
			))
			status.Children(func() {
				ui.Text(func() string {
					switch {
					case over():
						return "Over limit"
					case near():
						return "Near limit"
					default:
						return "Within limit"
					}
				})
			})
		})

		bar := ui.Row().Role(ui.RoleMeter).Range(0, 1, ratio).Style(s.Of(
			s.Height(10), s.Radius(999), s.Background(s.Palette.SurfaceHover), s.Overflow(s.Clip),
		))
		bar.Children(func() {
			ui.For(coloredSegments(segments), func(seg UsageSegment) string { return seg.ID }, func(seg UsageSegment) {
				ui.Box().Style(s.Of(
					s.Height(10), s.Width(func() s.Length { return s.Percent(float32(shareOf(segments, limit, seg.ID))) }),
					s.Background(seg.Color),
					s.When(func() bool { return pinned.Get() == seg.ID }, s.Opacity(1)),
					s.When(func() bool { return pinned.Get() != "" && pinned.Get() != seg.ID }, s.Opacity(0.35)),
				))
			})
		})

		legend := ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true)))
		legend.Children(func() {
			ui.For(coloredSegments(segments), func(seg UsageSegment) string { return seg.ID }, func(seg UsageSegment) {
				item := ui.ButtonBase().Label(seg.Label).Style(s.Of(
					myarc.ControlStyle(myarc.VariantGhost, myarc.SizeSM), s.Gap(6),
					s.When(func() bool { return pinned.Get() == seg.ID }, s.Background(s.Palette.SurfacePressed)),
				))
				item.Children(func() {
					ui.Box().Style(s.Of(s.Width(8), s.Height(8), s.Radius(999), s.Background(seg.Color)))
					ui.Text(seg.Label + "  " + formatNumber(seg.Value, decimals) + p.Unit)
				})
				item.OnClick(func() {
					if pinned.Peek() == seg.ID {
						pinned.Set("")
					} else {
						pinned.Set(seg.ID)
					}
				})
			})
			ui.Text(func() string {
				free := max(limitValue()-total(), 0)
				return "Free  " + formatNumber(free, decimals) + p.Unit
			}).Style(myarc.MutedStyle, s.Padding(myarc.PaddingY(myarc.SizeSM), myarc.PaddingX(myarc.SizeSM)))
			ui.Show(over, func() {
				ui.Text(func() string {
					return "Over limit  " + formatNumber(max(total()-limitValue(), 0), decimals) + p.Unit
				}).Style(s.TextColor(s.Palette.Danger), s.Padding(myarc.PaddingY(myarc.SizeSM), myarc.PaddingX(myarc.SizeSM)))
			})
		})
	})
	return card
}

func coloredSegments(segments func() []UsageSegment) func() []UsageSegment {
	return func() []UsageSegment {
		list := append([]UsageSegment(nil), segments()...)
		for i := range list {
			if !list[i].Color.IsSet() {
				list[i].Color = segmentColor(i)
			}
		}
		return list
	}
}

func segmentColor(i int) s.Color {
	switch i % 4 {
	case 1:
		return s.Palette.Success
	case 2:
		return s.Palette.Warning
	case 3:
		return s.Palette.TextMuted
	default:
		return s.Palette.Accent
	}
}

func shareOf(segments func() []UsageSegment, limit func() float64, id string) float64 {
	l := max(limit(), 0)
	if l <= 0 {
		return 0
	}
	left := l
	for _, seg := range segments() {
		used := min(max(seg.Value, 0), left)
		if seg.ID == id {
			return used / l
		}
		left -= used
	}
	return 0
}

// StepperOrientation chooses the flow of a Stepper.
type StepperOrientation uint8

const (
	StepperHorizontal StepperOrientation = iota
	StepperVertical
)

// StepperDetails controls how much explanatory text a Stepper shows.
type StepperDetails uint8

const (
	StepperAll StepperDetails = iota
	StepperCurrentOnly
)

// StepDef is one step of a strict flow. An Error replaces its description.
type StepDef struct {
	Label       string
	Description string
	Error       string
}

// StepperProps describes a flow indicator driven by current.
type StepperProps struct {
	Steps         []StepDef
	Current       *ui.Signal[int]
	Orientation   StepperOrientation
	Details       StepperDetails
	Compact       bool
	Label         string
	CompleteLabel string
	OnStepSelect  func(int)
}

// Stepper adapts Arc's step indicator to MyGo buttons and roles. Completed
// steps can be revisited through OnStepSelect; upcoming ones stay disabled.
// It only indicates position: the app owns the step's content.
func Stepper(p StepperProps) ui.Element {
	current := p.Current
	if current == nil {
		current = ui.NewSignal(0)
	}
	label := p.Label
	if label == "" {
		label = "Progress"
	}
	completeLabel := p.CompleteLabel
	if completeLabel == "" {
		completeLabel = "All steps complete"
	}
	root := ui.Row()
	if p.Orientation == StepperVertical {
		root = ui.Column()
	}
	root.Style(s.Of(s.Gap(8), s.Align(s.Start)))
	if p.OnStepSelect != nil {
		root.Role(ui.RoleNavigation).Label(label)
	} else {
		root.Role(ui.RoleGroup).Label(label)
	}
	controls := make([]ui.Element, 0, len(p.Steps))
	state := func(i int) int {
		if p.Steps[i].Error != "" {
			return -1
		}
		switch {
		case current.Get() > i:
			return 0
		case current.Get() == i:
			return 1
		default:
			return 2
		}
	}

	root.Children(func() {
		for i, step := range p.Steps {
			if i > 0 {
				connector := ui.Box().Style(s.Of(
					s.Grow(1), s.Height(2), s.AlignSelf(s.Center),
					s.When(func() bool { return current.Get() > i }, s.Background(s.Palette.Accent)),
					s.When(func() bool { return current.Get() <= i }, s.Background(s.Palette.Border)),
				))
				if p.Orientation == StepperVertical {
					connector.Style(s.Width(2), s.Height(12), s.AlignSelf(s.Center))
				}
			}
			control := ui.ButtonBase().Label(step.Label).Role(ui.RoleStepper)
			control.Style(s.Of(s.Gap(6), s.Align(s.Center), myarc.FocusRing))
			if p.OnStepSelect != nil {
				control.Disabled(func() bool { return current.Get() <= i })
				control.OnClick(func() {
					if current.Peek() > i {
						p.OnStepSelect(i)
					}
				})
			}
			control.Children(func() {
				marker := ui.Box().Style(s.Of(
					s.Width(26), s.Height(26), s.Radius(999), s.Align(s.Center), s.Justify(s.Center),
					s.FontSize(12), s.FontWeight(s.Semibold),
					s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.TextMuted),
					s.When(func() bool { return state(i) == 0 }, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
					s.When(func() bool { return state(i) == 1 }, s.BorderWidth(2), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)),
					s.When(func() bool { return state(i) == -1 }, s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText)),
				))
				marker.Children(func() {
					ui.Text(func() string {
						switch state(i) {
						case -1:
							return "!"
						case 0:
							return "✓"
						default:
							return strconv.Itoa(i + 1)
						}
					})
				})
				if !p.Compact {
					ui.Column().Style(s.Of(s.Gap(2))).Children(func() {
						ui.Text(step.Label).Style(s.FontSize(13), s.FontWeight(s.Semibold))
						ui.Show(func() bool {
							return p.Details == StepperAll || current.Get() == i || step.Error != ""
						}, func() {
							text := step.Description
							if step.Error != "" {
								text = step.Error
							}
							ui.Text(text).Style(s.FontSize(12), myarc.MutedStyle,
								s.When(func() bool { return step.Error != "" }, s.TextColor(s.Palette.Danger)))
						})
					})
				}
			})
			controls = append(controls, control)
		}
		ui.Show(func() bool { return len(p.Steps) > 0 && current.Get() >= len(p.Steps) }, func() {
			ui.Text(completeLabel).Style(s.FontSize(12), s.TextColor(s.Palette.Success))
		})
	})
	ui.Watch(current.Get, func(now, prev int) {
		for i, control := range controls {
			if i == now {
				control.Current(ui.CurrentStep)
			} else {
				control.Current(ui.CurrentNone)
			}
		}
		if now != prev && now >= 0 && now < len(p.Steps) {
			ui.Current().Announce(fmt.Sprintf("Step %d of %d: %s", now+1, len(p.Steps), p.Steps[now].Label))
		}
	})
	if p.OnStepSelect != nil {
		root.OnKey(func(k ui.KeyEvent) bool {
			if len(controls) == 0 {
				return false
			}
			at := clamp(float64(current.Peek()), 0, float64(len(controls)-1))
			next := -1
			switch k.Key {
			case ui.KeyLeft, ui.KeyUp:
				next = int(at) - 1
			case ui.KeyRight, ui.KeyDown:
				next = int(at) + 1
			case ui.KeyHome:
				next = 0
			case ui.KeyEnd:
				next = int(at)
			default:
				return false
			}
			next = int(clamp(float64(next), 0, float64(len(controls)-1)))
			controls[next].Focus()
			return true
		})
	}
	return root
}

// CountdownUnit is one division shown by a Countdown.
type CountdownUnit uint8

const (
	UnitDays CountdownUnit = iota
	UnitHours
	UnitMinutes
	UnitSeconds
)

// CountdownVariant chooses a large display or an inline pill.
type CountdownVariant uint8

const (
	CountdownLarge CountdownVariant = iota
	CountdownCompact
)

// CountdownProps describes a fixed moment to count down to. Clock is
// optional: without it the remaining time decreases once a second; with
// it the time is recomputed from the clock on every tick.
type CountdownProps struct {
	Target        time.Time
	Clock         func() time.Time
	Units         []CountdownUnit
	Variant       CountdownVariant
	Label         string
	CompleteLabel string
	OnComplete    func()
}

// Countdown adapts Arc's launch countdown to a MyGo timer role. Digits use
// MyGo's numeric content transition rather than a per-digit wheel, and the
// shell swaps to a live label at zero.
func Countdown(p CountdownProps) ui.Element {
	clock := p.Clock
	if clock == nil {
		clock = time.Now
	}
	units := normalizeUnits(p.Units)
	label := p.Label
	if label == "" {
		label = "Time remaining"
	}
	completeLabel := p.CompleteLabel
	if completeLabel == "" {
		completeLabel = "Live now"
	}
	initial := ceilSeconds(p.Target.Sub(clock()))
	remaining := ui.NewSignal(initial)
	root := ui.Column().Role(ui.RoleTimer).Label(label).Style(s.Of(s.Gap(6)))
	root.Children(func() {
		ui.Show(func() bool { return remaining.Get() <= 0 }, func() {
			ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
				ui.Box().Style(s.Of(s.Width(8), s.Height(8), s.Radius(999), s.Background(s.Palette.Success)))
				ui.Text(completeLabel).Style(s.FontWeight(s.Semibold), s.TextColor(s.Palette.Success))
			})
		}, func() {
			if p.Variant == CountdownCompact {
				ui.Text(func() string { return compactCountdown(remaining.Get(), units) }).
					Style(s.FontWeight(s.Semibold)).
					ContentTransition(ui.ContentTransition{Numeric: true, Animation: ui.Animation{Duration: myarc.DurationFast}})
				return
			}
			ui.Row().Style(s.Of(s.Gap(12), s.Align(s.Start))).Children(func() {
				for i, unit := range units {
					ui.Text(func() string { return fmt.Sprintf("%02d", countdownValues(remaining.Get(), units)[i]) }).
						Style(s.FontSize(28), s.FontWeight(s.Bold)).
						ContentTransition(ui.ContentTransition{Numeric: true, Animation: ui.Animation{Duration: myarc.DurationFast}})
					ui.Column().Style(s.Of(s.Gap(2), s.Align(s.Center))).Children(func() {
						ui.Text(unitName(unit)).Style(s.FontSize(11), myarc.MutedStyle)
					})
				}
			})
		})
	})

	c := ui.Current()
	if initial > 0 {
		stop := repeatWhile(c, time.Second, func() bool {
			if p.Clock != nil {
				remaining.Set(ceilSeconds(p.Target.Sub(clock())))
			} else {
				remaining.Update(func(d time.Duration) time.Duration { return max(d-time.Second, 0) })
			}
			if remaining.Peek() > 0 {
				return true
			}
			if p.OnComplete != nil {
				p.OnComplete()
			}
			return false
		})
		ui.OnCleanup(stop)
	} else if p.OnComplete != nil {
		ui.OnCleanup(c.After(0, p.OnComplete))
	}
	return root
}

func normalizeUnits(units []CountdownUnit) []CountdownUnit {
	if len(units) == 0 {
		return []CountdownUnit{UnitDays, UnitHours, UnitMinutes, UnitSeconds}
	}
	out := append([]CountdownUnit(nil), units...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	kept := out[:0]
	for _, u := range out {
		if len(kept) == 0 || kept[len(kept)-1] != u {
			kept = append(kept, u)
		}
	}
	return kept
}

func countdownValues(d time.Duration, units []CountdownUnit) []int {
	minutes := int(max(d, 0) / time.Minute)
	has := func(want CountdownUnit) bool {
		for _, u := range units {
			if u == want {
				return true
			}
		}
		return false
	}
	out := make([]int, 0, len(units))
	if has(UnitDays) {
		days := minutes / 1440
		out = append(out, days)
		minutes -= days * 1440
	}
	if has(UnitHours) {
		hours := minutes / 60
		out = append(out, hours)
		minutes -= hours * 60
	}
	if has(UnitMinutes) {
		out = append(out, minutes)
		minutes = 0
	}
	if has(UnitSeconds) {
		out = append(out, int(max(d, 0)/time.Second)%60+minutes*60)
	}
	return out
}

func compactCountdown(d time.Duration, units []CountdownUnit) string {
	values := countdownValues(d, units)
	out := ""
	for i, v := range values {
		if i > 0 {
			out += ":"
		}
		if units[i] == UnitDays {
			out += strconv.Itoa(v) + "d"
		} else {
			out += fmt.Sprintf("%02d", v)
		}
	}
	return out
}

func unitName(u CountdownUnit) string {
	switch u {
	case UnitDays:
		return "days"
	case UnitHours:
		return "hours"
	case UnitMinutes:
		return "minutes"
	default:
		return "seconds"
	}
}
