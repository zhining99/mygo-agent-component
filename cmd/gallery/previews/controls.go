package previews

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/controls"
)

func init() {
	add("billing-toggle", previewBillingToggle)
	add("calendar", previewCalendar)
	add("checkbox", previewCheckbox)
	add("chip-group", previewChipGroup)
	add("color-picker", previewColorPicker)
	add("date-picker", previewDatePicker)
	add("date-range-picker", previewDateRangePicker)
	add("elastic-slider", previewElasticSlider)
	add("morph-select", previewMorphSelect)
	add("radio-cards", previewRadioCards)
	add("radio-group", previewRadioGroup)
	add("range-histogram-slider", previewRangeHistogramSlider)
	add("rating", previewRating)
	add("ruler-slider", previewRulerSlider)
	add("segmented-control", previewSegmentedControl)
	add("slider", previewSlider)
	add("switch", previewSwitch)
	add("time-picker", previewTimePicker)
	add("toggle-group", previewToggleGroup)
}

func previewBillingToggle() {
	yearly := ui.NewSignal(false)
	controls.BillingToggle(yearly, controls.BillingProps{
		Label:        "Plan",
		MonthlyPrice: "$12 / month",
		YearlyPrice:  "$120 / year",
		Savings:      "Save 2 months",
	})
}

func previewCalendar() {
	date := ui.NewSignal(time.Date(2026, time.June, 15, 9, 30, 0, 0, time.UTC))
	ui.ScrollView().Style(s.Of(s.Width(320), s.Height(84))).Children(func() {
		controls.Calendar(date, controls.CalendarProps{Label: "Delivery date"})
	})
}

func previewCheckbox() {
	myarc.Checkbox(ui.NewSignal(true), "Send weekly summaries", myarc.ChoiceProps{})
}

func previewChipGroup() {
	selected := ui.NewSignalFunc([]string{"Design"}, func(a, b []string) bool { return slices.Equal(a, b) })
	controls.ChipGroup(selected, []string{"Design", "Marketing", "Support"},
		controls.ChipGroupProps{Label: "Teams"})
}

func previewColorPicker() {
	color := ui.NewSignal(s.Hex("#3457d5"))
	controls.ColorPicker(color, controls.ColorPickerProps{
		Label:        "Accent color",
		Compact:      true,
		ShowContrast: true,
	})
}

func previewDatePicker() {
	date := ui.NewSignal(time.Date(2026, time.June, 15, 9, 30, 0, 0, time.UTC))
	controls.DatePicker(date, controls.DatePickerProps{Label: "Delivery date"})
}

func previewDateRangePicker() {
	start := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 7, 0, 0, 0, 0, time.UTC)
	r := ui.NewSignalFunc(ui.DateRange{Start: start, End: end},
		func(a, b ui.DateRange) bool { return a == b })
	controls.DateRangePicker(r, controls.DateRangePickerProps{
		Label: "Stay",
		Presets: []controls.DateRangePreset{{
			Label: "First week",
			Range: func() ui.DateRange { return ui.DateRange{Start: start, End: end} },
		}},
	})
}

func previewElasticSlider() {
	value := ui.NewSignal(50.0)
	controls.ElasticSlider(value, controls.ElasticSliderProps{
		SliderProps: controls.SliderProps{
			Label:  "Zoom",
			Min:    0,
			Max:    100,
			Step:   5,
			Format: func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
		},
		Elastic: 10,
	})
}

func previewMorphSelect() {
	selected := ui.NewSignal("")
	controls.MorphSelect(selected, []string{"React", "Vue", "Svelte", "Solid"},
		controls.MorphSelectProps{Label: "Framework", Placeholder: "Pick a framework"})
}

func previewRadioCards() {
	selected := ui.NewSignal("starter")
	controls.RadioCards(selected, []controls.RadioCardOption[string]{
		{Value: "starter", Title: "Starter", Price: "Free"},
		{Value: "pro", Title: "Pro", Price: "$20 / mo"},
	}, controls.RadioCardsProps{Label: "Plan"})
}

func previewRadioGroup() {
	selected := ui.NewSignal("daily")
	controls.RadioGroup(selected, []controls.RadioOption[string]{
		{Value: "daily", Label: "Daily"},
		{Value: "weekly", Label: "Weekly"},
	}, controls.RadioGroupProps{Label: "Repeat", Horizontal: true})
}

func previewRangeHistogramSlider() {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(80.0)
	controls.RangeHistogramSlider(low, high,
		[]float64{0.1, 0.2, 0.35, 0.5, 0.75, 0.9, 1, 0.8, 0.6, 0.4, 0.25, 0.15},
		controls.HistogramSliderProps{
			Label:     "Price",
			Min:       0,
			Max:       100,
			Step:      10,
			BarHeight: 28,
			Format:    func(v float64) string { return fmt.Sprintf("$%.0f", v) },
		})
}

func previewRating() {
	value := ui.NewSignal(4)
	controls.Rating(value, controls.RatingProps{
		Label:     "Quality",
		Max:       5,
		ShowValue: true,
	})
}

func previewRulerSlider() {
	value := ui.NewSignal(20.0)
	controls.RulerSlider(value, controls.RulerProps{
		Label:      "Budget",
		Min:        0,
		Max:        50,
		Step:       5,
		MajorEvery: 2,
		Format:     func(v float64) string { return fmt.Sprintf("$%.0f", v) },
	})
}

func previewSegmentedControl() {
	selected := ui.NewSignal(0)
	myarc.SegmentedControl(selected, "Day", "Week", "Month")
}

func previewSlider() {
	value := ui.NewSignal(35.0)
	controls.Slider(value, controls.SliderProps{
		Label:  "Volume",
		Min:    0,
		Max:    100,
		Step:   5,
		Format: func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
	})
}

func previewSwitch() {
	myarc.Switch(ui.NewSignal(true), "Auto-save", myarc.ChoiceProps{})
}

func previewTimePicker() {
	tm := ui.NewSignal(time.Date(2026, time.June, 15, 9, 30, 0, 0, time.UTC))
	controls.TimePicker(tm, controls.TimePickerProps{Label: "Start time"})
}

func previewToggleGroup() {
	controls.ToggleGroup([]controls.ToggleItem{
		{Label: "Bold", On: ui.NewSignal(false)},
		{Label: "Italic", On: ui.NewSignal(true)},
		{Label: "Underline", On: ui.NewSignal(false)},
	}, controls.ToggleGroupProps{Label: "Formatting"})
}
