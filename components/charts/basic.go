package charts

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	myarc "github.com/zhining99/mygo-agent-component"
)

// Sparkline is Arc's compact trend beside a value. MyGo has no sparkline
// widget, so the line and its fill are painted into a Draw function while the
// number stays a bound text element; both follow the same signal.
func Sparkline(title string, values Values) ui.Element {
	selected := ui.NewSignal(-1)
	read := func() []float64 {
		if values == nil {
			return nil
		}
		return values.Get()
	}
	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(6)))
	root.Children(func() {
		ui.Text(func() string {
			vs := read()
			if len(vs) == 0 {
				return title + "  —"
			}
			return title + "  " + fmtNum(vs[len(vs)-1])
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))

		var area ui.Element
		area = ui.Box().Label(func() string {
			i := selected.Get()
			vs := read()
			if i >= 0 && i < len(vs) {
				return fmt.Sprintf("%s: %s", title, fmtNum(vs[i]))
			}
			return title + " trend"
		}).Style(s.Of(s.Height(48), s.MinWidth(0)))
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			vs := data(values)
			if len(vs) == 0 {
				p.Line(r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2, 1, s.Palette.Border)
				return
			}
			sc := scaleFor(vs)
			xs, ys := uniform(len(vs)), fractions(sc, vs)
			p.FillPath(chart.Area(r, xs, nil, ys, chart.CurveMonotone), s.Palette.Accent.Alpha(0.13))
			p.StrokePath(chart.Line(r, xs, ys, chart.CurveMonotone), 2, s.Palette.Accent)
			if i := selected.Peek(); i >= 0 && i < len(xs) {
				x, y := chart.X(r, xs[i]), chart.Y(r, ys[i])
				p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.BorderStrong)
				dot(p, x, y, 3.5, s.Palette.Accent)
			}
		})
		area.OnPointerMove(func(x, _ float32) {
			xs := uniform(len(data(values)))
			if w := area.Bounds().W; w > 0 && len(xs) > 0 {
				selected.Set(chart.Nearest(xs, x/w))
			}
		})
		area.OnHover(func(in bool) {
			if !in {
				selected.Set(-1)
			}
		})
		area.Focusable().OnKey(func(k ui.KeyEvent) bool {
			n := len(data(values))
			if n == 0 {
				return false
			}
			i := selected.Peek()
			switch k.Key {
			case ui.KeyRight:
				i++
			case ui.KeyLeft:
				i--
			case ui.KeyHome:
				i = 0
			case ui.KeyEnd:
				i = n - 1
			default:
				return false
			}
			selected.Set(max(0, min(n-1, i)))
			return true
		})
		follow(area, readValues(values), func() { _ = selected.Get() })
	})
	return root
}

// Gauge paints a value against a known range as a 270-degree arc. Arc's
// gauge has no direct MyGo counterpart; chart.Sector supplies the arc and an
// Animated value supplies the motion, so it respects reduced motion.
func Gauge(title string, value *ui.Signal[float64], low, high float64) ui.Element {
	if high <= low {
		high = low + 1
	}
	progress := ui.AnimateTo(func() float32 {
		if value == nil {
			return 0
		}
		return clamp01(float32((value.Get() - low) / (high - low)))
	}, ease())

	const (
		startAngle = -math.Pi * 0.75
		endAngle   = math.Pi * 0.75
	)
	var ring ui.Element
	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(4)))
	root.Children(func() {
		ui.Text(title).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Box().Style(s.Of(s.Position(s.Relative), s.Height(150), s.MinWidth(0))).Children(func() {
			ring = ui.Box().Style(s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill)))
			ring.Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				outer := min(r.W, r.H)/2 - 6
				inner := outer * 0.68
				if outer <= 0 {
					return
				}
				track := chart.Slice{Start: startAngle, End: endAngle}
				p.FillPath(chart.Sector(cx, cy, inner, outer, track), s.Palette.Border.Alpha(0.55))
				t := float64(progress.Peek())
				if t > 0 {
					filled := chart.Slice{Start: startAngle, End: startAngle + (endAngle-startAngle)*t}
					p.FillPath(chart.Sector(cx, cy, inner, outer, filled), s.Palette.Accent)
				}
				a := startAngle + (endAngle-startAngle)*t
				x0, y0 := chart.Polar(cx, cy, inner*0.65, a)
				x1, y1 := chart.Polar(cx, cy, outer-3, a)
				p.Line(x0, y0, x1, y1, 2, s.Palette.Text)
				dot(p, cx, cy, 4, s.Palette.Text)
			})
			ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center),
			)).IgnoreInput(true).Children(func() {
				ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(0))).Children(func() {
					ui.Text(func() string {
						if value == nil {
							return "—"
						}
						return fixed(value.Get(), 0)
					}).Style(s.FontSize(26), s.FontWeight(s.Semibold))
					ui.Text(func() string {
						if value == nil {
							return ""
						}
						return fmt.Sprintf("%.0f%%", 100*clamp01(float32((value.Get()-low)/(high-low))))
					}).Style(s.FontSize(11), myarc.MutedStyle)
				})
			})
		})
		follow(ring, func() { _ = progress.Get() }, func() {
			if value != nil {
				_ = value.Get()
			}
		})
	})
	return root
}

// AnimatedCounter gives a changing total a sense of movement. MyGo has no
// counter widget, so this is a bound text element reading an Animated number:
// the value rolls to its target, and arrives at once with reduced motion.
func AnimatedCounter(label string, value *ui.Signal[float64], decimals int) ui.Element {
	number := ui.AnimateTo(func() float32 {
		if value == nil {
			return 0
		}
		return float32(value.Get())
	}, ui.Animation{Duration: myarc.DurationSlow, Ease: ui.EaseOut})
	root := ui.Column().Style(s.Of(s.Gap(2), s.Align(s.Start)))
	root.Children(func() {
		ui.Text(label).Style(s.FontSize(11), myarc.MutedStyle)
		ui.Text(func() string { return fixed(float64(number.Get()), decimals) }).Style(
			s.FontSize(28), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
		)
	})
	return root
}

// LineChart compares one measure over a series of points, with a rule and a
// readout that follow the pointer or the arrow keys. The paths are drawn in
// the plot's area; changing samples never rebuild the view.
func LineChart(labels []string, series ...Series) ui.Element {
	if len(series) == 0 {
		return ui.Text("No series")
	}
	selected := ui.NewSignal(-1)
	y := chart.AnimateLinear(func() chart.Linear {
		sets := make([][]float64, 0, len(series))
		for _, sr := range series {
			sets = append(sets, readSignalValues(sr.Values))
		}
		return scaleFor(sets...)
	}, ease())
	band := chart.NewBand(labels...).Padding(0.3, 0.15)
	describe := func(i int) string {
		name := fmt.Sprintf("Point %d", i+1)
		if i >= 0 && i < len(labels) {
			name = labels[i]
		}
		return fmt.Sprintf("%s: %s", name, fmtNum(valueAt(data(series[0].Values), i)))
	}

	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(6)))
	root.Children(func() {
		var area ui.Element
		chart.Plot(chart.Axes{
			Ticks: func(side chart.Side) []chart.Tick {
				switch side {
				case chart.Left:
					return y.Ticks(4)
				case chart.Bottom:
					if len(labels) > 0 {
						return band.Ticks()
					}
				}
				return nil
			},
			Label: func(side chart.Side, tick chart.Tick) {
				ui.Text(tick.Label).Style(s.NoWrap(true), s.FontSize(10), myarc.MutedStyle)
			},
			Gap: 6,
		}, func(a ui.Element) {
			area = a
			area.Label(func() string {
				if i := selected.Get(); i >= 0 {
					return describe(i)
				}
				return "Line chart"
			})
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				grid(p, r, y.PeekTicks(4))
				for k, sr := range series {
					vs := data(sr.Values)
					if len(vs) == 0 {
						continue
					}
					xs, ys := uniform(len(vs)), fractions(y.Peek(), vs)
					col := seriesColor(sr, k)
					if k == 0 {
						p.FillPath(chart.Area(r, xs, nil, ys, chart.CurveMonotone), col.Alpha(0.12))
					}
					p.StrokePath(chart.Line(r, xs, ys, chart.CurveMonotone), 2, col)
				}
				if i := selected.Peek(); i >= 0 && i < len(data(series[0].Values)) {
					x := chart.X(r, uniform(len(data(series[0].Values)))[i])
					p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.BorderStrong)
					for k, sr := range series {
						ys := fractions(y.Peek(), data(sr.Values))
						if i < len(ys) {
							dot(p, x, chart.Y(r, ys[i]), 3.5, seriesColor(sr, k))
						}
					}
				}
			})
			chart.Select(area, chart.Selection{
				Index: selected,
				Xs: func() []float32 {
					n := 0
					for _, sr := range series {
						n = max(n, len(data(sr.Values)))
					}
					return uniform(n)
				},
				Label:    "Line chart",
				Describe: describe,
			})
			reads := []func(){func() { _ = y.Get() }, func() { _ = selected.Get() }}
			for _, sr := range series {
				reads = append(reads, readValues(sr.Values))
			}
			follow(area, reads...)
		}).Style(s.Height(190), s.MinWidth(0))
		ui.Text(func() string {
			i := selected.Get()
			_ = readSignalValues(series[0].Values)
			if i < 0 {
				return "Hover or use ← → to read a point"
			}
			name := fmt.Sprintf("Point %d", i+1)
			if i < len(labels) {
				name = labels[i]
			}
			return describe(i) + "  ·  " + name
		}).Style(s.FontSize(11), myarc.MutedStyle)
	})
	return root
}

// BarChart compares a measure across categories. Bars are painted as
// rounded marks in the plot; scrubbing or arrowing through them reads the
// value of the bar under the pointer.
func BarChart(labels []string, series ...Series) ui.Element {
	if len(series) == 0 {
		return ui.Text("No series")
	}
	selected := ui.NewSignal(-1)
	y := chart.AnimateLinear(func() chart.Linear {
		sets := make([][]float64, 0, len(series))
		for _, sr := range series {
			sets = append(sets, readSignalValues(sr.Values))
		}
		return scaleFor(sets...)
	}, ease())
	band := chart.NewBand(labels...).Padding(0.3, 0.15)
	count := func() int {
		if len(labels) > 0 {
			return len(labels)
		}
		n := 0
		for _, sr := range series {
			n = max(n, len(data(sr.Values)))
		}
		return n
	}
	spanOf := func(i, k, groups int) chart.Span {
		step := float32(1) / float32(max(count(), 1))
		base := float32(i) * step
		width := step
		if len(labels) > 0 && i < len(labels) {
			sp := band.Band(i)
			base, width = sp.Lo, sp.Hi-sp.Lo
		}
		slot := width / float32(groups)
		pad := slot * 0.1
		return chart.Span{Lo: base + float32(k)*slot + pad, Hi: base + float32(k+1)*slot - pad}
	}
	describe := func(i int) string {
		name := fmt.Sprintf("Item %d", i+1)
		if i < len(labels) {
			name = labels[i]
		}
		parts := make([]string, 0, len(series))
		for _, sr := range series {
			parts = append(parts, fmt.Sprintf("%s %s", sr.Label, fmtNum(valueAt(data(sr.Values), i))))
		}
		return name + ": " + joinParts(parts)
	}

	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(6)))
	root.Children(func() {
		var area ui.Element
		chart.Plot(chart.Axes{
			Ticks: func(side chart.Side) []chart.Tick {
				switch side {
				case chart.Left:
					return y.Ticks(4)
				case chart.Bottom:
					if len(labels) > 0 {
						return band.Ticks()
					}
				}
				return nil
			},
			Label: func(side chart.Side, tick chart.Tick) {
				ui.Text(tick.Label).Style(s.NoWrap(true), s.FontSize(10), myarc.MutedStyle)
			},
			Gap: 6,
		}, func(a ui.Element) {
			area = a
			area.Label(func() string {
				if i := selected.Get(); i >= 0 {
					return describe(i)
				}
				return "Bar chart"
			})
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				grid(p, r, y.PeekTicks(4))
				sc := y.Peek()
				bottom := chart.Y(r, 0)
				n := count()
				for k, sr := range series {
					vs := data(sr.Values)
					col := seriesColor(sr, k)
					for i, v := range vs {
						if i >= n {
							break
						}
						sp := spanOf(i, k, len(series))
						top := chart.Y(r, sc.At(v))
						rect := ui.Rect{
							X: chart.X(r, sp.Lo), Y: min(top, bottom),
							W: max(1, chart.X(r, sp.Hi)-chart.X(r, sp.Lo)),
							H: max(1, float32(math.Abs(float64(bottom-top)))),
						}
						p.Fill(rect, col, 3)
						if i == selected.Peek() {
							p.Border(rect, s.Palette.Text, 1, 3)
						}
					}
				}
			})
			chart.Select(area, chart.Selection{
				Index: selected,
				Xs: func() []float32 {
					if len(labels) > 0 {
						xs := make([]float32, len(labels))
						for i := range xs {
							xs[i] = band.At(i)
						}
						return xs
					}
					return uniform(count())
				},
				Label:    "Bar chart",
				Describe: describe,
			})
			reads := []func(){func() { _ = y.Get() }, func() { _ = selected.Get() }}
			for _, sr := range series {
				reads = append(reads, readValues(sr.Values))
			}
			follow(area, reads...)
		}).Style(s.Height(190), s.MinWidth(0))
		ui.Text(func() string {
			i := selected.Get()
			for _, sr := range series {
				_ = readSignalValues(sr.Values)
			}
			if i < 0 {
				return "Scrub a bar or use ← → to read a value"
			}
			return describe(i)
		}).Style(s.FontSize(11), myarc.MutedStyle)
	})
	return root
}

// readSignalValues is the tracked counterpart of data, for animated scales.
func readSignalValues(v Values) []float64 {
	if v == nil {
		return nil
	}
	return v.Get()
}

func valueAt(vs []float64, i int) float64 {
	if i < 0 || i >= len(vs) || math.IsNaN(vs[i]) {
		return 0
	}
	return vs[i]
}

func joinParts(parts []string) string {
	out := ""
	for i, part := range parts {
		if i > 0 {
			out += ", "
		}
		out += part
	}
	return out
}
