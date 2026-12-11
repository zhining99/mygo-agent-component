package myarc

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Badge is a small label for status, counts and categories.
func Badge[V ui.StringValue](text V, variant Variant) ui.Element {
	tone := s.Palette.Accent
	switch variant {
	case VariantSecondary:
		tone = s.Palette.TextMuted
	case VariantDestructive:
		tone = s.Palette.Danger
	case VariantOutline:
		return ui.Box().Style(s.Of(
			s.Padding(2, 8), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		)).Children(func() { ui.Text(text).Style(s.FontSize(11)) })
	}
	return ui.Box().Style(s.Of(
		s.Padding(2, 8), s.Radius(999),
		s.Background(tone.Alpha(0.14)), s.TextColor(tone),
	)).Children(func() { ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Semibold)) })
}

// Avatar shows the initials of name, using MyGo's own fallback image when
// image is nil.
func Avatar(name string, image *ui.Bitmap) ui.Element {
	return ui.Avatar(name, image).Style(s.Of(s.Radius(999)))
}

// Card is a titled surface with body content, as Arc's Card.
func Card(title string, body func()) ui.Element {
	el := ui.Column().Style(CardStyle)
	el.Children(func() {
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold))
		if body != nil {
			body()
		}
	})
	return el
}

// Kbd is a keyboard key label.
func Kbd[V ui.StringValue](text V) ui.Element {
	return ui.Box().Style(s.Of(
		s.Padding(2, 6), s.Radius(5), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.FontSize(11), s.TextColor(s.Palette.TextMuted),
	)).Children(func() { ui.Text(text) })
}

// Separator is a thin rule between sections.
func Separator() ui.Element {
	return ui.Divider().Style(s.Of(s.Background(s.Palette.Border)))
}

// EmptyState is Arc's empty state shell: a title, an optional explanation
// and optional actions.
func EmptyState(title, description string, actions func()) ui.Element {
	el := ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(8), s.Padding(32)))
	el.Children(func() {
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold))
		if description != "" {
			ui.Text(description).Style(MutedStyle)
		}
		if actions != nil {
			actions()
		}
	})
	return el
}
