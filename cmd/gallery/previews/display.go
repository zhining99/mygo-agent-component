package previews

import (
	"image"
	"image/color"
	"image/draw"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/display"
)

func init() {
	add("avatar", previewAvatar)
	add("avatar-group", previewAvatarGroup)
	add("badge", previewBadge)
	add("card", previewCard)
	add("card-stack", previewCardStack)
	add("carousel", previewCarousel)
	add("chat-thread", previewChatThread)
	add("code-block", previewCodeBlock)
	add("comment-thread", previewCommentThread)
	add("empty-state", previewEmptyState)
	add("image-compare", previewImageCompare)
	add("metric-card", previewMetricCard)
	add("pagination", previewPagination)
	add("timeline", previewTimeline)
	add("slot-text", previewSlotText)
	add("in-view-title", previewInViewTitle)
	add("text-morph", previewTextMorph)
	add("text-reveal", previewTextReveal)
	add("text-shimmer", previewTextShimmer)
}

func previewAvatar() {
	myarc.Avatar("Maya Chen", nil)
}

func previewAvatarGroup() {
	members := ui.NewSignalFunc([]display.Member{
		{Name: "Maya", Online: true},
		{Name: "Leo"},
		{Name: "Sara"},
		{Name: "Omar", Online: true},
		{Name: "Ines"},
	}, nil)
	display.AvatarGroup(display.AvatarGroupProps{
		Members: members.Get, Max: 3, Size: myarc.SizeMD, Label: "reviewers",
	})
}

func previewBadge() {
	ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center))).Children(func() {
		myarc.Badge("Live", myarc.VariantDefault)
		myarc.Badge("Beta", myarc.VariantSecondary)
		myarc.Badge("3 open", myarc.VariantOutline)
	})
}

func previewCard() {
	card := myarc.Card("Release 1.4", func() {
		ui.Text("Two fixes and a calmer inbox.").Style(myarc.MutedStyle, s.FontSize(12))
	})
	card.Style(s.Padding(12))
}

func previewCardStack() {
	cards := []string{"Lisbon", "Oslo", "Kyoto"}
	display.CardStack(cards,
		func(v string) string { return v },
		func(v string) string { return v },
		func(v string) ui.Element {
			return ui.Text(v).Style(s.FontSize(13), s.FontWeight(s.Semibold))
		},
		display.CardStackProps[string]{
			Cursor: ui.NewSignal(0), Width: 170, Height: 30,
			Labels: [2]string{"Skip", "Save"},
		},
	)
}

func previewCarousel() {
	display.Carousel(display.CarouselProps{
		Label: "Stays", Index: ui.NewSignal(0), SlideWidth: 120, Height: 36,
		Slides: []func(){
			func() { ui.Text("Sea view") },
			func() { ui.Text("Garden") },
			func() { ui.Text("Loft") },
		},
	})
}

func previewChatThread() {
	messages := ui.NewSignalFunc([]display.ChatMessage{
		{ID: "m1", AuthorID: "sam", Text: "Is the build green?", CreatedAt: "09:12", Status: "sent"},
	}, nil)
	display.ChatThread(display.ChatThreadProps{
		Participants: []display.ChatParticipant{
			{ID: "me", Name: "Alex"}, {ID: "sam", Name: "Sam"},
		},
		CurrentUserID: "me",
		Messages:      messages,
		ReadBy:        map[string]string{"sam": "m1"},
		Height:        34,
	})
}

func previewCodeBlock() {
	display.CodeBlock(display.CodeBlockProps{
		Code: "package main\nfunc main() {}", Filename: "main.go", Language: "go", MaxLines: 2,
	})
}

func previewCommentThread() {
	author := display.CommentAuthor{ID: "maya", Name: "Maya"}
	comments := ui.NewSignalFunc([]display.ThreadComment{
		{ID: "c1", Author: author, Body: "Can we shorten the headline?", CreatedAt: "2h"},
	}, nil)
	thread := display.CommentThread(display.CommentThreadProps{
		Title:       "Hero copy",
		Comments:    comments,
		CurrentUser: display.CommentAuthor{ID: "me", Name: "Alex"},
	})
	thread.Style(s.Padding(8), s.MaxHeight(86), s.Overflow(s.Scroll))
}

func previewEmptyState() {
	empty := myarc.EmptyState("No projects yet", "Create one to get started.", nil)
	empty.Style(s.Padding(8))
}

func previewImageCompare() {
	before := compareSource(
		color.RGBA{R: 0x9f, G: 0xae, B: 0xd0, A: 0xff},
		color.RGBA{R: 0xb9, G: 0xc4, B: 0xdb, A: 0xff},
	)
	after := compareSource(
		color.RGBA{R: 0x34, G: 0x57, B: 0xd5, A: 0xff},
		color.RGBA{R: 0xf2, G: 0xb1, B: 0x4a, A: 0xff},
	)
	display.ImageCompare(display.ImageCompareProps{
		Label: "Retouch", Before: before, After: after,
		Width: 160, Height: 56, Position: ui.NewSignal(52.0),
	})
}

// compareSource makes a small two-tone image so the divider has visible work.
func compareSource(a, b color.RGBA) ui.ImageSource {
	img := image.NewRGBA(image.Rect(0, 0, 160, 64))
	middle := 80
	draw.Draw(img, image.Rect(0, 0, middle, 64), &image.Uniform{C: a}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(middle, 0, 160, 64), &image.Uniform{C: b}, image.Point{}, draw.Src)
	return ui.NewBitmap(img)
}

func previewMetricCard() {
	value := ui.NewSignal(1240.0)
	metric := display.MetricCard(display.MetricCardProps{
		Label: "Active users", Value: value.Get, Context: "This week", Change: "+12%",
	})
	metric.Style(s.Padding(10), s.MinWidth(150))
}

func previewPagination() {
	display.Pagination(display.PaginationProps{Page: ui.NewSignal(2), PageCount: 8})
}

func previewTimeline() {
	base := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	events := ui.NewSignalFunc([]display.TimelineEvent{
		{ID: "e1", At: base, Actor: "Maya", Title: "shipped the release", Meta: "v1.4", Detail: "Signed and published."},
		{ID: "e2", At: base.Add(-2 * time.Hour), Title: "Build finished", Meta: "CI"},
	}, nil)
	display.Timeline(display.TimelineProps{
		Events: events, Now: func() time.Time { return base.Add(30 * time.Minute) },
		Label: "Activity", MaxHeight: 60,
	})
}

func previewSlotText() {
	value := ui.NewSignal("12,480")
	display.SlotText(display.SlotTextProps{Value: value.Get, Numeric: true})
}

func previewInViewTitle() {
	display.InViewTitle(display.InViewTitleProps{
		Text: "A calmer release", Size: 20, Variant: display.InViewBlur,
	})
}

func previewTextMorph() {
	label := ui.NewSignal("Saving")
	saved := false
	ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
		display.TextMorph(label.Get)
		myarc.GhostButton("Morph", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
			if saved {
				label.Set("Saving")
			} else {
				label.Set("Saved")
			}
			saved = !saved
		}})
	})
}

func previewTextReveal() {
	display.TextReveal(display.TextRevealProps{Text: "Ship precise interfaces", Size: 20})
}

func previewTextShimmer() {
	text := ui.NewSignal("Generating summary")
	active := ui.NewSignal(true)
	display.TextShimmer(display.TextShimmerProps{Text: text.Get, Active: active.Get})
}
