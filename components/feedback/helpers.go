// Package feedback ports Arc's free feedback components to MyGo 1.0's
// retained UI. Timers use the window's Context so a Tester can drive them
// with its clock, and changing values are always passed to MyGo as
// bindings rather than read in a view body.
package feedback

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// repeatWhile runs fn every d, starting after d, and stops when fn returns
// false or the returned cancel is called. It uses the window's timer, so a
// Tester's Advance moves it along.
func repeatWhile(c *ui.Context, d time.Duration, fn func() bool) func() {
	var cancel func()
	stopped := false
	var step func()
	step = func() {
		cancel = c.After(d, func() {
			if stopped {
				return
			}
			if !fn() || stopped {
				return
			}
			step()
		})
	}
	step()
	return func() {
		stopped = true
		if cancel != nil {
			cancel()
		}
	}
}

// ceilSeconds rounds a positive duration up to the next whole second, so a
// target two seconds away still shows two digits on the first frame.
func ceilSeconds(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}
	return (d + time.Second - 1) / time.Second * time.Second
}

// clamp keeps v in [lo, hi].
func clamp(v, lo, hi float64) float64 {
	return max(lo, min(v, hi))
}

// formatNumber prints v with a fixed number of decimals.
func formatNumber(v float64, decimals int) string {
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

// formatDuration prints a remaining time as a short, stable string.
func formatDuration(d time.Duration) string {
	d = max(d, 0)
	total := int(d / time.Second)
	h := total / 3600
	m := total % 3600 / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func copyStrings(list []string) []string {
	out := make([]string, len(list))
	copy(out, list)
	return out
}
