package charts_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/components/charts"
)

// mount makes every Tester with less motion, so a value change settles in
// one frame and the assertions stay about bindings rather than timing.
func mount(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, w, h, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(tt.Close)
	return tt
}

func shown(tt *ui.Tester) string { return strings.Join(tt.Texts(), " ") }

func wantText(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if got := shown(tt); !strings.Contains(got, want) {
		t.Fatalf("texts = %q, want %q", got, want)
	}
}

func noUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSparklineFollowsItsSeries(t *testing.T) {
	values := charts.NewValues(1, 2, 3, 4)
	tt := mount(t, func() { charts.Sparkline("Revenue", values) }, 260, 100)
	wantText(t, tt, "Revenue")
	wantText(t, tt, "4.00")
	if _, ok := tt.Find("Revenue trend"); !ok {
		t.Fatal("sparkline has no labelled plot")
	}
	values.Set([]float64{1, 2, 9})
	tt.Frame()
	wantText(t, tt, "9.00")
	noUntracked(t, tt)
}

func TestGaugeAndCounterFollowValue(t *testing.T) {
	value := ui.NewSignal(40.0)
	tt := mount(t, func() {
		ui.Column().Children(func() {
			charts.Gauge("CPU", value, 0, 100)
			charts.AnimatedCounter("Requests", value, 0)
		})
	}, 260, 220)
	wantText(t, tt, "40%")
	wantText(t, tt, "Requests")
	value.Set(75)
	tt.Frame()
	wantText(t, tt, "75%")
	wantText(t, tt, "75")
	noUntracked(t, tt)
}

func TestLineChartReadsSelectedPoint(t *testing.T) {
	values := charts.NewValues(10, 20, 30)
	tt := mount(t, func() {
		charts.LineChart([]string{"Jan", "Feb", "Mar"}, charts.Series{Label: "Sales", Values: values})
	}, 380, 260)
	wantText(t, tt, "Mar")
	area, ok := tt.Find("Line chart")
	if !ok {
		t.Fatal("line chart has no labelled plot")
	}
	tt.MoveTo(ui.Point{X: area.X + area.W*0.9, Y: area.Y + area.H/2})
	tt.Frame()
	wantText(t, tt, "30.00")
	values.Set([]float64{5, 15, 45})
	tt.Frame()
	wantText(t, tt, "45.00")
	noUntracked(t, tt)
}

func TestBarChartReadsHoveredBar(t *testing.T) {
	values := charts.NewValues(10, 20, 30)
	tt := mount(t, func() {
		charts.BarChart([]string{"Jan", "Feb", "Mar"}, charts.Series{Label: "Sales", Values: values})
	}, 380, 260)
	area, ok := tt.Find("Bar chart")
	if !ok {
		t.Fatal("bar chart has no labelled plot")
	}
	tt.MoveTo(ui.Point{X: area.X + area.W*0.9, Y: area.Y + area.H/2})
	tt.Frame()
	wantText(t, tt, "30.00")
	values.Set([]float64{5, 15, 45})
	tt.Frame()
	wantText(t, tt, "45.00")
	noUntracked(t, tt)
}

func TestDonutChartMorphsShares(t *testing.T) {
	a, b := ui.NewSignal(30.0), ui.NewSignal(70.0)
	tt := mount(t, func() {
		charts.DonutChart(
			charts.DonutSlice{Label: "A", Value: a},
			charts.DonutSlice{Label: "B", Value: b},
		)
	}, 320, 280)
	wantText(t, tt, "A 30%")
	wantText(t, tt, "B 70%")
	a.Set(80)
	b.Set(20)
	tt.Frame()
	wantText(t, tt, "A 80%")
	wantText(t, tt, "B 20%")
	ring, ok := tt.Find("Donut chart")
	if !ok {
		t.Fatal("donut has no labelled ring")
	}
	tt.MoveTo(ui.Point{X: ring.X + ring.W/2, Y: ring.Y + 8})
	tt.Frame()
	if _, ok := tt.Find("A: 80%"); !ok {
		t.Errorf("ring did not select the top arc; texts = %q", shown(tt))
	}
	noUntracked(t, tt)
}

func TestActivityHeatmapTotalsDays(t *testing.T) {
	counts := charts.NewValues(1, 0, 3, 5)
	tt := mount(t, func() { charts.ActivityHeatmap(counts, 1) }, 200, 160)
	wantText(t, tt, "9 contributions")
	counts.Set([]float64{2, 2, 2, 2})
	tt.Frame()
	wantText(t, tt, "8 contributions")
	noUntracked(t, tt)
}

func TestStreamgraphIsolatesAndReadsWeek(t *testing.T) {
	a := charts.NewValues(1, 2, 3)
	b := charts.NewValues(3, 2, 1)
	tt := mount(t, func() {
		charts.Streamgraph(
			charts.Series{Label: "A", Values: a},
			charts.Series{Label: "B", Values: b},
		)
	}, 380, 300)
	area, ok := tt.Find("Streamgraph")
	if !ok {
		t.Fatal("streamgraph has no labelled plot")
	}
	tt.MoveTo(ui.Point{X: area.X + area.W*0.9, Y: area.Y + area.H/2})
	tt.Frame()
	wantText(t, tt, "Week 3")
	wantText(t, tt, "A 3.00")
	a.Set([]float64{4, 5, 9})
	tt.Frame()
	wantText(t, tt, "A 9.00")
	noUntracked(t, tt)
}

func TestRidgelineSwitchesDatasets(t *testing.T) {
	datasets := []charts.RidgeDataset{
		{Label: "Q1", Groups: []charts.RidgeGroup{{Label: "Alpha", Values: []float64{1, 2, 3, 4}}}},
		{Label: "Q2", Groups: []charts.RidgeGroup{{Label: "Beta", Values: []float64{5, 6, 7, 8}}}},
	}
	tt := mount(t, func() { charts.Ridgeline(datasets...) }, 420, 320)
	wantText(t, tt, "Alpha")
	if err := tt.Click("Q2"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantText(t, tt, "Beta")
	area, ok := tt.Find("Ridgeline chart")
	if !ok {
		t.Fatal("ridgeline has no labelled plot")
	}
	tt.MoveTo(ui.Point{X: area.X + area.W/2, Y: area.Y + area.H/2})
	tt.Frame()
	wantText(t, tt, "median")
	noUntracked(t, tt)
}

func TestWaffleChartMovesShares(t *testing.T) {
	share := ui.NewSignal(0.25)
	tt := mount(t, func() {
		charts.WaffleChart(charts.WaffleGroup{Label: "A", Share: share})
	}, 260, 260)
	wantText(t, tt, "A 25%")
	share.Set(0.5)
	tt.Frame()
	wantText(t, tt, "A 50%")
	noUntracked(t, tt)
}

func TestTreemapDrillsIntoChildren(t *testing.T) {
	items := charts.NewTreeItems(charts.TreeItem{Name: "All", Children: []charts.TreeItem{
		{Name: "A", Children: []charts.TreeItem{{Name: "A1", Value: 30}, {Name: "A2", Value: 20}}},
		{Name: "B", Value: 50},
	}})
	tt := mount(t, func() { charts.Treemap(items) }, 320, 340)
	wantText(t, tt, "A")
	wantText(t, tt, "B")
	if err := tt.Click("A: 50.00"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantText(t, tt, "A1")
	wantText(t, tt, "A2")
	noUntracked(t, tt)
}

func TestSlopeChartSwitchesDataset(t *testing.T) {
	datasets := []charts.SlopeDataset{
		{Label: "2024", From: []float64{10, 20}, To: []float64{30, 5}},
		{Label: "2025", From: []float64{15, 25}, To: []float64{5, 30}},
	}
	tt := mount(t, func() { charts.SlopeChart([]string{"A", "B"}, datasets...) }, 420, 320)
	wantText(t, tt, "2024")
	wantText(t, tt, "A 10")
	if err := tt.Click("2025"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantText(t, tt, "A 15")
	noUntracked(t, tt)
}

func TestBrushChartZoomsOverview(t *testing.T) {
	values := make([]float64, 100)
	for i := range values {
		values[i] = float64((i*17)%53) / 53
	}
	series := charts.NewValues(values...)
	tt := mount(t, func() { charts.BrushChart(series, nil, nil) }, 420, 260)
	wantText(t, tt, "1 → 100")
	overview, ok := tt.Find("Brush overview: drag or use arrow keys")
	if !ok {
		t.Fatal("brush chart has no overview")
	}
	y := overview.Y + overview.H/2
	start := ui.Point{X: overview.X + overview.W*0.99, Y: y}
	end := ui.Point{X: overview.X + overview.W*0.6, Y: y}
	tt.PressButton(start, 0, 1)
	tt.MoveTo(end)
	tt.ReleaseButton(end, 0)
	tt.Frame()
	if got := shown(tt); strings.Contains(got, "1 → 100") {
		t.Fatalf("window did not move after drag: %q", got)
	}
	noUntracked(t, tt)
}
