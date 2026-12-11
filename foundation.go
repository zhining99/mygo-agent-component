// Package myarc provides Arc-inspired components for MyGo 1.0's retained UI.
//
// Every component in this module follows the same rules as MyGo 1.0: views run
// once, state lives in ui.Signal values, and changing values are bound as
// functions/signals rather than read in a view body.
package myarc

import (
	s "github.com/egoist/mygo/style"
)

// Variant is the visual role of a component, matching Arc's button and badge
// variants.
type Variant uint8

const (
	VariantDefault Variant = iota
	VariantSecondary
	VariantOutline
	VariantGhost
	VariantDestructive
	VariantLink
)

// Size is the density shared by controls in this library.
type Size uint8

const (
	SizeSM Size = iota
	SizeMD
	SizeLG
	SizeIcon
)

var (
	// FocusRing is the keyboard focus appearance shared by every control.
	FocusRing = s.Of(s.FocusVisible(s.BorderWidth(2), s.BorderColor(s.Palette.Focus)))
	// DisabledStyle dims a control that cannot be used.
	DisabledStyle = s.Of(s.Disabled(s.Opacity(0.45)))
	// CardStyle is the surface used by cards and panels.
	CardStyle = s.Of(
		s.Padding(18),
		s.Radius(12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.06)}),
	)
	// MutedStyle is secondary text.
	MutedStyle = s.Of(s.TextColor(s.Palette.TextMuted))
	// InverseStyle is the look of tooltips and toasts.
	InverseStyle = s.Of(s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText), s.Radius(6))
)

// Surface returns the fill and border attributes for v.
func Surface(v Variant) s.Attr {
	switch v {
	case VariantSecondary:
		return s.Of(
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
		)
	case VariantOutline:
		return s.Of(
			s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		)
	case VariantGhost:
		return s.Of(
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
		)
	case VariantDestructive:
		return s.Of(
			s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText),
			s.Hover(s.Background(s.Palette.Danger.Alpha(0.85))),
		)
	case VariantLink:
		return s.Of(
			s.Background(s.Transparent), s.TextColor(s.Palette.Accent), s.Underline(true),
			s.Hover(s.TextColor(s.Palette.AccentHover)),
		)
	default:
		return s.Of(
			s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
			s.Hover(s.Background(s.Palette.AccentHover)),
			s.Pressed(s.Background(s.Palette.AccentPressed)),
		)
	}
}

// PaddingX is the horizontal padding of a control of size v.
func PaddingX(v Size) float32 {
	switch v {
	case SizeSM:
		return 10
	case SizeLG:
		return 20
	case SizeIcon:
		return 8
	default:
		return 14
	}
}

// PaddingY is the vertical padding of a control of size v.
func PaddingY(v Size) float32 {
	switch v {
	case SizeSM:
		return 5
	case SizeLG:
		return 11
	default:
		return 8
	}
}

// FontSize is the text size of a control of size v.
func FontSize(v Size) float32 {
	switch v {
	case SizeSM:
		return 12
	case SizeLG:
		return 16
	default:
		return 14
	}
}

// CornerRadius is the corner radius of a control of size v.
func CornerRadius(v Size) float32 {
	switch v {
	case SizeSM:
		return 6
	case SizeLG:
		return 10
	default:
		return 8
	}
}

// ControlStyle bundles the common look of an interactive control.
func ControlStyle(v Variant, size Size) s.Attr {
	return s.Of(
		s.Padding(PaddingY(size), PaddingX(size)),
		s.Radius(CornerRadius(size)),
		s.FontSize(FontSize(size)),
		Surface(v),
		FocusRing,
		DisabledStyle,
	)
}
