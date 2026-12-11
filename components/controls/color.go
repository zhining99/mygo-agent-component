package controls

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// ColorPickerProps describes a color picker's trigger and readout.
type ColorPickerProps struct {
	Label        string
	Compact      bool
	ShowContrast bool
	Format       func(s.Color) string
	Disabled     func() bool
}

func colorHex(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// contrastOnWhite reports the WCAG contrast of c against white, which is a
// quick check that a chosen tint still carries readable text.
func contrastOnWhite(c s.Color) float64 {
	channel := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	l := 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
	return 1.05 / (l + 0.05)
}

// ColorPicker chooses a color with MyGo's picker: a saturation square, hue
// and opacity sliders, an editable hex field and a row of common swatches.
// MyGo has no screen eyedropper, so Compact offers a color well that opens
// the same picker from a small swatch. The hex and contrast readouts bind to
// the signal and follow both the picker and app changes.
func ColorPicker(color *ui.Signal[s.Color], p ColorPickerProps) ui.Element {
	format := p.Format
	if format == nil {
		format = colorHex
	}
	col := ui.Column().Style(s.Of(s.Gap(8), s.Align(s.Start)))
	col.Children(func() {
		if p.Label != "" {
			ui.Text(p.Label).Style(myarc.MutedStyle, s.FontSize(12))
		}
		ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
			var picker ui.Element
			if p.Compact {
				picker = ui.ColorWell(color).Style(s.Of(s.Width(44), s.Height(26), s.Radius(6)))
			} else {
				picker = ui.ColorPicker(color).Style(s.Of(s.MaxWidth(320), s.Radius(myarc.CornerRadius(myarc.SizeMD))))
			}
			if p.Disabled != nil {
				picker.Disabled(p.Disabled)
			}
			ui.Column().Style(s.Of(s.Gap(2))).Children(func() {
				ui.Text(func() string { return format(color.Get()) }).
					Style(s.FontSize(12), s.FontWeight(s.Semibold))
				if p.ShowContrast {
					ui.Text(func() string {
						return fmt.Sprintf("%.1f:1 on white", contrastOnWhite(color.Get()))
					}).Style(myarc.MutedStyle, s.FontSize(11))
				}
			})
		})
	})
	return col
}
