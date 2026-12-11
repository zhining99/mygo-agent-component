// Package charts ports Arc's free chart items to MyGo's retained UI.
//
// Every chart here is made once in a view: its data lives in signals, which
// the components follow through bindings, effects and animated values. Draw
// functions read data with Peek and are repainted from an Effect, so no view
// is rebuilt as samples arrive. Motion uses MyGo's Animated and Transition,
// which honour the desktop's reduced-motion preference.
package charts

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	myarc "github.com/zhining99/mygo-agent-component"
)

// Values holds a numeric series. NewValues makes one that wakes readers only
// when the samples actually change: Set a new slice rather than editing one
// in place.
type Values = *ui.Signal[[]float64]

// NewValues returns a signal holding a copy of vs, for a chart's data.
func NewValues(vs ...float64) Values {
	return ui.NewSignalFunc(slices.Clone(vs), slices.Equal)
}

// Series is one series of a chart, with an optional color. A zero Color uses
// the next color of the component's palette.
type Series struct {
	Label  string
	Values Values
	Color  s.Color
}

var seriesPalette = []s.Color{
	s.Palette.Accent, s.Palette.Success, s.Palette.Warning,
	s.Palette.Danger, s.Palette.Focus, s.Palette.Selection,
}

func seriesColor(spec Series, i int) s.Color {
	if spec.Color.IsSet() {
		return spec.Color
	}
	return seriesPalette[i%len(seriesPalette)]
}

// data reads the current samples without subscribing, for Draw functions and
// pointer handlers, which are not bindings.
func data(v Values) []float64 {
	if v == nil {
		return nil
	}
	return v.Peek()
}

// readValues is a tracked read for an Effect that repaints a drawing.
func readValues(v Values) func() {
	return func() {
		if v != nil {
			_ = v.Get()
		}
	}
}

// follow repaints el whenever one of reads changes. Every caller passes at
// least one signal read, so the effect is not static.
func follow(el ui.Element, reads ...func()) {
	ui.Effect(func() {
		for _, read := range reads {
			read()
		}
		el.Repaint()
	})
}

// scaleFor makes a round domain covering sets, always including zero. An
// empty or constant input maps onto a small, useful domain.
func scaleFor(sets ...[]float64) chart.Linear {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, set := range sets {
		l, h := chart.Extent(set...)
		if math.IsNaN(l) || math.IsInf(l, 0) || math.IsNaN(h) || math.IsInf(h, 0) {
			continue
		}
		lo, hi = min(lo, l), max(hi, h)
	}
	if math.IsInf(lo, 1) {
		lo, hi = 0, 1
	}
	lo, hi = min(lo, 0), max(hi, 0)
	if lo == hi {
		if hi == 0 {
			hi = 1
		} else {
			lo, hi = lo-math.Abs(lo)*0.1, hi+math.Abs(hi)*0.1
		}
	}
	return chart.NewLinear(lo, hi).Nice(4)
}

// uniform places n points evenly from 0 to 1, with one point in the middle.
func uniform(n int) []float32 {
	if n <= 0 {
		return nil
	}
	xs := make([]float32, n)
	if n == 1 {
		xs[0] = 0.5
		return xs
	}
	for i := range xs {
		xs[i] = float32(i) / float32(n-1)
	}
	return xs
}

// fractions turns samples into scale positions, skipping nothing: NaN stays
// NaN so chart's paths leave a gap there.
func fractions(sc chart.Linear, vs []float64) []float32 {
	ys := make([]float32, len(vs))
	for i, v := range vs {
		ys[i] = sc.At(v)
	}
	return ys
}

// grid paints horizontal rules at a scale's ticks.
func grid(p *ui.Painter, r ui.Rect, ticks []chart.Tick) {
	for _, tick := range ticks {
		y := chart.Y(r, tick.At)
		p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border.Alpha(0.6))
	}
}

// dot paints a small filled circle at a point.
func dot(p *ui.Painter, x, y, radius float32, c s.Color) {
	path := (&ui.Path{}).Circle(x, y, radius)
	p.FillPath(path, c)
}

// fmtNum is a short label for a number on a chart.
func fmtNum(v float64) string {
	switch a := math.Abs(v); {
	case math.IsNaN(v):
		return "—"
	case a >= 1e6:
		return fmt.Sprintf("%.1fm", v/1e6)
	case a >= 1e3:
		return fmt.Sprintf("%.1fk", v/1e3)
	case a >= 100:
		return fmt.Sprintf("%.0f", v)
	default:
		return fmt.Sprintf("%.2f", v)
	}
}

// fixed formats a number for a rolling value.
func fixed(v float64, decimals int) string {
	if decimals < 0 {
		decimals = 0
	}
	if decimals > 6 {
		decimals = 6
	}
	return fmt.Sprintf("%.*f", decimals, v)
}

// clamp01 keeps a fraction in [0, 1].
func clamp01(v float32) float32 { return max(0, min(1, v)) }

// quantiles returns the first quartile, median and third quartile of vs.
func quantiles(vs []float64) (q1, median, q3 float64) {
	if len(vs) == 0 {
		return 0, 0, 0
	}
	sorted := slices.Clone(vs)
	slices.SortFunc(sorted, func(a, b float64) int {
		switch {
		case a < b:
			return -1
		case a > b:
			return 1
		}
		return 0
	})
	at := func(q float64) float64 {
		p := q * float64(len(sorted)-1)
		lo := int(math.Floor(p))
		hi := int(math.Ceil(p))
		return sorted[lo] + (sorted[hi]-sorted[lo])*(p-float64(lo))
	}
	return at(0.25), at(0.5), at(0.75)
}

// ease is the curve every chart value moves along, except where a component
// says otherwise.
func ease() ui.Animation {
	return ui.Animation{Duration: myarc.DurationNormal, Ease: ui.EaseOut}
}

// slowEase is the curve for dataset morphs.
func slowEase() ui.Animation {
	return ui.Animation{Duration: myarc.DurationSlow, Ease: ui.EaseOut}
}
