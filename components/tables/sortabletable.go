package tables

import (
	"slices"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortableColumn describes a column of a SortableDataTable. Value is the text
// shown in the cell and, unless Compare is set, the value sorted by. Compare
// may be given for numbers or other ordered values.
type SortableColumn[T any] struct {
	Title   string
	ID      string
	Width   float32
	Align   s.Alignment
	Value   func(T) string
	Compare func(a, b T) int
}

func (c SortableColumn[T]) id() string {
	if c.ID != "" {
		return c.ID
	}
	return c.Title
}

// SortableDataTableProps configures a SortableDataTable. Rows is a binding
// returning the records; Sort receives header clicks and can be set by the
// app. Cell overrides the default text rendering when present.
type SortableDataTableProps[T any, K comparable] struct {
	Rows     func() []T
	Key      func(T) K
	Columns  []SortableColumn[T]
	Sort     *ui.Signal[ui.SortOrder]
	Selected *ui.Signal[K]
	Cell     func(item T, col int)
	Label    string
}

// SortableDataTable compares structured records under sortable headers.
//
// MyGo's Table provides the header click, its arrow and keyboard sorting; it
// leaves ordering the records to the app. This wrapper derives a memo of the
// rows from the Rows binding and the Sort signal with a stable sort, and gives
// that memo to the table as its items. Nothing is read while the view is made.
func SortableDataTable[T any, K comparable](p SortableDataTableProps[T, K]) *ui.TableElement[T, K] {
	order := p.Sort
	if order == nil {
		order = ui.NewSignal(ui.SortOrder{})
	}
	sorted := ui.NewMemoFunc(func() []T {
		out := slices.Clone(p.Rows())
		o := order.Get()
		if o.Column == "" {
			return out
		}
		idx := -1
		for i, col := range p.Columns {
			if col.id() == o.Column {
				idx = i
				break
			}
		}
		if idx < 0 {
			return out
		}
		col := p.Columns[idx]
		cmp := col.Compare
		if cmp == nil && col.Value != nil {
			cmp = func(a, b T) int {
				return strings.Compare(strings.ToLower(col.Value(a)), strings.ToLower(col.Value(b)))
			}
		}
		if cmp == nil {
			return out
		}
		sort.SliceStable(out, func(i, j int) bool {
			c := cmp(out[i], out[j])
			if o.Descending {
				return c > 0
			}
			return c < 0
		})
		return out
	}, nil)
	cols := make([]ui.TableColumn, len(p.Columns))
	for i, c := range p.Columns {
		cols[i] = ui.TableColumn{
			Title: c.Title, ID: c.ID, Width: c.Width, Align: c.Align, Sortable: true,
		}
	}
	el := ui.Table(sorted.Get, p.Key, cols, func(item T, col int) {
		if p.Cell != nil {
			p.Cell(item, col)
			return
		}
		if p.Columns[col].Value == nil {
			return
		}
		ui.Text(func() string { return p.Columns[col].Value(item) })
	}).Sort(order).Style(s.Of(s.MinWidth(240), s.MaxHeight(300)))
	if p.Selected != nil {
		el.Select(p.Selected)
	}
	if p.Label != "" {
		el.Label(p.Label)
	}
	return el
}
