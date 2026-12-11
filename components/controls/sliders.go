package controls

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// SliderProps is shared by the track-based controls in this package. Format
// turns the current value into the readout; when nil a compact number is
// shown.
type SliderProps struct {
	Label    string
	Min      float64
	Max      float64
	Step     float64
	Format   func(float64) string
	Disabled func() bool
}

func sliderBounds(p SliderProps) (float64, float64) {
	lo, hi := p.Min, p.Max
	if hi <= lo {
		hi = lo + 1
	}
	return lo, hi
}

func sliderStep(p SliderProps, lo, hi float64) float64 {
	if p.Step > 0 && p.Step < hi-lo {
		return p.Step
	}
	return 0
}

func sliderText(p SliderProps, v float64) string {
	if p.Format != nil {
		return p.Format(v)
	}
	return fmt.Sprintf("%g", v)
}

func newTrack(value *ui.Signal[float64], p SliderProps, lo, hi, step float64) ui.Element {
	var track ui.Element
	if step > 0 {
		track = ui.StepSlider(value, lo, hi, step)
	} else {
		track = ui.Slider(value, lo, hi)
	}
	track.Style(s.Of(s.Width(260), myarc.FocusRing))
	if p.Label != "" {
		track.Label(p.Label)
	}
	if p.Disabled != nil {
		track.Disabled(p.Disabled)
	}
	return track
}

func valueHeader(label string, text func() string) ui.Element {
	row := ui.Row().Style(s.Of(s.Justify(s.SpaceBetween), s.Gap(12)))
	row.Children(func() {
		if label != "" {
			ui.Text(label+":").Style(myarc.MutedStyle, s.FontSize(12))
		}
		ui.Text(text).Style(s.FontSize(12), s.FontWeight(s.Semibold))
	})
	return row
}

// Slider picks a value on a MyGo slider: a drag, click or arrow key changes
// value, and StepSlider is used when Step is set. The readout binds to the
// signal, so it follows keyboard and pointer changes alike.
func Slider(value *ui.Signal[float64], p SliderProps) ui.Element {
	lo, hi := sliderBounds(p)
	step := sliderStep(p, lo, hi)
	col := ui.Column().Style(s.Of(s.Gap(8), s.Align(s.Stretch)))
	col.Children(func() {
		valueHeader(p.Label, func() string { return sliderText(p, value.Get()) })
		newTrack(value, p, lo, hi, step)
	})
	return col
}

// ElasticSliderProps adds the rubber-band range and detents to SliderProps.
type ElasticSliderProps struct {
	SliderProps
	// Elastic is how far, in value units, the knob may stretch past either
	// end. A non-positive value uses a tenth of the range.
	Elastic float64
}

// ElasticSlider is a slider that stretches past its ends. MyGo sliders clamp
// at their limits, so this one moves an internal knob over a range widened by
// Elastic, clamps the app-visible value to the real limits, and colors its
// readout while the knob is outside them. A positive Step gives the detents
// the thumb settles into.
func ElasticSlider(value *ui.Signal[float64], p ElasticSliderProps) ui.Element {
	lo, hi := sliderBounds(p.SliderProps)
	step := sliderStep(p.SliderProps, lo, hi)
	stretch := p.Elastic
	if stretch <= 0 {
		stretch = (hi - lo) / 10
	}
	if stretch <= 0 {
		stretch = 1
	}
	if step > 0 {
		stretch = math.Ceil(stretch/step) * step
	}

	knob := ui.NewSignal(0.0)
	fromKnob := false
	ui.Watch(value.Get, func(v, _ float64) {
		if fromKnob {
			fromKnob = false
			return
		}
		if knob.Peek() != v {
			knob.Set(v)
		}
	})
	ui.Watch(knob.Get, func(v, _ float64) {
		clamped := math.Max(lo, math.Min(hi, v))
		if clamped != value.Peek() {
			fromKnob = true
			value.Set(clamped)
		}
	})

	col := ui.Column().Style(s.Of(s.Gap(8), s.Align(s.Stretch)))
	col.Children(func() {
		row := ui.Row().Style(s.Of(s.Justify(s.SpaceBetween), s.Gap(12)))
		row.Children(func() {
			if p.Label != "" {
				ui.Text(p.Label+":").Style(myarc.MutedStyle, s.FontSize(12))
			}
			ui.Text(func() string {
				return sliderText(p.SliderProps, knob.Get())
			}).Style(s.FontSize(12), s.FontWeight(s.Semibold),
				s.When(func() bool {
					v := knob.Get()
					return v < lo || v > hi
				}, s.TextColor(s.Palette.Warning)))
		})
		newTrack(knob, p.SliderProps, lo-stretch, hi+stretch, step)
	})
	return col
}

// HistogramSliderProps controls the bins and readout of a
// RangeHistogramSlider.
type HistogramSliderProps struct {
	Label     string
	Min       float64
	Max       float64
	Step      float64
	BarHeight float32
	Format    func(float64) string
	Disabled  func() bool
}

// RangeHistogramSlider lays a two-ended slider over a histogram of weights,
// where each weight is a relative height between 0 and 1. Bars inside the
// chosen range are tinted; nil weights draw a neutral grid of empty bars.
// The histogram is a view of fixed bars whose tint binds to the two signals,
// so dragging never rebuilds it.
func RangeHistogramSlider(low, high *ui.Signal[float64], weights []float64, p HistogramSliderProps) ui.Element {
	sp := SliderProps{Label: p.Label, Min: p.Min, Max: p.Max, Step: p.Step, Format: p.Format, Disabled: p.Disabled}
	lo, hi := sliderBounds(sp)
	step := sliderStep(sp, lo, hi)
	barHeight := p.BarHeight
	if barHeight <= 0 {
		barHeight = 40
	}
	n := len(weights)
	if n == 0 {
		n = 12
	}

	col := ui.Column().Style(s.Of(s.Gap(8), s.Width(280)))
	col.Children(func() {
		valueHeader(p.Label, func() string {
			return sliderText(sp, low.Get()) + " – " + sliderText(sp, high.Get())
		})
		bars := ui.Row().Style(s.Of(s.Gap(2), s.Align(s.End), s.Height(barHeight)))
		bars.Children(func() {
			for i := range n {
				h := float32(8)
				if i < len(weights) {
					h = 6 + float32(math.Max(0, math.Min(1, weights[i])))*barHeight
				}
				ui.Box().Style(s.Of(
					s.Grow(1),
					s.Height(h),
					s.Radius(2, 2, 0, 0),
					s.Background(s.Palette.SurfaceHover),
					s.When(func() bool {
						from := lo + float64(i)/float64(n)*(hi-lo)
						to := lo + float64(i+1)/float64(n)*(hi-lo)
						return low.Get() <= to && high.Get() >= from
					}, s.Background(s.Palette.Accent.Alpha(0.55))),
				))
			}
		})
		track := ui.RangeSlider(low, high, lo, hi, step).Style(s.Of(s.Width(280), myarc.FocusRing))
		if p.Label != "" {
			track.Label(p.Label)
		}
		if p.Disabled != nil {
			track.Disabled(p.Disabled)
		}
	})
	return col
}

// RulerProps describes a ruler slider's ticks and readout.
type RulerProps struct {
	Label      string
	Min        float64
	Max        float64
	Step       float64
	MajorEvery int
	Format     func(float64) string
	Disabled   func() bool
}

// RulerSlider shows a tape of ticks sliding under a fixed needle, with a
// readout that follows the value. MyGo has no drag-the-tape widget, so the
// tape is a reactive view and a StepSlider underneath supplies dragging,
// keyboard steps and snapping; both follow the same signal.
func RulerSlider(value *ui.Signal[float64], p RulerProps) ui.Element {
	lo, hi := sliderBounds(SliderProps{Min: p.Min, Max: p.Max})
	step := p.Step
	if step <= 0 || step >= hi-lo {
		step = (hi - lo) / 10
	}
	count := int(math.Round((hi-lo)/step)) + 1
	if count > 48 {
		count = 48
		step = (hi - lo) / float64(count-1)
	}
	if count < 2 {
		count = 2
		step = hi - lo
	}
	major := p.MajorEvery
	if major <= 0 {
		major = 5
	}
	const spacing float32 = 24
	label := p.Label
	if label == "" {
		label = "Ruler"
	}

	col := ui.Column().Style(s.Of(s.Gap(8), s.Align(s.Stretch)))
	col.Children(func() {
		valueHeader(label, func() string { return sliderText(SliderProps{Format: p.Format}, value.Get()) })
		ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(2), s.Height(26), s.Radius(1),
				s.Background(s.Palette.Accent), s.NoShrink(true),
			))
			tape := ui.Box().Style(s.Of(s.Grow(1), s.Overflow(s.ClipX), s.Height(30)))
			tape.Children(func() {
				ui.Row().Style(s.Of(
					s.Gap(spacing),
					s.Align(s.End),
					s.X(func() float32 {
						f := (value.Get() - lo) / step
						f = math.Max(0, math.Min(float64(count-1), f))
						return -float32(f) * spacing
					}),
				)).Children(func() {
					for i := range count {
						tick := ui.Column().Style(s.Of(s.Width(spacing), s.Align(s.Center), s.Gap(3)))
						tick.Children(func() {
							h := float32(8)
							if i%major == 0 {
								h = 17
							}
							ui.Box().Style(s.Of(s.Width(1), s.Height(h), s.Background(s.Palette.Border)))
							if i%major == 0 {
								ui.Text(fmt.Sprintf("%g", lo+float64(i)*step)).
									Style(s.FontSize(9), myarc.MutedStyle)
							}
						})
					}
				})
			})
		})
		track := ui.StepSlider(value, lo, hi, step).Style(s.Of(s.Width(280), myarc.FocusRing))
		track.Label(label)
		if p.Disabled != nil {
			track.Disabled(p.Disabled)
		}
	})
	return col
}
