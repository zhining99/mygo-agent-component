// Package actions ports Arc's action components to MyGo 1.0's retained UI.
//
// Arc's motion-heavy variants are expressed with MyGo's own signals and
// style transitions: views run once, and the parts that move are bound to
// state instead of being rebuilt every frame.
package actions

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// MenuProps is shared by DropdownMenu and the attached menus of the
// button groups. Disabled is a binding: give a function that reads the
// signals it depends on, never a value read in a view body.
type MenuProps struct {
	Variant  myarc.Variant
	Size     myarc.Size
	Disabled func() bool
	Icon     func()
	Tooltip  string
}

func menuPanel() s.Attr {
	return s.Of(
		s.Padding(6),
		s.Radius(myarc.CornerRadius(myarc.SizeMD)),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.14)}),
		ui.Animate(myarc.PanelTransition()),
	)
}

func menuLook(m *ui.Menu) {
	m.Style(menuPanel())
	m.ItemStyle(s.Of(s.Padding(5, 9), s.Radius(myarc.CornerRadius(myarc.SizeSM)), ui.Animate(myarc.SmoothTransition())))
	m.SeparatorStyle(s.Margin(4, 6))
	m.MaxWidth(260)
}

func menuOptions() ui.PopoverMenuButtonOptions {
	return ui.PopoverMenuButtonOptions{
		Panel:     menuPanel(),
		Item:      s.Of(s.Padding(5, 9), s.Radius(myarc.CornerRadius(myarc.SizeSM))),
		Separator: s.Margin(4, 6),
	}
}

// ActionSwap swaps an action's label while keeping its place and intent.
// Clicking toggles active and then calls onClick, if given. A minimum
// width holds the button still while the words change. Passing nil makes
// a signal local to the component.
func ActionSwap(active *ui.Signal[bool], offLabel, onLabel string, onClick func()) ui.Element {
	if active == nil {
		active = ui.NewSignal(false)
	}
	width := float32(max(len([]rune(offLabel)), len([]rune(onLabel)))*8) + 2*myarc.PaddingX(myarc.SizeMD) + 16
	el := ui.ButtonBase().Label(offLabel).OnClick(func() {
		active.Set(!active.Peek())
		if onClick != nil {
			onClick()
		}
	})
	el.Style(s.Of(
		myarc.ControlStyle(myarc.VariantDefault, myarc.SizeMD),
		s.MinWidth(width),
		s.Gap(6),
		ui.Animate(myarc.SmoothTransition()),
	))
	el.Children(func() {
		ui.Text(func() string {
			if active.Get() {
				return onLabel
			}
			return offLabel
		})
	})
	return el
}

// ActionButtonProps describes a compact toolbar action. Icon may draw any
// MyGo content before the label; with no label it becomes an icon button
// whose accessible name is still label.
type ActionButtonProps struct {
	Variant  myarc.Variant
	Size     myarc.Size
	Disabled func() bool
	Icon     func()
	Tooltip  string
}

// ActionButton is a compact button for a frequent action. It is a real
// ButtonBase, so click, Enter, Space and assistive activation all work;
// Tooltip names the action for an icon-only button.
func ActionButton(label string, onClick func(), p ActionButtonProps) ui.Element {
	el := ui.ButtonBase().Label(label)
	if onClick != nil {
		el.OnClick(onClick)
	}
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	if p.Tooltip != "" {
		el.Tooltip(p.Tooltip)
	}
	st := []s.Attr{
		myarc.ControlStyle(p.Variant, p.Size),
		s.Gap(6),
		ui.Animate(myarc.SmoothTransition()),
	}
	if p.Icon != nil && label == "" {
		st = append(st, s.Width(34), s.Height(34))
	}
	el.Style(s.Of(st...))
	el.Children(func() {
		if p.Icon != nil {
			p.Icon()
		}
		if label != "" {
			ui.Text(label)
		}
	})
	return el
}

// SplitButtonProps describes a primary action with nearby alternatives.
// Menu is called as MyGo builds the menu, so read signals with Peek in it.
type SplitButtonProps struct {
	Variant  myarc.Variant
	Size     myarc.Size
	Disabled func() bool
	Menu     func(*ui.Menu)
	Tooltip  string
}

// SplitButton joins a primary action to a menu of alternatives. It uses
// MyGo's split button, which is one focusable group with two segments and
// the familiar arrow keys between them; the Arc surface is applied to
// its parts.
func SplitButton(label string, onClick func(), p SplitButtonProps) ui.Element {
	parts := ui.SplitButton(label)
	if onClick != nil {
		parts.Button.OnClick(onClick)
	}
	if p.Disabled != nil {
		parts.Group.Disabled(p.Disabled)
	}
	if p.Tooltip != "" {
		parts.Group.Tooltip(p.Tooltip)
	}
	parts.Group.Style(s.Of(
		s.Radius(myarc.CornerRadius(p.Size)),
		myarc.Surface(p.Variant),
		ui.Animate(myarc.SmoothTransition()),
	))
	parts.Button.Style(s.Of(
		s.Padding(myarc.PaddingY(p.Size), myarc.PaddingX(p.Size)),
		s.FontSize(myarc.FontSize(p.Size)),
	))
	parts.Arrow.Style(s.Of(
		s.PaddingY(myarc.PaddingY(p.Size)),
		s.PaddingX(myarc.PaddingX(p.Size)-4),
	))
	if p.Menu != nil {
		parts.Arrow.PopoverMenuButton(func(m *ui.Menu) {
			menuLook(m)
			p.Menu(m)
		}, menuOptions())
	}
	return parts.Group
}

// DropdownMenu is a focused list of actions anchored to an Arc-styled
// trigger. The menu is drawn in the window so the Arc surface and motion
// are visible on every platform; build runs each time it opens.
func DropdownMenu(label string, build func(*ui.Menu), p MenuProps) ui.Element {
	el := ui.ButtonBase().Label(label)
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	if p.Tooltip != "" {
		el.Tooltip(p.Tooltip)
	}
	el.Style(s.Of(myarc.ControlStyle(p.Variant, p.Size), s.Gap(6), ui.Animate(myarc.SmoothTransition())))
	el.Children(func() {
		if p.Icon != nil {
			p.Icon()
		}
		ui.Text(label)
		ui.Text("▾").Style(myarc.MutedStyle, s.FontSize(10))
	})
	return el.PopoverMenuButton(func(m *ui.Menu) {
		menuLook(m)
		if build != nil {
			build(m)
		}
	}, menuOptions())
}

// ContextMenu gives target Arc's menu for the secondary actions of a
// selected object. MyGo opens it on a right-click, the menu key or a long
// press, and keeps the keyboard navigation and assistive roles.
func ContextMenu(target ui.Element, build func(*ui.Menu)) ui.Element {
	return target.PopoverMenu(func(m *ui.Menu) {
		menuLook(m)
		if build != nil {
			build(m)
		}
	})
}

// CopyButtonProps describes the feedback shown after a successful copy.
type CopyButtonProps struct {
	Label    string
	Copied   string
	Variant  myarc.Variant
	Size     myarc.Size
	OnCopied func()
}

// CopyButton puts value on the clipboard and confirms in place. value is
// a function so a field may keep changing: read it with a signal's Peek
// inside the function, or pass a closure that builds the text.
func CopyButton(value func() string, p CopyButtonProps) ui.Element {
	if value == nil {
		value = func() string { return "" }
	}
	label, done := p.Label, p.Copied
	if label == "" {
		label = "Copy"
	}
	if done == "" {
		done = "Copied"
	}
	copied := ui.NewSignal(false)
	var cancel func()
	el := ui.ButtonBase().Label(label).OnClick(func() {
		text := ui.Untrack(value)
		ui.Current().Clipboard().SetText(text)
		if cancel != nil {
			cancel()
		}
		copied.Set(true)
		cancel = ui.Current().After(1600*time.Millisecond, func() {
			copied.Set(false)
			cancel = nil
		})
		if p.OnCopied != nil {
			p.OnCopied()
		}
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	el.Style(s.Of(myarc.ControlStyle(p.Variant, p.Size), s.Gap(6), ui.Animate(myarc.SmoothTransition())))
	el.Children(func() {
		ui.Show(copied,
			func() {
				ui.Text(done).Style(s.TextColor(s.Palette.Success))
			},
			func() { ui.Text(label) },
		)
	})
	return el
}
