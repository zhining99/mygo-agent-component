package charts

import (
	"fmt"
	"math"
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	myarc "github.com/zhining99/mygo-agent-component"
)

// DonutSlice is one arc of a donut, with its own value signal.
type DonutSlice struct {
	Label string
	Value *ui.Signal[float64]
	Color s.Color
}

// DonutChart shows parts of a whole whose arcs morph as values change, with
// the active value rolling into the middle. MyGo's chart.Sector paints the
// arcs; Animated values move them, and the center stays a bound text element.
func DonutChart(slices ...DonutSlice) ui.Element {
	anims := make([]*ui.Animated, len(slices))
	for i, part := range slices {
		part := part
		if part.Value == nil {
			continue
		}
		anims[i] = ui.AnimateTo(func() float32 {
			return float32(max(0, part.Value.Get()))
		}, ease())
	}
	active := ui.NewSignal(-1)

	values := func(peek bool) []float64 {
		out := make([]float64, len(slices))
		for i, part := range slices {
			if peek {
				if anims[i] != nil {
					out[i] = float64(anims[i].Peek())
				} else if part.Value != nil {
					out[i] = max(0, part.Value.Peek())
				}
				continue
			}
			if part.Value != nil {
				out[i] = max(0, part.Value.Get())
			}
		}
		return out
	}
	sectors := func(peek bool) []chart.Slice { return chart.Pie(values(peek), 0.02) }
	geometry := func(r ui.Rect) (cx, cy, inner, outer float32) {
		cx, cy = r.X+r.W/2, r.Y+r.H/2
		outer = min(r.W, r.H)/2 - 5
		inner = outer * 0.62
		return
	}
	share := func(i int) float64 {
		vs := values(false)
		total := 0.0
		for _, v := range vs {
			total += v
		}
		if i < 0 || i >= len(vs) || total <= 0 {
			return 0
		}
		return vs[i] / total
	}

	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(10)))
	root.Children(func() {
		var ring ui.Element
		ui.Box().Style(s.Of(s.Position(s.Relative), s.Height(190), s.MinWidth(0))).Children(func() {
			ring = ui.Box().Style(s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill)))
			ring.Label(func() string {
				i := active.Get()
				if i >= 0 && i < len(slices) {
					return fmt.Sprintf("%s: %.0f%%", slices[i].Label, 100*share(i))
				}
				return "Donut chart"
			})
			ring.Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy, inner, outer := geometry(r)
				if outer <= 0 {
					return
				}
				for i, arc := range sectors(true) {
					o := outer
					if active.Peek() == i {
						o += 4
					}
					col := slices[i].Color
					if !col.IsSet() {
						col = seriesPalette[i%len(seriesPalette)]
					}
					if active.Peek() >= 0 && active.Peek() != i {
						col = col.Alpha(0.4)
					}
					p.FillPath(chart.Sector(cx, cy, inner, o, arc), col)
				}
			})
			hit := func(x, y float32) {
				r := ring.Bounds()
				if r.W <= 0 || r.H <= 0 {
					return
				}
				_, _, inner, outer := geometry(r)
				if i, ok := chart.SliceAt(sectors(true), x-r.W/2, y-r.H/2, inner, outer); ok {
					active.Set(i)
				} else {
					active.Set(-1)
				}
			}
			ring.OnPointerMove(hit)
			ring.OnHover(func(in bool) {
				if !in {
					active.Set(-1)
				}
			})
			ring.Focusable().OnKey(func(k ui.KeyEvent) bool {
				n := len(slices)
				if n == 0 {
					return false
				}
				i := active.Peek()
				switch k.Key {
				case ui.KeyRight, ui.KeyDown:
					i++
				case ui.KeyLeft, ui.KeyUp:
					i--
				case ui.KeyEscape:
					active.Set(-1)
					return true
				default:
					return false
				}
				active.Set((i + n) % n)
				return true
			})
			ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center),
			)).IgnoreInput(true).Children(func() {
				ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(0))).Children(func() {
					ui.Text(func() string {
						i := active.Get()
						if i < 0 || i >= len(slices) {
							return "Total"
						}
						return slices[i].Label
					}).Style(s.FontSize(11), myarc.MutedStyle, s.NoWrap(true))
					ui.Text(func() string {
						i := active.Get()
						if i < 0 || i >= len(slices) {
							return ""
						}
						return fmt.Sprintf("%.0f%%", 100*share(i))
					}).Style(s.FontSize(24), s.FontWeight(s.Semibold))
				})
			})
		})
		ui.Row().Style(s.Of(s.Gap(12), s.Wrap(true))).Children(func() {
			for i, part := range slices {
				col := part.Color
				if !col.IsSet() {
					col = seriesPalette[i%len(seriesPalette)]
				}
				ui.Row().Style(s.Of(s.Gap(5), s.Align(s.Center))).Children(func() {
					ui.Box().Style(s.Of(s.Width(8), s.Height(8), s.Radius(2), s.Background(col)))
					ui.Text(func() string {
						return fmt.Sprintf("%s %.0f%%", part.Label, 100*share(i))
					}).Style(s.FontSize(11), myarc.MutedStyle)
				})
			}
		})
		reads := []func(){func() { _ = active.Get() }}
		for _, a := range anims {
			if a != nil {
				reads = append(reads, func() { _ = a.Get() })
			}
		}
		follow(ring, reads...)
	})
	return root
}

// ActivityHeatmap is one square per day of activity, in columns of seven.
// Arc's calendar-like grid has no MyGo widget, so the squares are ordinary
// elements in a grid: each one binds its fill and tooltip to the day's
// count, and a transition softens color changes.
func ActivityHeatmap(counts Values, weeks int) ui.Element {
	if weeks <= 0 {
		weeks = 52
	}
	at := func(i int, read func() []float64) float64 {
		vs := read()
		if i < 0 || i >= len(vs) || math.IsNaN(vs[i]) {
			return 0
		}
		return vs[i]
	}
	getAt := func(i int) float64 {
		return at(i, func() []float64 {
			if counts == nil {
				return nil
			}
			return counts.Get()
		})
	}
	heatColor := func(n float64) s.Color {
		switch {
		case n <= 0:
			return s.Palette.Border.Alpha(0.45)
		case n < 2:
			return s.Palette.Accent.Alpha(0.3)
		case n < 4:
			return s.Palette.Accent.Alpha(0.55)
		case n < 7:
			return s.Palette.Accent.Alpha(0.78)
		default:
			return s.Palette.Accent
		}
	}
	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(8)))
	root.Children(func() {
		ui.Text(func() string {
			total := 0.0
			if counts != nil {
				for _, v := range counts.Get() {
					if !math.IsNaN(v) {
						total += v
					}
				}
			}
			return fmt.Sprintf("%.0f contributions", total)
		}).Style(s.FontSize(12), myarc.MutedStyle)
		ui.Row().Style(s.Of(s.Gap(2), s.Align(s.Start))).Children(func() {
			ui.For(func() []int {
				n := 0
				if counts != nil {
					n = len(counts.Get())
				}
				cols := min(weeks, (n+6)/7)
				out := make([]int, cols)
				for i := range out {
					out[i] = i
				}
				return out
			}, func(w int) int { return w }, func(w int) {
				ui.Column().Style(s.Of(s.Gap(2), s.NoShrink(true))).Children(func() {
					for d := range 7 {
						day := w*7 + d
						ui.Box().Style(s.Of(
							s.Width(10), s.Height(10), s.Radius(2),
							s.Background(func() s.Color { return heatColor(getAt(day)) }),
							ui.Animate(myarc.SmoothTransition()),
						)).Label(func() string {
							return fmt.Sprintf("Day %d: %.0f contributions", day+1, getAt(day))
						}).Tooltip(func() string {
							return fmt.Sprintf("Day %d: %.0f contributions", day+1, getAt(day))
						})
					}
				})
			})
		})
		ui.Row().Style(s.Gap(3)).Children(func() {
			ui.Text("Less").Style(s.FontSize(10), myarc.MutedStyle)
			for _, n := range []float64{0, 1, 3, 5, 8} {
				ui.Box().Style(s.Of(s.Width(9), s.Height(9), s.Radius(2), s.Background(heatColor(n))))
			}
			ui.Text("More").Style(s.FontSize(10), myarc.MutedStyle)
		})
	})
	return root
}

// WaffleGroup is one color of a ten-by-ten unit chart. Share is a fraction
// from 0 to 1 and is followed as it changes.
type WaffleGroup struct {
	Label string
	Share *ui.Signal[float64]
	Color s.Color
}

type waffleCell struct {
	Group int
	Col   int
	Row   int
}

// WaffleChart is Arc's hundred-cell unit chart: each cell is one percent,
// and cells move to their new place and color when a share changes. The grid
// is made of bound boxes with a position-and-color transition, so MyGo keeps
// the same cells instead of rebuilding them.
func WaffleChart(groups ...WaffleGroup) ui.Element {
	shareAt := func(i int, read func(*ui.Signal[float64]) float64) float64 {
		if i < 0 || i >= len(groups) || groups[i].Share == nil {
			return 0
		}
		return float64(clamp01(float32(read(groups[i].Share))))
	}
	colorAt := func(i int) s.Color {
		if i < 0 || i >= len(groups) {
			return s.Palette.Border.Alpha(0.25)
		}
		if groups[i].Color.IsSet() {
			return groups[i].Color
		}
		return seriesPalette[i%len(seriesPalette)]
	}
	cells := ui.NewMemoFunc(func() []waffleCell {
		floor := make([]int, len(groups))
		frac := make([]float64, len(groups))
		total := 0
		for i := range groups {
			v := 100 * float64(shareAt(i, func(sh *ui.Signal[float64]) float64 { return sh.Get() }))
			floor[i] = int(math.Floor(v))
			frac[i] = v - float64(floor[i])
			total += floor[i]
		}
		// Hand the leftover cells to the largest remainders.
		for total < 100 {
			best, bestFrac := -1, -1.0
			for i := range groups {
				if floor[i] < 100 && frac[i] > bestFrac {
					best, bestFrac = i, frac[i]
				}
			}
			if best < 0 || bestFrac <= 0 {
				break
			}
			floor[best]++
			frac[best] = 0
			total++
		}
		out := make([]waffleCell, 0, 100)
		for i, count := range floor {
			for range count {
				k := len(out)
				out = append(out, waffleCell{Group: i, Col: k % 10, Row: k / 10})
			}
		}
		for len(out) < 100 {
			k := len(out)
			out = append(out, waffleCell{Group: -1, Col: k % 10, Row: k / 10})
		}
		return out
	}, slices.Equal)

	move := &ui.Transition{Animation: ui.Animation{Duration: myarc.DurationSlow, Ease: ui.EaseOut}, Position: true, Size: true}
	tint := &ui.Transition{Animation: ui.Animation{Duration: myarc.DurationNormal}, Colors: true, Radius: true}
	indices := make([]int, 100)
	for i := range indices {
		indices[i] = i
	}
	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(10)))
	root.Children(func() {
		ui.Box().Style(s.Of(s.Position(s.Relative), s.Height(200), s.MinWidth(0), s.AspectRatio(1))).Children(func() {
			ui.For(indices, func(i int) int { return i }, func(i int) {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					c := cells.Get()[i]
					return s.Of(
						s.Position(s.Absolute), s.Left(s.Percent(float32(c.Col)*10)), s.Top(s.Percent(float32(c.Row)*10)),
						s.Width(s.Percent(10)), s.Height(s.Percent(10)), s.Padding(1), ui.Animate(move),
					)
				})).Children(func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						c := cells.Get()[i]
						return s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Radius(2), s.Background(colorAt(c.Group)), ui.Animate(tint))
					}))
				})
			})
		})
		ui.Row().Style(s.Of(s.Gap(12), s.Wrap(true))).Children(func() {
			for i, group := range groups {
				ui.Row().Style(s.Gap(5)).Children(func() {
					ui.Box().Style(s.Of(s.Width(8), s.Height(8), s.Radius(2), s.Background(colorAt(i))))
					ui.Text(func() string {
						return fmt.Sprintf("%s %.0f%%", group.Label, 100*shareAt(i, func(sh *ui.Signal[float64]) float64 { return sh.Get() }))
					}).Style(s.FontSize(11), myarc.MutedStyle)
				})
			}
		})
	})
	return root
}

// TreeItem is a node of a treemap. Value is used as its weight; when Value
// is zero the sum of its children's weights is used instead.
type TreeItem struct {
	Name     string
	Value    float64
	Children []TreeItem
	Color    s.Color
}

// NewTreeItems returns a signal of items for a Treemap.
func NewTreeItems(items ...TreeItem) *ui.Signal[[]TreeItem] {
	return ui.NewSignalFunc(slices.Clone(items), func(a, b []TreeItem) bool { return reflect.DeepEqual(a, b) })
}

type treeTile struct {
	Name        string
	Value       float64
	X, Y, W, H  float32
	Color       s.Color
	Index       int
	HasChildren bool
}

type treeInput struct {
	name  string
	value float64
	index int
	color s.Color
	kids  bool
}

func treeValue(item TreeItem) float64 {
	if item.Value > 0 {
		return item.Value
	}
	total := 0.0
	for _, child := range item.Children {
		total += treeValue(child)
	}
	return total
}

// treeLevel follows path from roots, treating a single root as the level
// shown at the start: a treemap of one named tree opens on its children.
func treeLevel(roots []TreeItem, path []int) ([]TreeItem, []string) {
	current, names := roots, []string{"All"}
	if len(roots) == 1 && len(roots[0].Children) > 0 {
		current = roots[0].Children
		name := roots[0].Name
		if name == "" {
			name = "All"
		}
		names = []string{name}
	}
	for _, step := range path {
		if step < 0 || step >= len(current) {
			break
		}
		names = append(names, current[step].Name)
		current = current[step].Children
	}
	return current, names
}

// squarify lays weighted items out in a rectangle by the Bruls rule: each
// row is chosen to keep the tiles as close to squares as possible.
func squarify(items []treeInput, x, y, w, h float32) []treeTile {
	slices.SortStableFunc(items, func(a, b treeInput) int {
		switch {
		case a.value > b.value:
			return -1
		case a.value < b.value:
			return 1
		}
		return 0
	})
	total := 0.0
	for _, item := range items {
		total += item.value
	}
	if total <= 0 || w <= 0 || h <= 0 {
		return nil
	}
	areas := make([]float64, len(items))
	for i, item := range items {
		areas[i] = item.value / total * float64(w*h)
	}
	worst := func(row []int) float64 {
		sum, lo, hi := 0.0, math.Inf(1), math.Inf(-1)
		for _, j := range row {
			sum += areas[j]
			lo, hi = min(lo, areas[j]), max(hi, areas[j])
		}
		if lo <= 0 || sum <= 0 {
			return math.Inf(1)
		}
		short := float64(min(w, h))
		return max(short*short*hi/(sum*sum), sum*sum/(short*short*lo))
	}
	out := make([]treeTile, 0, len(items))
	for next := 0; next < len(items); {
		row := []int{next}
		for next+len(row) < len(items) {
			candidate := append(slices.Clone(row), next+len(row))
			if worst(candidate) > worst(row) {
				break
			}
			row = candidate
		}
		sum := 0.0
		for _, j := range row {
			sum += areas[j]
		}
		if w >= h {
			stripW := float32(sum) / h
			cy := y
			for k, j := range row {
				height := float32(areas[j]) / max(stripW, 1e-6)
				if k == len(row)-1 {
					height = y + h - cy
				}
				out = append(out, treeTile{
					Name: items[j].name, Value: items[j].value, Color: items[j].color,
					X: x / 100, Y: cy / 100, W: stripW / 100, H: height / 100,
					Index: items[j].index, HasChildren: items[j].kids,
				})
				cy += height
			}
			x, w = x+stripW, w-stripW
		} else {
			stripH := float32(sum) / w
			cx := x
			for k, j := range row {
				width := float32(areas[j]) / max(stripH, 1e-6)
				if k == len(row)-1 {
					width = x + w - cx
				}
				out = append(out, treeTile{
					Name: items[j].name, Value: items[j].value, Color: items[j].color,
					X: cx / 100, Y: y / 100, W: width / 100, H: stripH / 100,
					Index: items[j].index, HasChildren: items[j].kids,
				})
				cx += width
			}
			y, h = y+stripH, h-stripH
		}
		next += len(row)
	}
	return out
}

// Treemap is a squarified treemap you can drill into. MyGo has no treemap
// widget: tiles are absolutely placed elements bound to a memo of their
// geometry, so a click on a tile grows its children into the same view.
func Treemap(items *ui.Signal[[]TreeItem]) ui.Element {
	path := ui.NewSignalFunc[[]int](nil, slices.Equal)
	tiles := ui.NewMemoFunc(func() []treeTile {
		roots := []TreeItem(nil)
		if items != nil {
			roots = items.Get()
		}
		current, _ := treeLevel(roots, path.Get())
		inputs := make([]treeInput, 0, len(current))
		for i, item := range current {
			inputs = append(inputs, treeInput{
				name: item.Name, value: treeValue(item), index: i,
				color: item.Color, kids: len(item.Children) > 0,
			})
		}
		out := squarify(inputs, 0, 0, 100, 100)
		for i := range out {
			if !out[i].Color.IsSet() {
				out[i].Color = seriesPalette[i%len(seriesPalette)]
			}
		}
		return out
	}, func(a, b []treeTile) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	crumbs := ui.NewMemoFunc(func() []string {
		roots := []TreeItem(nil)
		if items != nil {
			roots = items.Get()
		}
		_, names := treeLevel(roots, path.Get())
		return names
	}, slices.Equal)

	transition := &ui.Transition{
		Animation: ui.Animation{Duration: myarc.DurationSlow, Ease: ui.EaseOut},
		Position:  true, Size: true, Colors: true, Radius: true,
	}
	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(8)))
	root.Children(func() {
		ui.Breadcrumbs(crumbs, func(i int) {
			steps := path.Peek()
			if i <= 0 {
				path.Set(nil)
				return
			}
			if i-1 <= len(steps) {
				path.Set(slices.Clone(steps[:i-1]))
			}
		})
		ui.Box().Style(s.Of(s.Position(s.Relative), s.Height(280), s.MinWidth(0), s.Radius(8), s.Background(s.Palette.Background))).Children(func() {
			ui.ForStore(tiles, func(t treeTile) string { return t.Name }, func(tile *ui.Store[treeTile]) {
				el := ui.Box()
				el.Label(func() string {
					t := tile.Get()
					return fmt.Sprintf("%s: %s", t.Name, fmtNum(t.Value))
				})
				el.Style(s.Dynamic(func() s.Attr {
					t := tile.Get()
					return s.Of(
						s.Position(s.Absolute), s.Left(s.Percent(t.X*100)), s.Top(s.Percent(t.Y*100)),
						s.Width(s.Percent(t.W*100)), s.Height(s.Percent(t.H*100)),
						s.Background(t.Color), s.Radius(6), s.Padding(6),
						s.TextColor(s.Palette.AccentText), ui.Animate(transition),
					)
				}))
				el.OnClick(func() {
					t := tile.Peek()
					if !t.HasChildren {
						return
					}
					next := append(slices.Clone(path.Peek()), t.Index)
					path.Set(next)
				})
				el.Tooltip(func() string {
					t := tile.Get()
					return fmt.Sprintf("%s: %s", t.Name, fmtNum(t.Value))
				})
				el.Children(func() {
					ui.Text(tile.Select(func(t *treeTile) string { return t.Name })).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.NoWrap(true))
					ui.Text(tile.Select(func(t *treeTile) string { return fmtNum(t.Value) })).Style(s.FontSize(11))
				})
			})
		})
	})
	return root
}

// SlopeDataset gives the before and after values of a slope chart.
type SlopeDataset struct {
	Label string
	From  []float64
	To    []float64
}

type slopePoint struct{ from, to float32 }

// SlopeChart draws before and after on two axes; lines slide to a new slope
// when the dataset changes, and the rank change sits beside each value.
// MyGo has no slope graph, so the lines are painted while the labels stay
// bound elements placed along the animated positions.
func SlopeChart(labels []string, datasets ...SlopeDataset) ui.Element {
	if len(datasets) == 0 {
		return ui.Text("No datasets")
	}
	y := scaleFor(allValues(datasets)...)
	active := ui.NewSignal(0)
	progress := ui.NewAnimated(1, slowEase())
	sample := func(i int) []slopePoint {
		if i < 0 || i >= len(datasets) {
			return nil
		}
		ds := datasets[i]
		out := make([]slopePoint, len(labels))
		for row := range labels {
			from, to := valueAt(ds.From, row), valueAt(ds.To, row)
			out[row] = slopePoint{float32(y.At(from)), float32(y.At(to))}
		}
		return out
	}
	from := sample(0)
	to := append([]slopePoint(nil), from...)
	current := func() []slopePoint {
		t := float32(progress.Peek())
		out := make([]slopePoint, len(to))
		for i := range to {
			a, b := slopePoint{}, slopePoint{}
			if i < len(from) {
				a = from[i]
			}
			b = to[i]
			out[i] = slopePoint{
				from: a.from + (b.from-a.from)*t,
				to:   a.to + (b.to-a.to)*t,
			}
		}
		return out
	}
	rank := func(vs []float64, i int) int {
		rank := 1
		v := valueAt(vs, i)
		for j := range labels {
			if j != i && valueAt(vs, j) > v {
				rank++
			}
		}
		return rank
	}
	rankText := func(i int) string {
		idx := active.Get()
		if idx < 0 || idx >= len(datasets) {
			return ""
		}
		ds := datasets[idx]
		delta := rank(ds.From, i) - rank(ds.To, i)
		switch {
		case delta > 0:
			return fmt.Sprintf(" ↑%d", delta)
		case delta < 0:
			return fmt.Sprintf(" ↓%d", -delta)
		}
		return ""
	}
	ui.Watch(active.Get, func(i, _ int) {
		if i < 0 || i >= len(datasets) {
			return
		}
		from = current()
		to = sample(i)
		progress.Jump(0)
		progress.Animate(1, slowEase())
	})

	root := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(8)))
	root.Children(func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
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
		ui.Box().Style(s.Of(s.Position(s.Relative), s.Height(240), s.MinWidth(0))).Children(func() {
			var plot ui.Element
			plot = ui.Box().Style(s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill)))
			plot.Label("Before and after by item")
			plot.Draw(func(p *ui.Painter, r ui.Rect) {
				grid(p, r, y.Ticks(4))
				p.Line(chart.X(r, 0.06), r.Y, chart.X(r, 0.06), r.Y+r.H, 1, s.Palette.BorderStrong)
				p.Line(chart.X(r, 0.94), r.Y, chart.X(r, 0.94), r.Y+r.H, 1, s.Palette.BorderStrong)
				points := current()
				for i, pt := range points {
					x0, x1 := chart.X(r, 0.06), chart.X(r, 0.94)
					y0, y1 := chart.Y(r, pt.from), chart.Y(r, pt.to)
					col := seriesPalette[i%len(seriesPalette)]
					path := (&ui.Path{}).MoveTo(x0, y0).LineTo(x1, y1)
					p.StrokePath(path, 2, col)
					dot(p, x0, y0, 4, col)
					dot(p, x1, y1, 4, col)
				}
			})
			follow(plot, func() { _ = progress.Get() }, func() { _ = active.Get() })
			for i, name := range labels {
				col := seriesPalette[i%len(seriesPalette)]
				pos := func(end bool) func() s.Length {
					return func() s.Length {
						pts := current()
						_ = progress.Get()
						if i >= len(pts) {
							return s.Percent(0)
						}
						v := pts[i].from
						if end {
							v = pts[i].to
						}
						return s.Percent((1 - v) * 100)
					}
				}
				ui.Box().Style(s.Of(s.Position(s.Absolute), s.Left(0), s.Top(pos(false)))).Children(func() {
					ui.Row().Style(s.Of(s.Gap(4), s.Align(s.Center))).Children(func() {
						dotBox := ui.Box().Style(s.Of(s.Width(6), s.Height(6), s.Radius(3), s.Background(col)))
						_ = dotBox
						ui.Text(func() string {
							idx := active.Get()
							if idx < 0 || idx >= len(datasets) {
								return name
							}
							return fmt.Sprintf("%s %.0f%s", name, valueAt(datasets[idx].From, i), rankText(i))
						}).Style(s.FontSize(10), s.NoWrap(true))
					})
				})
				ui.Box().Style(s.Of(s.Position(s.Absolute), s.Right(0), s.Top(pos(true)))).Children(func() {
					ui.Text(func() string {
						idx := active.Get()
						if idx < 0 || idx >= len(datasets) {
							return ""
						}
						return fmt.Sprintf("%.0f", valueAt(datasets[idx].To, i))
					}).Style(s.FontSize(10), s.NoWrap(true))
				})
			}
		})
	})
	return root
}

func allValues(datasets []SlopeDataset) [][]float64 {
	out := make([][]float64, 0, 2*len(datasets))
	for _, ds := range datasets {
		out = append(out, ds.From, ds.To)
	}
	return out
}
