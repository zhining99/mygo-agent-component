package display_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/components/display"
)

func tester(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(view, 960, 900)
	t.Cleanup(tt.Close)
	return tt
}

func noUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked reads: %v", got)
	}
}

func TestAvatarGroupShowsOverflow(t *testing.T) {
	members := ui.NewSignalFunc([]display.Member{
		{Name: "Maya", Online: true}, {Name: "Leo"}, {Name: "Sara"},
		{Name: "Tom"}, {Name: "Ines"},
	}, nil)
	tt := tester(t, func() {
		display.AvatarGroup(display.AvatarGroupProps{Members: members.Get, Max: 2, Label: "Editors"})
	})
	if !tt.HasText("+3") {
		t.Fatalf("texts = %q, want +3", tt.Texts())
	}
	members.Set(append(members.Peek(), display.Member{Name: "Alex"}))
	tt.Frame()
	if !tt.HasText("+4") {
		t.Errorf("texts = %q, want +4", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMetricCardFollowsValue(t *testing.T) {
	value := ui.NewSignal(99.9)
	tt := tester(t, func() {
		display.MetricCard(display.MetricCardProps{
			Label: "Uptime", Value: value.Get, Suffix: "%",
			Context: "Last 30 days", Change: "+0.2%",
		})
	})
	if !tt.HasText("99.9%") {
		t.Fatalf("texts = %q, want 99.9%%", tt.Texts())
	}
	value.Set(100.0)
	tt.Frame()
	if !tt.HasText("100%") {
		t.Errorf("texts = %q, want 100%%", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestPaginationMovesBoundedPages(t *testing.T) {
	page := ui.NewSignal(1)
	tt := tester(t, func() {
		display.Pagination(display.PaginationProps{Page: page, PageCount: 12})
	})
	if err := tt.Click("Page 3"); err != nil {
		t.Fatal(err)
	}
	if got := page.Peek(); got != 3 {
		t.Fatalf("page = %d, want 3", got)
	}
	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	if got := page.Peek(); got != 4 {
		t.Errorf("page = %d, want 4", got)
	}
	page.Set(12)
	tt.Frame()
	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	if got := page.Peek(); got != 12 {
		t.Errorf("page moved past the end: %d", got)
	}
	noUntracked(t, tt)
}

func TestCodeBlockExpandsAndCopies(t *testing.T) {
	var lines []string
	for i := 1; i <= 8; i++ {
		lines = append(lines, fmt.Sprintf("line%d := %d", i, i))
	}
	tt := tester(t, func() {
		display.CodeBlock(display.CodeBlockProps{
			Code: strings.Join(lines, "\n"), Filename: "example.go", Language: "go", MaxLines: 3,
		})
	})
	if tt.HasText("line8 :=") {
		t.Fatal("long source was not collapsed")
	}
	if err := tt.Click("Show all 8 lines"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("line8 :=") {
		t.Errorf("texts = %q, want expanded source", tt.Texts())
	}
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Copied") {
		t.Errorf("texts = %q, want copy feedback", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestImageCompareMovesDividerWithKeys(t *testing.T) {
	pos := ui.NewSignal(50.0)
	tt := tester(t, func() {
		display.ImageCompare(display.ImageCompareProps{
			Label: "Retouch", Width: 200, Height: 120, Position: pos,
		})
	})
	if err := tt.Focus("Retouch divider"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if got := pos.Peek(); got != 51 {
		t.Fatalf("position = %v, want 51", got)
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	if got := pos.Peek(); got != 41 {
		t.Errorf("position = %v, want 41 after shift+left", got)
	}
	if !tt.HasText("Before") || !tt.HasText("After") {
		t.Errorf("texts = %q, want both captions", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestCarouselNavigatesSlides(t *testing.T) {
	index := ui.NewSignal(0)
	tt := tester(t, func() {
		display.Carousel(display.CarouselProps{
			Label: "Suites", Index: index, SlideWidth: 160, Height: 100,
			Slides: []func(){
				func() { ui.Text("Sea view") },
				func() { ui.Text("Garden") },
				func() { ui.Text("Loft") },
			},
		})
	})
	if err := tt.Click("Slide 3 of 3"); err != nil {
		t.Fatal(err)
	}
	if got := index.Peek(); got != 2 {
		t.Fatalf("index = %d, want 2", got)
	}
	if err := tt.Click("Previous slide"); err != nil {
		t.Fatal(err)
	}
	if got := index.Peek(); got != 1 {
		t.Errorf("index = %d, want 1", got)
	}
	if !tt.HasText("Garden") || !tt.HasText("2 of 3") {
		t.Errorf("texts = %q, want active slide and count", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestCardStackDecidesUndoesAndResets(t *testing.T) {
	items := []string{"Lisbon", "Oslo", "Kyoto"}
	cursor := ui.NewSignal(0)
	var decided []string
	tt := tester(t, func() {
		display.CardStack(items,
			func(s string) string { return s },
			func(s string) string { return s },
			func(s string) ui.Element { return ui.Text(s) },
			display.CardStackProps[string]{Cursor: cursor, OnDecide: func(s string, d display.StackDecision) {
				decided = append(decided, fmt.Sprintf("%s:%d", s, d))
			}},
		)
	})
	if err := tt.Click("Pass"); err != nil {
		t.Fatal(err)
	}
	if got := cursor.Peek(); got != 1 {
		t.Fatalf("cursor = %d, want 1", got)
	}
	if len(decided) != 1 || decided[0] != "Lisbon:0" {
		t.Errorf("decisions = %q", decided)
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if got := cursor.Peek(); got != 0 {
		t.Errorf("cursor after undo = %d, want 0", got)
	}
	if err := tt.Click("Keep"); err != nil {
		t.Fatal(err)
	}
	if len(decided) != 2 || decided[1] != "Lisbon:1" {
		t.Errorf("decisions = %q", decided)
	}
	if err := tt.Click("Start over"); err != nil {
		t.Fatal(err)
	}
	if got := cursor.Peek(); got != 0 {
		t.Errorf("cursor after reset = %d, want 0", got)
	}
	noUntracked(t, tt)
}

func TestTimelineGroupsAndExpandsDetails(t *testing.T) {
	base := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	events := ui.NewSignalFunc([]display.TimelineEvent{
		{ID: "e1", At: base, Actor: "Maya", Title: "merged redesign", Meta: "PR #482"},
		{ID: "e2", At: base.Add(-26 * time.Hour), Title: "Deploy failed", Detail: "Build step exited 1"},
	}, nil)
	tt := tester(t, func() {
		display.Timeline(display.TimelineProps{
			Events: events, Label: "Project activity", Now: func() time.Time { return base.Add(time.Hour) },
		})
	})
	if !tt.HasText("Maya merged redesign") || !tt.HasText("2026-12-10") {
		t.Fatalf("texts = %q, want both day groups", tt.Texts())
	}
	if err := tt.Click("Deploy failed"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Build step exited 1") {
		t.Errorf("texts = %q, want expanded detail", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestChatThreadSendsAndReacts(t *testing.T) {
	messages := ui.NewSignalFunc([]display.ChatMessage{
		{ID: "m1", AuthorID: "sam", Text: "Is the build green?", CreatedAt: "09:12", Status: "sent"},
	}, nil)
	typing := ui.NewSignalFunc([]string{"sam"}, nil)
	tt := tester(t, func() {
		display.ChatThread(display.ChatThreadProps{
			Participants:  []display.ChatParticipant{{ID: "me", Name: "Alex"}, {ID: "sam", Name: "Sam"}},
			CurrentUserID: "me",
			Messages:      messages,
			Typing:        typing.Get,
			ReadBy:        map[string]string{"sam": "m1"},
			Height:        400,
		})
	})
	if err := tt.Focus("Message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Shipping now")
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	if len(messages.Peek()) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages.Peek()))
	}
	if !tt.HasText("Shipping now") {
		t.Errorf("texts = %q, want sent message", tt.Texts())
	}
	if err := tt.Click("Add reaction"); err != nil {
		t.Fatal(err)
	}
	if len(messages.Peek()[0].Reactions) == 0 {
		t.Error("reaction was not recorded")
	}
	if !tt.HasText("Sam is typing") {
		t.Errorf("texts = %q, want typing indicator", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestCommentThreadRepliesAndResolves(t *testing.T) {
	me := display.CommentAuthor{ID: "me", Name: "Alex"}
	comments := ui.NewSignalFunc([]display.ThreadComment{
		{ID: "c1", Author: me, Body: "Check the hero copy", CreatedAt: "2h"},
	}, nil)
	tt := tester(t, func() {
		display.CommentThread(display.CommentThreadProps{
			Title: "Hero headline", Comments: comments, CurrentUser: me,
		})
	})
	if err := tt.Click("Reply"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("Write a reply"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Agreed")
	if err := tt.Click("Send reply"); err != nil {
		t.Fatal(err)
	}
	if len(comments.Peek()[0].Replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(comments.Peek()[0].Replies))
	}
	if err := tt.Click("Resolve"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Resolved") {
		t.Errorf("texts = %q, want resolved chip", tt.Texts())
	}
	if err := tt.Click("Reopen"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Check the hero copy") {
		t.Errorf("texts = %q, want reopened thread", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestTextRevealPlaysWords(t *testing.T) {
	tt := tester(t, func() {
		display.TextReveal(display.TextRevealProps{Text: "Ship precise interfaces", Size: 22})
	})
	tt.Advance(2 * time.Second)
	if !tt.HasText("Ship") || !tt.HasText("interfaces") {
		t.Errorf("texts = %q, want revealed words", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestInViewTitleShowsHeading(t *testing.T) {
	tt := tester(t, func() {
		display.InViewTitle(display.InViewTitleProps{Text: "Everything your team needs"})
	})
	tt.Frame()
	if !tt.HasText("Everything") || !tt.HasText("needs") {
		t.Errorf("texts = %q, want heading words", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestTextMorphFollowsLabel(t *testing.T) {
	label := ui.NewSignal("Save")
	tt := tester(t, func() {
		display.TextMorph(label.Get)
	})
	if !tt.HasText("S") {
		t.Fatalf("texts = %q, want initial label", tt.Texts())
	}
	label.Set("Saved")
	tt.Frame()
	if !tt.HasText("d") {
		t.Errorf("texts = %q, want new glyph", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestTextShimmerSettlesWhenInactive(t *testing.T) {
	text := ui.NewSignal("Generating summary")
	active := ui.NewSignal(true)
	tt := tester(t, func() {
		display.TextShimmer(display.TextShimmerProps{Text: text.Get, Active: active.Get})
	})
	if !tt.HasText("Generating") {
		t.Fatalf("texts = %q, want status line", tt.Texts())
	}
	active.Set(false)
	tt.Frame()
	if !tt.HasText("summary") {
		t.Errorf("texts = %q, want settled status", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestSlotTextFollowsValue(t *testing.T) {
	value := ui.NewSignal("1200")
	tt := tester(t, func() {
		display.SlotText(display.SlotTextProps{Value: value.Get, Numeric: true})
	})
	if !tt.HasText("2") {
		t.Fatalf("texts = %q, want initial reels", tt.Texts())
	}
	value.Set("1300")
	tt.Frame()
	if !tt.HasText("3") {
		t.Errorf("texts = %q, want changed reel", tt.Texts())
	}
	noUntracked(t, tt)
}
