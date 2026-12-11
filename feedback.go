package myarc

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Alert is an inline message with a tone matching variant.
func Alert(title, message string, variant Variant) ui.Element {
	tone := s.Palette.Accent
	switch variant {
	case VariantDestructive:
		tone = s.Palette.Danger
	case VariantSecondary:
		tone = s.Palette.TextMuted
	}
	el := ui.Row().Style(s.Of(
		s.Padding(12, 14), s.Radius(CornerRadius(SizeMD)),
		s.Background(tone.Alpha(0.1)), s.Gap(10), s.Align(s.Start),
	))
	el.Children(func() {
		ui.Box().Style(s.Of(s.Width(3), s.Align(s.Stretch), s.Background(tone), s.Radius(999)))
		ui.Column().Style(s.Of(s.Gap(4))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Semibold), s.TextColor(tone))
			if message != "" {
				ui.Text(message).Style(s.FontSize(13))
			}
		})
	})
	return el
}

// Progress follows value without rebuilding its bar.
func Progress[V ui.FloatValue](value V) ui.Element {
	return ui.ProgressBar(value).Style(s.Of(
		s.Height(6), s.Radius(999), s.Background(s.Palette.SurfaceHover),
	))
}

// Skeleton is a loading placeholder of the given size.
func Skeleton(width, height float32) ui.Element {
	return ui.Box().Style(s.Of(
		s.Width(width), s.Height(height), s.Radius(6),
		s.Background(s.Palette.SurfaceHover),
	))
}
