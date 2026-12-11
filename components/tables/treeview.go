package tables

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeViewProps configures a TreeView. Key and Children describe the model;
// Label supplies the row text. Selected, when given, receives the chosen key.
// Expanded holds the keys whose children show; when nil the view owns a set.
// Icon and LabelText are optional bindings used for row decoration and the
// accessible name.
type TreeViewProps[T any, K comparable] struct {
	Key       func(T) K
	Children  func(T) []T
	Label     func(T) string
	Selected  *ui.Signal[K]
	Expanded  *ui.Set[K]
	Icon      func(T) string
	LabelText string
}

// TreeView navigates nested folders or structured content.
//
// MyGo's Tree already supplies the arrows, indentation, lazy row creation and
// the Right/Left keys, so this wrapper is deliberately thin: it binds the
// caller's selection signal and expansion set, and renders each row as an Arc
// styled line. Children is read by the tree's reactive model, not by the view,
// so a closure may read signals there.
func TreeView[T any, K comparable](roots func() []T, p TreeViewProps[T, K]) *ui.TreeElement[T, K] {
	expanded := p.Expanded
	if expanded == nil {
		expanded = ui.NewSet[K]()
	}
	label := p.Label
	if label == nil {
		label = func(item T) string { return fmt.Sprint(p.Key(item)) }
	}
	children := p.Children
	if children == nil {
		children = func(T) []T { return nil }
	}
	el := ui.Tree(roots, p.Key, children, func(item T, _ ui.TreeRow) {
		ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center), s.NoWrap(true))).Children(func() {
			if p.Icon != nil {
				ui.Text(func() string { return p.Icon(item) }).
					Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			}
			ui.Text(func() string { return label(item) }).Style(s.NoWrap(true))
		})
	}).Expanded(expanded).Style(s.Of(s.MinWidth(180), s.MaxHeight(300)))
	if p.Selected != nil {
		el.Select(p.Selected)
	}
	if p.LabelText != "" {
		el.Label(p.LabelText)
	}
	return el
}
