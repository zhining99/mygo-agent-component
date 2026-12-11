// Package display implements Arc's data, activity and text-effect components
// with MyGo 1.0's retained UI. Views run once; changing values are read in
// bindings, never in a view body.
package display

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// Member is one person in an AvatarGroup. Names are the stable keys of the
// group, matching Arc's use of names as keys.
type Member struct {
	Name   string
	Image  *ui.Bitmap
	Online bool
}

// AvatarGroupProps configures an AvatarGroup. Members is a binding: pass a
// signal's Get, or a closure returning the current team.
type AvatarGroupProps struct {
	Members func() []Member
	Max     int
	Size    myarc.Size
	Label   string
}

// AvatarGroup is an overlapping stack of avatars with a +N overflow chip.
// MyGo has no avatar-stack widget, so the group is a For of native avatars
// inside a clipped row; the overflow is a labelled chip.
func AvatarGroup(p AvatarGroupProps) ui.Element {
	max := p.Max
	if max <= 0 {
		max = 4
	}
	shown := ui.NewMemoFunc(func() []Member {
		all := p.Members()
		if len(all) > max {
			all = all[:max]
		}
		return all
	}, nil)
	overflow := ui.NewMemo(func() int {
		n := len(p.Members()) - max
		if n < 0 {
			return 0
		}
		return n
	})
	side := avatarSide(p.Size)
	row := ui.Row().Label(p.Label).Style(s.Of(
		s.Gap(-8), s.Align(s.Center), s.NoWrap(true),
	))
	row.Children(func() {
		ui.For(shown, func(m Member) string { return m.Name }, func(m Member) {
			ui.Box().Style(s.Of(
				s.Width(side+4), s.Height(side+4), s.Radius(999),
				s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center),
			)).Children(func() {
				myarc.Avatar(m.Name, m.Image).Style(s.Of(s.Width(side), s.Height(side)))
				ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Right(0), s.Bottom(0),
					s.Width(8), s.Height(8), s.Radius(999),
					s.Background(func() s.Color {
						if m.Online {
							return s.Palette.Success
						}
						return s.Palette.BorderStrong
					}),
				))
			})
		})
		ui.Show(func() bool { return overflow.Get() > 0 }, func() {
			ui.Box().Label(func() string { return fmt.Sprintf("%d more %s", overflow.Get(), p.Label) }).
				Style(s.Of(
					s.Width(side), s.Height(side), s.Radius(999),
					s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Align(s.Center), s.Justify(s.Center),
				)).Children(func() {
				ui.Textf("+%d", overflow).Style(s.FontSize(11), s.FontWeight(s.Semibold))
			})
		})
	})
	return row
}

func avatarSide(size myarc.Size) float32 {
	switch size {
	case myarc.SizeSM:
		return 26
	case myarc.SizeLG:
		return 44
	default:
		return 34
	}
}

// MetricCardProps configures a MetricCard. Value is a binding; pass value.Get
// to follow a signal.
type MetricCardProps struct {
	Label   string
	Value   func() float64
	Suffix  string
	Context string
	Change  string
}

// MetricCard is a compact summary of a number. MyGo rolls changing digits
// with ContentTransition's Numeric mode, which is the native odometer.
func MetricCard(p MetricCardProps) ui.Element {
	card := ui.Column().Style(s.Of(
		myarc.CardStyle, s.Gap(6), s.MinWidth(160),
	))
	card.Children(func() {
		tone := s.Palette.TextMuted
		if strings.HasPrefix(p.Change, "-") {
			tone = s.Palette.Danger
		} else if strings.HasPrefix(p.Change, "+") {
			tone = s.Palette.Success
		}
		ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center))).Children(func() {
			ui.Text(p.Label).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			if p.Change != "" {
				ui.Text(p.Change).Style(s.Of(
					s.FontSize(11), s.FontWeight(s.Semibold),
					s.TextColor(tone), s.Padding(2, 6), s.Radius(999),
					s.Background(tone.Alpha(0.12)),
				))
			}
		})
		ui.Text(func() string { return formatMetric(p.Value(), p.Suffix) }).
			Style(s.FontSize(28), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		ui.Text(p.Context).Style(myarc.MutedStyle, s.FontSize(12))
	})
	return card
}

func formatMetric(v float64, suffix string) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d%s", int64(v), suffix)
	}
	return fmt.Sprintf("%.1f%s", v, suffix)
}

// PaginationProps configures Pagination. Page is a 1-based signal owned by
// the caller; Pagination writes the requested page back to it.
type PaginationProps struct {
	Page      *ui.Signal[int]
	PageCount int
	Label     string
}

// Pagination is a bounded five-page window with previous and next actions.
// MyGo buttons carry the keyboard and assistive behaviour, while the window
// is a keyed For over memoised page numbers.
func Pagination(p PaginationProps) ui.Element {
	label := p.Label
	if label == "" {
		label = "Pagination"
	}
	pages := ui.NewMemoFunc(func() []int {
		cur := clampInt(p.Page.Get(), 1, p.PageCount)
		start := cur - 2
		if start < 1 {
			start = 1
		}
		end := start + 4
		if end > p.PageCount {
			end = p.PageCount
			start = end - 4
			if start < 1 {
				start = 1
			}
		}
		out := make([]int, 0, end-start+1)
		for i := start; i <= end; i++ {
			out = append(out, i)
		}
		return out
	}, nil)
	row := ui.Row().Label(label).Style(s.Of(s.Gap(4), s.Align(s.Center), s.Wrap(true)))
	row.Children(func() {
		ui.Show(func() bool { return p.PageCount > 0 }, func() {
			myarc.Button("Previous", myarc.ButtonProps{
				Variant: myarc.VariantSecondary,
				Size:    myarc.SizeSM,
				Disabled: func() bool {
					return p.Page.Get() <= 1
				},
				OnClick: func() { p.Page.Set(clampInt(p.Page.Peek()-1, 1, p.PageCount)) },
			}).Label("Previous page")
			ui.For(pages, func(i int) int { return i }, func(i int) {
				button := myarc.Button(fmt.Sprintf("%d", i), myarc.ButtonProps{
					Variant: myarc.VariantGhost,
					Size:    myarc.SizeSM,
					OnClick: func() { p.Page.Set(clampInt(i, 1, p.PageCount)) },
				})
				button.Label(fmt.Sprintf("Page %d", i)).Style(s.When(func() bool {
					return p.Page.Get() == i
				}, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
			})
			myarc.Button("Next", myarc.ButtonProps{
				Variant: myarc.VariantSecondary,
				Size:    myarc.SizeSM,
				Disabled: func() bool {
					return p.Page.Get() >= p.PageCount
				},
				OnClick: func() { p.Page.Set(clampInt(p.Page.Peek()+1, 1, p.PageCount)) },
			}).Label("Next page")
		})
	})
	return row
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// CodeBlockProps configures a CodeBlock. MaxLines collapses longer sources;
// zero shows every line.
type CodeBlockProps struct {
	Code     string
	Filename string
	Language string
	MaxLines int
}

// CodeBlock is a source viewer with line numbers, a copy action and an
// optional expand toggle. MyGo's clipboard and Text provide the native
// equivalents of Arc's copy button and scrollable <pre>.
func CodeBlock(p CodeBlockProps) ui.Element {
	lines := strings.Split(strings.ReplaceAll(p.Code, "\r\n", "\n"), "\n")
	type numberedLine struct {
		No   int
		Text string
	}
	items := make([]numberedLine, len(lines))
	for i, line := range lines {
		items[i] = numberedLine{No: i + 1, Text: line}
	}
	expanded := ui.NewSignal(false)
	copied := ui.NewSignal(false)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	copyCode := func() {
		if c := ui.Current(); c != nil {
			c.WriteClipboard(p.Code)
			if cancel != nil {
				cancel()
			}
			cancel = c.After(1400*time.Millisecond, func() { copied.Set(false) })
		}
		copied.Set(true)
	}
	filename := p.Filename
	if filename == "" {
		filename = "Source code"
	}
	language := p.Language
	if language == "" {
		language = "text"
	}
	block := ui.Column().Label(filename + " source code").Style(s.Of(
		myarc.CardStyle, s.Gap(0), s.Padding(0), s.MinWidth(240),
	))
	block.Children(func() {
		ui.Row().Style(s.Of(
			s.Padding(8, 12), s.Gap(8), s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		)).Children(func() {
			ui.Text(filename).Style(s.FontWeight(s.Semibold), s.FontSize(13))
			ui.Text(language).Style(myarc.MutedStyle, s.FontSize(11))
			ui.Spacer()
			myarc.Button(func() string {
				if copied.Get() {
					return "Copied"
				}
				return "Copy"
			}, myarc.ButtonProps{Variant: myarc.VariantGhost, Size: myarc.SizeSM, OnClick: copyCode})
		})
		scroller := ui.ScrollView().Style(s.Of(
			s.Padding(10, 12), s.MaxHeight(300), s.Font("monospace"), s.FontSize(12),
		))
		scroller.Children(func() {
			ui.For(items, func(l numberedLine) int { return l.No }, func(l numberedLine) {
				ui.Show(func() bool {
					return p.MaxLines <= 0 || l.No <= p.MaxLines || expanded.Get()
				}, func() {
					ui.Row().Style(s.Of(s.Gap(12), s.NoWrap(true))).Children(func() {
						ui.Text(fmt.Sprintf("%2d", l.No)).Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						ui.Text(l.Text).Style(s.TextColor(s.Palette.Text)).PreserveSpaces()
					})
				})
			})
		})
		if p.MaxLines > 0 && len(items) > p.MaxLines {
			myarc.GhostButton(func() string {
				if expanded.Get() {
					return "Show less"
				}
				return fmt.Sprintf("Show all %d lines", len(items))
			}, myarc.ButtonProps{OnClick: func() { expanded.Set(!expanded.Peek()) }})
		}
	})
	return block
}

// CompareOrientation is the direction an ImageCompare wipes across.
type CompareOrientation uint8

const (
	// CompareHorizontal reveals the after image from left to right.
	CompareHorizontal CompareOrientation = iota
	// CompareVertical reveals the after image from top to bottom.
	CompareVertical
)

// ImageCompareProps configures an ImageCompare. Position is an optional
// 0..100 signal; when absent the component owns one starting at 50.
type ImageCompareProps struct {
	Label       string
	Before      ui.ImageSource
	After       ui.ImageSource
	Width       float32
	Height      float32
	Orientation CompareOrientation
	Position    *ui.Signal[float64]
	OnChange    func(float64)
}

// ImageCompare is a before/after slider. MyGo has no split-image widget, so
// two Images are stacked in a ZStack: the before image lives in a clipped box
// whose size follows the divider signal. Scrub supplies drag, and the divider
// handles keys.
func ImageCompare(p ImageCompareProps) ui.Element {
	pos := p.Position
	if pos == nil {
		pos = ui.NewSignal(50.0)
	}
	width, height := p.Width, p.Height
	if width <= 0 {
		width = 320
	}
	if height <= 0 {
		height = 200
	}
	label := p.Label
	if label == "" {
		label = "Before and after"
	}
	vertical := p.Orientation == CompareVertical
	changed := func(next float64) {
		if next < 0 {
			next = 0
		}
		if next > 100 {
			next = 100
		}
		pos.Set(next)
		if p.OnChange != nil {
			p.OnChange(next)
		}
	}
	frame := ui.ZStack().Label(label).Style(s.Of(
		s.Width(width), s.Height(height), s.Radius(myarc.CornerRadius(myarc.SizeMD)),
		s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	))
	frame.Children(func() {
		ui.Image(func() ui.ImageSource { return p.After }).Fit(ui.FillBox).Style(s.Of(s.Width(width), s.Height(height)))
		beforeBox := ui.Box().Style(s.Of(
			s.Overflow(s.Clip),
			s.Width(func() float32 {
				if vertical {
					return width
				}
				return width * float32(pos.Get()) / 100
			}),
			s.Height(func() float32 {
				if vertical {
					return height * float32(pos.Get()) / 100
				}
				return height
			}),
		))
		beforeBox.Children(func() {
			ui.Image(func() ui.ImageSource { return p.Before }).Fit(ui.FillBox).Style(s.Of(s.Width(width), s.Height(height)))
		})
		ui.ZStack().Style(s.Of(s.Position(s.Absolute), s.Width(width), s.Height(height))).Children(func() {
			ui.Text("Before").Style(s.Of(
				s.Position(s.Absolute), s.Left(6), s.Top(6), s.Padding(2, 6),
				s.Radius(999), s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
				s.FontSize(11),
			))
			ui.Text("After").Style(s.Of(
				s.Position(s.Absolute), s.Right(6), s.Bottom(6), s.Padding(2, 6),
				s.Radius(999), s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
				s.FontSize(11),
			))
		})
		handle := ui.Box().Label(label + " divider").Focusable().Style(s.Of(
			s.Position(s.Absolute), s.Width(22), s.Height(22), s.Radius(999),
			s.Background(s.Palette.Surface), s.BorderWidth(2), s.BorderColor(s.Palette.Accent),
			s.Align(s.Center), s.Justify(s.Center), myarc.FocusRing,
			s.Left(func() float32 {
				if vertical {
					return width/2 - 11
				}
				return width*float32(pos.Get())/100 - 11
			}),
			s.Top(func() float32 {
				if vertical {
					return height*float32(pos.Get())/100 - 11
				}
				return height/2 - 11
			}),
		))
		handle.Children(func() { ui.Text("↔").Style(s.FontSize(11)) })
		handle.OnKey(func(e ui.KeyEvent) bool {
			step := 1.0
			if e.Mods&ui.Shift != 0 {
				step = 10
			}
			switch e.Key {
			case ui.KeyLeft, ui.KeyDown:
				changed(pos.Peek() - step)
			case ui.KeyRight, ui.KeyUp:
				changed(pos.Peek() + step)
			case ui.KeyHome:
				changed(0)
			case ui.KeyEnd:
				changed(100)
			default:
				return false
			}
			return true
		})
	})
	axis := s.Horizontal
	pixels := width / 100
	if vertical {
		axis = s.Vertical
		pixels = height / 100
	}
	frame.Scrub(pos, 0, 100, 1, ui.ScrubOptions{Axis: axis, Pixels: pixels, OnScrubEnd: func(_, to float64) {
		if p.OnChange != nil {
			p.OnChange(to)
		}
	}})
	return frame
}
