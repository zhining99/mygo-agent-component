package display

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// CarouselProps configures a Carousel. Index is the caller's active-slide
// signal; when nil the carousel owns one. Slides are builders, so a view is
// made once per slide and rows stay keyed when the list changes.
type CarouselProps struct {
	Label      string
	Slides     []func()
	Index      *ui.Signal[int]
	SlideWidth float32
	Height     float32
}

// Carousel browses a short row of slides. MyGo's ScrollView with mandatory
// snap supplies native drag/flick; buttons and arrow keys move the same
// signal, and a keyed For keeps each slide mounted.
func Carousel(p CarouselProps) ui.Element {
	index := p.Index
	if index == nil {
		index = ui.NewSignal(0)
	}
	width := p.SlideWidth
	if width <= 0 {
		width = 240
	}
	height := p.Height
	if height <= 0 {
		height = 160
	}
	type slide struct {
		I     int
		Build func()
	}
	slides := make([]slide, len(p.Slides))
	for i, build := range p.Slides {
		slides[i] = slide{I: i, Build: build}
	}
	state := ui.NewScrollState()
	goTo := func(i int) {
		i = clampInt(i, 0, len(slides)-1)
		index.Set(i)
		state.ScrollTo(float32(i)*width, 0)
	}
	ui.Watch(func() float32 { return state.X() }, func(x, _ float32) {
		if len(slides) == 0 {
			return
		}
		i := int(math.Round(float64(x / width)))
		index.Set(clampInt(i, 0, len(slides)-1))
	})
	root := ui.Column().Label(p.Label).Style(s.Of(s.Gap(8), s.MinWidth(width)))
	root.Children(func() {
		rail := ui.ScrollView().ScrollSnap(s.SnapMandatory).TrackScroll(state).
			ScrollbarAxes(false, false).Style(s.Of(
			s.Width(width), s.Height(height),
		)).Focusable()
		rail.Children(func() {
			ui.Row().Style(s.Of(s.Gap(0), s.NoWrap(true))).Children(func() {
				ui.For(slides, func(v slide) int { return v.I }, func(v slide) {
					ui.Box().Style(s.Of(
						s.Width(width), s.Height(height), s.NoShrink(true), s.SnapAlign(s.Center),
						s.Opacity(func() float32 {
							if index.Get() == v.I {
								return 1
							}
							return 0.62
						}),
					)).Children(v.Build)
				})
			})
		})
		rail.OnKey(func(e ui.KeyEvent) bool {
			switch e.Key {
			case ui.KeyLeft:
				goTo(index.Peek() - 1)
			case ui.KeyRight:
				goTo(index.Peek() + 1)
			case ui.KeyHome:
				goTo(0)
			case ui.KeyEnd:
				goTo(len(slides) - 1)
			default:
				return false
			}
			return true
		})
		ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
			myarc.IconButton("Previous slide", func() { ui.Text("‹") }, myarc.ButtonProps{
				Variant:  myarc.VariantSecondary,
				Disabled: func() bool { return index.Get() <= 0 },
				OnClick:  func() { goTo(index.Peek() - 1) },
			})
			ui.For(slides, func(v slide) int { return v.I }, func(v slide) {
				dot := myarc.Button(fmt.Sprintf("%d", v.I+1), myarc.ButtonProps{
					Variant: myarc.VariantGhost,
					Size:    myarc.SizeSM,
					OnClick: func() { goTo(v.I) },
				})
				dot.Label(fmt.Sprintf("Slide %d of %d", v.I+1, len(slides))).
					Style(s.When(func() bool { return index.Get() == v.I },
						s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
			})
			myarc.IconButton("Next slide", func() { ui.Text("›") }, myarc.ButtonProps{
				Variant:  myarc.VariantSecondary,
				Disabled: func() bool { return index.Get() >= len(slides)-1 },
				OnClick:  func() { goTo(index.Peek() + 1) },
			})
		})
		ui.Text(func() string {
			n := len(slides)
			if n == 0 {
				return "No slides"
			}
			return fmt.Sprintf("%d of %d", clampInt(index.Get()+1, 1, n), n)
		}).Style(myarc.MutedStyle, s.FontSize(11))
	})
	return root
}

// StackDecision is the direction a card was thrown.
type StackDecision uint8

const (
	// StackLeft is the left/pass action.
	StackLeft StackDecision = iota
	// StackRight is the right/keep action.
	StackRight
)

// CardStackProps configures a CardStack. Every callback is optional; Cursor
// may be supplied to observe the next card index.
type CardStackProps[T any] struct {
	Cursor   *ui.Signal[int]
	Labels   [2]string
	OnDecide func(T, StackDecision)
	OnUndo   func(T, StackDecision)
	OnReset  func()
	Width    float32
	Height   float32
}

type decidedCard[T any] struct {
	Item T
	Dir  StackDecision
}

type stackEntry[T any] struct {
	Item T
	Key  string
	Rank int
}

// CardStack reviews a deck one card at a time, with drag, buttons, keys,
// undo and reset. Draggable gives MyGo's native throw gesture; the visible
// few cards are a keyed For over a memo derived from the cursor signal.
func CardStack[T any](items []T, getKey func(T) string, getLabel func(T) string, card func(T) ui.Element, p CardStackProps[T]) ui.Element {
	cursor := p.Cursor
	if cursor == nil {
		cursor = ui.NewSignal(0)
	}
	labels := p.Labels
	if labels[0] == "" {
		labels[0] = "Pass"
	}
	if labels[1] == "" {
		labels[1] = "Keep"
	}
	width, height := p.Width, p.Height
	if width <= 0 {
		width = 280
	}
	if height <= 0 {
		height = 180
	}
	visible := ui.NewMemoFunc(func() []stackEntry[T] {
		out := make([]stackEntry[T], 0, 3)
		start := clampInt(cursor.Get(), 0, len(items))
		for rank := 0; rank < 3 && start+rank < len(items); rank++ {
			item := items[start+rank]
			out = append(out, stackEntry[T]{Item: item, Key: getKey(item), Rank: rank})
		}
		return out
	}, nil)
	var history []decidedCard[T]
	decide := func(dir StackDecision) {
		i := cursor.Peek()
		if i < 0 || i >= len(items) {
			return
		}
		item := items[i]
		history = append(history, decidedCard[T]{Item: item, Dir: dir})
		cursor.Set(i + 1)
		if p.OnDecide != nil {
			p.OnDecide(item, dir)
		}
	}
	undo := func() {
		if len(history) == 0 {
			return
		}
		last := history[len(history)-1]
		history = history[:len(history)-1]
		cursor.Set(clampInt(cursor.Peek()-1, 0, len(items)))
		if p.OnUndo != nil {
			p.OnUndo(last.Item, last.Dir)
		}
	}
	reset := func() {
		history = nil
		cursor.Set(0)
		if p.OnReset != nil {
			p.OnReset()
		}
	}
	root := ui.Column().Label("Card stack").Style(s.Of(s.Gap(10), s.Align(s.Center)))
	root.Children(func() {
		stage := ui.ZStack().Label("Card stack").Focusable().Style(s.Of(
			s.Width(width), s.Height(height), s.Radius(myarc.CornerRadius(myarc.SizeLG)),
		))
		stage.Children(func() {
			ui.For(visible, func(e stackEntry[T]) string { return e.Key }, func(e stackEntry[T]) {
				offset := ui.NewSignal(ui.Point{})
				el := card(e.Item)
				style := s.Of(
					s.Width(width), s.Height(height), s.Background(s.Palette.Surface),
					s.Radius(myarc.CornerRadius(myarc.SizeLG)), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.12)}),
					s.Y(float32(e.Rank)*9), s.Scale(1-float32(e.Rank)*0.035),
					s.ZIndex(10-e.Rank), s.Align(s.Center), s.Justify(s.Center),
				)
				el.Label(getLabel(e.Item))
				if e.Rank == 0 {
					el.Draggable(offset, ui.DraggableOptions{
						Axis: s.Horizontal,
						OnDragEnd: func(v ui.Point) {
							x := offset.Peek().X
							if x > 60 || v.X > 500 {
								decide(StackRight)
							} else if x < -60 || v.X < -500 {
								decide(StackLeft)
							}
							offset.Set(ui.Point{})
						},
					})
				}
				el.Style(style)
			})
		})
		stage.OnKey(func(e ui.KeyEvent) bool {
			switch e.Key {
			case ui.KeyLeft:
				decide(StackLeft)
			case ui.KeyRight:
				decide(StackRight)
			case ui.KeyBackspace:
				undo()
			default:
				return false
			}
			return true
		})
		ui.Text(func() string {
			total := len(items)
			if total == 0 {
				return "No cards"
			}
			return fmt.Sprintf("%d of %d", clampInt(cursor.Get()+1, 1, total), total)
		}).Style(myarc.MutedStyle, s.FontSize(12))
		ui.Row().Style(s.Of(s.Gap(8), s.Justify(s.Center))).Children(func() {
			myarc.Button(labels[0], myarc.ButtonProps{
				Variant:  myarc.VariantSecondary,
				Disabled: func() bool { return cursor.Get() >= len(items) },
				OnClick:  func() { decide(StackLeft) },
			})
			myarc.Button(labels[1], myarc.ButtonProps{
				Disabled: func() bool { return cursor.Get() >= len(items) },
				OnClick:  func() { decide(StackRight) },
			})
			myarc.GhostButton("Undo", myarc.ButtonProps{
				OnClick:  undo,
				Disabled: func() bool { return cursor.Get() <= 0 },
			})
			myarc.GhostButton("Start over", myarc.ButtonProps{OnClick: reset})
		})
		ui.Show(func() bool { return cursor.Get() >= len(items) && len(items) > 0 }, func() {
			ui.Text("All cards reviewed").Style(myarc.MutedStyle, s.FontSize(12))
		})
	})
	return root
}

// TimelineEvent is one row of a Timeline. At is the event time; Detail is
// shown when the row is expanded.
type TimelineEvent struct {
	ID     string
	At     time.Time
	Actor  string
	Title  string
	Meta   string
	Detail string
	Tone   myarc.Variant
}

// TimelineProps configures a Timeline. Events is a signal of updates in any
// order; Now is a binding giving the reference time for relative labels.
type TimelineProps struct {
	Events    *ui.Signal[[]TimelineEvent]
	Now       func() time.Time
	Label     string
	MaxHeight float32
}

type timelineGroup struct {
	Day    string
	Events []TimelineEvent
}

// Timeline is a newest-first activity feed grouped by day, with expandable
// rows. Grouping is a memo of the events signal and both levels use keyed
// For, so a new event never rebuilds the rows that stayed.
func Timeline(p TimelineProps) ui.Element {
	events := p.Events
	if events == nil {
		events = ui.NewSignalFunc([]TimelineEvent{}, nil)
	}
	now := p.Now
	if now == nil {
		now = time.Now
	}
	groups := ui.NewMemoFunc(func() []timelineGroup {
		all := append([]TimelineEvent(nil), events.Get()...)
		sort.SliceStable(all, func(i, j int) bool { return all[i].At.After(all[j].At) })
		var out []timelineGroup
		byDay := make(map[string]int)
		for _, ev := range all {
			day := ev.At.Format("2006-01-02")
			i, ok := byDay[day]
			if !ok {
				i = len(out)
				byDay[day] = i
				out = append(out, timelineGroup{Day: day})
			}
			out[i].Events = append(out[i].Events, ev)
		}
		return out
	}, nil)
	root := ui.Column().Label(p.Label).Style(s.Of(s.Gap(10)))
	root.Children(func() {
		body := ui.Column().Style(s.Of(s.Gap(12)))
		if p.MaxHeight > 0 {
			body.Style(s.Height(p.MaxHeight), s.Overflow(s.Scroll))
		}
		body.Children(func() {
			ui.For(groups, func(g timelineGroup) string { return g.Day }, func(g timelineGroup) {
				ui.Column().Style(s.Of(s.Gap(4))).Children(func() {
					ui.Text(g.Day).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
					ui.For(g.Events, func(ev TimelineEvent) string { return ev.ID }, func(ev TimelineEvent) {
						open := ui.NewSignal(false)
						tone := s.Palette.Accent
						switch ev.Tone {
						case myarc.VariantDestructive:
							tone = s.Palette.Danger
						case myarc.VariantSecondary:
							tone = s.Palette.TextMuted
						case myarc.VariantDefault:
							tone = s.Palette.Success
						}
						ui.Column().Style(s.Of(s.Gap(2), s.PaddingLeft(12), s.BorderWidth(0, 0, 0, 2), s.BorderColor(tone))).Children(func() {
							title := ev.Title
							if ev.Actor != "" {
								title = ev.Actor + " " + ev.Title
							}
							row := myarc.GhostButton(title, myarc.ButtonProps{
								OnClick: func() { open.Set(!open.Peek()) },
							})
							row.Style(s.Of(s.Padding(2, 0), s.Justify(s.Start)))
							ui.Row().Style(s.Of(s.Gap(8))).Children(func() {
								ui.Text(func() string { return relativeTime(ev.At, now()) }).Style(myarc.MutedStyle, s.FontSize(11))
								if ev.Meta != "" {
									ui.Text(ev.Meta).Style(myarc.MutedStyle, s.FontSize(11))
								}
							})
							if ev.Detail != "" {
								ui.Show(open.Get, func() {
									ui.Text(ev.Detail).Style(s.FontSize(12), s.Padding(6, 8), s.Background(s.Palette.Surface), s.Radius(6))
								})
							}
						})
					})
				})
			})
		})
	})
	return root
}

func relativeTime(at time.Time, now time.Time) string {
	d := now.Sub(at)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return at.Format("Jan 2, 15:04")
	}
}

// ChatParticipant is a person shown in a ChatThread.
type ChatParticipant struct {
	ID     string
	Name   string
	Avatar *ui.Bitmap
}

// ChatReaction is an emoji and its count on a chat message.
type ChatReaction struct {
	Emoji string
	Count int
	Mine  bool
}

// ChatMessage is one message in a ChatThread.
type ChatMessage struct {
	ID        string
	AuthorID  string
	Text      string
	CreatedAt string
	Status    string
	Reactions []ChatReaction
}

// ChatThreadProps configures a ChatThread. Messages may be owned by the
// caller; Typing is a binding of participant ids currently composing.
type ChatThreadProps struct {
	Participants  []ChatParticipant
	CurrentUserID string
	Messages      *ui.Signal[[]ChatMessage]
	Typing        func() []string
	ReadBy        map[string]string
	OnSend        func(ChatMessage)
	OnReact       func(messageID, emoji string)
	Placeholder   string
	Height        float32
}

type chatRow struct {
	Message     ChatMessage
	ShowAuthor  bool
	AuthorName  string
	ReadReceipt string
}

// ChatThread is a two-way conversation with grouped bubbles, reactions,
// read receipts, a typing indicator and a composer. Messages are a keyed For
// over a signal, so a send or reaction updates only what changed.
func ChatThread(p ChatThreadProps) ui.Element {
	messages := p.Messages
	if messages == nil {
		messages = ui.NewSignalFunc([]ChatMessage{}, nil)
	}
	typing := p.Typing
	if typing == nil {
		typing = func() []string { return nil }
	}
	names := make(map[string]string, len(p.Participants))
	for _, person := range p.Participants {
		names[person.ID] = person.Name
	}
	rows := ui.NewMemoFunc(func() []chatRow {
		all := messages.Get()
		out := make([]chatRow, 0, len(all))
		var lastAuthor string
		for _, m := range all {
			receipt := ""
			for id, read := range p.ReadBy {
				if read == m.ID && id != p.CurrentUserID {
					if name := names[id]; name != "" {
						receipt = name
					}
				}
			}
			out = append(out, chatRow{
				Message:     m,
				ShowAuthor:  m.AuthorID != lastAuthor,
				AuthorName:  names[m.AuthorID],
				ReadReceipt: receipt,
			})
			lastAuthor = m.AuthorID
		}
		return out
	}, nil)
	draft := ui.NewSignal("")
	nextID := 0
	send := func() {
		text := strings.TrimSpace(draft.Peek())
		if text == "" {
			return
		}
		nextID++
		m := ChatMessage{
			ID:        fmt.Sprintf("local-%d", nextID),
			AuthorID:  p.CurrentUserID,
			Text:      text,
			CreatedAt: time.Now().Format("15:04"),
			Status:    "sent",
		}
		messages.Update(func(all []ChatMessage) []ChatMessage { return append(all, m) })
		draft.Set("")
		if p.OnSend != nil {
			p.OnSend(m)
		}
	}
	toggleReaction := func(id, emoji string) {
		messages.Update(func(all []ChatMessage) []ChatMessage {
			out := append([]ChatMessage(nil), all...)
			for i := range out {
				if out[i].ID != id {
					continue
				}
				found := false
				for j := range out[i].Reactions {
					if out[i].Reactions[j].Emoji != emoji {
						continue
					}
					found = true
					r := &out[i].Reactions[j]
					if r.Mine {
						r.Mine = false
						r.Count--
					} else {
						r.Mine = true
						r.Count++
					}
				}
				if !found {
					out[i].Reactions = append(out[i].Reactions, ChatReaction{Emoji: emoji, Count: 1, Mine: true})
				}
				break
			}
			return out
		})
		if p.OnReact != nil {
			p.OnReact(id, emoji)
		}
	}
	state := ui.NewScrollState()
	ui.Watch(func() int { return len(messages.Get()) }, func(_, _ int) {
		state.ScrollTo(state.MaxY(), 0)
	})
	root := ui.Column().Label("Conversation").Style(s.Of(s.Gap(8)))
	root.Children(func() {
		log := ui.ScrollView().TrackScroll(state).Style(s.Of(s.Gap(8)))
		if p.Height > 0 {
			log.Style(s.Height(p.Height))
		}
		log.Children(func() {
			ui.For(rows, func(r chatRow) string { return r.Message.ID }, func(r chatRow) {
				mine := r.Message.AuthorID == p.CurrentUserID
				ui.Column().Style(s.Of(
					s.Gap(2), s.MaxWidth(340),
					s.Justify(func() s.Alignment {
						if mine {
							return s.End
						}
						return s.Start
					}),
				)).Children(func() {
					if r.ShowAuthor && r.AuthorName != "" {
						ui.Text(r.AuthorName).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
					}
					ui.Box().Style(s.Of(
						s.Padding(8, 12), s.Radius(12),
						s.Background(func() s.Color {
							if mine {
								return s.Palette.Accent
							}
							return s.Palette.SurfaceHover
						}),
						s.TextColor(func() s.Color {
							if mine {
								return s.Palette.AccentText
							}
							return s.Palette.Text
						}),
					)).Children(func() {
						ui.Text(r.Message.Text).Style(s.Wrap(true))
					})
					ui.Row().Style(s.Of(s.Gap(4), s.Align(s.Center))).Children(func() {
						ui.For(r.Message.Reactions, func(rc ChatReaction) string { return rc.Emoji }, func(rc ChatReaction) {
							myarc.GhostButton(fmt.Sprintf("%s %d", rc.Emoji, rc.Count), myarc.ButtonProps{
								Size:    myarc.SizeSM,
								OnClick: func() { toggleReaction(r.Message.ID, rc.Emoji) },
							})
						})
						myarc.GhostButton("+1", myarc.ButtonProps{
							Size:    myarc.SizeSM,
							OnClick: func() { toggleReaction(r.Message.ID, "👍") },
						}).Label("Add reaction")
						if mine {
							ui.Text(func() string {
								if r.ReadReceipt != "" {
									return "Read by " + r.ReadReceipt
								}
								return r.Message.Status
							}).Style(myarc.MutedStyle, s.FontSize(10))
						}
					})
				})
			})
		})
		ui.Show(func() bool { return len(typing()) > 0 }, func() {
			ui.Text(func() string {
				who := make([]string, 0, len(typing()))
				for _, id := range typing() {
					if id != p.CurrentUserID {
						who = append(who, names[id])
					}
				}
				return strings.Join(who, ", ") + " is typing…"
			}).Style(myarc.MutedStyle, s.FontSize(11))
		})
		ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center))).Children(func() {
			placeholder := p.Placeholder
			if placeholder == "" {
				placeholder = "Message"
			}
			myarc.Input(draft, myarc.InputProps{Label: placeholder, Placeholder: placeholder, OnSubmit: send})
			myarc.Button("Send", myarc.ButtonProps{OnClick: send})
		})
	})
	return root
}

// CommentAuthor is a person in a CommentThread.
type CommentAuthor struct {
	ID     string
	Name   string
	Avatar *ui.Bitmap
}

// ThreadReaction records the users who gave one emoji to a comment.
type ThreadReaction struct {
	Emoji string
	Users []string
}

// ThreadComment is one node in a CommentThread's reply tree.
type ThreadComment struct {
	ID        string
	Author    CommentAuthor
	Body      string
	CreatedAt string
	Edited    bool
	Deleted   bool
	Reactions []ThreadReaction
	Replies   []ThreadComment
}

// CommentThreadProps configures a CommentThread. Comments and Resolved may
// be caller-owned signals; otherwise the thread keeps its own state.
type CommentThreadProps struct {
	Title       string
	Comments    *ui.Signal[[]ThreadComment]
	Resolved    *ui.Signal[bool]
	CurrentUser CommentAuthor
	OnChange    func([]ThreadComment)
	OnResolved  func(bool)
	Placeholder string
}

// CommentThread is a threaded review discussion. Replies, replies' collapse,
// inline edit, delete and reactions all live in signals; the tree is rendered
// with keyed For at every level.
func CommentThread(p CommentThreadProps) ui.Element {
	comments := p.Comments
	if comments == nil {
		comments = ui.NewSignalFunc([]ThreadComment{}, nil)
	}
	resolved := p.Resolved
	if resolved == nil {
		resolved = ui.NewSignal(false)
	}
	changed := func() {
		if p.OnChange != nil {
			p.OnChange(comments.Peek())
		}
	}
	update := func(id string, fn func(*ThreadComment)) {
		comments.Update(func(all []ThreadComment) []ThreadComment { return mapComment(all, id, fn) })
		changed()
	}
	addReply := func(parentID, text string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		reply := ThreadComment{
			ID:        fmt.Sprintf("c-%d", time.Now().UnixNano()),
			Author:    p.CurrentUser,
			Body:      text,
			CreatedAt: "now",
		}
		update(parentID, func(c *ThreadComment) { c.Replies = append(c.Replies, reply) })
	}
	var render func(c ThreadComment, depth int) ui.Element
	render = func(c ThreadComment, depth int) ui.Element {
		open := ui.NewSignal(true)
		replying := ui.NewSignal(false)
		editing := ui.NewSignal(false)
		editText := ui.NewSignal(c.Body)
		replyText := ui.NewSignal("")
		card := ui.Column().Style(s.Of(
			s.Gap(4), s.PaddingLeft(float32(depth)*14),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
		))
		card.Children(func() {
			ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center))).Children(func() {
				ui.Text(c.Author.Name).Style(s.FontSize(12), s.FontWeight(s.Semibold))
				ui.Text(c.CreatedAt).Style(myarc.MutedStyle, s.FontSize(11))
				if c.Edited {
					ui.Text("(edited)").Style(myarc.MutedStyle, s.FontSize(10))
				}
			})
			ui.Show(editing.Get, func() {
				area := myarc.Textarea(editText, myarc.InputProps{Placeholder: "Edit comment"})
				area.Style(s.MinHeight(56))
				ui.Row().Style(s.Gap(6)).Children(func() {
					myarc.Button("Save", myarc.ButtonProps{
						OnClick: func() {
							body := strings.TrimSpace(editText.Peek())
							if body == "" {
								return
							}
							update(c.ID, func(v *ThreadComment) { v.Body = body; v.Edited = true })
							editing.Set(false)
						},
					})
					myarc.GhostButton("Cancel", myarc.ButtonProps{OnClick: func() { editing.Set(false) }})
				})
			}, func() {
				body := c.Body
				if c.Deleted {
					body = "Deleted comment"
				}
				ui.Text(body).Style(s.Of(s.FontSize(13), s.When(func() bool { return c.Deleted }, s.TextColor(s.Palette.TextMuted))))
			})
			ui.Row().Style(s.Of(s.Gap(4), s.Wrap(true))).Children(func() {
				if c.Author.ID == p.CurrentUser.ID && !c.Deleted {
					myarc.GhostButton("Edit", myarc.ButtonProps{
						Size:    myarc.SizeSM,
						OnClick: func() { editText.Set(c.Body); editing.Set(true) },
					})
					myarc.GhostButton("Delete", myarc.ButtonProps{
						Size:    myarc.SizeSM,
						OnClick: func() { update(c.ID, func(v *ThreadComment) { v.Deleted = true; v.Body = "" }) },
					})
				}
				myarc.GhostButton("Reply", myarc.ButtonProps{
					Size:    myarc.SizeSM,
					OnClick: func() { replying.Set(!replying.Peek()) },
				})
				myarc.GhostButton("👍", myarc.ButtonProps{
					Size: myarc.SizeSM,
					OnClick: func() {
						update(c.ID, func(v *ThreadComment) { toggleUsers(v, "👍", p.CurrentUser.ID) })
					},
				}).Label("Add reaction")
				ui.For(c.Reactions, func(rc ThreadReaction) string { return rc.Emoji }, func(rc ThreadReaction) {
					ui.Text(fmt.Sprintf("%s %d", rc.Emoji, len(rc.Users))).Style(s.FontSize(11))
				})
			})
			ui.Show(replying.Get, func() {
				ui.Row().Style(s.Gap(6)).Children(func() {
					myarc.Input(replyText, myarc.InputProps{
						Label:       "Write a reply",
						Placeholder: "Reply",
						OnSubmit:    func() { addReply(c.ID, replyText.Peek()) },
					})
					myarc.Button("Send reply", myarc.ButtonProps{
						Size:    myarc.SizeSM,
						OnClick: func() { addReply(c.ID, replyText.Peek()) },
					})
				})
			})
			if len(c.Replies) > 0 {
				myarc.GhostButton(func() string {
					if open.Get() {
						return fmt.Sprintf("Hide %d replies", len(c.Replies))
					}
					return fmt.Sprintf("Show %d replies", len(c.Replies))
				}, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() { open.Set(!open.Peek()) }})
				ui.Show(open.Get, func() {
					ui.For(c.Replies, func(child ThreadComment) string { return child.ID }, func(child ThreadComment) {
						render(child, depth+1)
					})
				})
			}
		})
		return card
	}
	root := ui.Column().Label(p.Title).Style(s.Of(myarc.CardStyle, s.Gap(10)))
	root.Children(func() {
		ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(p.Title).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Show(func() bool { return resolved.Get() }, func() {
				ui.Text("Resolved").Style(s.Of(
					s.Padding(2, 8), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.14)),
					s.TextColor(s.Palette.Success), s.FontSize(11),
				))
			})
		})
		ui.Show(func() bool { return !resolved.Get() }, func() {
			ui.For(comments, func(c ThreadComment) string { return c.ID }, func(c ThreadComment) {
				render(c, 0)
			})
			draft := ui.NewSignal("")
			placeholder := p.Placeholder
			if placeholder == "" {
				placeholder = "Add a comment"
			}
			ui.Row().Style(s.Gap(6)).Children(func() {
				myarc.Input(draft, myarc.InputProps{Label: placeholder, Placeholder: placeholder, OnSubmit: func() {
					text := strings.TrimSpace(draft.Peek())
					if text == "" {
						return
					}
					comments.Update(func(all []ThreadComment) []ThreadComment {
						return append(all, ThreadComment{
							ID:        fmt.Sprintf("c-%d", time.Now().UnixNano()),
							Author:    p.CurrentUser,
							Body:      text,
							CreatedAt: "now",
						})
					})
					draft.Set("")
					changed()
				}})
				myarc.Button("Comment", myarc.ButtonProps{OnClick: func() {
					text := strings.TrimSpace(draft.Peek())
					if text == "" {
						return
					}
					comments.Update(func(all []ThreadComment) []ThreadComment {
						return append(all, ThreadComment{
							ID:        fmt.Sprintf("c-%d", time.Now().UnixNano()),
							Author:    p.CurrentUser,
							Body:      text,
							CreatedAt: "now",
						})
					})
					draft.Set("")
					changed()
				}})
			})
			myarc.GhostButton("Resolve", myarc.ButtonProps{
				OnClick: func() {
					resolved.Set(true)
					if p.OnResolved != nil {
						p.OnResolved(true)
					}
				},
			})
		}, func() {
			myarc.GhostButton("Reopen", myarc.ButtonProps{
				OnClick: func() {
					resolved.Set(false)
					if p.OnResolved != nil {
						p.OnResolved(false)
					}
				},
			})
		})
	})
	return root
}

func mapComment(tree []ThreadComment, id string, fn func(*ThreadComment)) []ThreadComment {
	out := make([]ThreadComment, len(tree))
	copy(out, tree)
	for i := range out {
		if out[i].ID == id {
			fn(&out[i])
			return out
		}
		if len(out[i].Replies) > 0 {
			out[i].Replies = mapComment(out[i].Replies, id, fn)
		}
	}
	return out
}

func toggleUsers(c *ThreadComment, emoji, user string) {
	for i := range c.Reactions {
		if c.Reactions[i].Emoji != emoji {
			continue
		}
		for j, u := range c.Reactions[i].Users {
			if u == user {
				c.Reactions[i].Users = append(c.Reactions[i].Users[:j], c.Reactions[i].Users[j+1:]...)
				return
			}
		}
		c.Reactions[i].Users = append(c.Reactions[i].Users, user)
		return
	}
	c.Reactions = append(c.Reactions, ThreadReaction{Emoji: emoji, Users: []string{user}})
}
