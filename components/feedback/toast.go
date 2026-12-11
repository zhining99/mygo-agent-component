package feedback

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// ToastProps describes a single transient confirmation.
type ToastProps struct {
	ID          string
	Description string
	// Variant maps Destructive to MyGo's error toast; other variants use
	// the theme's regular toast look.
	Variant  myarc.Variant
	Duration time.Duration
	Action   string
	OnAction func()
	OnClose  func()
}

// Toast shows one brief confirmation in the window's toast layer and
// returns its id, which can be passed to ui.Current().CloseToast.
//
// Arc's Toast is a locally controlled element; MyGo already has a toast
// layer with timing, hover/focus pauses, actions and announcements. This
// adapts the component to that primitive, so a confirmation is raised by
// calling Toast from a handler rather than by mounting an element.
func Toast(title string, p ToastProps) string {
	kind := ""
	if p.Variant == myarc.VariantDestructive {
		kind = "error"
	}
	return ui.Current().AddToast(ui.Toast{
		ID: p.ID, Title: title, Description: p.Description, Type: kind,
		Timeout: p.Duration, Action: p.Action, OnAction: p.OnAction, OnClose: p.OnClose,
	})
}

// ToastKind is the role of a queued toast.
type ToastKind uint8

const (
	ToastInfo ToastKind = iota
	ToastSuccess
	ToastWarning
	ToastError
	ToastLoading
)

// StackToast is one message in a ToastQueue.
type StackToast struct {
	ID          string
	Title       string
	Description string
	Kind        ToastKind
	Action      string
	OnAction    func()
	// Duration is the lifetime; zero uses five seconds and a negative
	// duration keeps the toast until dismissed.
	Duration time.Duration
}

// ToastQueue is the state behind ToastStack. Count follows the number of
// queued messages, including those tucked behind the visible ones, so it
// can be bound to a badge.
type ToastQueue struct {
	Items *ui.Signal[[]StackToast]
	Count *ui.Signal[int]

	limit  int
	next   int
	timers map[string]func()
}

// NewToastQueue makes an empty queue, keeping at most limit messages;
// limit <= 0 leaves them all.
func NewToastQueue(limit int) *ToastQueue {
	return &ToastQueue{
		Items:  ui.NewSignalFunc[[]StackToast](nil, sameToasts),
		Count:  ui.NewSignal(0),
		limit:  limit,
		timers: map[string]func(){},
	}
}

func sameToasts(a, b []StackToast) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.ID != y.ID || x.Title != y.Title || x.Description != y.Description ||
			x.Kind != y.Kind || x.Action != y.Action {
			return false
		}
	}
	return true
}

// Put shows t, replacing a toast with the same id in place, and returns
// its id. Call it from a handler or a view with a current MyGo context:
// timers belong to that window.
func (q *ToastQueue) Put(t StackToast) string {
	if t.ID == "" {
		q.next++
		t.ID = fmt.Sprintf("toast-%d", q.next)
	}
	list := append([]StackToast(nil), q.Items.Peek()...)
	at := -1
	for i := range list {
		if list[i].ID == t.ID {
			at = i
			break
		}
	}
	if at >= 0 {
		q.stopTimer(list[at].ID)
		list[at] = t
	} else {
		list = append(list, t)
	}
	if q.limit > 0 && len(list) > q.limit {
		for _, gone := range list[:len(list)-q.limit] {
			q.stopTimer(gone.ID)
		}
		list = append([]StackToast(nil), list[len(list)-q.limit:]...)
	}
	q.Items.Set(list)
	q.Count.Set(len(list))
	q.schedule(t)
	return t.ID
}

// Update replaces the toast of id, keeping its place in the queue.
func (q *ToastQueue) Update(id string, t StackToast) {
	t.ID = id
	q.Put(t)
}

// Dismiss removes one toast, or all when id is empty.
func (q *ToastQueue) Dismiss(id string) {
	list := q.Items.Peek()
	kept := make([]StackToast, 0, len(list))
	for _, t := range list {
		if id == "" || t.ID == id {
			q.stopTimer(t.ID)
			continue
		}
		kept = append(kept, t)
	}
	q.Items.Set(kept)
	q.Count.Set(len(kept))
}

func (q *ToastQueue) stopTimer(id string) {
	if cancel, ok := q.timers[id]; ok {
		cancel()
		delete(q.timers, id)
	}
}

func (q *ToastQueue) schedule(t StackToast) {
	if t.Duration < 0 {
		return
	}
	d := t.Duration
	if d == 0 {
		d = 5 * time.Second
	}
	q.stopTimer(t.ID)
	q.timers[t.ID] = ui.Current().After(d, func() { q.Dismiss(t.ID) })
}

// ToastStackPosition is the window edge the stack rests against.
type ToastStackPosition uint8

const (
	ToastBottomRight ToastStackPosition = iota
	ToastBottomCenter
	ToastBottomLeft
	ToastTopRight
	ToastTopCenter
	ToastTopLeft
)

// ToastStackProps positions an Arc-style stack of short results.
type ToastStackProps struct {
	Label    string
	Position ToastStackPosition
	Width    float32
	// Visible is how many of the newest messages show; the rest stay in
	// the queue and count towards ToastQueue.Count.
	Visible int
}

// ToastStack renders q as a stack above the window's content. Arc's stack
// is an app-wide queue with types and actions; here the queue is a pair of
// signals and the viewport is a MyGo Overlay. MyGo's own toast layer is
// still used by Toast for one-off confirmations.
func ToastStack(q *ToastQueue, p ToastStackProps) ui.Element {
	shown := p.Visible
	if shown <= 0 {
		shown = 3
	}
	width := p.Width
	if width <= 0 {
		width = 340
	}
	label := p.Label
	if label == "" {
		label = "Notifications"
	}
	root := ui.Box()
	root.Children(func() {
		ui.Show(func() bool { return q.Count.Get() > 0 }, func() {
			ui.Overlay(func() {
				column := ui.Column().Role(ui.RoleRegion).Label(label).Style(s.Of(
					s.Position(s.Absolute), stackPosition(p.Position), s.Width(width),
					s.Gap(10), s.Align(s.End),
				))
				column.Children(func() {
					ui.For(func() []StackToast {
						list := q.Items.Get()
						return list[max(0, len(list)-shown):]
					}, func(t StackToast) string { return t.ID }, func(t StackToast) {
						toastRow(q, t)
					})
				})
			})
		})
	})
	return root
}

func stackPosition(p ToastStackPosition) s.Attr {
	vertical := s.Bottom(18)
	switch p {
	case ToastTopRight, ToastTopCenter, ToastTopLeft:
		vertical = s.Top(18)
	}
	var horizontal s.Attr
	switch p {
	case ToastBottomLeft, ToastTopLeft:
		horizontal = s.Left(18)
	case ToastBottomCenter, ToastTopCenter:
		horizontal = s.MarginX(s.AutoMargin)
	default:
		horizontal = s.Right(18)
	}
	return s.Of(vertical, horizontal)
}

func toastRow(q *ToastQueue, t StackToast) {
	row := ui.Row().Role(ui.RoleStatus).Label(t.Title).Style(s.Of(
		s.Padding(10, 12), s.Radius(myarc.CornerRadius(myarc.SizeMD)), s.Gap(10),
		s.Align(s.Start), s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, 0.2)}),
	))
	row.Children(func() {
		ui.Box().Style(s.Of(
			s.Width(3), s.MinHeight(18), s.Align(s.Stretch), s.Radius(999),
			s.Background(toastKindColor(t.Kind)),
		))
		ui.Column().Style(s.Of(s.Grow(1), s.Gap(2))).Children(func() {
			ui.Text(t.Title).Style(s.FontWeight(s.Semibold))
			if t.Description != "" {
				ui.Text(t.Description).Style(s.Opacity(0.78), s.FontSize(12))
			}
		})
		if t.Action != "" {
			myarc.Button(t.Action, myarc.ButtonProps{
				Variant: myarc.VariantSecondary,
				Size:    myarc.SizeSM,
				OnClick: func() {
					if t.OnAction != nil {
						t.OnAction()
					}
					q.Dismiss(t.ID)
				},
			})
		}
		myarc.IconButton("Dismiss notification", func() { ui.Text("×") }, myarc.ButtonProps{
			Variant: myarc.VariantGhost,
			OnClick: func() { q.Dismiss(t.ID) },
		})
	})
}

func toastKindColor(k ToastKind) s.Color {
	switch k {
	case ToastSuccess:
		return s.Palette.Success
	case ToastWarning:
		return s.Palette.Warning
	case ToastError:
		return s.Palette.Danger
	case ToastLoading:
		return s.Palette.TextMuted
	default:
		return s.Palette.Accent
	}
}
