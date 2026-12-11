package fields

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// ShortcutRecorderProps configures ShortcutRecorder.
type ShortcutRecorderProps struct {
	FieldProps
	OnChange func(ui.KeyShortcut)
}

// ShortcutRecorder records key combinations into key caps. It wraps
// MyGo's ShortcutRecorder, which already handles modifier capture and
// conflict messages, with Arc's label, field look and validation text.
func ShortcutRecorder(value *ui.Signal[ui.KeyShortcut], p ShortcutRecorderProps) ui.Element {
	notify(value, p.OnChange)
	return fieldShell(p.FieldProps, func() {
		rec := ui.ShortcutRecorder(value).Label(p.Label).
			Style(s.Of(fieldStyle(p.FieldProps), s.MinWidth(160)))
		if p.Disabled != nil {
			rec.Disabled(p.Disabled)
		}
	})
}

// FileDropzoneProps configures FileDropzone.
type FileDropzoneProps struct {
	Label    string
	Hint     string
	Height   float32
	Multiple bool
	Invalid  func() bool
	Message  func() string
	OnDrop   func([]string)
}

// FileDropzone is a large target that accepts files dragged from another
// app. MyGo's OnFileDrop supplies the native drop; the zone keeps the
// paths in a signal and shows removable file names below the target.
func FileDropzone(files *ui.Signal[[]string], p FileDropzoneProps) ui.Element {
	if files == nil {
		files = ui.NewSignalFunc[[]string](nil, func(a, b []string) bool { return sameStrings(a, b) })
	}
	over := ui.NewSignal(false)
	height := p.Height
	if height <= 0 {
		height = 120
	}
	col := ui.Column().Style(s.Of(s.Gap(8)))
	col.Children(func() {
		if p.Label != "" {
			ui.Text(p.Label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
		}
		zone := ui.Box().Style(s.Of(s.MinHeight(height), s.Padding(16), s.Radius(10),
			s.Background(s.Palette.Surface),
			s.When(over.Get, s.Background(s.Palette.Accent.Alpha(0.08))),
			s.Align(s.Center), s.Justify(s.Center),
		))
		zone.OnFileDragOver(func(in bool) { over.Set(in) })
		zone.OnFileDrop(func(paths []string) {
			over.Set(false)
			if len(paths) == 0 {
				return
			}
			next := append([]string(nil), paths...)
			if !p.Multiple && len(next) > 1 {
				next = next[:1]
			}
			files.Set(next)
			if p.OnDrop != nil {
				p.OnDrop(next)
			}
		})
		zone.Draw(func(painter *ui.Painter, r ui.Rect) {
			tone := s.Palette.BorderStrong
			if over.Peek() {
				tone = s.Palette.Accent
			}
			if r.W > 2 && r.H > 2 {
				painter.StrokeDashed(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, tone, 10, 1)
			}
		})
		zone.Children(func() {
			ui.Text(func() string {
				if over.Get() {
					return "Release to add files"
				}
				if p.Hint != "" {
					return p.Hint
				}
				return "Drop files here"
			}).Style(s.TextColor(s.Palette.TextMuted), s.Align(s.Center))
		})
		ui.For(func() []string { return files.Get() }, func(path string) string { return path }, func(path string) {
			row := ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center)))
			row.Children(func() {
				ui.Text(path).Style(s.Grow(1), s.FontSize(12))
				ui.Button("×").Label("Remove " + path).OnClick(func() {
					current := files.Peek()
					next := make([]string, 0, len(current))
					for _, f := range current {
						if f != path {
							next = append(next, f)
						}
					}
					files.Set(next)
				}).Style(s.Of(s.TextColor(s.Palette.TextMuted)))
			})
		})
		if p.Invalid != nil && p.Message != nil {
			ui.Show(func() bool { return p.Invalid() }, func() {
				ui.Text(p.Message).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
		}
	})
	return col
}

// SignaturePoint is one sample of ink, with the width chosen at that
// sample. Width is in DIPs; X and Y are in the pad's box.
type SignaturePoint struct {
	X, Y  float32
	Width float32
}

// SignatureStroke is a connected sequence of points.
type SignatureStroke struct {
	Points []SignaturePoint
}

// SignaturePadProps configures SignaturePad.
type SignaturePadProps struct {
	Label    string
	Height   float32
	Invalid  func() bool
	Message  func() string
	OnChange func()
}

// SignaturePad captures pen or pointer ink as strokes. MyGo has no stamp
// or stroke widget, so the pad paints with Element.Draw and stores ink in
// the bound signal; undo, replay and Clear act on that signal.
// SignatureSVG exports the geometry without needing a GPU frame.
func SignaturePad(strokes *ui.Signal[[]SignatureStroke], p SignaturePadProps) ui.Element {
	if strokes == nil {
		strokes = ui.NewSignalFunc[[]SignatureStroke](nil, func(a, b []SignatureStroke) bool { return false })
	}
	shown := ui.NewSignal(-1) // -1 shows every stroke; >=0 replays the first n.
	var replayTimer *time.Timer
	var active = -1
	var lastAt time.Time
	notifyChange := func() {
		if p.OnChange != nil {
			p.OnChange()
		}
	}
	setStrokes := func(next []SignatureStroke) {
		strokes.Set(next)
		shown.Set(-1)
		notifyChange()
	}

	height := p.Height
	if height <= 0 {
		height = 180
	}
	name := p.Label
	if name == "" {
		name = "Signature"
	}
	col := ui.Column().Style(s.Of(s.Gap(6)))
	col.Children(func() {
		if p.Label != "" {
			ui.Text(p.Label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
		}
		pad := ui.Box().Label(name + " pad").Style(s.Of(s.Height(height), s.Radius(10),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorCrosshair)))
		pad.OnPointer(func(ev ui.PointerEvent) {
			if p.Invalid != nil && ui.Untrack(p.Invalid) {
				return
			}
			current := strokes.Peek()
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				current = append(copyStrokes(current), SignatureStroke{
					Points: []SignaturePoint{{X: ev.X, Y: ev.Y, Width: inkWidth(ev.Pressure, 0)}},
				})
				active = len(current) - 1
				lastAt = time.Now()
				setStrokes(current)
			case ui.PointerMove:
				if active < 0 || active >= len(current) || len(current[active].Points) == 0 {
					return
				}
				points := current[active].Points
				prev := points[len(points)-1]
				elapsed := time.Since(lastAt).Seconds()
				if elapsed <= 0 {
					elapsed = 1.0 / 240
				}
				dx, dy := ev.X-prev.X, ev.Y-prev.Y
				distance := float32Complex(dx, dy)
				speed := distance / float32(elapsed)
				width := inkWidth(ev.Pressure, speed)
				mid := SignaturePoint{X: (prev.X + ev.X) / 2, Y: (prev.Y + ev.Y) / 2, Width: (prev.Width + width) / 2}
				current[active].Points = append(append(points, mid), SignaturePoint{X: ev.X, Y: ev.Y, Width: width})
				lastAt = time.Now()
				strokes.Set(current)
			case ui.PointerRelease, ui.PointerCancel:
				active = -1
				notifyChange()
			}
		})
		pad.Draw(func(painter *ui.Painter, _ ui.Rect) {
			current := strokes.Peek()
			count := len(current)
			if n := shown.Peek(); n >= 0 && n < count {
				count = n
			}
			for _, stroke := range current[:count] {
				points := stroke.Points
				for i := 1; i < len(points); i++ {
					painter.Line(points[i-1].X, points[i-1].Y, points[i].X, points[i].Y,
						points[i].Width, s.Palette.Text)
				}
			}
		})
		ui.Effect(func() {
			strokes.Get()
			shown.Get()
			pad.Repaint()
		})
		ui.OnCleanup(func() {
			if replayTimer != nil {
				replayTimer.Stop()
			}
		})

		bar := ui.Row().Style(s.Of(s.Gap(6)))
		bar.Children(func() {
			ui.Button("Undo").Label("Undo last stroke").OnClick(func() {
				current := strokes.Peek()
				if len(current) == 0 {
					return
				}
				setStrokes(current[:len(current)-1])
			}).Style(myarc.ControlStyle(myarc.VariantSecondary, myarc.SizeSM))
			ui.Button("Clear").Label("Clear signature").OnClick(func() {
				setStrokes(nil)
			}).Style(myarc.ControlStyle(myarc.VariantSecondary, myarc.SizeSM))
			ui.Button(func() string {
				if shown.Get() >= 0 {
					return "Next"
				}
				return "Replay"
			}).Label("Replay signature").OnClick(func() { replaySignature(strokes, shown, &replayTimer) }).
				Style(myarc.ControlStyle(myarc.VariantSecondary, myarc.SizeSM))
		})
		if p.Invalid != nil && p.Message != nil {
			ui.Show(func() bool { return p.Invalid() }, func() {
				ui.Text(p.Message).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
		}
	})
	return col
}

func copyStrokes(strokes []SignatureStroke) []SignatureStroke {
	out := make([]SignatureStroke, len(strokes))
	for i, stroke := range strokes {
		out[i] = SignatureStroke{Points: append([]SignaturePoint(nil), stroke.Points...)}
	}
	return out
}

func float32Complex(x, y float32) float32 {
	return float32(math.Hypot(float64(x), float64(y)))
}

// inkWidth makes quick strokes thinner and lets a pen's pressure thicken
// the line, within a small range that still reads as handwriting.
func inkWidth(pressure, speed float32) float32 {
	width := 2.2 / (1 + speed*0.0015)
	if pressure > 0 {
		width *= 0.75 + pressure*0.5
	}
	if width < 0.8 {
		return 0.8
	}
	if width > 4 {
		return 4
	}
	return width
}

func replaySignature(strokes *ui.Signal[[]SignatureStroke], shown *ui.Signal[int], timer **time.Timer) {
	if *timer != nil {
		(*timer).Stop()
	}
	c := ui.Current()
	total := len(strokes.Peek())
	if total == 0 || c == nil {
		shown.Set(-1)
		return
	}
	shown.Set(0)
	var step func()
	step = func() {
		if shown.Peek() >= total {
			shown.Set(-1)
			*timer = nil
			return
		}
		shown.Set(shown.Peek() + 1)
		*timer = time.AfterFunc(140*time.Millisecond, func() { c.Post(step) })
	}
	*timer = time.AfterFunc(140*time.Millisecond, func() { c.Post(step) })
}

// SignatureSVG exports strokes as an SVG path string. Varying widths are
// approximated by one rounded path per stroke using its mean width; the
// vector geometry itself is exact.
func SignatureSVG(strokes []SignatureStroke, width, height float32) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`,
		strconv.FormatFloat(float64(width), 'f', 1, 32), strconv.FormatFloat(float64(height), 'f', 1, 32),
		strconv.FormatFloat(float64(width), 'f', 1, 32), strconv.FormatFloat(float64(height), 'f', 1, 32))
	for _, stroke := range strokes {
		if len(stroke.Points) == 0 {
			continue
		}
		var path strings.Builder
		total := float32(0)
		for i, point := range stroke.Points {
			if i == 0 {
				fmt.Fprintf(&path, "M %.1f %.1f", point.X, point.Y)
			} else {
				fmt.Fprintf(&path, " L %.1f %.1f", point.X, point.Y)
			}
			total += point.Width
		}
		fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="currentColor" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"/>`,
			path.String(), total/float32(len(stroke.Points)))
	}
	b.WriteString("</svg>")
	return b.String()
}
