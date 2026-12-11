package tables

import (
	"encoding/json"
	"fmt"
	"maps"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// DecodeJSON parses raw JSON into the value a JSONViewer displays.
func DecodeJSON(raw string) (any, error) {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, err
	}
	return v, nil
}

type jsonKind uint8

const (
	jsonScalar jsonKind = iota
	jsonObject
	jsonArray
	jsonPage
)

// jsonNode is a row of the viewer. Path is the property path used as the
// tree's key and by copy-path; Text is the row's one-line preview.
type jsonNode struct {
	Path  string
	Name  string
	Text  string
	Value any
	Kind  jsonKind
	Page  int
}

// JSONViewerProps configures a JSONViewer. Value is a decoded JSON value or
// any Go value made of maps and slices. Query, Expanded, Selected and Pages
// are optional bindings; when omitted the viewer owns them. Split follows the
// divider's x offset when Preview is set.
type JSONViewerProps struct {
	Value    any
	Query    *ui.Signal[string]
	Expanded *ui.Set[string]
	Selected *ui.Signal[string]
	Pages    *ui.Signal[map[string]int]
	PageSize int
	Preview  bool
	Split    *ui.Signal[ui.Point]
	Label    string
}

type jsonModel struct {
	root     jsonNode
	values   map[string]any
	query    func() string
	pages    *ui.Signal[map[string]int]
	pageSize int
}

func jsonText(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

// scalarText is for search: containers are matched through their children,
// so marshalling a whole object for every candidate would do no useful work.
func scalarText(v any) string {
	switch v.(type) {
	case map[string]any, []any:
		return ""
	}
	return jsonText(v)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

// jsonAction is a small labelled button: the accessible name keeps the full
// path while the visible face stays short in a narrow tree row.
func jsonAction(label func() string, face string, onClick func()) ui.Element {
	el := ui.ButtonBase().Label(label).Style(s.Of(
		myarc.ControlStyle(myarc.VariantGhost, myarc.SizeSM), s.NoShrink(true),
	))
	el.OnClick(onClick)
	el.Children(func() { ui.Text(face) })
	return el
}

func makeJSONNode(path, name string, value any) jsonNode {
	n := jsonNode{Path: path, Name: name, Value: value}
	switch v := value.(type) {
	case map[string]any:
		n.Kind = jsonObject
		n.Text = fmt.Sprintf("%s {%d}", name, len(v))
	case []any:
		n.Kind = jsonArray
		n.Text = fmt.Sprintf("%s [%d]", name, len(v))
	default:
		n.Text = name + ": " + truncate(jsonText(value), 48)
	}
	return n
}

func indexJSON(v any) map[string]any {
	out := map[string]any{"$": v}
	var walk func(any, string)
	walk = func(cur any, path string) {
		switch x := cur.(type) {
		case map[string]any:
			for k, child := range x {
				p := path + "." + k
				out[p] = child
				walk(child, p)
			}
		case []any:
			for i, child := range x {
				p := fmt.Sprintf("%s[%d]", path, i)
				out[p] = child
				walk(child, p)
			}
		}
	}
	walk(v, "$")
	return out
}

func (m *jsonModel) allChildren(n jsonNode) []jsonNode {
	switch x := n.Value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]jsonNode, 0, len(keys))
		for _, k := range keys {
			out = append(out, makeJSONNode(n.Path+"."+k, k, x[k]))
		}
		return out
	case []any:
		out := make([]jsonNode, 0, len(x))
		for i, child := range x {
			p := fmt.Sprintf("%s[%d]", n.Path, i)
			out = append(out, makeJSONNode(p, fmt.Sprintf("[%d]", i), child))
		}
		return out
	default:
		return nil
	}
}

func (m *jsonModel) matches(n jsonNode) bool {
	q := strings.TrimSpace(m.query())
	if q == "" {
		return true
	}
	if containsFold(n.Name, q) || containsFold(n.Path, q) || containsFold(scalarText(n.Value), q) {
		return true
	}
	for _, child := range m.allChildren(n) {
		if m.matches(child) {
			return true
		}
	}
	return false
}

// children is the tree's reactive children binding: it follows the search
// query and the paged array position, so neither is read in a view body. A
// search shows all matching nodes; paging applies to the unfiltered tree.
func (m *jsonModel) children(n jsonNode) []jsonNode {
	switch x := n.Value.(type) {
	case map[string]any:
		out := []jsonNode{}
		for _, child := range m.allChildren(n) {
			if m.matches(child) {
				out = append(out, child)
			}
		}
		return out
	case []any:
		out := []jsonNode{}
		if strings.TrimSpace(m.query()) != "" {
			for _, child := range m.allChildren(n) {
				if m.matches(child) {
					out = append(out, child)
				}
			}
			return out
		}
		page := m.pages.Get()[n.Path]
		start := page * m.pageSize
		if start < 0 {
			start = 0
		}
		if start >= len(x) {
			start = max(0, len(x)-m.pageSize)
		}
		end := min(len(x), start+m.pageSize)
		for _, child := range m.allChildren(n)[start:end] {
			out = append(out, child)
		}
		if end < len(x) {
			out = append(out, jsonNode{
				Path: n.Path + "#more", Name: fmt.Sprintf("Show %d more", len(x)-end),
				Value: n.Path, Kind: jsonPage, Page: page + 1,
			})
		}
		if start > 0 {
			out = append(out, jsonNode{
				Path: n.Path + "#prev", Name: "Previous page",
				Value: n.Path, Kind: jsonPage, Page: page - 1,
			})
		}
		return out
	default:
		return nil
	}
}

// JSONViewer shows decoded JSON as a collapsible tree with search, paged long
// arrays and copy actions for a value or its path.
//
// MyGo has no JSON widget, so this is a Tree of property paths. Its children
// binding derives the visible nodes from the query and the page-per-path map,
// and a watch expands branches that hold a search hit; the root opens at
// first and clearing a search leaves those branches open. Copy uses MyGo's
// clipboard. The optional preview pane is split by a Draggable divider whose
// offset is a signal, the adaptation for Arc's resizable detail panel.
func JSONViewer(p JSONViewerProps) ui.Element {
	query := p.Query
	if query == nil {
		query = ui.NewSignal("")
	}
	expanded := p.Expanded
	if expanded == nil {
		expanded = ui.NewSet[string]()
	}
	selected := p.Selected
	if selected == nil {
		selected = ui.NewSignal("")
	}
	pages := p.Pages
	if pages == nil {
		pages = ui.NewSignalFunc(map[string]int{}, maps.Equal)
	}
	split := p.Split
	if split == nil {
		split = ui.NewSignal(ui.Point{X: 240})
	}
	size := p.PageSize
	if size <= 0 {
		size = 20
	}
	root := makeJSONNode("$", "$", p.Value)
	m := &jsonModel{root: root, values: indexJSON(p.Value), query: query.Get, pages: pages, pageSize: size}
	expanded.Add(root.Path)

	ui.WatchFunc(query.Get, func(q, _ string) {
		if strings.TrimSpace(q) == "" {
			return
		}
		var walk func(jsonNode)
		walk = func(n jsonNode) {
			for _, child := range m.allChildren(n) {
				if !m.matches(child) {
					continue
				}
				if child.Kind == jsonObject || child.Kind == jsonArray {
					expanded.Add(child.Path)
				}
				walk(child)
			}
		}
		walk(root)
	}, nil)

	copied := ui.NewSignal("")
	copyText := func(text, what string) {
		if c := ui.Current(); c != nil {
			c.WriteClipboard(text)
		}
		copied.Set(what)
	}

	rootEl := ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Stretch), s.MinHeight(240)))
	rootEl.Children(func() {
		leftAttrs := []s.Attr{s.Gap(6)}
		if p.Preview {
			leftAttrs = append(leftAttrs, s.Width(func() float32 { return max(float32(160), split.Get().X) }))
		} else {
			leftAttrs = append(leftAttrs, s.Width(s.Fill))
		}
		ui.Column().Style(s.Of(leftAttrs...)).Children(func() {
			ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
				myarc.SearchField(query, myarc.InputProps{
					Label: "Search JSON", Placeholder: "Search keys and values",
				})
			})
			ui.Tree([]jsonNode{root}, func(n jsonNode) string { return n.Path }, m.children,
				func(n jsonNode, _ ui.TreeRow) {
					if n.Kind == jsonPage {
						path, _ := n.Value.(string)
						page := n.Page
						myarc.GhostButton(n.Name, myarc.ButtonProps{
							Size: myarc.SizeSM,
							OnClick: func() {
								pages.Update(func(cur map[string]int) map[string]int {
									next := maps.Clone(cur)
									if next == nil {
										next = map[string]int{}
									}
									next[path] = max(page, 0)
									return next
								})
							},
						})
						return
					}
					ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center), s.NoWrap(true))).Children(func() {
						ui.Text(n.Text).Style(s.NoWrap(true))
						jsonAction(func() string {
							if copied.Get() == "value:"+n.Path {
								return "Copied value"
							}
							return "Copy value " + n.Path
						}, "Value", func() { copyText(jsonText(n.Value), "value:"+n.Path) })
						jsonAction(func() string {
							if copied.Get() == "path:"+n.Path {
								return "Copied path"
							}
							return "Copy path " + n.Path
						}, "Path", func() { copyText(n.Path, "path:"+n.Path) })
					})
				}).Expanded(expanded).Style(s.Of(s.MaxHeight(280))).Select(selected)
		})
		if !p.Preview {
			return
		}
		ui.Box().Style(s.Of(
			s.Width(8), s.NoShrink(true), s.Cursor(s.CursorResizeColumn),
			s.Background(s.Palette.Border), s.Align(s.Center),
		)).Label("Resize JSON panes").Draggable(split, ui.DraggableOptions{Axis: s.Horizontal}).Children(func() {
			ui.Text("|").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.ScrollView().Style(s.Of(
			s.Grow(1), s.MinWidth(160), s.Padding(10, 12), s.Font("monospace"), s.FontSize(12),
			s.Background(s.Palette.Surface), s.Radius(myarc.CornerRadius(myarc.SizeSM)),
		)).Children(func() {
			ui.Text(func() string {
				path := selected.Get()
				v, ok := m.values[path]
				if !ok {
					return "Select a value to inspect"
				}
				b, err := json.MarshalIndent(v, "", "  ")
				if err != nil {
					return fmt.Sprint(v)
				}
				return path + "\n" + string(b)
			}).PreserveSpaces()
		})
	})
	if p.Label != "" {
		rootEl.Label(p.Label)
	}
	return rootEl
}
