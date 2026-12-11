package previews

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/components/charts"
)

func init() {
	add("activity-heatmap", previewActivityHeatmap)
	add("animated-counter", previewAnimatedCounter)
	add("bar-chart", previewBarChart)
	add("brush-chart", previewBrushChart)
	add("donut-chart", previewDonutChart)
	add("gauge", previewGauge)
	add("line-chart", previewLineChart)
	add("ridgeline", previewRidgeline)
	add("slope-chart", previewSlopeChart)
	add("sparkline", previewSparkline)
	add("streamgraph", previewStreamgraph)
	add("treemap", previewTreemap)
	add("waffle-chart", previewWaffleChart)
}

func previewActivityHeatmap() {
	counts := charts.NewValues(
		0, 1, 2, 4, 7, 0, 3,
		5, 2, 6, 1, 4, 3, 8,
		2, 0, 5, 7, 1, 3, 6,
		4, 9, 1, 0, 3, 5, 2,
	)
	charts.ActivityHeatmap(counts, 4)
}

func previewAnimatedCounter() {
	charts.AnimatedCounter("Requests today", ui.NewSignal(12840.0), 0)
}

func previewBarChart() {
	charts.BarChart(
		[]string{"Mon", "Tue", "Wed", "Thu", "Fri"},
		charts.Series{Label: "Sales", Values: charts.NewValues(12, 19, 14, 23, 18)},
	)
}

func previewBrushChart() {
	values := charts.NewValues(3, 5, 4, 8, 6, 9, 7, 11, 8, 12, 10, 14, 12, 15, 13, 17)
	events := make([]float64, 16)
	for i := range events {
		events[i] = math.NaN()
	}
	events[5], events[12] = 1, 1
	charts.BrushChart(values, charts.NewValues(events...), nil)
}

func previewDonutChart() {
	charts.DonutChart(
		charts.DonutSlice{Label: "Direct", Value: ui.NewSignal(52.0)},
		charts.DonutSlice{Label: "Search", Value: ui.NewSignal(28.0)},
		charts.DonutSlice{Label: "Social", Value: ui.NewSignal(20.0)},
	)
}

func previewGauge() {
	charts.Gauge("CPU", ui.NewSignal(64.0), 0, 100)
}

func previewLineChart() {
	charts.LineChart(
		[]string{"Jan", "Feb", "Mar", "Apr", "May"},
		charts.Series{Label: "Sales", Values: charts.NewValues(8, 14, 11, 19, 17)},
		charts.Series{Label: "Target", Values: charts.NewValues(10, 12, 14, 16, 18)},
	)
}

func previewRidgeline() {
	charts.Ridgeline(
		charts.RidgeDataset{Label: "Q1", Groups: []charts.RidgeGroup{
			{Label: "Alpha", Values: []float64{2, 3, 3, 4, 5, 5, 6}},
			{Label: "Beta", Values: []float64{1, 2, 4, 4, 5, 7, 8}},
		}},
		charts.RidgeDataset{Label: "Q2", Groups: []charts.RidgeGroup{
			{Label: "Alpha", Values: []float64{3, 4, 5, 5, 6, 7, 8}},
			{Label: "Beta", Values: []float64{1, 2, 2, 3, 4, 4, 6}},
		}},
	)
}

func previewSlopeChart() {
	charts.SlopeChart(
		[]string{"Alpha", "Beta", "Gamma"},
		charts.SlopeDataset{Label: "2024", From: []float64{18, 12, 8}, To: []float64{22, 9, 14}},
		charts.SlopeDataset{Label: "2025", From: []float64{14, 10, 16}, To: []float64{20, 17, 7}},
	)
}

func previewSparkline() {
	charts.Sparkline("Revenue", charts.NewValues(4, 7, 6, 9, 12, 10, 14))
}

func previewStreamgraph() {
	charts.Streamgraph(
		charts.Series{Label: "Direct", Values: charts.NewValues(4, 6, 5, 9, 12)},
		charts.Series{Label: "Referral", Values: charts.NewValues(7, 5, 8, 6, 9)},
		charts.Series{Label: "Social", Values: charts.NewValues(3, 5, 7, 6, 8)},
	)
}

func previewTreemap() {
	charts.Treemap(charts.NewTreeItems(charts.TreeItem{Name: "All", Children: []charts.TreeItem{
		{Name: "Search", Value: 42},
		{Name: "Direct", Value: 33},
		{Name: "Social", Value: 25},
	}}))
}

func previewWaffleChart() {
	charts.WaffleChart(
		charts.WaffleGroup{Label: "Desktop", Share: ui.NewSignal(0.62)},
		charts.WaffleGroup{Label: "Mobile", Share: ui.NewSignal(0.38)},
	)
}
