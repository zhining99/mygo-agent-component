package actions

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// ConfirmProps describes the look of a confirmation control. Hint is the
// tooltip and assistive description of what a hold will do; Disabled is a
// binding.
type ConfirmProps struct {
	Variant  myarc.Variant
	Size     myarc.Size
	Hint     string
	Disabled func() bool
}

// HoldToConfirm requires a held press (or held Space at the keyboard) to
// run a destructive action. A short click only advances the fill a little
// and cancels; releasing early resets it. The progress bar is bound to a
// signal, so the button itself is never rebuilt while time passes.
func HoldToConfirm(label string, duration time.Duration, onConfirm func(), p ConfirmProps) ui.Element {
	if duration <= 0 {
		duration = 800 * time.Millisecond
	}
	progress := ui.NewSignal(float64(0))
	held := ui.NewSignal(false)
	var cancel func()
	var started time.Time
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		progress.Set(0)
		held.Set(false)
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	step := func() {}
	step = func() {
		fraction := ui.Current().Now().Sub(started).Seconds() / duration.Seconds()
		if fraction >= 1 {
			stop()
			if onConfirm != nil {
				onConfirm()
			}
			return
		}
		progress.Set(fraction)
		cancel = ui.Current().After(duration/16, step)
	}
	start := func() {
		if cancel != nil || (p.Disabled != nil && p.Disabled()) {
			return
		}
		started = ui.Current().Now()
		held.Set(true)
		step()
	}

	makeButton := func() ui.Element {
		button := ui.ButtonBase().Label(label)
		if p.Hint != "" {
			button.Tooltip(p.Hint)
		}
		if p.Disabled != nil {
			button.Disabled(p.Disabled)
		}
		button.OnPress(func(down bool) {
			if down {
				start()
			} else {
				stop()
			}
		})
		// A click, including Enter at the keyboard, never confirms by itself.
		button.OnClick(func() { stop() })
		button.Style(s.Of(
			myarc.ControlStyle(myarc.VariantDestructive, p.Size),
			s.When(held, s.Background(s.Palette.Danger.Alpha(0.75))),
			s.Gap(6),
			ui.Animate(myarc.SmoothTransition()),
		))
		button.Children(func() { ui.Text(label) })
		return button
	}

	return ui.Column().Style(s.Of(s.Gap(6), s.Align(s.Start))).Children(func() {
		makeButton()
		ui.Box().Style(s.Of(s.Width(200), s.Height(4), s.Radius(999), s.Background(s.Palette.SurfaceHover))).
			Children(func() {
				ui.Box().Style(s.Of(
					s.Width(func() float64 { return 200 * progress.Get() }),
					s.Height(4), s.Radius(999), s.Background(s.Palette.Danger),
					ui.Animate(myarc.SmoothTransition()),
				))
			})
	})
}

const (
	confirmIdle = iota
	confirmAsk
	confirmWorking
	confirmDone
)

// ConfirmMorph is a destructive action that becomes an inline question,
// then a spinner, then a result with Undo. The four states are one signal;
// Show swaps the small pieces in place so the button keeps its position.
func ConfirmMorph(label string, onConfirm func(), onUndo func()) ui.Element {
	phase := ui.NewSignal(confirmIdle)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})

	action := func(run func(), text string) ui.Element {
		return ActionButton(text, func() {
			if run != nil {
				run()
			}
		}, ActionButtonProps{Variant: myarc.VariantDestructive, Size: myarc.SizeSM})
	}

	shell := func(body func()) ui.Element {
		return ui.Row().Style(s.Of(
			s.Padding(4), s.Radius(myarc.CornerRadius(myarc.SizeMD)),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Gap(8), s.Align(s.Center),
			s.Enter(s.Opacity(0), s.X(6)), s.Exit(s.Opacity(0)),
			ui.Animate(myarc.PanelTransition()),
		)).Children(body)
	}

	return ui.Box().Children(func() {
		ui.Show(func() bool { return phase.Get() == confirmIdle }, func() {
			shell(func() {
				action(func() { phase.Set(confirmAsk) }, label)
			})
		})
		ui.Show(func() bool { return phase.Get() == confirmAsk }, func() {
			shell(func() {
				ui.Text("Delete this?").Style(myarc.MutedStyle)
				action(func() { phase.Set(confirmIdle) }, "Cancel")
				action(func() {
					phase.Set(confirmWorking)
					cancel = ui.Current().After(650*time.Millisecond, func() {
						phase.Set(confirmDone)
						cancel = nil
					})
					if onConfirm != nil {
						onConfirm()
					}
				}, "Delete")
			})
		})
		ui.Show(func() bool { return phase.Get() == confirmWorking }, func() {
			shell(func() {
				ui.Spinner().Style(s.Width(14), s.Height(14))
				ui.Text("Deleting…").Style(myarc.MutedStyle)
			})
		})
		ui.Show(func() bool { return phase.Get() == confirmDone }, func() {
			shell(func() {
				ui.Text("Deleted").Style(s.TextColor(s.Palette.Success))
				action(func() {
					phase.Set(confirmIdle)
					if onUndo != nil {
						onUndo()
					}
				}, "Undo")
			})
		})
	})
}
