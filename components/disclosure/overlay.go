// Package disclosure implements Arc's disclosure, navigation and overlay
// items with MyGo's native retained widgets. Overlay items are presented by
// calling them from a view; like MyGo's own dialogs and popovers they keep
// the focus, the keyboard and assistive technology while they show.
package disclosure

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// DrawerSide is the edge a drawer enters from. Start and End follow the
// window's direction; Top and Bottom are physical.
type DrawerSide uint8

const (
	DrawerStart DrawerSide = iota
	DrawerEnd
	DrawerTop
	DrawerBottom
)

// DrawerProps describes a temporary side surface for focused work.
type DrawerProps struct {
	Side    DrawerSide
	Extent  float32 // width for Start/End, height for Top/Bottom; 320 by default
	Title   string
	Body    func()
	Actions func()
}

// Drawer is Arc's drawer, adapted to ui.DialogBase: the dialog backdrop is
// aligned to the chosen edge and the panel fills that edge, so the drawer
// keeps DialogBase's focus trap, Escape, outside click and focus return.
func Drawer(open *ui.Signal[bool], p DrawerProps) {
	extent := p.Extent
	if extent <= 0 {
		extent = 320
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Of(
			s.Background(s.RGBA(0, 0, 0, 0.42)),
			ui.Animate(myarc.PanelTransition()),
		))
		look := s.Of(
			myarc.CardStyle,
			s.Padding(0), s.Radius(0), s.Overflow(s.Clip),
			ui.Animate(myarc.PanelTransition()),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		)
		switch p.Side {
		case DrawerEnd:
			backdrop.Style(s.Align(s.End))
			panel.Style(look, s.Width(extent), s.Height(s.Fill))
		case DrawerTop, DrawerBottom:
			if p.Side == DrawerBottom {
				backdrop.Style(s.Justify(s.End))
			} else {
				backdrop.Style(s.Justify(s.Start))
			}
			panel.Style(look, s.Width(s.Fill), s.MaxWidth(560), s.Height(extent))
		default:
			backdrop.Style(s.Align(s.Start))
			panel.Style(look, s.Width(extent), s.Height(s.Fill))
		}
		panel.Children(func() {
			ui.Row().Style(s.Of(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(14, 18))).Children(func() {
				if p.Title != "" {
					ui.Text(p.Title).Style(s.FontSize(16), s.FontWeight(s.Semibold))
				} else {
					ui.Spacer()
				}
				closeButton(open)
			})
			ui.Box().Style(s.Of(s.Height(1), s.Background(s.Palette.Border)))
			ui.Column().Style(s.Of(s.Padding(16, 18), s.Gap(10))).Children(func() {
				if p.Body != nil {
					p.Body()
				}
				if p.Actions != nil {
					ui.Row().Style(s.Of(s.Justify(s.End), s.Gap(8))).Children(p.Actions)
				}
			})
		})
	})
}

// DialogProps describes a focused decision surface.
type DialogProps struct {
	Title       string
	Description string
	Width       float32
	Content     func()
	Actions     func()
}

// Dialog is Arc's dialog, built on ui.DialogBase so Escape, the focus trap,
// the outside press and the return of focus behave as MyGo's dialogs do.
func Dialog(open *ui.Signal[bool], p DialogProps) {
	width := p.Width
	if width <= 0 {
		width = 440
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Of(
			s.Background(s.RGBA(0, 0, 0, 0.45)),
			ui.Animate(myarc.PanelTransition()),
		))
		panel.Style(s.Of(
			myarc.CardStyle,
			s.Width(width), s.MaxWidth(s.Fill), s.Padding(0), s.Overflow(s.Clip),
			ui.Animate(myarc.PanelTransition()),
			s.Enter(s.Opacity(0), s.Scale(0.97)), s.Exit(s.Opacity(0), s.Scale(0.97)),
		))
		panel.Children(func() {
			ui.Row().Style(s.Of(s.Align(s.Start), s.Justify(s.SpaceBetween), s.Padding(18, 20, 8, 20))).Children(func() {
				ui.Column().Style(s.Of(s.Grow(1), s.Gap(4))).Children(func() {
					if p.Title != "" {
						ui.Text(p.Title).Style(s.FontSize(17), s.FontWeight(s.Semibold))
					}
					if p.Description != "" {
						ui.Text(p.Description).Style(s.Of(myarc.MutedStyle, s.FontSize(13)))
					}
				})
				closeButton(open)
			})
			if p.Content != nil {
				ui.Column().Style(s.Of(s.Padding(8, 20), s.Gap(8))).Children(p.Content)
			}
			if p.Actions != nil {
				ui.Row().Style(s.Of(s.Justify(s.End), s.Gap(8), s.Padding(12, 20, 18, 20))).Children(p.Actions)
			}
		})
	})
}

// BottomSheetProps describes a sheet that rests at a peek height and can be
// expanded. Expanded is optional; a sheet without one keeps its own state.
type BottomSheetProps struct {
	Title      string
	PeekHeight float32
	Expanded   *ui.Signal[bool]
	Content    func()
}

// BottomSheet is Arc's bottom sheet, adapted to ui.DialogBase: the backdrop
// justifies its panel to the bottom, the handle is a real button so the
// sheet can be expanded with Enter or Space, and Escape closes it.
func BottomSheet(open *ui.Signal[bool], p BottomSheetProps) {
	expanded := p.Expanded
	if expanded == nil {
		expanded = ui.NewSignal(false)
	}
	peek := p.PeekHeight
	if peek <= 0 {
		peek = 240
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Of(
			s.Justify(s.End),
			s.Background(s.RGBA(0, 0, 0, 0.42)),
			ui.Animate(myarc.PanelTransition()),
		))
		panel.Style(s.Of(
			myarc.CardStyle,
			s.Radius(18, 18, 0, 0),
			s.Width(s.Fill), s.MaxWidth(560), s.MaxHeight(s.Fill),
			s.Height(func() float32 {
				if expanded.Get() {
					return 640
				}
				return peek
			}),
			s.Padding(0), s.Overflow(s.Clip),
			ui.Animate(myarc.PanelTransition()),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		))
		panel.Children(func() {
			ui.Column().Style(s.Of(s.Align(s.Center), s.Padding(8, 0, 4, 0))).Children(func() {
				myarc.IconButton(func() string {
					if expanded.Get() {
						return "Collapse sheet"
					}
					return "Expand sheet"
				}, func() {
					ui.Box().Style(s.Of(s.Width(36), s.Height(4), s.Radius(999), s.Background(s.Palette.BorderStrong)))
				}, myarc.ButtonProps{
					Variant: myarc.VariantGhost,
					OnClick: func() { expanded.Set(!expanded.Peek()) },
				})
			})
			ui.Row().Style(s.Of(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(4, 20, 10, 20))).Children(func() {
				if p.Title != "" {
					ui.Text(p.Title).Style(s.FontSize(16), s.FontWeight(s.Semibold))
				} else {
					ui.Spacer()
				}
				closeButton(open)
			})
			if p.Content != nil {
				ui.Column().Style(s.Of(s.Padding(0, 20, 20, 20), s.Gap(8))).Children(p.Content)
			}
		})
	})
}

// PopoverProps places a small anchored surface beside its trigger.
type PopoverProps struct {
	Side   ui.Side
	Align  s.Alignment
	Offset float32
	Width  float32
}

// Popover is Arc's anchored surface on ui.PopoverBase: an outside press or
// Escape closes it, Tab walks its content and the focus returns on close.
func Popover(anchor ui.Element, open *ui.Signal[bool], build func(), p PopoverProps) {
	place := ui.Placement{Side: p.Side, Align: p.Align, Offset: p.Offset}
	if place.Side == 0 {
		place.Side = ui.SideBottom
	}
	if place.Offset == 0 {
		place.Offset = 8
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(s.Of(
			myarc.CardStyle,
			s.Padding(12), s.MaxWidth(320),
			ui.Animate(myarc.PanelTransition()),
			s.Enter(s.Opacity(0), s.Scale(0.97)), s.Exit(s.Opacity(0), s.Scale(0.97)),
		))
		if p.Width > 0 {
			panel.Style(s.Width(p.Width))
		}
		if build != nil {
			build()
		}
	}, place)
}

// Tooltip gives an anchor Arc's dark tooltip, using MyGo's hover, focus and
// escape behavior through ui.TooltipBase.
func Tooltip[V ui.StringValue](anchor ui.Element, text V) {
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(s.Of(
			myarc.InverseStyle,
			s.Padding(5, 9), s.FontSize(12), s.MaxWidth(260),
			s.LineHeight(1.35),
		))
		ui.Text(text)
	})
}

// HoverCardProps describes a preview shown while the pointer or keyboard
// focus rests on its trigger.
type HoverCardProps struct {
	Title   string
	Content func()
	Side    ui.Side
	Delay   time.Duration
}

// HoverCard is Arc's hover card, adapted to ui.PreviewCardBase: the preview
// is extra, it never takes the focus, and it can be reached with the
// keyboard as well as the pointer.
func HoverCard(trigger ui.Element, p HoverCardProps) {
	place := ui.Placement{Side: p.Side, Offset: 8}
	if place.Side == 0 {
		place.Side = ui.SideBottom
	}
	ui.PreviewCardBase(trigger, func(panel ui.Element) {
		panel.Style(s.Of(
			myarc.CardStyle,
			s.Width(280), s.Gap(6),
			ui.Animate(myarc.PanelTransition()),
			s.Enter(s.Opacity(0), s.Scale(0.97)), s.Exit(s.Opacity(0), s.Scale(0.97)),
		))
		if p.Title != "" {
			ui.Text(p.Title).Style(s.FontSize(14), s.FontWeight(s.Semibold))
		}
		if p.Content != nil {
			p.Content()
		}
	}, ui.PreviewCardOptions{Placement: place, Delay: p.Delay})
}

func closeButton(open *ui.Signal[bool]) {
	myarc.IconButton("Close", func() {
		ui.Text("×").Style(s.FontSize(18))
	}, myarc.ButtonProps{
		Variant: myarc.VariantGhost,
		OnClick: func() { open.Set(false) },
	})
}
