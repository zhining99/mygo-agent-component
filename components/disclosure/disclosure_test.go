package disclosure_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/disclosure"
)

func checkUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestAccordionOpensByClickAndKeyboard(t *testing.T) {
	first, second := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		disclosure.Accordion(
			disclosure.AccordionItem{Title: "General", Open: first, Content: func() { ui.Text("General details") }},
			disclosure.AccordionItem{Title: "Privacy", Open: second, Content: func() { ui.Text("Privacy details") }},
		)
	}, 360, 240)
	t.Cleanup(tt.Close)

	if tt.HasText("General details") {
		t.Error("a closed section shows its content")
	}
	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	if !first.Peek() || !tt.HasText("General details") {
		t.Error("click did not open the section")
	}
	if err := tt.Focus("Privacy"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if !second.Peek() || !tt.HasText("Privacy details") {
		t.Error("Space did not open the focused section")
	}
	checkUntracked(t, tt)
}

func TestDrawerUsesDialogKeyboardAndFocus(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		myarc.Button("Show drawer", myarc.ButtonProps{OnClick: func() { open.Set(true) }})
		disclosure.Drawer(open, disclosure.DrawerProps{
			Side: disclosure.DrawerEnd, Title: "Filters",
			Body: func() { ui.Text("Sort by date") },
		})
	}, 360, 240)
	t.Cleanup(tt.Close)

	if err := tt.Click("Show drawer"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Filters") || !tt.HasText("Sort by date") {
		t.Errorf("drawer content missing: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || tt.HasText("Sort by date") {
		t.Error("Escape did not close the drawer")
	}
	checkUntracked(t, tt)
}

func TestDialogActionCloses(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		myarc.Button("Show dialog", myarc.ButtonProps{OnClick: func() { open.Set(true) }})
		disclosure.Dialog(open, disclosure.DialogProps{
			Title:   "Rename file",
			Content: func() { ui.Text("Dialog body") },
			Actions: func() {
				myarc.SubmitButton("Done", myarc.ButtonProps{OnClick: func() { open.Set(false) }})
			},
		})
	}, 400, 300)
	t.Cleanup(tt.Close)

	if err := tt.Click("Show dialog"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Rename file") || !tt.HasText("Dialog body") {
		t.Errorf("dialog content missing: %q", tt.Texts())
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || tt.HasText("Dialog body") {
		t.Error("the action did not close the dialog")
	}
	checkUntracked(t, tt)
}

func TestPopoverDismissesWithEscape(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		anchor := myarc.Button("Options", myarc.ButtonProps{
			OnClick: func() { open.Set(!open.Peek()) },
		})
		disclosure.Popover(anchor, open, func() {
			ui.Text("Popover body")
		}, disclosure.PopoverProps{})
	}, 400, 300)
	t.Cleanup(tt.Close)

	if err := tt.Click("Options"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Popover body") {
		t.Errorf("popover content missing: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || tt.HasText("Popover body") {
		t.Error("Escape did not close the popover")
	}
	checkUntracked(t, tt)
}

func TestTooltipShowsOnHover(t *testing.T) {
	tt := ui.NewTester(func() {
		save := myarc.Button("Save", myarc.ButtonProps{})
		disclosure.Tooltip(save, "Save the file")
	}, 360, 240)
	t.Cleanup(tt.Close)

	if err := tt.Hover("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Save the file") {
		t.Errorf("tooltip missing: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestHoverCardShowsPreview(t *testing.T) {
	tt := ui.NewTester(func() {
		trigger := myarc.Button("Ada", myarc.ButtonProps{})
		disclosure.HoverCard(trigger, disclosure.HoverCardProps{
			Title:   "Ada Lovelace",
			Content: func() { ui.Text("Engineer") },
			Delay:   -1,
		})
	}, 360, 240)
	t.Cleanup(tt.Close)

	if err := tt.Hover("Ada"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Ada Lovelace") || !tt.HasText("Engineer") {
		t.Errorf("hover card content missing: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestBottomSheetExpandsAndCloses(t *testing.T) {
	open := ui.NewSignal(true)
	expanded := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		disclosure.BottomSheet(open, disclosure.BottomSheetProps{
			Title: "Share", PeekHeight: 140, Expanded: expanded,
			Content: func() { ui.Text("Sheet body") },
		})
	}, 360, 240)
	t.Cleanup(tt.Close)

	if !tt.HasText("Sheet body") {
		t.Errorf("sheet content missing: %q", tt.Texts())
	}
	if err := tt.Click("Expand sheet"); err != nil {
		t.Fatal(err)
	}
	if !expanded.Peek() {
		t.Error("the handle did not expand the sheet")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Error("Escape did not close the sheet")
	}
	checkUntracked(t, tt)
}

func TestExpandableCardTogglesBody(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		disclosure.ExpandableCard("Order #42", open, disclosure.ExpandableCardProps{
			Subtitle: "3 items",
			Content:  func() { ui.Text("Item details") },
		})
	}, 360, 240)
	t.Cleanup(tt.Close)

	if tt.HasText("Item details") {
		t.Error("collapsed card shows its body")
	}
	if err := tt.Click("Order #42"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || !tt.HasText("Item details") {
		t.Error("the card header did not expand the body")
	}
	checkUntracked(t, tt)
}

func TestBreadcrumbChoosesNonCurrentCrumb(t *testing.T) {
	picked := -1
	tt := ui.NewTester(func() {
		disclosure.Breadcrumb([]string{"Home", "Projects", "Board"}, func(i int) { picked = i })
	}, 360, 240)
	t.Cleanup(tt.Close)

	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	if picked != 1 {
		t.Errorf("picked = %d, want 1", picked)
	}
	if err := tt.Click("Board"); err != nil {
		t.Fatal(err)
	}
	if picked != 1 {
		t.Errorf("the current page was clickable: picked = %d", picked)
	}
	checkUntracked(t, tt)
}

func TestResizablePanelsMoveDividerWithKeyboard(t *testing.T) {
	width := ui.NewSignal(float32(120))
	tt := ui.NewTester(func() {
		disclosure.ResizablePanels(width,
			func() { ui.Text("Left pane") },
			func() { ui.Text("Right pane") },
			disclosure.PanelsProps{},
		)
		ui.Text(func() string { return fmt.Sprintf("%.0f", width.Get()) })
	}, 480, 240)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Divider"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if got := width.Peek(); got <= 120 {
		t.Errorf("divider did not widen the first pane: width = %v", got)
	}
	checkUntracked(t, tt)
}

func TestScrollAreaTracksScrollPosition(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		disclosure.ScrollArea(func() {
			for i := range 30 {
				ui.Textf("row %d", i)
			}
		}, disclosure.ScrollAreaProps{Height: 80, State: state})
	}, 360, 240)
	t.Cleanup(tt.Close)

	if !tt.HasText("row 0") {
		t.Errorf("scroll area has no content: %q", tt.Texts())
	}
	state.ScrollTo(0, 100)
	tt.Frame()
	if got := state.Y(); got <= 0 {
		t.Errorf("scroll position = %v, want > 0", got)
	}
	checkUntracked(t, tt)
}

func TestExpandableTextRevealsOverflowOnly(t *testing.T) {
	short := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		disclosure.ExpandableText("A short sentence.", disclosure.ExpandableTextProps{MaxLines: 2, MaxWidth: 200})
		disclosure.ExpandableText(strings.Repeat("A long sentence that wraps onto more lines. ", 12),
			disclosure.ExpandableTextProps{MaxLines: 2, MaxWidth: 160, Expanded: short})
	}, 360, 240)
	t.Cleanup(tt.Close)

	tt.Frame()
	if !tt.HasText("Read more") {
		t.Errorf("clamped text has no toggle: %q", tt.Texts())
	}
	if err := tt.Click("Read more"); err != nil {
		t.Fatal(err)
	}
	if !short.Peek() || !tt.HasText("Show less") {
		t.Error("the toggle did not expand the text")
	}
	checkUntracked(t, tt)
}

func TestExpandableTextWithoutOverflowHasNoToggle(t *testing.T) {
	tt := ui.NewTester(func() {
		disclosure.ExpandableText("A short sentence.", disclosure.ExpandableTextProps{MaxLines: 2, MaxWidth: 200})
	}, 360, 240)
	t.Cleanup(tt.Close)

	tt.Frame()
	if tt.HasText("Read more") {
		t.Errorf("text that fits has a toggle: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}
