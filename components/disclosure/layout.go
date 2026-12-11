package disclosure

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// PanelsProps describes how two panes share their room.
type PanelsProps struct {
	Vertical bool
	Percent  bool
	Second   bool // size measures the second pane instead of the first
	Gap      float32
	Reset    float32
	Limits   ui.SplitLimits
}

// ResizablePanels is Arc's split view, adapted to ui.Split: the native
// divider is focusable, its arrow keys resize the panes, and Resize and
// Limits carry Arc's bounds and double-click reset.
func ResizablePanels(size *ui.Signal[float32], first, second func(), p PanelsProps) ui.Element {
	var split *ui.SplitElement
	switch {
	case p.Vertical && p.Percent:
		split = ui.SplitVerticalPercent(size, first, second)
	case p.Vertical:
		split = ui.SplitVertical(size, first, second)
	case p.Percent:
		split = ui.SplitPercent(size, first, second)
	default:
		split = ui.Split(size, first, second)
	}
	if p.Second {
		split.Second()
	}
	if p.Gap > 0 {
		split.Gap(p.Gap)
	}
	if p.Reset > 0 {
		split.Reset(p.Reset)
	}
	split.Limits(p.Limits)
	split.Style(s.Of(myarc.CardStyle, s.Padding(0), s.Overflow(s.Clip), s.MinHeight(120)))
	return split.Element
}

// ScrollAreaProps describes the viewport's size, axes and optional scroll
// state.
type ScrollAreaProps struct {
	Height     float32
	MaxHeight  float32
	Horizontal bool
	State      *ui.ScrollState
	Padding    float32
}

// ScrollArea is Arc's scroll area, adapted to ui.ScrollView: content keeps
// MyGo's native scrolling by wheel, keys and pointer, while the bars get a
// thin Arc-styled overlay look. A State lets an app follow or set the
// scroll position without rebuilding the view.
func ScrollArea(content func(), p ScrollAreaProps) ui.Element {
	look := []s.Attr{
		s.Width(s.Fill),
		s.Radius(myarc.CornerRadius(myarc.SizeMD)),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	}
	if p.Padding > 0 {
		look = append(look, s.Padding(p.Padding))
	} else {
		look = append(look, s.Padding(10, 12))
	}
	if p.Height > 0 {
		look = append(look, s.Height(p.Height))
	}
	if p.MaxHeight > 0 {
		look = append(look, s.MaxHeight(p.MaxHeight))
	}
	el := ui.ScrollView().Style(s.Of(look...))
	el.ScrollbarStyle(ui.ScrollbarStyle{
		ThumbWidth: 6,
		Radius:     999,
		Thumb:      s.Palette.BorderStrong.Alpha(0.7),
		Hover:      s.Palette.TextMuted.Alpha(0.85),
		Active:     s.Palette.Accent,
	})
	el.Scrollbars(true)
	el.ScrollbarAxes(p.Horizontal, true)
	if p.State != nil {
		el.TrackScroll(p.State)
	}
	if content != nil {
		el.Children(content)
	}
	return el
}
