package tables

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReorderableListProps configures a ReorderableList. Items is the bound slice
// the list reorders; a signal is required so a drop can write the new order.
// Row may render richer content, Selected and Selection bind the row choices,
// and OnReorder is called after a successful drop.
type ReorderableListProps[T any, K comparable] struct {
	Items     *ui.Signal[[]T]
	Key       func(T) K
	Label     func(T) string
	Row       func(T, ui.ListRow)
	Selected  *ui.Signal[K]
	Selection *ui.Set[K]
	RowHeight float32
	LabelText string
	OnReorder func(rows []int, to int)
}

// ReorderableList organizes items by dragging them into place.
//
// MyGo's List has native Reorder: a drag chooses the selected rows, shows a
// drop line and scrolls near the edges. This wrapper writes the new order back
// to the caller's signal with ui.MoveItems and keeps the app's row renderer,
// selection and notification in the same bindings.
func ReorderableList[T any, K comparable](p ReorderableListProps[T, K]) *ui.ListElement[T, K] {
	label := p.Label
	if label == nil {
		label = func(item T) string { return fmt.Sprint(p.Key(item)) }
	}
	row := p.Row
	if row == nil {
		row = func(item T, _ ui.ListRow) {
			ui.Text(func() string { return label(item) })
		}
	}
	el := ui.List(p.Items, p.Key, row).Style(s.Of(s.MinWidth(180), s.MaxHeight(320)))
	if p.RowHeight > 0 {
		el.RowHeight(p.RowHeight)
	}
	el.Reorder(func(rows []int, to int) {
		p.Items.Set(ui.MoveItems(p.Items.Peek(), rows, to))
		if p.OnReorder != nil {
			p.OnReorder(rows, to)
		}
	})
	if p.Selected != nil {
		el.Select(p.Selected)
	}
	if p.Selection != nil {
		el.SelectMany(p.Selection)
	}
	if p.LabelText != "" {
		el.Label(p.LabelText)
	}
	return el
}
