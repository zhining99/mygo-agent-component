package myarc

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Arc's shared motion durations, kept in one place so every component moves
// at the same pace.
const (
	DurationFast   = 120 * time.Millisecond
	DurationNormal = 200 * time.Millisecond
	DurationSlow   = 320 * time.Millisecond
)

// SmoothTransition animates the paint properties that change on hover,
// focus and theme changes.
func SmoothTransition() *ui.Transition {
	return &ui.Transition{
		Animation: ui.Animation{Duration: DurationFast},
		Colors:    true,
		Opacity:   true,
		Radius:    true,
		Shadow:    true,
	}
}

// PanelTransition adds position to SmoothTransition, for popovers, drawers
// and sheets that move as they appear.
func PanelTransition() *ui.Transition {
	t := SmoothTransition()
	t.Pose = true
	t.Position = true
	return t
}

// Reduced reports whether the window has asked for less motion.
func Reduced() bool {
	c := ui.Current()
	return c != nil && c.Preferences().ReduceMotion
}
