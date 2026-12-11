package previews

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/actions"
)

func init() {
	add("action-button", previewActionButton)
	add("action-swap", previewActionSwap)
	add("button", previewButton)
	add("button-group", previewButtonGroup)
	add("confirm-morph", previewConfirmMorph)
	add("context-menu", previewContextMenu)
	add("copy-button", previewCopyButton)
	add("dropdown-menu", previewDropdownMenu)
	add("expanding-button-group", previewExpandingButtonGroup)
	add("floating-button-group", previewFloatingButtonGroup)
	add("hold-to-confirm", previewHoldToConfirm)
	add("icon-morph", previewIconMorph)
	add("reactions", previewReactions)
	add("split-button", previewSplitButton)
	add("swipe-actions", previewSwipeActions)
	add("theme-switch", previewThemeSwitch)
	add("theme-switch-eclipse", previewThemeSwitchEclipse)
	add("theme-switch-rise", previewThemeSwitchRise)
	add("theme-switch-split", previewThemeSwitchSplit)
	add("user-menu", previewUserMenu)
}

var (
	iconRefresh = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 5v6h-6"/></svg>`))
	iconPlus    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>`))
	iconSave    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><path d="M17 21v-8H7v8M7 3v5h8"/></svg>`))
	iconEdit    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/></svg>`))
	iconShare   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="M8.6 13.5l6.8 4M8.6 10.5l6.8-4"/></svg>`))
	iconStar    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2l3 6 7 1-5 5 1 7-6-3-6 3 1-7-5-5 7-1z"/></svg>`))
	iconList    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M8 6h13M8 12h13M8 18h13"/><path d="M3 6h.01M3 12h.01M3 18h.01"/></svg>`))
)

// previewRow gives each demo one compact, evenly padded card.
func previewRow(build func()) {
	ui.Row().Style(s.Of(
		s.Padding(8, 10),
		s.Gap(10),
		s.Align(s.Center),
		s.Radius(myarc.CornerRadius(myarc.SizeMD)),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)).Children(build)
}

func previewIcon(svg *ui.SVG) func() {
	return func() {
		ui.Icon(svg).Style(s.Width(16), s.Height(16))
	}
}

func previewState(value func() string) {
	ui.Text(value).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
}

func previewCount(format string, count *ui.Signal[int]) {
	ui.Textf(format, count).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
}

func previewActionButton() {
	clicks := ui.NewSignal(0)
	previewRow(func() {
		actions.ActionButton("Refresh", func() {
			clicks.Update(func(n int) int { return n + 1 })
		}, actions.ActionButtonProps{
			Variant: myarc.VariantDefault,
			Size:    myarc.SizeMD,
			Icon:    previewIcon(iconRefresh),
			Tooltip: "Refresh the list",
		})
		previewCount("clicked %d", clicks)
	})
}

func previewActionSwap() {
	active := ui.NewSignal(false)
	previewRow(func() {
		actions.ActionSwap(active, "Follow", "Following", nil)
		previewState(func() string {
			if active.Get() {
				return "following"
			}
			return "not following"
		})
	})
}

func previewButton() {
	saves := ui.NewSignal(0)
	previewRow(func() {
		myarc.Button("Save", myarc.ButtonProps{
			Variant: myarc.VariantDefault,
			Size:    myarc.SizeMD,
			Icon:    previewIcon(iconSave),
			OnClick: func() { saves.Update(func(n int) int { return n + 1 }) },
		})
		previewCount("saved %d", saves)
	})
}

func previewButtonGroup() {
	last := ui.NewSignal("none")
	choose := func(label string) func() {
		return func() { last.Set(label) }
	}
	previewRow(func() {
		actions.ButtonGroup([]actions.GroupAction{
			{Label: "Edit", Icon: previewIcon(iconEdit), OnClick: choose("Edit")},
			{Label: "Share", Icon: previewIcon(iconShare), OnClick: choose("Share"), Menu: func(m *ui.Menu) {
				m.Item("Copy link").OnClick(choose("Copy link"))
				m.Item("Duplicate").OnClick(choose("Duplicate"))
			}},
		}, actions.GroupProps{Variant: myarc.VariantSecondary, Size: myarc.SizeMD})
		previewState(func() string { return "last: " + last.Get() })
	})
}

func previewConfirmMorph() {
	deleted := ui.NewSignal(false)
	previewRow(func() {
		actions.ConfirmMorph("Delete", func() { deleted.Set(true) }, func() { deleted.Set(false) })
		previewState(func() string {
			if deleted.Get() {
				return "deleted"
			}
			return "ready"
		})
	})
}

func previewContextMenu() {
	last := ui.NewSignal("none")
	previewRow(func() {
		target := ui.Text("Selected item").Style(s.Of(
			s.Padding(8, 10),
			s.Radius(myarc.CornerRadius(myarc.SizeSM)),
			s.Background(s.Palette.SurfaceHover),
		))
		actions.ContextMenu(target, func(m *ui.Menu) {
			m.Item("Rename").OnClick(func() { last.Set("Rename") })
			m.Item("Duplicate").OnClick(func() { last.Set("Duplicate") })
			m.Separator()
			m.Item("Delete").Danger().OnClick(func() { last.Set("Delete") })
		})
		previewState(func() string { return "last: " + last.Get() })
	})
}

func previewCopyButton() {
	code := ui.NewSignal("arc-2026")
	previewRow(func() {
		actions.CopyButton(func() string { return code.Peek() }, actions.CopyButtonProps{
			Label:   "Copy code",
			Copied:  "Copied!",
			Variant: myarc.VariantSecondary,
			Size:    myarc.SizeMD,
		})
		previewState(func() string { return "value: " + code.Get() })
	})
}

func previewDropdownMenu() {
	last := ui.NewSignal("none")
	previewRow(func() {
		actions.DropdownMenu("Actions", func(m *ui.Menu) {
			m.Item("Rename").OnClick(func() { last.Set("Rename") })
			m.Item("Duplicate").OnClick(func() { last.Set("Duplicate") })
			m.Separator()
			m.Item("Archive").OnClick(func() { last.Set("Archive") })
		}, actions.MenuProps{
			Variant: myarc.VariantSecondary,
			Size:    myarc.SizeMD,
			Icon:    previewIcon(iconList),
			Tooltip: "More actions",
		})
		previewState(func() string { return "last: " + last.Get() })
	})
}

func previewExpandingButtonGroup() {
	last := ui.NewSignal("none")
	previewRow(func() {
		actions.ExpandingButtonGroup([]actions.ExpandingAction{
			{Label: "Edit", Icon: previewIcon(iconEdit), OnClick: func() { last.Set("Edit") }},
			{Label: "Share", Icon: previewIcon(iconShare), OnClick: func() { last.Set("Share") }},
			{Label: "Star", Icon: previewIcon(iconStar), OnClick: func() { last.Set("Star") }},
		}, actions.GroupProps{Size: myarc.SizeSM})
		previewState(func() string { return "last: " + last.Get() })
	})
}

func previewFloatingButtonGroup() {
	last := ui.NewSignal("none")
	previewRow(func() {
		actions.FloatingButtonGroup([]actions.GroupAction{
			{Label: "Add", Icon: previewIcon(iconPlus), OnClick: func() { last.Set("Add") }},
			{Label: "Save", Icon: previewIcon(iconSave), OnClick: func() { last.Set("Save") }},
		}, actions.GroupProps{Variant: myarc.VariantSecondary, Size: myarc.SizeSM})
		previewState(func() string { return "last: " + last.Get() })
	})
}

func previewHoldToConfirm() {
	confirmed := ui.NewSignal(0)
	previewRow(func() {
		actions.HoldToConfirm("Hold to delete", 800*time.Millisecond, func() {
			confirmed.Update(func(n int) int { return n + 1 })
		}, actions.ConfirmProps{
			Variant: myarc.VariantDestructive,
			Size:    myarc.SizeMD,
			Hint:    "Hold to delete this item",
		})
		previewCount("confirmed %d", confirmed)
	})
}

func previewIconMorph() {
	playing := ui.NewSignal(false)
	previewRow(func() {
		actions.IconMorph(actions.MorphPlayPause, playing, actions.IconMorphProps{
			Label:   "Play or pause",
			Variant: myarc.VariantSecondary,
			Size:    myarc.SizeMD,
		})
		previewState(func() string {
			if playing.Get() {
				return "playing"
			}
			return "paused"
		})
	})
}

func previewReactions() {
	likes := ui.NewSignal(12)
	liked := ui.NewSignal(false)
	partyCount := ui.NewSignal(3)
	party := ui.NewSignal(false)
	previewRow(func() {
		actions.Reactions([]actions.Reaction{
			{Emoji: "👍", Count: likes, Selected: liked},
			{Emoji: "🎉", Count: partyCount, Selected: party},
		}, nil)
	})
}

func previewSplitButton() {
	last := ui.NewSignal("none")
	previewRow(func() {
		actions.SplitButton("Save", func() { last.Set("Save") }, actions.SplitButtonProps{
			Variant: myarc.VariantDefault,
			Size:    myarc.SizeMD,
			Menu: func(m *ui.Menu) {
				m.Item("Save As").OnClick(func() { last.Set("Save As") })
				m.Item("Save Copy").OnClick(func() { last.Set("Save Copy") })
			},
			Tooltip: "Save with options",
		})
		previewState(func() string { return "last: " + last.Get() })
	})
}

func previewSwipeActions() {
	last := ui.NewSignal("none")
	previewRow(func() {
		actions.SwipeActions(func() {
			ui.Text("Inbox message").Style(s.Of(
				s.Padding(6, 8),
				s.Radius(myarc.CornerRadius(myarc.SizeSM)),
				s.Background(s.Palette.SurfaceHover),
			))
		}, []actions.SwipeAction{
			{Label: "Archive", OnClick: func() { last.Set("Archive") }},
			{Label: "Delete", OnClick: func() { last.Set("Delete") }, Danger: true},
		})
		previewState(func() string { return "last: " + last.Get() })
	})
}

func themePreview(label string, build func(actions.ThemeSwitchProps) ui.Element) {
	dark := ui.NewSignal(false)
	previewRow(func() {
		build(actions.ThemeSwitchProps{Dark: dark, Label: label})
	})
}

func previewThemeSwitch() {
	themePreview("Appearance", actions.ThemeSwitch)
}

func previewThemeSwitchEclipse() {
	themePreview("Eclipse", actions.ThemeSwitchEclipse)
}

func previewThemeSwitchRise() {
	themePreview("Rise", actions.ThemeSwitchRise)
}

func previewThemeSwitchSplit() {
	themePreview("Split", actions.ThemeSwitchSplit)
}

func previewUserMenu() {
	dark := ui.NewSignal(false)
	last := ui.NewSignal("none")
	previewRow(func() {
		actions.UserMenu(actions.UserMenuProps{
			Name:       "Ada Lovelace",
			Email:      "ada@example.com",
			Dark:       dark,
			OnSettings: func() { last.Set("Settings") },
			OnSignOut:  func() { last.Set("Sign out") },
		})
		previewState(func() string {
			mode := "light"
			if dark.Get() {
				mode = "dark"
			}
			return mode + " · " + last.Get()
		})
	})
}
