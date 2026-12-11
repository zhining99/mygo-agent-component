package charts

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	myarc "github.com/zhining99/mygo-agent-component"
)

// Streamgraph piles layered series around a moving baseline, with a layer
// you can isolate and a week you can read. MyGo's chart.Stack and chart.Area
// build the bands in a Draw function; animated scales and values morph the
// streams when the data changes, and stop at once with reduced motion.
func Streamgraph(series ...Series) ui.Element {
	if len(series) == 0 {
		return ui.Text("No series")
	}
	active := ui.NewSignal(-1)
	hover := ui.NewSignal(-1)
	stackedValues := func(read func(Values) []float64) [][]Segment {
		sets := make([][]float64, len(series))
		for i, sr := range series {
			sets[i] = read(sr.Values)
		}
		return chart.Stack(sets, chart.StackCenter)
	}
	y := chart.AnimateLinear(func() chart.Linear {
		sets := stackedValues(readSignalValues)
		flat := make([]float64, 0, len(sets)*4)
		for _, rows := range sets {
			for _, seg := range rows {
				flat = append(flat, seg.Lo, seg.Hi)
			}
		}
		return scaleFor(flat)
	}, ease())

	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(8)))
	root.Children(func() {
		ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true))).Children(func() {
			for i, sr := range series {
				col := seriesColor(sr, i)
				ui.Button(sr.Label).Style(s.Dynamic(func() s.Attr {
					bg := s.Palette.Surface
					if active.Get() == i {
						bg = col.Alpha(0.2)
					}
					return s.Of(myarc.ControlStyle(myarc.VariantSecondary, myarc.SizeSM), s.Background(bg))
				})).OnClick(func() {
					if active.Peek() == i {
						active.Set(-1)
					} else {
						active.Set(i)
					}
				})
			}
		})
		var area ui.Element
		chart.Plot(chart.Axes{
			Ticks: func(side chart.Side) []chart.Tick {
				if side == chart.Left {
					return y.Ticks(4)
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
				i := hover.Get()
				if i >= 0 {
					return fmt.Sprintf("Week %d", i+1)
				}
				return "Streamgraph"
			})
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				grid(p, r, y.PeekTicks(4))
				stacks := stackedValues(data)
				n := 0
				for _, rows := range stacks {
					n = max(n, len(rows))
				}
				if n == 0 {
					return
				}
				xs := uniform(n)
				sc := y.Peek()
				for k := len(stacks) - 1; k >= 0; k-- {
					lo, hi := make([]float32, n), make([]float32, n)
					for i := range n {
						seg := stacks[k][i]
						lo[i], hi[i] = sc.At(seg.Lo), sc.At(seg.Hi)
					}
					col := seriesColor(series[k], k)
					if chosen := active.Peek(); chosen >= 0 && chosen != k {
						col = col.Alpha(0.28)
					}
					p.FillPath(chart.Area(r, xs, lo, hi, chart.CurveMonotone), col)
					p.StrokePath(chart.Line(r, xs, hi, chart.CurveLinear), 1, col.Alpha(0.8))
				}
				if i := hover.Peek(); i >= 0 && i < n {
					x := chart.X(r, xs[i])
					p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.TextMuted)
				}
			})
			chart.Select(area, chart.Selection{
				Index: hover,
				Xs: func() []float32 {
					n := 0
					for _, sr := range series {
						n = max(n, len(data(sr.Values)))
					}
					return uniform(n)
				},
				Label:    "Streamgraph",
				Describe: func(i int) string { return fmt.Sprintf("Week %d", i+1) },
			})
			reads := []func(){func() { _ = y.Get() }, func() { _ = active.Get() }, func() { _ = hover.Get() }}
			for _, sr := range series {
				reads = append(reads, readValues(sr.Values))
			}
			follow(area, reads...)
		}).Style(s.Height(210), s.MinWidth(0))
		ui.Text(func() string {
			i := hover.Get()
			if i < 0 {
				return "Hover a week, or choose a layer to isolate it"
			}
			k := active.Get()
			if k < 0 {
				k = 0
			}
			if k >= len(series) {
				return fmt.Sprintf("Week %d", i+1)
			}
			return fmt.Sprintf("Week %d · %s %s", i+1, series[k].Label, fmtNum(valueAt(dataAt(series[k].Values), i)))
		}).Style(s.FontSize(11), myarc.MutedStyle)
	})
	return root
}

// Segment is a value's stretch in a stack, used by the streamgraph's
// stacked bands.
type Segment = chart.Segment

func dataAt(v Values) []float64 {
	if v == nil {
		return nil
	}
	return v.Get()
}

// RidgeGroup is one distribution of a ridgeline: Values are the samples
// whose density makes the curve.
type RidgeGroup struct {
	Label  string
	Values []float64
	Color  s.Color
}

// RidgeDataset is a complete set of ridges, switchable in one step.
type RidgeDataset struct {
	Label  string
	Groups []RidgeGroup
}

const ridgeSamples = 48

func density(values []float64, n int) []float32 {
	out := make([]float32, n)
	if len(values) == 0 {
		return out
	}
	lo, hi := chart.Extent(values...)
	if math.IsNaN(lo) || math.IsInf(lo, 0) || math.IsNaN(hi) || math.IsInf(hi, 0) {
		return out
	}
	if lo == hi {
		out[n/2] = 1
		return out
	}
	span := hi - lo
	band := span / math.Sqrt(float64(len(values))) / 2
	if band <= 0 {
		band = span / 10
	}
	for i := range out {
		x := lo + span*float64(i)/float64(n-1)
		sum := 0.0
		for _, v := range values {
			if math.IsNaN(v) {
				continue
			}
			d := (x - v) / band
			sum += math.Exp(-0.5 * d * d)
		}
		out[i] = float32(sum)
	}
	peak := 0.0
	for _, v := range out {
		peak = max(peak, float64(v))
	}
	if peak > 0 {
		for i := range out {
			out[i] /= float32(peak)
		}
	}
	return out
}

// Ridgeline shows overlapping distributions, one ridge per group. Arc's
// ridgeline has no MyGo widget: densities are sampled into paths and painted
// in a Draw function, while a Watch morphs them between datasets on switch.
func Ridgeline(datasets ...RidgeDataset) ui.Element {
	if len(datasets) == 0 {
		return ui.Text("No datasets")
	}
	slots := 0
	for _, ds := range datasets {
		slots = max(slots, len(ds.Groups))
	}
	if slots == 0 {
		return ui.Text("No ridges")
	}
	sample := func(i int) [][]float32 {
		out := make([][]float32, slots)
		for g := range out {
			out[g] = make([]float32, ridgeSamples)
		}
		if i < 0 || i >= len(datasets) {
			return out
		}
		for g, group := range datasets[i].Groups {
			out[g] = density(group.Values, ridgeSamples)
		}
		return out
	}
	progress := ui.NewAnimated(1, slowEase())
	from, to := sample(0), sample(0)
	current := func() [][]float32 {
		t := float64(progress.Peek())
		out := make([][]float32, slots)
		for g := range out {
			out[g] = make([]float32, ridgeSamples)
			for i := range out[g] {
				out[g][i] = from[g][i] + (to[g][i]-from[g][i])*float32(t)
			}
		}
		return out
	}
	active := ui.NewSignal(0)
	hoverGroup := ui.NewSignal(-1)
	hoverX := ui.NewSignal(-1)
	ui.Watch(active.Get, func(i, _ int) {
		from = current()
		to = sample(i)
		progress.Jump(0)
		progress.Animate(1, slowEase())
	})

	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(8)))
	root.Children(func() {
		ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true))).Children(func() {
			for i, ds := range datasets {
				ui.Button(ds.Label).Style(s.Dynamic(func() s.Attr {
					bg := s.Palette.Surface
					if active.Get() == i {
						bg = s.Palette.Accent.Alpha(0.16)
					}
					return s.Of(myarc.ControlStyle(myarc.VariantSecondary, myarc.SizeSM), s.Background(bg))
				})).OnClick(func() { active.Set(i) })
			}
		})
		var area ui.Element
		area = ui.Box().Label("Ridgeline chart").Style(s.Of(s.Height(210), s.MinWidth(0)))
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			cur := current()
			xs := uniform(ridgeSamples)
			for g := slots - 1; g >= 0; g-- {
				baseline := 0.06 + 0.82*float32(g)/float32(slots)
				if hoverGroup.Peek() == g {
					baseline += 0.025
				}
				lo, hi := make([]float32, ridgeSamples), make([]float32, ridgeSamples)
				height := 0.9 / float32(slots) * 1.8
				for i := range lo {
					lo[i] = baseline
					hi[i] = min(1, baseline+cur[g][i]*height)
				}
				col := seriesPalette[g%len(seriesPalette)]
				if g < len(datasets[max(0, active.Peek())].Groups) {
					if c := datasets[active.Peek()].Groups[g].Color; c.IsSet() {
						col = c
					}
				}
				if picked := hoverGroup.Peek(); picked >= 0 && picked != g {
					col = col.Alpha(0.45)
				}
				p.FillPath(chart.Area(r, xs, lo, hi, chart.CurveMonotone), col.Alpha(0.7))
				p.StrokePath(chart.Line(r, xs, hi, chart.CurveLinear), 1.2, col)
			}
			if i := hoverX.Peek(); i >= 0 && i < ridgeSamples && hoverGroup.Peek() >= 0 {
				p.Line(chart.X(r, xs[i]), r.Y, chart.X(r, xs[i]), r.Y+r.H, 1, s.Palette.TextMuted)
			}
		})
		area.OnPointerMove(func(x, y float32) {
			r := area.Bounds()
			if r.H <= 0 || r.W <= 0 {
				return
			}
			up := clamp01((r.H - y) / r.H)
			hoverGroup.Set(max(0, min(slots-1, int(up/0.88*float32(slots)))))
			hoverX.Set(chart.Nearest(uniform(ridgeSamples), x/r.W))
		})
		area.OnHover(func(in bool) {
			if !in {
				hoverGroup.Set(-1)
				hoverX.Set(-1)
			}
		})
		follow(area, func() { _ = progress.Get() }, func() { _ = active.Get() },
			func() { _ = hoverGroup.Get() }, func() { _ = hoverX.Get() })
		ui.Text(func() string {
			i, k := hoverGroup.Get(), active.Get()
			if i < 0 || i >= slots || k < 0 || k >= len(datasets) || i >= len(datasets[k].Groups) {
				return "Hover a ridge for its quartiles"
			}
			q1, mid, q3 := quantiles(datasets[k].Groups[i].Values)
			return fmt.Sprintf("%s · Q1 %s · median %s · Q3 %s", datasets[k].Groups[i].Label, fmtNum(q1), fmtNum(mid), fmtNum(q3))
		}).Style(s.FontSize(11), myarc.MutedStyle)
		ui.Dynamic(func() {
			k := active.Get()
			if k < 0 || k >= len(datasets) {
				return
			}
			ui.Row().Style(s.Of(s.Gap(10), s.Wrap(true))).Children(func() {
				for i, group := range datasets[k].Groups {
					col := group.Color
					if !col.IsSet() {
						col = seriesPalette[i%len(seriesPalette)]
					}
					ui.Row().Style(s.Gap(4)).Children(func() {
						ui.Box().Style(s.Of(s.Width(8), s.Height(8), s.Radius(2), s.Background(col)))
						ui.Text(group.Label).Style(s.FontSize(10), myarc.MutedStyle)
					})
				}
			})
		})
	})
	return root
}

// BrushChart is a dense time series with an overview strip: drag the window
// to zoom, drag either handle to resize, and read events in place. MyGo has
// no brush widget, so both strips are Draw functions bound to a pair of
// fraction signals, with keyboard movement on the overview.
func BrushChart(values Values, events Values, labels []string) ui.Element {
	lo := ui.NewSignal(float32(0))
	hi := ui.NewSignal(float32(1))
	drag := ui.NewSignal(0) // 0 none, 1 move, 2 left handle, 3 right handle
	hover := ui.NewSignal(-1)
	labelAt := func(i int) string {
		if i >= 0 && i < len(labels) {
			return labels[i]
		}
		return fmt.Sprintf("%d", i+1)
	}
	window := func(n int) (start, end int) {
		last := max(n-1, 0)
		start = int(math.Round(float64(lo.Peek()) * float64(last)))
		end = int(math.Round(float64(hi.Peek()) * float64(last)))
		if end <= start {
			end = min(last, start+1)
		}
		return
	}

	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(6)))
	root.Children(func() {
		var main, overview ui.Element
		main = ui.Box().Label("Zoomed time series").Style(s.Of(s.Height(160), s.MinWidth(0)))
		main.Draw(func(p *ui.Painter, r ui.Rect) {
			vs := data(values)
			if len(vs) == 0 {
				return
			}
			start, end := window(len(vs))
			end = min(end, len(vs)-1)
			visible := vs[start : end+1]
			sc := scaleFor(visible)
			xs, ys := uniform(len(visible)), fractions(sc, visible)
			p.Clip(r, 0, func() {
				grid(p, r, sc.Ticks(4))
				p.FillPath(chart.Area(r, xs, nil, ys, chart.CurveMonotone), s.Palette.Accent.Alpha(0.12))
				p.StrokePath(chart.Line(r, xs, ys, chart.CurveMonotone), 2, s.Palette.Accent)
				for i, at := range data(events) {
					if math.IsNaN(at) || i < start || i > end {
						continue
					}
					p.Line(chart.X(r, xs[i-start]), r.Y, chart.X(r, xs[i-start]), r.Y+r.H, 1, s.Palette.Warning.Alpha(0.6))
				}
				if h := hover.Peek(); h >= start && h <= end {
					x := chart.X(r, xs[h-start])
					p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.BorderStrong)
					dot(p, x, chart.Y(r, ys[h-start]), 3.5, s.Palette.Accent)
				}
			})
		})
		main.OnPointerMove(func(x, _ float32) {
			vs := data(values)
			if len(vs) == 0 || main.Bounds().W <= 0 {
				return
			}
			start, end := window(len(vs))
			f := clamp01(x / main.Bounds().W)
			hover.Set(min(len(vs)-1, start+int(f*float32(end-start))))
		})
		main.OnHover(func(in bool) {
			if !in {
				hover.Set(-1)
			}
		})

		overview = ui.Box().Label("Brush overview: drag or use arrow keys").Style(s.Of(s.Height(56), s.MinWidth(0)))
		overview.Draw(func(p *ui.Painter, r ui.Rect) {
			vs := data(values)
			if len(vs) == 0 {
				return
			}
			sc := scaleFor(vs)
			xs, ys := uniform(len(vs)), fractions(sc, vs)
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}, s.Palette.Surface, 4)
			p.Clip(r, 4, func() {
				p.StrokePath(chart.Line(r, xs, ys, chart.CurveLinear), 1.5, s.Palette.TextMuted.Alpha(0.8))
				x0, x1 := chart.X(r, lo.Peek()), chart.X(r, hi.Peek())
				p.Fill(ui.Rect{X: x0, Y: r.Y, W: max(1, x1-x0), H: r.H}, s.Palette.Accent.Alpha(0.14), 3)
				p.Border(ui.Rect{X: x0, Y: r.Y, W: max(1, x1-x0), H: r.H}, s.Palette.Accent, 1, 3)
				p.Fill(ui.Rect{X: x0 - 2, Y: r.Y + r.H/2 - 8, W: 4, H: 16}, s.Palette.Accent, 2)
				p.Fill(ui.Rect{X: x1 - 2, Y: r.Y + r.H/2 - 8, W: 4, H: 16}, s.Palette.Accent, 2)
			})
		})
		overview.Focusable().OnPointer(func(e ui.PointerEvent) {
			w := overview.Bounds().W
			if w <= 0 {
				return
			}
			f := clamp01(e.X / w)
			grip := 7 / w
			switch e.Kind {
			case ui.PointerPress:
				switch {
				case math.Abs(float64(f-lo.Peek())) <= float64(grip):
					drag.Set(2)
				case math.Abs(float64(f-hi.Peek())) <= float64(grip):
					drag.Set(3)
				case f > lo.Peek() && f < hi.Peek():
					drag.Set(1)
				default:
					lo.Set(min(f, 0.98))
					hi.Set(max(f+0.02, lo.Peek()))
					drag.Set(3)
				}
			case ui.PointerMove:
				switch drag.Peek() {
				case 1:
					width := hi.Peek() - lo.Peek()
					start := clamp01(f - width/2)
					lo.Set(start)
					hi.Set(clamp01(start + width))
				case 2:
					lo.Set(min(f, hi.Peek()-0.02))
				case 3:
					hi.Set(max(f, lo.Peek()+0.02))
				}
			case ui.PointerRelease, ui.PointerCancel:
				drag.Set(0)
			}
		}).OnKey(func(k ui.KeyEvent) bool {
			step := float32(0.05)
			a, b := lo.Peek(), hi.Peek()
			switch k.Key {
			case ui.KeyLeft:
				a, b = clamp01(a-step), clamp01(b-step)
			case ui.KeyRight:
				a, b = clamp01(a+step), clamp01(b+step)
			case ui.KeyHome:
				a, b = 0, 1
			default:
				return false
			}
			if b <= a {
				b = min(1, a+0.02)
			}
			lo.Set(a)
			hi.Set(b)
			return true
		})
		reads := []func(){
			func() { _ = lo.Get() }, func() { _ = hi.Get() }, func() { _ = hover.Get() },
			readValues(values),
		}
		if events != nil {
			reads = append(reads, readValues(events))
		}
		follow(main, reads...)
		follow(overview, func() { _ = lo.Get() }, func() { _ = hi.Get() }, readValues(values))

		ui.Text(func() string {
			vs := readSignalValues(values)
			start, end := 0, len(vs)-1
			if len(vs) > 0 {
				start = int(math.Round(float64(lo.Get()) * float64(len(vs)-1)))
				end = int(math.Round(float64(hi.Get()) * float64(len(vs)-1)))
			}
			if h := hover.Get(); h >= 0 && h < len(vs) {
				return fmt.Sprintf("%s → %s · %s: %s", labelAt(start), labelAt(end), labelAt(h), fmtNum(valueAt(vs, h)))
			}
			return fmt.Sprintf("%s → %s · drag the overview to zoom", labelAt(start), labelAt(end))
		}).Style(s.FontSize(11), myarc.MutedStyle)
	})
	return root
}
