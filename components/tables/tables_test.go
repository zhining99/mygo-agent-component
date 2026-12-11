package tables_test

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/components/tables"
)

func mount(t *testing.T, view func(), check func(*ui.Tester)) {
	t.Helper()
	tt := ui.NewTester(view, 900, 640)
	t.Cleanup(tt.Close)
	defer func() {
		if reads := tt.Untracked(); len(reads) > 0 {
			t.Errorf("untracked reads: %v", reads)
		}
	}()
	check(tt)
}

type fileNode struct {
	ID   string
	Name string
	Kids []fileNode
}

func TestTreeViewSelectsAndExpands(t *testing.T) {
	roots := ui.NewSignalFunc([]fileNode{
		{ID: "src", Name: "src", Kids: []fileNode{{ID: "main", Name: "main.go"}}},
		{ID: "docs", Name: "docs"},
	}, nil)
	selected := ui.NewSignal("")
	expanded := ui.NewSet[string]()
	mount(t, func() {
		tables.TreeView(roots.Get, tables.TreeViewProps[fileNode, string]{
			Key:       func(n fileNode) string { return n.ID },
			Children:  func(n fileNode) []fileNode { return n.Kids },
			Label:     func(n fileNode) string { return n.Name },
			Selected:  selected,
			Expanded:  expanded,
			LabelText: "Project files",
		})
	}, func(tt *ui.Tester) {
		if err := tt.Click("docs"); err != nil {
			t.Fatal(err)
		}
		if got := selected.Peek(); got != "docs" {
			t.Fatalf("selected = %q, want docs", got)
		}
		if err := tt.Click("src"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		if !expanded.PeekHas("src") {
			t.Fatal("Right did not expand src")
		}
		if !tt.HasText("main.go") {
			t.Errorf("texts = %q, want the child row", tt.Texts())
		}
		tt.Key(0, ui.KeyLeft)
		if expanded.PeekHas("src") {
			t.Error("Left did not collapse src")
		}
	})
}

func TestFilterToolbarFiltersAndResets(t *testing.T) {
	query := ui.NewSignal("")
	active := ui.NewSet[string]()
	count := ui.NewSignal(12)
	mount(t, func() {
		tables.FilterToolbar(tables.FilterToolbarProps{
			Query:  query,
			Active: active,
			Facets: []tables.FilterFacet{
				{Name: "Status", Values: []string{"Open", "Closed"}},
				{Name: "Label", Values: []string{"Bug"}},
			},
			ResultCount: func() string { return fmt.Sprintf("%d items", count.Get()) },
		})
	}, func(tt *ui.Tester) {
		if err := tt.Click("Open"); err != nil {
			t.Fatal(err)
		}
		if !tables.HasFilter(active, "Status", "Open")() {
			t.Fatalf("active = %v, want Status=Open", active.PeekKeys())
		}
		if err := tt.Click("Bug"); err != nil {
			t.Fatal(err)
		}
		if active.PeekLen() != 2 {
			t.Fatalf("active = %v, want two filters", active.PeekKeys())
		}
		if err := tt.Click("Filter"); err != nil {
			t.Fatal(err)
		}
		tt.Type("api")
		if got := query.Peek(); got != "api" {
			t.Fatalf("query = %q, want api", got)
		}
		count.Set(3)
		tt.Frame()
		if !tt.HasText("3 items") {
			t.Errorf("texts = %q, want the new count", tt.Texts())
		}
		if err := tt.Click("Clear all"); err != nil {
			t.Fatal(err)
		}
		if query.Peek() != "" || active.PeekLen() != 0 {
			t.Errorf("reset left query %q and filters %v", query.Peek(), active.PeekKeys())
		}
	})
}

type record struct {
	Name  string
	Score int
}

func TestSortableDataTableSortsRows(t *testing.T) {
	rows := ui.NewSignalFunc([]record{{"Ada", 30}, {"Bob", 10}, {"Cleo", 20}}, nil)
	order := ui.NewSignal(ui.SortOrder{})
	selected := ui.NewSignal("")
	mount(t, func() {
		tables.SortableDataTable(tables.SortableDataTableProps[record, string]{
			Rows: rows.Get,
			Key:  func(r record) string { return r.Name },
			Columns: []tables.SortableColumn[record]{
				{Title: "Name", Value: func(r record) string { return r.Name }},
				{
					Title:   "Score",
					Value:   func(r record) string { return strconv.Itoa(r.Score) },
					Compare: func(a, b record) int { return a.Score - b.Score },
				},
			},
			Sort:     order,
			Selected: selected,
		})
	}, func(tt *ui.Tester) {
		if err := tt.Click("Score"); err != nil {
			t.Fatal(err)
		}
		if got := order.Peek(); got.Column != "Score" {
			t.Fatalf("sort = %+v, want by Score", got)
		}
		tt.Frame()
		bob, _ := tt.Find("Bob")
		cleo, _ := tt.Find("Cleo")
		ada, _ := tt.Find("Ada")
		if !(bob.Y < cleo.Y && cleo.Y < ada.Y) {
			t.Errorf("ascending rows at y %v, %v, %v", bob.Y, cleo.Y, ada.Y)
		}
		if err := tt.Click("Score"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		ada, _ = tt.Find("Ada")
		cleo, _ = tt.Find("Cleo")
		bob, _ = tt.Find("Bob")
		if !order.Peek().Descending || !(ada.Y < cleo.Y && cleo.Y < bob.Y) {
			t.Errorf("descending: sort %+v, rows at y %v, %v, %v", order.Peek(), ada.Y, cleo.Y, bob.Y)
		}
		if err := tt.Click("Bob"); err != nil {
			t.Fatal(err)
		}
		if got := selected.Peek(); got != "Bob" {
			t.Errorf("selected = %q, want Bob", got)
		}
	})
}

func TestReorderableListDragsRows(t *testing.T) {
	items := ui.NewSignalFunc([]string{"a", "b", "c", "d", "e", "f"}, nil)
	var moves [][]int
	mount(t, func() {
		tables.ReorderableList(tables.ReorderableListProps[string, string]{
			Items:     items,
			Key:       func(s string) string { return s },
			RowHeight: 30,
			OnReorder: func(rows []int, to int) {
				moves = append(moves, append(append([]int(nil), rows...), to))
			},
		})
	}, func(tt *ui.Tester) {
		b, ok := tt.Find("b")
		if !ok {
			t.Fatal("no b row")
		}
		e, ok := tt.Find("e")
		if !ok {
			t.Fatal("no e row")
		}
		tt.Drag(b.Center(), ui.Point{X: e.X, Y: e.Y + e.H - 2})
		if want := []string{"a", "c", "d", "e", "b", "f"}; !slices.Equal(items.Peek(), want) {
			t.Errorf("items = %q, want %q", items.Peek(), want)
		}
		if len(moves) != 1 || !slices.Equal(moves[0], []int{1, 5}) {
			t.Errorf("moves = %v, want [[1 5]]", moves)
		}
	})
}

func TestJSONViewerSearchesPagesCopiesAndSplits(t *testing.T) {
	value, err := tables.DecodeJSON(`{"name":"Ada","token":"s3cr3t","items":[0,1,2,3,4,5,6]}`)
	if err != nil {
		t.Fatal(err)
	}
	query := ui.NewSignal("")
	expanded := ui.NewSet[string]()
	selected := ui.NewSignal("")
	pages := ui.NewSignalFunc(map[string]int{}, maps.Equal)
	split := ui.NewSignal(ui.Point{X: 240})
	mount(t, func() {
		tables.JSONViewer(tables.JSONViewerProps{
			Value:    value,
			Query:    query,
			Expanded: expanded,
			Selected: selected,
			Pages:    pages,
			PageSize: 3,
			Preview:  true,
			Split:    split,
		})
	}, func(tt *ui.Tester) {
		if !tt.HasText("token") {
			t.Fatalf("texts = %q, want the root's children", tt.Texts())
		}
		expanded.Add("$.items")
		tt.Frame()
		if !tt.HasText("[0]") || !tt.HasText("Show 4 more") {
			t.Fatalf("texts = %q, want the first page and its more action", tt.Texts())
		}
		if err := tt.Click("Show 4 more"); err != nil {
			t.Fatal(err)
		}
		if got := pages.Peek()["$.items"]; got != 1 {
			t.Fatalf("page = %d, want 1", got)
		}
		tt.Frame()
		if !tt.HasText("[3]") {
			t.Errorf("texts = %q, want the second page", tt.Texts())
		}
		query.Set("token")
		tt.Frame()
		if !tt.HasText("token") || tt.HasText("name:") {
			t.Errorf("texts = %q, want only the search hit", tt.Texts())
		}
		if !expanded.PeekHas("$") {
			t.Error("search did not expand the matching branch")
		}
		query.Set("")
		expanded.Delete("$.items")
		tt.Frame()
		if err := tt.Click("Copy value $.token"); err != nil {
			t.Fatal(err)
		}
		if got := tt.Clipboard(); got != `"s3cr3t"` {
			t.Errorf("clipboard = %q, want the JSON value", got)
		}
		if err := tt.Click("Copy path $.token"); err != nil {
			t.Fatal(err)
		}
		if got := tt.Clipboard(); got != "$.token" {
			t.Errorf("clipboard = %q, want the path", got)
		}
		selected.Set("$.token")
		tt.Frame()
		if !tt.HasText("$.token") {
			t.Errorf("texts = %q, want the selected value in the preview", tt.Texts())
		}
		handle, ok := tt.Find("|")
		if !ok {
			t.Fatal("no draggable divider")
		}
		tt.Drag(handle.Center(), ui.Point{X: handle.X + 60, Y: handle.Y + handle.H/2})
		if split.Peek().X <= 240 {
			t.Errorf("divider at %v, want it moved right", split.Peek())
		}
	})
}

type treeRow struct {
	ID   string
	Name string
	Kids []treeRow
}

func TestTreeTableChecksSortsAndLoads(t *testing.T) {
	roots := ui.NewSignalFunc([]treeRow{
		{ID: "z", Name: "zulu", Kids: []treeRow{{ID: "z1", Name: "zeta"}, {ID: "z2", Name: "aardvark"}}},
		{ID: "a", Name: "alpha"},
	}, nil)
	selected := ui.NewSet[string]()
	expanded := ui.NewSet[string]()
	order := ui.NewSignal(ui.SortOrder{})
	var loaded []string
	mount(t, func() {
		tables.TreeTable(tables.TreeTableProps[treeRow, string]{
			Roots:     roots.Get,
			Key:       func(r treeRow) string { return r.ID },
			Children:  func(r treeRow) []treeRow { return r.Kids },
			Label:     func(r treeRow) string { return r.Name },
			Columns:   []ui.TableColumn{{Title: "Name", Sortable: true}},
			SortValue: func(r treeRow) string { return r.Name },
			Selected:  selected,
			Expanded:  expanded,
			Sort:      order,
			OnLoad:    func(k string) { loaded = append(loaded, k) },
		})
	}, func(tt *ui.Tester) {
		expanded.Add("z")
		tt.Frame()
		if !slices.Contains(loaded, "z") {
			t.Errorf("loaded = %v, want z requested on expand", loaded)
		}
		if !tt.HasText("zeta") || !tt.HasText("aardvark") {
			t.Fatalf("texts = %q, want the loaded children", tt.Texts())
		}
		if err := tt.Click("Select zeta"); err != nil {
			t.Fatal(err)
		}
		if !selected.PeekHas("z1") || selected.PeekHas("z") {
			t.Errorf("selection = %v, want only the mixed parent's child", selected.PeekKeys())
		}
		if err := tt.Click("Select zulu"); err != nil {
			t.Fatal(err)
		}
		if !selected.PeekHas("z") || !selected.PeekHas("z1") || !selected.PeekHas("z2") {
			t.Errorf("selection = %v, want the parent and all its children", selected.PeekKeys())
		}
		if err := tt.Click("Select zulu"); err != nil {
			t.Fatal(err)
		}
		if selected.PeekLen() != 0 {
			t.Errorf("selection = %v, want none", selected.PeekKeys())
		}
		if err := tt.Click("Name"); err != nil {
			t.Fatal(err)
		}
		if order.Peek().Column != "Name" {
			t.Fatalf("sort = %+v, want by Name", order.Peek())
		}
		tt.Frame()
		alpha, _ := tt.Find("alpha")
		zulu, _ := tt.Find("zulu")
		if !(alpha.Y < zulu.Y) {
			t.Errorf("sorted rows at y %v and %v, want alpha above zulu", alpha.Y, zulu.Y)
		}
		aardvark, _ := tt.Find("aardvark")
		zeta, _ := tt.Find("zeta")
		if !(aardvark.Y < zeta.Y) {
			t.Errorf("children at y %v and %v, want aardvark above zeta", aardvark.Y, zeta.Y)
		}
	})
}
