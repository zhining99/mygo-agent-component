package actions_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/components/actions"
)

func checkUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestActionSwapAndActionButton(t *testing.T) {
	active := ui.NewSignal(false)
	swaps, refreshes := 0, 0
	tt := ui.NewTester(func() {
		actions.ActionSwap(active, "Follow", "Following", func() { swaps++ })
		actions.ActionButton("Refresh", func() { refreshes++ }, actions.ActionButtonProps{
			Icon: func() { ui.Text("↻") },
		})
	}, 360, 200)
	t.Cleanup(tt.Close)

	if err := tt.Click("Follow"); err != nil {
		t.Fatal(err)
	}
	if !active.Peek() || swaps != 1 || !tt.HasText("Following") {
		t.Fatalf("swap: active=%v calls=%d texts=%q", active.Peek(), swaps, tt.Texts())
	}
	if err := tt.Click("Following"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() || swaps != 2 {
		t.Fatalf("second swap: active=%v calls=%d", active.Peek(), swaps)
	}
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if refreshes != 1 {
		t.Errorf("action button calls = %d, want 1", refreshes)
	}
	checkUntracked(t, tt)
}

func TestSplitButtonDropdownAndContextMenu(t *testing.T) {
	main, as, rename, duplicate := 0, 0, 0, 0
	tt := ui.NewTester(func() {
		actions.SplitButton("Save", func() { main++ }, actions.SplitButtonProps{
			Menu: func(m *ui.Menu) {
				m.Item("Save As").OnClick(func() { as++ })
			},
		})
		actions.DropdownMenu("Actions", func(m *ui.Menu) {
			m.Item("Rename").OnClick(func() { rename++ })
		}, actions.MenuProps{})
		target := ui.Text("Target").Style(s.Padding(8))
		actions.ContextMenu(target, func(m *ui.Menu) {
			m.Item("Duplicate").OnClick(func() { duplicate++ })
		})
	}, 400, 260)
	t.Cleanup(tt.Close)

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if main != 1 {
		t.Fatalf("primary action = %d, want 1", main)
	}
	if err := tt.Click("More options"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Save As"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	if err := tt.RightClick("Target"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatal(err)
	}
	if as != 1 || rename != 1 || duplicate != 1 {
		t.Errorf("menu actions = %d/%d/%d, want 1/1/1", as, rename, duplicate)
	}
	checkUntracked(t, tt)
}

func TestCopyButtonWritesAndConfirms(t *testing.T) {
	value := ui.NewSignal("secret")
	tt := ui.NewTester(func() {
		actions.CopyButton(func() string { return value.Peek() }, actions.CopyButtonProps{})
	}, 320, 180)
	t.Cleanup(tt.Close)

	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "secret" {
		t.Fatalf("clipboard = %q, want secret", got)
	}
	if !tt.HasText("Copied") {
		t.Errorf("no confirmation: %q", tt.Texts())
	}
	tt.Advance(1700 * time.Millisecond)
	if !tt.HasText("Copy") || tt.HasText("Copied") {
		t.Errorf("confirmation did not reset: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestButtonGroups(t *testing.T) {
	left, right, top, bottom, edit := 0, 0, 0, 0, 0
	tt := ui.NewTester(func() {
		actions.ButtonGroup([]actions.GroupAction{
			{Label: "Left", OnClick: func() { left++ }},
			{Label: "Right", OnClick: func() { right++ }},
		}, actions.GroupProps{})
		actions.FloatingButtonGroup([]actions.GroupAction{
			{Label: "Top", OnClick: func() { top++ }},
			{Label: "Bottom", OnClick: func() { bottom++ }},
		}, actions.GroupProps{})
		actions.ExpandingButtonGroup([]actions.ExpandingAction{
			{Label: "Edit", OnClick: func() { edit++ }},
			{Label: "Share", OnClick: func() {}},
		}, actions.GroupProps{})
	}, 520, 260)
	t.Cleanup(tt.Close)

	for _, label := range []string{"Left", "Right", "Top", "Bottom", "Edit"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if left != 1 || right != 1 || top != 1 || bottom != 1 || edit != 1 {
		t.Fatalf("group actions = %d/%d/%d/%d/%d", left, right, top, bottom, edit)
	}
	if !tt.HasText("✓") {
		t.Errorf("expanding group did not confirm: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestThemeSwitches(t *testing.T) {
	cases := []struct {
		name  string
		build func(actions.ThemeSwitchProps) ui.Element
	}{
		{"switch", actions.ThemeSwitch},
		{"eclipse", actions.ThemeSwitchEclipse},
		{"split", actions.ThemeSwitchSplit},
		{"rise", actions.ThemeSwitchRise},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dark := ui.NewSignal(false)
			changes := 0
			tt := ui.NewTester(func() {
				tc.build(actions.ThemeSwitchProps{Dark: dark, OnChange: func(bool) { changes++ }})
			}, 320, 180)
			t.Cleanup(tt.Close)

			if err := tt.Click("Appearance"); err != nil {
				t.Fatal(err)
			}
			if !dark.Peek() || changes != 1 || !tt.HasText("Dark") {
				t.Fatalf("after click: dark=%v changes=%d texts=%q", dark.Peek(), changes, tt.Texts())
			}
			if err := tt.Click("Appearance"); err != nil {
				t.Fatal(err)
			}
			if dark.Peek() || changes != 2 || !tt.HasText("Light") {
				t.Fatalf("after second click: dark=%v changes=%d texts=%q", dark.Peek(), changes, tt.Texts())
			}
			checkUntracked(t, tt)
		})
	}
}

func TestHoldToConfirmAndConfirmMorph(t *testing.T) {
	held, confirmed, undone := 0, 0, 0
	tt := ui.NewTester(func() {
		actions.HoldToConfirm("Hold to delete", 240*time.Millisecond, func() { held++ }, actions.ConfirmProps{})
		actions.ConfirmMorph("Remove", func() { confirmed++ }, func() { undone++ })
	}, 360, 220)
	t.Cleanup(tt.Close)

	if err := tt.Click("Hold to delete"); err != nil {
		t.Fatal(err)
	}
	if held != 0 {
		t.Fatalf("a click confirmed: %d", held)
	}
	r, ok := tt.Find("Hold to delete")
	if !ok {
		t.Fatal("hold button has no box")
	}
	tt.PressButton(r.Center(), 0, 1)
	tt.Advance(300 * time.Millisecond)
	tt.ReleaseButton(r.Center(), 0)
	if held != 1 {
		t.Errorf("a held press confirmed %d times, want 1", held)
	}

	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Delete this?") {
		t.Fatalf("confirmation not shown: %q", tt.Texts())
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if confirmed != 1 || !tt.HasText("Deleting…") {
		t.Fatalf("confirm: calls=%d texts=%q", confirmed, tt.Texts())
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("Deleted") {
		t.Fatalf("no result: %q", tt.Texts())
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if undone != 1 || !tt.HasText("Remove") {
		t.Errorf("undo: calls=%d texts=%q", undone, tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestSwipeActionsReactionsUserMenuAndIconMorph(t *testing.T) {
	archived, trashed, settings, morphs := 0, 0, 0, 0
	count := ui.NewSignal(2)
	selected := ui.NewSignal(false)
	iconOn := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		actions.SwipeActions(func() { ui.Text("Row content") }, []actions.SwipeAction{
			{Label: "Archive", OnClick: func() { archived++ }},
			{Label: "Trash", OnClick: func() { trashed++ }, Danger: true},
		})
		actions.Reactions([]actions.Reaction{
			{Emoji: "👍", Count: count, Selected: selected},
		}, nil)
		actions.UserMenu(actions.UserMenuProps{
			Name: "Ada", Email: "ada@example.com", OnSettings: func() { settings++ },
		})
		actions.IconMorph(actions.MorphMenuClose, iconOn, actions.IconMorphProps{
			Label: "Menu icon", OnClick: func() { morphs++ },
		})
		ui.Text(func() string {
			if iconOn.Get() {
				return "icon open"
			}
			return "icon closed"
		})
	}, 440, 260)
	t.Cleanup(tt.Close)

	if err := tt.Click("Row actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Archive"); err != nil {
		t.Fatal(err)
	}
	if archived != 1 {
		t.Errorf("menu archive = %d", archived)
	}
	if err := tt.Click("👍 reaction"); err != nil {
		t.Fatal(err)
	}
	if count.Peek() != 3 || !selected.Peek() || !tt.HasText("3") {
		t.Errorf("reaction: count=%d selected=%v texts=%q", count.Peek(), selected.Peek(), tt.Texts())
	}
	if err := tt.Click("Account menu"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if settings != 1 {
		t.Errorf("settings = %d", settings)
	}
	if err := tt.Click("Menu icon"); err != nil {
		t.Fatal(err)
	}
	if morphs != 1 || !tt.HasText("icon open") {
		t.Errorf("icon morph: calls=%d texts=%q", morphs, tt.Texts())
	}

	r, ok := tt.Find("Row content")
	if !ok {
		t.Fatal("row content has no box")
	}
	tt.Drag(r.Center(), ui.Point{X: r.Center().X + 120, Y: r.Center().Y})
	if !tt.HasText("Trash") {
		t.Fatalf("swipe did not reveal actions: %q", tt.Texts())
	}
	if err := tt.Click("Trash"); err != nil {
		t.Fatal(err)
	}
	if trashed != 1 {
		t.Errorf("swipe action = %d", trashed)
	}
	checkUntracked(t, tt)
}
