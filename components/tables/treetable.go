package tables

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeTableProps configures a TreeTable. Key, Children and Label describe the
// hierarchy; Cell renders the other columns. Selected holds the checked keys
// (a parent is on when all its descendants are on and mixed when some are),
// Expanded holds open keys, Sort receives header clicks, and SortValue is the
// text used to order siblings. OnLoad is called once for each newly expanded
// key, so an app can fill Children lazily.
type TreeTableProps[T any, K comparable] struct {
	Roots     func() []T
	Key       func(T) K
	Children  func(T) []T
	Label     func(T) string
	Columns   []ui.TableColumn
	Cell      func(T, int)
	SortValue func(T) string
	Selected  *ui.Set[K]
	Expanded  *ui.Set[K]
	Chosen    *ui.Signal[K]
	Sort      *ui.Signal[ui.SortOrder]
	OnLoad    func(K)
	LabelText string
}

func (p TreeTableProps[T, K]) childrenOf(item T) []T {
	if p.Children == nil {
		return nil
	}
	return p.Children(item)
}

func (p TreeTableProps[T, K]) keysOf(item T) []K {
	var out []K
	var walk func(T)
	walk = func(cur T) {
		out = append(out, p.Key(cur))
		for _, child := range p.childrenOf(cur) {
			walk(child)
		}
	}
	walk(item)
	return out
}

func (p TreeTableProps[T, K]) stateOf(item T, selected *ui.Set[K]) ui.CheckState {
	keys := p.keysOf(item)
	on := 0
	for _, k := range keys {
		if selected.Has(k) {
			on++
		}
	}
	switch {
	case on == 0:
		return ui.CheckOff
	case on == len(keys):
		return ui.CheckOn
	default:
		return ui.CheckMixed
	}
}

func (p TreeTableProps[T, K]) sorted(nodes []T, order ui.SortOrder) []T {
	if order.Column == "" || p.SortValue == nil {
		return nodes
	}
	found := false
	for _, col := range p.Columns {
		id := col.ID
		if id == "" {
			id = col.Title
		}
		if id == order.Column {
			found = true
			break
		}
	}
	if !found {
		return nodes
	}
	out := slices.Clone(nodes)
	sort.SliceStable(out, func(i, j int) bool {
		a := strings.ToLower(p.SortValue(out[i]))
		b := strings.ToLower(p.SortValue(out[j]))
		if order.Descending {
			return a > b
		}
		return a < b
	})
	return out
}

// TreeTable shows nested rows in columns, with tri-state checks, a
// hierarchy-preserving sort and lazy children.
//
// MyGo's OutlineTable supplies the tree arrows, the columns and the sort
// headers. This wrapper derives its roots and children from the sort signal so
// every level is ordered in place, uses CheckboxStateBase for the parent/child
// check states, and watches the expansion set to request children on first
// open. All of those reads happen in bindings and watches, not in the view.
func TreeTable[T any, K comparable](p TreeTableProps[T, K]) *ui.OutlineTableElement[T, K] {
	selected := p.Selected
	if selected == nil {
		selected = ui.NewSet[K]()
	}
	expanded := p.Expanded
	if expanded == nil {
		expanded = ui.NewSet[K]()
	}
	order := p.Sort
	if order == nil {
		order = ui.NewSignal(ui.SortOrder{})
	}
	label := p.Label
	if label == nil {
		label = func(item T) string { return fmt.Sprint(p.Key(item)) }
	}
	roots := func() []T {
		return p.sorted(slices.Clone(p.Roots()), order.Get())
	}
	children := func(item T) []T {
		kids := p.childrenOf(item)
		if kids == nil {
			return nil
		}
		return p.sorted(kids, order.Get())
	}
	cell := func(item T, col int) {
		if col != 0 {
			if p.Cell != nil {
				p.Cell(item, col)
			}
			return
		}
		state := ui.NewSignal(ui.CheckOff)
		ui.WatchFunc(func() ui.CheckState { return p.stateOf(item, selected) },
			func(v, _ ui.CheckState) {
				if v != ui.CheckMixed && state.Peek() != v {
					state.Set(v)
				}
			}, nil)
		ui.Watch(state.Get, func(v, _ ui.CheckState) {
			if v == ui.CheckMixed {
				return
			}
			for _, k := range p.keysOf(item) {
				selected.Set(k, v == ui.CheckOn)
			}
		})
		ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center), s.NoWrap(true))).Children(func() {
			box := ui.CheckboxStateBase(state).Label("Select " + label(item))
			box.Children(func() {
				ui.Box().Style(s.Of(
					s.Width(16), s.Height(16), s.Radius(3), s.Align(s.Center), s.NoShrink(true),
					s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
					s.When(func() bool { return state.Get() == ui.CheckOn }, s.Background(s.Palette.Accent)),
				)).Children(func() {
					ui.Text(func() string {
						switch state.Get() {
						case ui.CheckOn:
							return "✓"
						case ui.CheckMixed:
							return "–"
						}
						return ""
					}).Style(s.FontSize(11), s.TextColor(s.Palette.AccentText))
				})
			})
			if p.Cell != nil {
				p.Cell(item, 0)
			} else {
				ui.Text(label(item))
			}
		})
	}
	el := ui.OutlineTable(roots, p.Key, children, p.Columns, cell).
		Expanded(expanded).Sort(order).Style(s.Of(s.MinWidth(320), s.MaxHeight(320)))
	if p.Chosen != nil {
		el.Select(p.Chosen)
	}
	if p.LabelText != "" {
		el.Label(p.LabelText)
	}
	if p.OnLoad != nil {
		requested := map[K]bool{}
		ui.WatchFunc(expanded.Keys, func(keys []K, _ []K) {
			for _, k := range keys {
				if !requested[k] {
					requested[k] = true
					p.OnLoad(k)
				}
			}
		}, func(a, b []K) bool { return slices.Equal(a, b) })
	}
	return el
}
