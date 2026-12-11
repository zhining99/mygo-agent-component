package blocks

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// heading builds the title block shared by the marketing and account pages.
func heading(title, description string) ui.Element {
	el := ui.Column().Style(s.Of(s.Gap(6), s.Align(s.Start)))
	el.Children(func() {
		ui.Text(title).Style(s.FontSize(26), s.FontWeight(s.Bold), s.LineHeight(1.15))
		if description != "" {
			ui.Text(description).Style(s.Of(myarc.MutedStyle, s.FontSize(14)))
		}
	})
	return el
}

// eyebrow is the small label above a section title.
func eyebrow(text string) ui.Element {
	return ui.Text(text).Style(s.Of(
		s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent),
	))
}

// action makes a quiet, keyboard accessible text action.
func action(label string, onClick func()) ui.Element {
	return myarc.Button(label, myarc.ButtonProps{
		Variant: myarc.VariantLink,
		Size:    myarc.SizeSM,
		OnClick: onClick,
	})
}

// panel is the plain raised surface used by cards inside a block.
func panel(grow bool) ui.Element {
	attrs := []s.Attr{myarc.CardStyle, s.Gap(10)}
	if grow {
		attrs = append(attrs, s.Grow(1))
	}
	return ui.Column().Style(s.Of(attrs...))
}

// chip is a small static tag used on cards and feed rows.
func chip(text string, variant myarc.Variant) ui.Element {
	return myarc.Badge(text, variant)
}
