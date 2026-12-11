package controls_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/components/controls"
)

func checkUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestRadioGroupChoosesOption(t *testing.T) {
	selected := ui.NewSignal("small")
	tt := ui.NewTester(func() {
		controls.RadioGroup(selected, []controls.RadioOption[string]{
			{Value: "small", Label: "Small"},
			{Value: "large", Label: "Large"},
		}, controls.RadioGroupProps{Label: "Size"})
	}, 360, 240)
	t.Cleanup(tt.Close)

	if err := tt.Click("Large"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Peek(); got != "large" {
		t.Errorf("selected = %q, want large", got)
	}
	checkUntracked(t, tt)
}

func TestRadioCardsSelectsCard(t *testing.T) {
	selected := ui.NewSignal("free")
	tt := ui.NewTester(func() {
		controls.RadioCards(selected, []controls.RadioCardOption[string]{
			{Value: "free", Title: "Free", Description: "One project"},
			{Value: "team", Title: "Team", Description: "Shared work", Price: "$20"},
		}, controls.RadioCardsProps{Label: "Plan"})
	}, 520, 300)
	t.Cleanup(tt.Close)

	if err := tt.Click("Team"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Peek(); got != "team" {
		t.Errorf("selected = %q, want team", got)
	}
	if !tt.HasText("$20") {
		t.Errorf("texts = %q, want price", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestToggleGroupTogglesEachButton(t *testing.T) {
	bold := ui.NewSignal(false)
	italic := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		controls.ToggleGroup([]controls.ToggleItem{
			{Label: "Bold", On: bold},
			{Label: "Italic", On: italic},
		}, controls.ToggleGroupProps{Label: "Style"})
	}, 360, 200)
	t.Cleanup(tt.Close)

	if err := tt.Click("Italic"); err != nil {
		t.Fatal(err)
	}
	if !italic.Peek() || bold.Peek() {
		t.Errorf("bold = %v, italic = %v; want false, true", bold.Peek(), italic.Peek())
	}
	if !tt.Checked("Italic") {
		t.Error("Italic is not checked")
	}
	checkUntracked(t, tt)
}

func TestChipGroupBuildsSelection(t *testing.T) {
	selected := ui.NewSignalFunc([]string(nil), func(a, b []string) bool { return slices.Equal(a, b) })
	tt := ui.NewTester(func() {
		controls.ChipGroup(selected, []string{"Sports", "Music"}, controls.ChipGroupProps{Label: "Interests"})
	}, 360, 200)
	t.Cleanup(tt.Close)

	if err := tt.Click("Sports"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Peek(); !slices.Equal(got, []string{"Sports"}) {
		t.Errorf("selected = %q, want [Sports]", got)
	}
	checkUntracked(t, tt)
}

func TestBillingToggleSwitchesPrice(t *testing.T) {
	yearly := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		controls.BillingToggle(yearly, controls.BillingProps{
			Label:        "Billing",
			MonthlyPrice: "$9/mo",
			YearlyPrice:  "$90/yr",
			Savings:      "Save 17%",
		})
	}, 400, 240)
	t.Cleanup(tt.Close)

	if err := tt.Click("Yearly"); err != nil {
		t.Fatal(err)
	}
	if !yearly.Peek() {
		t.Error("yearly is false after clicking Yearly")
	}
	if !tt.HasText("$90/yr") || !tt.HasText("Save 17%") {
		t.Errorf("texts = %q, want yearly price and savings", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestRatingFollowsArrowKeys(t *testing.T) {
	value := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		controls.Rating(value, controls.RatingProps{Label: "Stars", Max: 5, ShowValue: true})
	}, 320, 200)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Stars"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if got := value.Peek(); got != 1 {
		t.Errorf("rating = %d, want 1", got)
	}
	if !tt.HasText("1 / 5") {
		t.Errorf("texts = %q, want 1 / 5", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestSliderStepsAndFormats(t *testing.T) {
	value := ui.NewSignal(4.0)
	tt := ui.NewTester(func() {
		controls.Slider(value, controls.SliderProps{
			Label: "Gain", Min: 0, Max: 10, Step: 2,
			Format: func(v float64) string { return fmt.Sprintf("%.0f dB", v) },
		})
	}, 320, 200)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Gain"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if got := value.Peek(); got != 6 {
		t.Errorf("value = %v, want 6", got)
	}
	if !tt.HasText("6 dB") {
		t.Errorf("texts = %q, want 6 dB", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestElasticSliderClampsStretchedValue(t *testing.T) {
	value := ui.NewSignal(5.0)
	tt := ui.NewTester(func() {
		controls.ElasticSlider(value, controls.ElasticSliderProps{
			SliderProps: controls.SliderProps{Label: "Stretch", Min: 0, Max: 10, Step: 1},
			Elastic:     2,
		})
	}, 360, 200)
	t.Cleanup(tt.Close)

	track, ok := tt.Find("Stretch")
	if !ok {
		t.Fatal("slider not found")
	}
	tt.ClickAt(ui.Point{X: track.X + track.W - 2, Y: track.Y + track.H/2})
	if got := value.Peek(); got != 10 {
		t.Errorf("clamped value = %v, want 10", got)
	}
	checkUntracked(t, tt)
}

func TestRangeHistogramSliderFollowsRange(t *testing.T) {
	low := ui.NewSignal(0.0)
	high := ui.NewSignal(6.0)
	tt := ui.NewTester(func() {
		controls.RangeHistogramSlider(low, high, []float64{0.1, 0.8, 0.4, 0.9, 0.2, 0.6},
			controls.HistogramSliderProps{Label: "Price", Min: 0, Max: 6, Step: 1})
	}, 360, 260)
	t.Cleanup(tt.Close)

	low.Set(2)
	high.Set(5)
	tt.Frame()
	if !tt.HasText("2 – 5") {
		t.Errorf("texts = %q, want 2 – 5", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestRulerSliderStepsValue(t *testing.T) {
	value := ui.NewSignal(5.0)
	tt := ui.NewTester(func() {
		controls.RulerSlider(value, controls.RulerProps{Label: "Ruler", Min: 0, Max: 10, Step: 1})
	}, 380, 240)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Ruler"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if got := value.Peek(); got != 6 {
		t.Errorf("value = %v, want 6", got)
	}
	checkUntracked(t, tt)
}

func TestMorphSelectShowsSelection(t *testing.T) {
	selected := ui.NewSignal("")
	tt := ui.NewTester(func() {
		controls.MorphSelect(selected, []string{"Free", "Team"}, controls.MorphSelectProps{
			Label: "Plan", Placeholder: "Choose a plan",
		})
	}, 320, 200)
	t.Cleanup(tt.Close)

	if err := tt.Click("Plan"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Team"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Peek(); got != "Team" {
		t.Errorf("selected = %q, want Team", got)
	}
	checkUntracked(t, tt)
}

func TestCalendarChoosesNextDay(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, time.June, 15, 9, 30, 0, 0, time.UTC))
	tt := ui.NewTester(func() {
		controls.Calendar(date, controls.CalendarProps{Label: "Due date"})
	}, 360, 320)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Due date"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if got := date.Peek().Day(); got != 16 {
		t.Errorf("day = %d, want 16", got)
	}
	checkUntracked(t, tt)
}

func TestDatePickerReflectsSignal(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, time.June, 15, 9, 30, 0, 0, time.UTC))
	tt := ui.NewTester(func() {
		controls.DatePicker(date, controls.DatePickerProps{Label: "Delivery"})
	}, 360, 240)
	t.Cleanup(tt.Close)

	before := fmt.Sprint(tt.Texts())
	date.Set(date.Peek().AddDate(0, 0, 3))
	tt.Frame()
	if after := fmt.Sprint(tt.Texts()); after == before {
		t.Errorf("texts did not follow the date: %s", after)
	}
	checkUntracked(t, tt)
}

func TestDateRangePickerPresetSetsRange(t *testing.T) {
	start := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 7, 0, 0, 0, 0, time.UTC)
	r := ui.NewSignalFunc(ui.DateRange{}, func(a, b ui.DateRange) bool { return a == b })
	tt := ui.NewTester(func() {
		controls.DateRangePicker(r, controls.DateRangePickerProps{
			Label: "Stay",
			Presets: []controls.DateRangePreset{{
				Label: "First week",
				Range: func() ui.DateRange { return ui.DateRange{Start: start, End: end} },
			}},
		})
	}, 420, 300)
	t.Cleanup(tt.Close)

	if err := tt.Click("First week"); err != nil {
		t.Fatal(err)
	}
	got := r.Peek()
	if got.Start != start || got.End != end {
		t.Errorf("range = %+v, want %v to %v", got, start, end)
	}
	checkUntracked(t, tt)
}

func TestTimePickerReflectsSignal(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, time.June, 15, 9, 30, 0, 0, time.UTC))
	tt := ui.NewTester(func() {
		controls.TimePicker(tm, controls.TimePickerProps{Label: "Alarm"})
	}, 360, 240)
	t.Cleanup(tt.Close)

	before := fmt.Sprint(tt.Texts())
	tm.Set(tm.Peek().Add(2 * time.Hour))
	tt.Frame()
	if after := fmt.Sprint(tt.Texts()); after == before {
		t.Errorf("texts did not follow the time: %s", after)
	}
	checkUntracked(t, tt)
}

func TestColorPickerShowsHexAndContrast(t *testing.T) {
	color := ui.NewSignal(s.Hex("#ff0000"))
	tt := ui.NewTester(func() {
		controls.ColorPicker(color, controls.ColorPickerProps{Label: "Tint", ShowContrast: true})
	}, 420, 420)
	t.Cleanup(tt.Close)

	if !tt.HasText("#ff0000") {
		t.Errorf("texts = %q, want #ff0000", tt.Texts())
	}
	color.Set(s.Hex("#00ff00"))
	tt.Frame()
	if !tt.HasText("#00ff00") {
		t.Errorf("texts = %q, want #00ff00", tt.Texts())
	}
	checkUntracked(t, tt)
}
