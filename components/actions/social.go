package actions

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// SwipeAction is one action of a revealed row, also offered in the row's
// keyboard-reachable menu.
type SwipeAction struct {
	Label   string
	OnClick func()
	Danger  bool
}

// SwipeActions reveals row actions with a horizontal drag, snapping open
// past the halfway point. The tray is a normal row of buttons while it
// shows, and a ⋮ menu button beside the content offers the very same
// actions to a keyboard or assistive-technology user. This is MyGo's
// native equivalent of a phone's swipe-actions sheet.
func SwipeActions(content func(), actions []SwipeAction) ui.Element {
	open := ui.NewSignal(false)
	drag := ui.NewSignal(float64(0))
	width := float64(88 * len(actions))
	if width < 88 {
		width = 88
	}
	var startX, startY float64
	var pressing, moved bool

	buildMenu := func(m *ui.Menu) {
		menuLook(m)
		for _, a := range actions {
			item := m.Item(a.Label).OnClick(a.OnClick)
			if a.Danger {
				item.Danger()
			}
		}
	}

	return ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(4), ui.Animate(myarc.PanelTransition()))).Children(func() {
		ui.Show(func() bool { return open.Get() || drag.Get() > 8 }, func() {
			ui.Row().Style(s.Of(
				s.Gap(4), s.Padding(4), s.Radius(myarc.CornerRadius(myarc.SizeSM)),
				s.Background(s.Palette.SurfaceHover),
				s.Enter(s.Opacity(0), s.X(-8)), s.Exit(s.Opacity(0)),
				ui.Animate(myarc.PanelTransition()),
			)).Children(func() {
				for _, a := range actions {
					variant := myarc.VariantSecondary
					if a.Danger {
						variant = myarc.VariantDestructive
					}
					a := a
					ActionButton(a.Label, func() {
						open.Set(false)
						drag.Set(0)
						if a.OnClick != nil {
							a.OnClick()
						}
					}, ActionButtonProps{Variant: variant, Size: myarc.SizeSM})
				}
			})
		})
		ui.MenuButton("Row actions", buildMenu).Style(s.Of(
			myarc.ControlStyle(myarc.VariantGhost, myarc.SizeIcon),
			s.Width(30), s.Height(30), ui.Animate(myarc.SmoothTransition()),
		))
		box := ui.Box().Style(s.Of(
			s.Grow(1),
			s.X(func() float64 { return drag.Get() }),
			ui.Animate(myarc.PanelTransition()),
		))
		box.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pressing, moved = true, false
				startX, startY = float64(ev.X), float64(ev.Y)
			case ui.PointerMove:
				if !pressing {
					return
				}
				dx, dy := float64(ev.X)-startX, float64(ev.Y)-startY
				if math.Abs(dx) > 6 || math.Abs(dy) > 6 {
					moved = true
				}
				if moved && math.Abs(dx) > math.Abs(dy) {
					drag.Set(min(max(dx, 0), width))
				}
			case ui.PointerRelease, ui.PointerCancel:
				pressing = false
				if !moved {
					return
				}
				if drag.Peek() >= width/2 {
					open.Set(true)
					drag.Set(width)
				} else {
					open.Set(false)
					drag.Set(0)
				}
			}
		})
		box.Children(func() {
			if content != nil {
				content()
			}
		})
	})
}

// Reaction is one emoji with its count and whether the current user has
// reacted. Give a signal for each so a post can keep its own state.
type Reaction struct {
	Emoji    string
	Count    *ui.Signal[int]
	Selected *ui.Signal[bool]
}

// Reactions acknowledges a post in one tap. The count rolls with a small
// pose change when it changes and the chosen chip keeps its accent.
func Reactions(items []Reaction, onToggle func(Reaction)) ui.Element {
	row := ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center)))
	row.Children(func() {
		for _, item := range items {
			item := item
			if item.Count == nil {
				item.Count = ui.NewSignal(0)
			}
			if item.Selected == nil {
				item.Selected = ui.NewSignal(false)
			}
			el := ui.ButtonBase().Label(item.Emoji + " reaction").OnClick(func() {
				selected := !item.Selected.Peek()
				item.Selected.Set(selected)
				delta := 1
				if !selected {
					delta = -1
				}
				item.Count.Update(func(n int) int { return max(0, n+delta) })
				if onToggle != nil {
					onToggle(item)
				}
			})
			el.Style(s.Of(
				myarc.ControlStyle(myarc.VariantSecondary, myarc.SizeSM),
				s.Radius(999),
				s.When(item.Selected.Get, s.Background(s.Palette.Accent.Alpha(0.14)), s.BorderColor(s.Palette.Accent)),
				s.Gap(5),
				ui.Animate(myarc.SmoothTransition()),
			))
			el.Children(func() {
				ui.Text(item.Emoji)
				ui.Textf("%d", item.Count).Style(s.Of(
					s.FontSize(12),
					s.Dynamic(func() s.Attr {
						if item.Selected.Get() {
							return s.Of(s.Y(-2), s.Scale(1.12))
						}
						return s.Of(s.Y(0), s.Scale(1))
					}),
					ui.Animate(myarc.SmoothTransition()),
				))
			})
		}
	})
	return row
}

// UserMenuProps describes the account behind the avatar menu. Dark, when
// supplied, is toggled by the appearance item; the callbacks let the app
// open settings or sign out.
type UserMenuProps struct {
	Name       string
	Email      string
	Avatar     *ui.Bitmap
	Dark       *ui.Signal[bool]
	OnSettings func()
	OnSignOut  func()
}

// UserMenu puts the account, settings, appearance and sign out behind an
// avatar button. MyGo has no phone sheet widget, so the items open in its
// own keyboard-navigable in-window menu, anchored to the avatar; the
// actions and roles are the same as the sheet's.
func UserMenu(p UserMenuProps) ui.Element {
	trigger := ui.ButtonBase().Label("Account menu").Tooltip(p.Name)
	trigger.Style(s.Of(
		myarc.ControlStyle(myarc.VariantGhost, myarc.SizeMD),
		s.Gap(8),
		ui.Animate(myarc.SmoothTransition()),
	))
	trigger.Children(func() {
		ui.Avatar(p.Name, p.Avatar).Style(s.Width(28), s.Height(28), s.Radius(999))
		ui.Text(p.Name)
		ui.Text("▾").Style(myarc.MutedStyle, s.FontSize(10))
	})
	return trigger.PopoverMenuButton(func(m *ui.Menu) {
		menuLook(m)
		account := m.Item(p.Name).Subtitle(p.Email)
		account.Disabled(true)
		m.Separator()
		m.Item("Settings").OnClick(func() {
			if p.OnSettings != nil {
				p.OnSettings()
			}
		})
		if p.Dark != nil {
			m.Item("Dark appearance").Checked(p.Dark.Peek()).OnClick(func() {
				p.Dark.Set(!p.Dark.Peek())
			})
		}
		m.Separator()
		m.Item("Sign out").Danger().OnClick(func() {
			if p.OnSignOut != nil {
				p.OnSignOut()
			}
		})
	}, menuOptions())
}

// MorphKind chooses which pair of icons morphs as state changes.
type MorphKind uint8

const (
	MorphMenuClose MorphKind = iota
	MorphPlayPause
	MorphCopyCheck
)

// IconMorphProps describes the button around a morphing icon.
type IconMorphProps struct {
	Label    string
	OnClick  func()
	Variant  myarc.Variant
	Size     myarc.Size
	Disabled func() bool
}

var morphIcons = map[MorphKind][2]*ui.SVG{
	MorphMenuClose: {
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 6h16M4 12h16M4 18h16"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M5 5l14 14M19 5L5 19"/></svg>`)),
	},
	MorphPlayPause: {
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="currentColor"><path d="M8 5l11 7-11 7z"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="currentColor"><path d="M6 5h4v14H6zM14 5h4v14h-4z"/></svg>`)),
	},
	MorphCopyCheck: {
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M9 9h11v11H9zM5 15H4V4h11v1"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12l5 5L20 6"/></svg>`)),
	},
}

// IconMorph toggles active on click and crosses between two real SVG
// icons with MyGo's content transition: menu to close, play to pause and
// copy to check. label stays the accessible name in both states.
func IconMorph(kind MorphKind, active *ui.Signal[bool], p IconMorphProps) ui.Element {
	if active == nil {
		active = ui.NewSignal(false)
	}
	label := p.Label
	if label == "" {
		switch kind {
		case MorphPlayPause:
			label = "Play or pause"
		case MorphCopyCheck:
			label = "Copy or copied"
		default:
			label = "Menu"
		}
	}
	icons := morphIcons[kind]
	if icons[0] == nil {
		icons = morphIcons[MorphMenuClose]
	}
	el := ui.ButtonBase().Label(label).Tooltip(label).OnClick(func() {
		active.Set(!active.Peek())
		if p.OnClick != nil {
			p.OnClick()
		}
	})
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	el.Style(s.Of(
		myarc.ControlStyle(p.Variant, p.Size),
		s.Width(36), s.Height(36),
		ui.Animate(myarc.SmoothTransition()),
	))
	el.Children(func() {
		ui.Icon(func() *ui.SVG {
			if active.Get() {
				return icons[1]
			}
			return icons[0]
		}).ContentTransition(ui.ContentTransition{Morph: true})
	})
	return el
}
