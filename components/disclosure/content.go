package disclosure

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// AccordionItem is one section of an Accordion. Open is the signal the
// section follows; Content is made only while the section is open.
type AccordionItem struct {
	Title    string
	Open     *ui.Signal[bool]
	Content  func()
	Disabled func() bool
}

// Accordion progressively reveals supporting information in place. It uses
// ui.AccordionBase, so Up, Down, Home and End move between the headers and
// each header keeps Enter, Space and its expanded state in accessibility.
func Accordion(items ...AccordionItem) ui.Element {
	acc := ui.AccordionBase()
	acc.Root.Style(s.Of(myarc.CardStyle, s.Padding(0), s.Gap(0), s.Overflow(s.Clip)))
	acc.Root.Children(func() {
		for i, item := range items {
			if i > 0 {
				ui.Box().Style(s.Of(s.Height(1), s.Background(s.Palette.Border)))
			}
			section := acc.Item(item.Open)
			section.Trigger.Label(item.Title).Style(s.Of(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(12, 16), s.Gap(8),
				s.Background(s.Transparent),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				myarc.FocusRing, myarc.DisabledStyle,
			)).Children(func() {
				ui.Text(item.Title).Style(s.Grow(1), s.FontWeight(s.Semibold))
				ui.Text("›").Style(s.Of(
					s.FontSize(18), s.NoShrink(true), s.TextColor(s.Palette.TextMuted),
					s.Rotate(0), s.When(item.Open, s.Rotate(90)),
				))
			})
			if item.Disabled != nil {
				section.Trigger.Disabled(item.Disabled)
			}
			section.Panel(func(panel ui.Element) {
				panel.Style(s.Of(s.Padding(0, 16, 14, 16), s.TextColor(s.Palette.TextMuted)))
				if item.Content != nil {
					item.Content()
				}
			})
		}
	})
	return acc.Root
}

// ExpandableCardProps describes a card that gives a dense summary more room
// when requested.
type ExpandableCardProps struct {
	Subtitle string
	Content  func()
	Disabled func() bool
}

// ExpandableCard is Arc's expandable card, adapted to ui.CollapsibleBase:
// the whole header is the disclosure trigger, so a click, Enter or Space
// toggles it and assistive technology sees its expanded state.
func ExpandableCard(title string, open *ui.Signal[bool], p ExpandableCardProps) ui.Element {
	card := ui.Column().Style(s.Of(myarc.CardStyle, s.Padding(0), s.Gap(0), s.Overflow(s.Clip)))
	card.Children(func() {
		disclosure := ui.CollapsibleBase(open)
		disclosure.Trigger.Label(title).Style(s.Of(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(14, 18), s.Gap(10),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			myarc.FocusRing, myarc.DisabledStyle,
		)).Children(func() {
			ui.Column().Style(s.Of(s.Grow(1), s.Gap(2))).Children(func() {
				ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				if p.Subtitle != "" {
					ui.Text(p.Subtitle).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
				}
			})
			ui.Text("›").Style(s.Of(
				s.FontSize(18), s.NoShrink(true), s.TextColor(s.Palette.TextMuted),
				s.Rotate(0), s.When(open, s.Rotate(90)),
			))
		})
		if p.Disabled != nil {
			disclosure.Trigger.Disabled(p.Disabled)
		}
		disclosure.Panel(func(panel ui.Element) {
			panel.Style(s.Of(
				s.Padding(0, 18, 16, 18),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
			))
			if p.Content != nil {
				p.Content()
			}
		})
	})
	return card
}

// ExpandableTextProps describes clamped text and its toggle.
type ExpandableTextProps struct {
	MaxLines  int
	Expanded  *ui.Signal[bool]
	MoreLabel string
	LessLabel string
	MaxWidth  float32
}

// ExpandableText is Arc's Read more text, adapted to MyGo's MaxLines and
// Truncated readers: the toggle only appears when the text is actually cut,
// and the label and the clamp both follow the expanded signal. The toggle
// is a normal button, so it keeps focus and keyboard activation.
func ExpandableText(text string, p ExpandableTextProps) ui.Element {
	expanded := p.Expanded
	if expanded == nil {
		expanded = ui.NewSignal(false)
	}
	maxLines := p.MaxLines
	if maxLines <= 0 {
		maxLines = 3
	}
	more, less := p.MoreLabel, p.LessLabel
	if more == "" {
		more = "Read more"
	}
	if less == "" {
		less = "Show less"
	}
	wrap := s.Of(s.Align(s.Start), s.Gap(4))
	if p.MaxWidth > 0 {
		wrap = s.Of(wrap, s.MaxWidth(p.MaxWidth))
	}
	el := ui.Column().Style(wrap)
	el.Children(func() {
		body := ui.Text(text).Style(s.Of(
			s.LineHeight(1.45),
			s.MaxLines(func() int {
				if expanded.Get() {
					return 0
				}
				return maxLines
			}),
		))
		cut := body.Truncated()
		overflow := ui.NewSignal(false)
		ui.Watch(cut.Get, func(now, _ bool) {
			if now {
				overflow.Set(true)
			}
		})
		ui.Show(overflow.Get, func() {
			label := func() string {
				if expanded.Get() {
					return less
				}
				return more
			}
			myarc.Button(label, myarc.ButtonProps{
				Variant: myarc.VariantLink,
				Size:    myarc.SizeSM,
				OnClick: func() { expanded.Set(!expanded.Peek()) },
			})
		})
	})
	return el
}
