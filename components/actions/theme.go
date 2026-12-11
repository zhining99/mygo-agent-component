package actions

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// ThemeSwitchProps is shared by the four appearance switches. Dark holds
// the current appearance; OnChange, if given, lets the app apply it to
// its own surfaces. A nil Dark is local to the switch.
type ThemeSwitchProps struct {
	Dark     *ui.Signal[bool]
	OnChange func(bool)
	Label    string
}

func themeSignal(p ThemeSwitchProps) *ui.Signal[bool] {
	if p.Dark == nil {
		return ui.NewSignal(false)
	}
	return p.Dark
}

func themeButton(p ThemeSwitchProps, swatch func(dark *ui.Signal[bool]) ui.Element) ui.Element {
	dark := themeSignal(p)
	label := p.Label
	if label == "" {
		label = "Appearance"
	}
	el := ui.ButtonBase().Label(label).Tooltip("Switch appearance").OnClick(func() {
		next := !dark.Peek()
		dark.Set(next)
		if p.OnChange != nil {
			p.OnChange(next)
		}
	})
	el.Style(s.Of(
		myarc.ControlStyle(myarc.VariantSecondary, myarc.SizeMD),
		s.Gap(8),
		s.MinWidth(112),
		ui.Animate(myarc.SmoothTransition()),
	))
	el.Children(func() {
		if swatch != nil {
			swatch(dark)
		}
		ui.Text(func() string {
			if dark.Get() {
				return "Dark"
			}
			return "Light"
		})
	})
	return el
}

func swatchBase() s.Attr {
	return s.Of(
		s.Width(22), s.Height(22), s.Radius(999),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Overflow(s.Clip),
	)
}

// ThemeSwitch is the quiet switch: the label and the swatch crossfade
// between light and dark with Arc's fast transition.
func ThemeSwitch(p ThemeSwitchProps) ui.Element {
	return themeButton(p, func(dark *ui.Signal[bool]) ui.Element {
		return ui.Box().Style(s.Of(
			swatchBase(),
			s.Dynamic(func() s.Attr {
				if dark.Get() {
					return s.Of(s.Background(s.Hex("#1f2937")))
				}
				return s.Of(s.Background(s.Hex("#ffd166")))
			}),
			ui.Animate(myarc.SmoothTransition()),
		))
	})
}

// ThemeSwitchEclipse grows the next appearance across the swatch like an
// eclipse: the dark disc crosses the light one from the centre.
func ThemeSwitchEclipse(p ThemeSwitchProps) ui.Element {
	return themeButton(p, func(dark *ui.Signal[bool]) ui.Element {
		return ui.Box().Style(s.Of(swatchBase(), s.Background(s.Hex("#ffd166")))).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(22), s.Height(22), s.Radius(999),
				s.Background(s.Hex("#1f2937")),
				s.Dynamic(func() s.Attr {
					if dark.Get() {
						return s.Of(s.Scale(1), s.Opacity(1))
					}
					return s.Of(s.Scale(0.05), s.Opacity(0))
				}),
				ui.Animate(myarc.PanelTransition()),
			))
		})
	})
}

// ThemeSwitchSplit opens the next appearance from a slim centre seam,
// scaling each half away from it as the other takes over.
func ThemeSwitchSplit(p ThemeSwitchProps) ui.Element {
	return themeButton(p, func(dark *ui.Signal[bool]) ui.Element {
		return ui.Box().Style(s.Of(swatchBase(), s.Background(s.Palette.Surface))).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(22), s.Height(22), s.Background(s.Hex("#ffd166")),
				s.Origin(0, 0.5),
				s.Dynamic(func() s.Attr {
					if dark.Get() {
						return s.Of(s.ScaleX(0), s.Opacity(0))
					}
					return s.Of(s.ScaleX(1), s.Opacity(1))
				}),
				ui.Animate(myarc.PanelTransition()),
			))
			ui.Box().Style(s.Of(
				s.Width(22), s.Height(22), s.Background(s.Hex("#1f2937")),
				s.Origin(0, 0.5),
				s.Dynamic(func() s.Attr {
					if dark.Get() {
						return s.Of(s.ScaleX(1), s.Opacity(1))
					}
					return s.Of(s.ScaleX(0), s.Opacity(0))
				}),
				ui.Animate(myarc.PanelTransition()),
			))
		})
	})
}

// ThemeSwitchRise lifts the next appearance into place from below while
// the old one fades out behind it.
func ThemeSwitchRise(p ThemeSwitchProps) ui.Element {
	return themeButton(p, func(dark *ui.Signal[bool]) ui.Element {
		return ui.Box().Style(s.Of(swatchBase(), s.Background(s.Palette.Surface))).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(22), s.Height(22), s.Radius(999),
				s.Background(s.Hex("#ffd166")),
				s.Dynamic(func() s.Attr {
					if dark.Get() {
						return s.Of(s.Y(-24), s.Opacity(0))
					}
					return s.Of(s.Y(0), s.Opacity(1))
				}),
				ui.Animate(myarc.PanelTransition()),
			))
			ui.Box().Style(s.Of(
				s.Width(22), s.Height(22), s.Radius(999),
				s.Background(s.Hex("#1f2937")),
				s.Dynamic(func() s.Attr {
					if dark.Get() {
						return s.Of(s.Y(0), s.Opacity(1))
					}
					return s.Of(s.Y(24), s.Opacity(0))
				}),
				ui.Animate(myarc.PanelTransition()),
			))
		})
	})
}
