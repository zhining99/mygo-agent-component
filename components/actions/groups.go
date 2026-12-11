package actions

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// GroupAction is one segment of a button group. Disabled is a binding.
// Menu, when set, attaches a ⋯ segment with Arc's menu to the row.
type GroupAction struct {
	Label    string
	Icon     func()
	OnClick  func()
	Disabled func() bool
	Menu     func(*ui.Menu)
}

// GroupProps is the shared density and role of a group.
type GroupProps struct {
	Variant myarc.Variant
	Size    myarc.Size
}

// ExpandingAction is a compact icon action whose label appears while the
// action is pointed at or focused.
type ExpandingAction struct {
	Label    string
	Icon     func()
	OnClick  func()
	Disabled func() bool
}

func groupActions(actions []GroupAction, p GroupProps, floating bool) ui.Element {
	hover := ui.NewSignal(-1)
	pressed := ui.NewSignal(-1)
	row := ui.Row().Style(s.Of(
		s.Padding(3),
		s.Gap(func() float32 {
			if floating {
				return 8
			}
			return 0
		}),
		s.Radius(myarc.CornerRadius(p.Size)+2),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		ui.Animate(myarc.PanelTransition()),
	))
	row.Children(func() {
		for i, a := range actions {
			i, a := i, a
			disabled := func() bool { return a.Disabled != nil && a.Disabled() }
			highlight := func() bool { return hover.Get() == i || pressed.Get() == i }
			el := ui.ButtonBase().Label(a.Label)
			if a.OnClick != nil {
				el.OnClick(a.OnClick)
			}
			if a.Disabled != nil {
				el.Disabled(a.Disabled)
			}
			el.OnHover(func(in bool) {
				if in {
					hover.Set(i)
				} else if hover.Peek() == i {
					hover.Set(-1)
				}
			})
			el.OnPress(func(down bool) {
				if down && !disabled() {
					pressed.Set(i)
				} else if pressed.Peek() == i {
					pressed.Set(-1)
				}
			})
			st := []s.Attr{
				s.Padding(myarc.PaddingY(p.Size), myarcPadding(p.Size, floating)),
				s.Radius(myarc.CornerRadius(p.Size)),
				s.FontSize(myarc.FontSize(p.Size)),
				s.Gap(6),
				myarc.FocusRing,
				myarc.DisabledStyle,
				s.When(highlight, s.Background(accentWash(floating)), s.TextColor(s.Palette.Accent)),
				ui.Animate(myarc.SmoothTransition()),
			}
			if !floating && i > 0 {
				st = append(st, s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
			}
			if floating {
				st = append(st, s.Width(38), s.Height(38))
			}
			el.Style(s.Of(st...))
			el.Children(func() {
				if a.Icon != nil {
					a.Icon()
				}
				if a.Label != "" {
					ui.Text(a.Label)
				}
			})
		}
		// A menu closes the row: the ⋯ segment shares the same surface and
		// highlight as the actions beside it.
		for _, a := range actions {
			if a.Menu == nil {
				continue
			}
			menu := a.Menu
			more := ui.ButtonBase().Label("More options").Tooltip(a.Label + " options")
			more.Style(s.Of(
				s.Padding(myarc.PaddingY(p.Size), myarcPadding(p.Size, floating)),
				s.Radius(myarc.CornerRadius(p.Size)),
				s.FontSize(myarc.FontSize(p.Size)),
				s.BorderWidth(0, 1, 0, 0),
				s.BorderColor(s.Palette.Border),
				myarc.FocusRing,
				ui.Animate(myarc.SmoothTransition()),
			))
			more.Children(func() { ui.Text("⋯") })
			more.PopoverMenuButton(func(m *ui.Menu) {
				menuLook(m)
				menu(m)
			}, menuOptions())
			break
		}
	})
	return row
}

func myarcPadding(size myarc.Size, floating bool) float32 {
	if floating {
		return myarc.PaddingX(size) + 4
	}
	return myarc.PaddingX(size)
}

func accentWash(floating bool) s.Color {
	if floating {
		return s.Palette.Accent.Alpha(0.16)
	}
	return s.Palette.Accent.Alpha(0.1)
}

// ButtonGroup joins related actions into one surface with hairline
// dividers. Hover, focus and press are one shared state, so the highlight
// glides between segments and settles on the pressed one. An action with
// Menu adds a ⋯ segment at the end of the row.
func ButtonGroup(actions []GroupAction, p GroupProps) ui.Element {
	return groupActions(actions, p, false)
}

// FloatingButtonGroup keeps the actions in a quiet tray as separate soft
// buttons, with the same shared highlight moving from one to the next.
func FloatingButtonGroup(actions []GroupAction, p GroupProps) ui.Element {
	row := groupActions(actions, p, true)
	row.Style(s.Of(
		s.Padding(6),
		s.Gap(8),
		s.Radius(16),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: s.RGBA(0, 0, 0, 0.06)}),
		ui.Animate(myarc.PanelTransition()),
	))
	return row
}

// ExpandingButtonGroup is a compact row of icon actions. The pointed or
// focused action grows to show its label and the neighbours glide aside;
// clicking an action confirms it in place with a check mark for a moment.
func ExpandingButtonGroup(actions []ExpandingAction, p GroupProps) ui.Element {
	active := ui.NewSignal(-1)
	confirmed := ui.NewSignal(-1)
	row := ui.Row().Style(s.Of(
		s.Gap(4),
		s.Padding(3),
		s.Radius(999),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.06)}),
		ui.Animate(myarc.PanelTransition()),
	))
	row.Children(func() {
		for i, a := range actions {
			i, a := i, a
			open := func() bool { return active.Get() == i }
			el := ui.ButtonBase().Label(a.Label).Tooltip(a.Label)
			if a.OnClick != nil {
				el.OnClick(func() {
					confirmed.Set(i)
					ui.Current().After(900*time.Millisecond, func() {
						if confirmed.Peek() == i {
							confirmed.Set(-1)
						}
					})
					a.OnClick()
				})
			}
			if a.Disabled != nil {
				el.Disabled(a.Disabled)
			}
			el.OnHover(func(in bool) {
				if in {
					active.Set(i)
				} else if active.Peek() == i {
					active.Set(-1)
				}
			})
			el.OnFocus(func(in bool) {
				if in {
					active.Set(i)
				} else if active.Peek() == i {
					active.Set(-1)
				}
			})
			el.Style(s.Of(
				s.Padding(myarc.PaddingY(p.Size), myarc.PaddingX(p.Size)),
				s.Radius(999),
				s.Gap(6),
				s.FontSize(myarc.FontSize(p.Size)),
				myarc.FocusRing,
				myarc.DisabledStyle,
				s.When(open, s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent)),
				ui.Animate(myarc.PanelTransition()),
			))
			el.Children(func() {
				ui.Show(func() bool { return confirmed.Get() == i }, func() { ui.Text("✓") }, func() {
					if a.Icon != nil {
						a.Icon()
					} else if a.Label != "" {
						ui.Text(string([]rune(a.Label)[0]))
					}
				})
				ui.Show(func() bool { return open() && a.Label != "" }, func() {
					ui.Text(a.Label).Style(s.NoWrap(true))
				})
			})
		}
	})
	return row
}
