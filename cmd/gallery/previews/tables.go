package previews

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/components/tables"
)

func init() {
	add("filter-toolbar", previewFilterToolbar)
	add("json-viewer", previewJSONViewer)
	add("reorderable-list", previewReorderableList)
	add("sortable-data-table", previewSortableDataTable)
	add("tree-table", previewTreeTable)
	add("tree-view", previewTreeView)
}

func previewFilterToolbar() {
	query := ui.NewSignal("")
	active := ui.NewSet[string]()
	tables.FilterToolbar(tables.FilterToolbarProps{
		Query:       query,
		Active:      active,
		Facets:      []tables.FilterFacet{{Name: "Status", Values: []string{"Open", "Done"}}},
		Placeholder: "Search tasks",
		ResultCount: func() string {
			if strings.TrimSpace(query.Get()) != "" {
				return "1 of 4"
			}
			return fmt.Sprintf("%d of 4", 4-active.Len())
		},
	})
}

func previewJSONViewer() {
	value := map[string]any{
		"name":  "Ada",
		"stack": []any{"Go", "MyGo", "SQL"},
		"on":    true,
	}
	query := ui.NewSignal("")
	expanded := ui.NewSet[string]()
	selected := ui.NewSignal("")
	tables.JSONViewer(tables.JSONViewerProps{
		Value:    value,
		Query:    query,
		Expanded: expanded,
		Selected: selected,
		PageSize: 3,
	}).Style(s.Of(s.MinHeight(88), s.MaxHeight(88)))
}

func previewReorderableList() {
	items := ui.NewSignalFunc([]string{"Design", "Build", "Review"}, nil)
	selected := ui.NewSignal("")
	tables.ReorderableList(tables.ReorderableListProps[string, string]{
		Items:     items,
		Key:       func(item string) string { return item },
		Selected:  selected,
		RowHeight: 22,
		LabelText: "Pipeline stages",
	}).Style(s.Of(s.MaxHeight(84)))
}

type previewRecord struct {
	Name  string
	Score int
}

func previewSortableDataTable() {
	rows := ui.NewSignalFunc([]previewRecord{{"Ada", 30}, {"Bo", 10}, {"Cy", 20}}, nil)
	order := ui.NewSignal(ui.SortOrder{})
	selected := ui.NewSignal("")
	tables.SortableDataTable(tables.SortableDataTableProps[previewRecord, string]{
		Rows: rows.Get,
		Key:  func(r previewRecord) string { return r.Name },
		Columns: []tables.SortableColumn[previewRecord]{
			{Title: "Name", Value: func(r previewRecord) string { return r.Name }, Width: 96},
			{
				Title:   "Score",
				Value:   func(r previewRecord) string { return strconv.Itoa(r.Score) },
				Compare: func(a, b previewRecord) int { return a.Score - b.Score },
				Width:   64,
			},
		},
		Sort:     order,
		Selected: selected,
	}).Style(s.Of(s.MaxHeight(84)))
}

type previewNode struct {
	ID   string
	Name string
	Kind string
	Kids []previewNode
}

func previewTreeTable() {
	roots := ui.NewSignalFunc([]previewNode{
		{ID: "src", Name: "src", Kind: "folder", Kids: []previewNode{{ID: "main", Name: "main.go", Kind: "go"}}},
		{ID: "docs", Name: "docs", Kind: "folder"},
	}, nil)
	selected := ui.NewSet[string]()
	expanded := ui.NewSet[string]()
	order := ui.NewSignal(ui.SortOrder{})
	chosen := ui.NewSignal("")
	tables.TreeTable(tables.TreeTableProps[previewNode, string]{
		Roots:    roots.Get,
		Key:      func(n previewNode) string { return n.ID },
		Children: func(n previewNode) []previewNode { return n.Kids },
		Label:    func(n previewNode) string { return n.Name },
		Columns: []ui.TableColumn{
			{Title: "Name", Sortable: true, Width: 120},
			{Title: "Kind", Width: 70},
		},
		Cell: func(n previewNode, col int) {
			if col == 1 {
				ui.Text(n.Kind)
			}
		},
		SortValue: func(n previewNode) string { return n.Name },
		Selected:  selected,
		Expanded:  expanded,
		Chosen:    chosen,
		Sort:      order,
		LabelText: "Project files",
	}).Style(s.Of(s.MaxHeight(84)))
}

func previewTreeView() {
	roots := ui.NewSignalFunc([]previewNode{
		{ID: "src", Name: "src", Kids: []previewNode{{ID: "main", Name: "main.go"}}},
		{ID: "docs", Name: "docs"},
	}, nil)
	selected := ui.NewSignal("")
	expanded := ui.NewSet[string]()
	tables.TreeView(roots.Get, tables.TreeViewProps[previewNode, string]{
		Key:      func(n previewNode) string { return n.ID },
		Children: func(n previewNode) []previewNode { return n.Kids },
		Label:    func(n previewNode) string { return n.Name },
		Icon: func(n previewNode) string {
			if len(n.Kids) > 0 {
				return "▸"
			}
			return "·"
		},
		Selected:  selected,
		Expanded:  expanded,
		LabelText: "Project files",
	}).Style(s.Of(s.MaxHeight(84)))
}
