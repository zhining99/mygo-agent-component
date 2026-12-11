package fields

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFieldProps configures NumberField.
type NumberFieldProps struct {
	FieldProps
	Min, Max float64
	Step     float64
	Unit     string
}

// NumberField is a bounded number with clear step controls. It is MyGo's
// NumberInput with Arc's field border, label and validation message.
func NumberField(value *ui.Signal[float64], p NumberFieldProps) ui.Element {
	lo, hi, step := p.Min, p.Max, p.Step
	if hi <= lo {
		hi = math.MaxFloat64 / 2
	}
	if step <= 0 {
		step = 1
	}
	return fieldShell(p.FieldProps, func() {
		row := ui.Row().Style(s.Of(fieldStyle(p.FieldProps), s.Gap(6), s.Align(s.Center)))
		row.Children(func() {
			in := ui.NumberInput(value, lo, hi, step).Label(p.Label).Style(s.Of(s.MinWidth(120)))
			if p.Disabled != nil {
				in.Disabled(p.Disabled)
			}
			if p.Unit != "" {
				ui.Text(p.Unit).Style(s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}

// MoneyInputProps configures MoneyInput. Amounts are decimal strings so
// cents are never lost to binary floating point.
type MoneyInputProps struct {
	FieldProps
	Currency string
	Min, Max string
	Step     string
}

// MoneyInput is a currency field with grouping and exact decimals. The
// bound value is a decimal string in major units, for example "1234.50";
// use MoneyCents to get a stable minor-unit integer. MyGo's DecimalInput
// supplies grouping, stepping and invalid-entry feedback.
func MoneyInput(value *ui.Signal[string], p MoneyInputProps) ui.Element {
	lo, hi, step := p.Min, p.Max, p.Step
	if lo == "" {
		lo = "0"
	}
	if step == "" {
		step = "0.01"
	}
	return fieldShell(p.FieldProps, func() {
		row := ui.Row().Style(s.Of(fieldStyle(p.FieldProps), s.Gap(6), s.Align(s.Center)))
		row.Children(func() {
			if p.Currency != "" {
				ui.Text(p.Currency).Style(s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			}
			in := ui.DecimalInput(value, lo, hi, step).Label(p.Label).Style(s.Of(s.MinWidth(120)))
			if p.Disabled != nil {
				in.Disabled(p.Disabled)
			}
		})
	})
}

// MoneyCents converts a grouped decimal string into minor units. It
// rejects values with more than two decimals or non-numeric text.
func MoneyCents(amount string) (int64, error) {
	text := strings.ReplaceAll(strings.TrimSpace(amount), ",", "")
	if text == "" {
		return 0, strconv.ErrSyntax
	}
	negative := strings.HasPrefix(text, "-")
	if negative || strings.HasPrefix(text, "+") {
		text = text[1:]
	}
	parts := strings.SplitN(text, ".", 2)
	if parts[0] == "" {
		parts[0] = "0"
	}
	for _, r := range strings.Join(parts, "") {
		if r < '0' || r > '9' {
			return 0, strconv.ErrSyntax
		}
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}
	cents := int64(0)
	if len(parts) == 2 {
		switch len(parts[1]) {
		case 0:
		case 1:
			cents = int64(parts[1][0]-'0') * 10
		case 2:
			cents = int64(parts[1][0]-'0')*10 + int64(parts[1][1]-'0')
		default:
			return 0, strconv.ErrSyntax
		}
	}
	if negative {
		return -(whole*100 + cents), nil
	}
	return whole*100 + cents, nil
}

// PhoneCountry is a country code and the formatting of its national number.
type PhoneCountry struct {
	Name   string
	Code   string
	Format func(digits string) string
}

// DefaultPhoneCountries is a small, editable set for PhoneInput. An app
// with a wider list passes its own in PhoneInputProps.
var DefaultPhoneCountries = []PhoneCountry{
	{Name: "US", Code: "+1", Format: usPhone},
	{Name: "UK", Code: "+44", Format: groupedPhone},
	{Name: "DE", Code: "+49", Format: groupedPhone},
	{Name: "CN", Code: "+86", Format: groupedPhone},
	{Name: "IN", Code: "+91", Format: groupedPhone},
}

// PhoneInputProps configures PhoneInput.
type PhoneInputProps struct {
	FieldProps
	Countries []PhoneCountry
	OnChange  func(e164 string)
}

// PhoneInput is a country picker plus a formatted national number. value
// holds the E.164 result ("+14155552671"); the field itself keeps the
// human-readable national form and follows changes made to value from
// outside. It is an adaptation of Arc's phone field using MyGo's Select
// and TextInput rather than a separate phone widget.
func PhoneInput(value *ui.Signal[string], p PhoneInputProps) ui.Element {
	countries := p.Countries
	if len(countries) == 0 {
		countries = DefaultPhoneCountries
	}
	codes := make([]string, len(countries))
	for i, c := range countries {
		codes[i] = c.Code
	}
	code := ui.NewSignal(codes[0])
	national := ui.NewSignal("")

	findCountry := func(cc string) (PhoneCountry, bool) {
		for _, c := range countries {
			if c.Code == cc {
				return c, true
			}
		}
		return PhoneCountry{}, false
	}
	format := func(c PhoneCountry, digits string) string {
		if c.Format != nil {
			return c.Format(digits)
		}
		return groupedPhone(digits)
	}
	clean := func(c PhoneCountry, text string) string {
		digits := digitsOnly(text)
		if max := nationalLength(c.Code); max > 0 && len(digits) > max {
			digits = digits[:max]
		}
		return digits
	}
	ui.Watch(value.Get, func(v, prev string) {
		if v == prev {
			return
		}
		if v == "" {
			national.Set("")
			return
		}
		best := PhoneCountry{}
		for _, c := range countries {
			if strings.HasPrefix(v, c.Code) && len(c.Code) > len(best.Code) {
				best = c
			}
		}
		if best.Code == "" {
			return
		}
		cc, digits := best.Code, v[len(best.Code):]
		code.Set(cc)
		national.Set(format(best, clean(best, digits)))
	})
	ui.Watch(national.Get, func(_, _ string) {
		c, ok := findCountry(code.Peek())
		if !ok {
			return
		}
		digits := clean(c, national.Peek())
		if formatted := format(c, digits); formatted != national.Peek() {
			national.Set(formatted)
			return
		}
		next := ""
		if digits != "" {
			next = c.Code + digits
		}
		if next != value.Peek() {
			value.Set(next)
			if p.OnChange != nil {
				p.OnChange(next)
			}
		}
	})
	ui.Watch(code.Get, func(_, _ string) {
		c, ok := findCountry(code.Peek())
		if !ok {
			return
		}
		digits := clean(c, national.Peek())
		national.Set(format(c, digits))
	})

	return fieldShell(p.FieldProps, func() {
		row := ui.Row().Style(s.Of(fieldStyle(p.FieldProps), s.Gap(6), s.Align(s.Center)))
		row.Children(func() {
			cc := ui.Select(code, codes).Label("Country code").Style(s.Of(s.MinWidth(76)))
			if p.Disabled != nil {
				cc.Disabled(p.Disabled)
			}
			in := ui.TextInput(national).Placeholder(p.Placeholder).Label(p.Label).Style(s.Of(s.Grow(1), s.MinWidth(120)))
			if p.Disabled != nil {
				in.Disabled(p.Disabled)
			}
		})
	})
}

func digitsOnly(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func nationalLength(code string) int {
	switch code {
	case "+1":
		return 10
	case "+44":
		return 10
	case "+86":
		return 11
	default:
		return 15
	}
}

func usPhone(digits string) string {
	switch len(digits) {
	case 0:
		return ""
	case 1, 2, 3:
		return "(" + digits
	case 4, 5, 6:
		return "(" + digits[:3] + ") " + digits[3:]
	default:
		return "(" + digits[:3] + ") " + digits[3:6] + "-" + digits[6:]
	}
}

func groupedPhone(digits string) string {
	switch {
	case len(digits) <= 3:
		return digits
	case len(digits) <= 6:
		return digits[:3] + " " + digits[3:]
	default:
		return digits[:3] + " " + digits[3:6] + " " + digits[6:]
	}
}

// ScrubInputProps configures ScrubInput.
type ScrubInputProps struct {
	FieldProps
	Min, Max float64
	Step     float64
	Unit     string
	Pixels   float32
}

// ScrubInput is the design-tool number field: drag the label to change the
// value, or type it. MyGo's Scrub handles the drag and its modifiers while
// NumberInput keeps the keyboard path.
func ScrubInput(value *ui.Signal[float64], p ScrubInputProps) ui.Element {
	lo, hi, step := p.Min, p.Max, p.Step
	if hi <= lo {
		hi = math.MaxFloat64 / 2
	}
	if step <= 0 {
		step = 1
	}
	return fieldShell(p.FieldProps, func() {
		label := p.Label
		if label == "" {
			label = p.Unit
		}
		if label == "" {
			label = "Value"
		}
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorResizeEW)).
			Scrub(value, lo, hi, step, ui.ScrubOptions{Pixels: p.Pixels})
		row := ui.Row().Style(s.Of(fieldStyle(p.FieldProps), s.Gap(6), s.Align(s.Center)))
		row.Children(func() {
			in := ui.NumberInput(value, lo, hi, step).Label(label).Style(s.Of(s.MinWidth(100)))
			if p.Disabled != nil {
				in.Disabled(p.Disabled)
			}
			if p.Unit != "" && p.Unit != label {
				ui.Text(p.Unit).Style(s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}
