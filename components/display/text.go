package display

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type textPart struct {
	I    int
	Text string
}

// TextRevealProps configures a TextReveal. Delay is waited before the first
// word; each following word starts a short stagger later.
type TextRevealProps struct {
	Text  string
	Delay time.Duration
	Size  float32
}

// TextReveal brings a short headline in word by word on mount. Arc does this
// in CSS; MyGo has no CSS keyframes, so a cursor signal drives Show branches
// and each word keeps its native Enter transition.
func TextReveal(p TextRevealProps) ui.Element {
	words := strings.Fields(p.Text)
	parts := make([]textPart, len(words))
	for i, w := range words {
		parts[i] = textPart{I: i, Text: w}
	}
	cursor := ui.NewSignal(0)
	var cancel []func()
	ui.OnCleanup(func() {
		for _, stop := range cancel {
			stop()
		}
	})
	if c := ui.Current(); c != nil {
		for i := range words {
			at := p.Delay + time.Duration(i)*70*time.Millisecond
			stop := c.After(at, func() { cursor.Set(i + 1) })
			if stop != nil {
				cancel = append(cancel, stop)
			}
		}
	}
	size := p.Size
	if size <= 0 {
		size = 24
	}
	trans := &ui.Transition{
		Animation: ui.Animation{Duration: myarcDurationSlow},
		Opacity:   true,
		Pose:      true,
	}
	root := ui.Row().Label(p.Text).Style(s.Of(
		s.Wrap(true), s.Gap(7), s.FontSize(size), s.FontWeight(s.Semibold),
	))
	root.Children(func() {
		ui.For(parts, func(v textPart) int { return v.I }, func(v textPart) {
			ui.Show(func() bool { return cursor.Get() > v.I }, func() {
				ui.Text(v.Text).Style(s.Of(
					ui.Animate(trans), s.Enter(s.Opacity(0), s.Y(8)),
				))
			})
		})
	})
	return root
}

// myarcDurationSlow keeps the local transitions on the shared Arc pace
// without importing the root package just for a duration.
const myarcDurationSlow = 320 * time.Millisecond

// InViewVariant is the way an InViewTitle reveals itself.
type InViewVariant uint8

const (
	// InViewBlur clears a soft blur as the title rises in.
	InViewBlur InViewVariant = iota
	// InViewWord lifts each word out of place.
	InViewWord
	// InViewLine lifts each explicit line out of place.
	InViewLine
	// InViewTracking opens the letter spacing.
	InViewTracking
	// InViewWipe uncovers the title from the left.
	InViewWipe
)

// InViewTitleProps configures an InViewTitle. Replay makes the title hide
// again when it leaves the viewport; the default reveals it once.
type InViewTitleProps struct {
	Text    string
	Lines   []string
	Size    float32
	Variant InViewVariant
	Replay  bool
}

// InViewTitle is a section heading that arrives when scrolled into view.
// Element.InView is MyGo's native intersection observer; a signal latches
// the reveal and style bindings animate it without rebuilding the heading.
func InViewTitle(p InViewTitleProps) ui.Element {
	raw := p.Lines
	if p.Variant != InViewLine || len(raw) == 0 {
		raw = strings.Fields(p.Text)
	}
	parts := make([]textPart, len(raw))
	for i, line := range raw {
		parts[i] = textPart{I: i, Text: line}
	}
	shown := ui.NewSignal(false)
	trans := &ui.Transition{
		Animation: ui.Animation{Duration: 380 * time.Millisecond},
		Opacity:   true,
		Pose:      true,
	}
	title := ui.Column().Label(p.Text).Style(s.Of(
		s.Gap(4), s.FontSize(titleSize(p.Size)), s.FontWeight(s.Semibold),
		s.Align(s.Start), ui.Animate(trans),
	))
	title.Children(func() {
		ui.For(parts, func(v textPart) int { return v.I }, func(v textPart) {
			style := []s.Attr{
				s.Opacity(func() float32 {
					if shown.Get() {
						return 1
					}
					return 0
				}),
			}
			switch p.Variant {
			case InViewWord, InViewLine:
				style = append(style, s.Y(func() float32 {
					if shown.Get() {
						return 0
					}
					return 12
				}))
			case InViewTracking:
				style = append(style, s.LetterSpacing(func() float32 {
					if shown.Get() {
						return 0
					}
					return 3
				}))
			case InViewWipe:
				style = append(style, s.ScaleX(func() float32 {
					if shown.Get() {
						return 1
					}
					return 0.2
				}), s.Origin(0, 0.5))
			default:
				style = append(style, s.Y(func() float32 {
					if shown.Get() {
						return 0
					}
					return 8
				}), s.Blur(func() float32 {
					if shown.Get() {
						return 0
					}
					return 5
				}))
			}
			ui.Text(v.Text).Style(s.Of(style...))
		})
	})
	inView := title.InView(ui.InViewOptions{Amount: 0.45})
	ui.Watch(inView.Get, func(in bool, _ bool) {
		if !p.Replay && !in {
			return
		}
		shown.Set(in)
	})
	return title
}

func titleSize(size float32) float32 {
	if size <= 0 {
		return 22
	}
	return size
}

type morphGlyph struct {
	Rune rune
	Seq  int
}

// TextMorph morphs a short label into its next value. MyGo's ContentTransition
// morphs text as a whole; to share letters the label is a keyed For of glyphs,
// so a glyph that survives a change keeps its key and glides to its new slot.
func TextMorph(value func() string) ui.Element {
	glyphs := ui.NewMemoFunc(func() []morphGlyph {
		counts := make(map[rune]int)
		var out []morphGlyph
		for _, r := range value() {
			n := counts[r]
			counts[r] = n + 1
			out = append(out, morphGlyph{Rune: r, Seq: n})
		}
		return out
	}, nil)
	trans := &ui.Transition{
		Animation: ui.Animation{Duration: 240 * time.Millisecond},
		Opacity:   true,
		Pose:      true,
		Position:  true,
	}
	root := ui.Row().Label(value).Style(s.Of(s.NoWrap(true), ui.Animate(trans)))
	root.Children(func() {
		ui.For(glyphs, func(g morphGlyph) morphGlyph { return g }, func(g morphGlyph) {
			ui.Text(string(g.Rune)).Style(s.Of(
				s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(4)),
			))
		})
	})
	return root
}

// TextShimmerProps configures a TextShimmer. Active and Text are bindings.
type TextShimmerProps struct {
	Text     func() string
	Active   func() bool
	Duration time.Duration
}

type shimmerWord struct {
	Text string
	Seq  int
}

// TextShimmer sweeps a calm highlight across a status line while work is
// ongoing. MyGo has no gradient text, so words take turns in the accent
// color along a looping timeline; stopping Active settles the label.
func TextShimmer(p TextShimmerProps) ui.Element {
	text := p.Text
	if text == nil {
		text = func() string { return "" }
	}
	active := p.Active
	if active == nil {
		active = func() bool { return true }
	}
	duration := p.Duration
	if duration <= 0 {
		duration = 1800 * time.Millisecond
	}
	tl := ui.NewTimeline(ui.TimelineOptions{Repeat: ui.RepeatForever, NonMotion: true, Paused: true})
	sweep := tl.Tween(ui.Tween{From: 0, To: 100, Duration: duration, Ease: ui.Linear})
	ui.Watch(func() bool { return active() }, func(on bool, _ bool) {
		if on {
			tl.Play()
		} else {
			tl.Pause()
		}
	})
	words := ui.NewMemoFunc(func() []shimmerWord {
		counts := make(map[string]int)
		var out []shimmerWord
		for _, w := range strings.Fields(text()) {
			n := counts[w]
			counts[w] = n + 1
			out = append(out, shimmerWord{Text: w, Seq: n})
		}
		return out
	}, nil)
	root := ui.Row().Style(s.Of(s.Gap(5), s.Wrap(true))).Busy(func() bool { return active() })
	root.Children(func() {
		ui.For(words, func(w shimmerWord) string { return fmt.Sprintf("%s#%d", w.Text, w.Seq) }, func(w shimmerWord) {
			ui.Text(w.Text).Style(s.TextColor(func() s.Color {
				if !active() {
					return s.Palette.Text
				}
				n := len(words.Peek())
				if n == 0 {
					return s.Palette.Text
				}
				slot := int(sweep.Get() / 100 * float32(n))
				if slot == w.Seq || slot == indexOf(words.Peek(), w) {
					return s.Palette.Accent
				}
				return s.Palette.TextMuted
			}))
		})
	})
	return root
}

func indexOf(words []shimmerWord, want shimmerWord) int {
	for i, w := range words {
		if w == want {
			return i
		}
	}
	return -1
}

type slotGlyph struct {
	Ch  rune
	Key int
	Pos int
}

// SlotTextProps configures a SlotText. Value is a binding; Numeric aligns
// reels from the right so added digits do not move the ones on the right.
type SlotTextProps struct {
	Value   func() string
	Numeric bool
}

// SlotText is a short value whose characters arrive as reels. MyGo rolls
// changing digits with ContentTransition; making each character its own
// keyed Text gives the staggered, slot-machine layout.
func SlotText(p SlotTextProps) ui.Element {
	value := p.Value
	if value == nil {
		value = func() string { return "" }
	}
	glyphs := ui.NewMemoFunc(func() []slotGlyph {
		chars := []rune(value())
		out := make([]slotGlyph, 0, len(chars))
		for i, r := range chars {
			key := i
			if p.Numeric {
				key = -(len(chars) - i)
			}
			out = append(out, slotGlyph{Ch: r, Key: key, Pos: i})
		}
		return out
	}, nil)
	trans := &ui.Transition{
		Animation: ui.Animation{Duration: 280 * time.Millisecond},
		Opacity:   true,
		Pose:      true,
		Position:  true,
	}
	root := ui.Row().Label(value).Style(s.Of(s.Align(s.Center), ui.Animate(trans)))
	root.Children(func() {
		ui.For(glyphs, func(g slotGlyph) int { return g.Key }, func(g slotGlyph) {
			ui.Text(string(g.Ch)).Style(s.Of(
				s.MinWidth(9), s.Align(s.Center),
				s.Enter(s.Y(-10), s.Opacity(0)), s.Exit(s.Y(10), s.Opacity(0)),
			)).ContentTransition(ui.ContentTransition{Numeric: p.Numeric, Morph: !p.Numeric})
		})
	})
	return root
}
