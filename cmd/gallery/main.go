// Command gallery opens a native MyGo window that mirrors the static gallery:
// search, category filters, a card grid for all Arc Free items, and a detail
// dialog with the Go package, symbol and source location.
package main

import (
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/catalog"
	"github.com/zhining99/mygo-agent-component/cmd/gallery/previews"
)

var (
	canvas     = s.Hex("#f4f6fa")
	paper      = s.Hex("#ffffff")
	ink        = s.Hex("#141a26")
	muted      = s.Hex("#5d6779")
	line       = s.Hex("#dce2ec")
	accent     = s.Hex("#3457d5")
	accentSoft = s.Hex("#e9edfd")
	success    = s.Hex("#12805c")

	rootStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(canvas))
	sideStyle = s.Of(s.Width(240), s.Height(s.Fill), s.Padding(16), s.Gap(10),
		s.Background(paper), s.BorderWidth(0, 1, 0, 0), s.BorderColor(line))
	cardStyle = s.Of(s.Padding(14), s.Radius(10), s.Background(paper),
		s.BorderWidth(1), s.BorderColor(line))
	chipStyle  = s.Of(s.Padding(6, 10), s.Radius(999), s.Background(canvas), s.TextColor(muted))
	previewBox = s.Of(s.Padding(10), s.Radius(8), s.Background(canvas), s.MinHeight(72), s.Overflow(s.Clip))
)

type category struct {
	key   string
	label string
	count int
}

var categoryLabels = map[string]string{
	"actions": "操作", "blocks": "页面块", "data": "数据展示",
	"disclosure": "展开与导航", "feedback": "反馈", "inputs": "输入",
	"special": "特殊", "text": "文本效果",
}

var categories = buildCategories()

func buildCategories() []category {
	counts := map[string]int{}
	for _, entry := range catalog.Gallery {
		counts[entry.Category]++
	}
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := []category{{key: "all", label: "全部", count: len(catalog.Gallery)}}
	for _, key := range keys {
		label := categoryLabels[key]
		if label == "" {
			label = key
		}
		out = append(out, category{key: key, label: label, count: counts[key]})
	}
	return out
}

func detailRow(label string, value func() string) {
	ui.Row().Style(s.Of(s.Padding(7, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(line), s.Gap(12))).Children(func() {
		ui.Text(label).Style(s.Width(78), s.TextColor(muted), s.FontSize(12))
		ui.Text(value).Style(s.TextColor(ink), s.FontSize(12))
	})
}

func view() {
	query := ui.NewSignal("")
	selectedCategory := ui.NewSignal("all")
	selected := ui.NewSignal(catalog.GalleryEntry{})
	detailOpen := ui.NewSignal(false)

	shown := ui.NewMemoFunc(func() []catalog.GalleryEntry {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		categoryKey := selectedCategory.Get()
		out := make([]catalog.GalleryEntry, 0, len(catalog.Gallery))
		for _, entry := range catalog.Gallery {
			if categoryKey != "all" && entry.Category != categoryKey {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(entry.Name+" "+entry.Title+" "+entry.Description+" "+entry.Symbol), q) {
				continue
			}
			out = append(out, entry)
		}
		return out
	}, slices.Equal)
	count := ui.NewMemo(func() int { return len(shown.Get()) })

	ui.Row().Style(rootStyle).Children(func() {
		ui.Column().Style(sideStyle).Children(func() {
			ui.Text("MyArc").Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(ink))
			ui.Text("MyGo 1.0 组件库").Style(s.FontSize(12), s.TextColor(muted))
			ui.TextInput(query).Placeholder("搜索组件或符号").Label("搜索组件或符号").Style(s.Of(
				s.Padding(8, 10), s.Radius(8), s.Background(canvas),
				s.BorderWidth(1), s.BorderColor(line),
			))
			for _, cat := range categories {
				ui.Button("").Label(cat.label).OnClick(func() { selectedCategory.Set(cat.key) }).Style(s.Of(
					s.Justify(s.SpaceBetween), s.Radius(7), s.TextColor(ink),
					s.When(func() bool { return selectedCategory.Get() == cat.key },
						s.Background(accentSoft), s.TextColor(accent)),
				)).Children(func() {
					ui.Text(cat.label)
					ui.Text(fmt.Sprintf("%d", cat.count)).Style(s.TextColor(muted), s.FontSize(11))
				})
			}
		})

		ui.Column().Style(s.Of(s.Grow(1), s.Height(s.Fill), s.Padding(24), s.Gap(12))).Children(func() {
			ui.Text("143 个组件，一个 Go 二进制。").Style(s.FontSize(30), s.FontWeight(s.Bold), s.TextColor(ink))
			ui.Text("按类别浏览全部 Arc Free 条目，每张卡片直接渲染组件，点击详情查看 Go 包、符号和源码位置。").Style(s.TextColor(muted), s.FontSize(14))
			ui.Textf("%d / %d 项", count, len(catalog.Gallery)).Style(s.TextColor(accent), s.FontSize(13))

			ui.ScrollView().Style(s.Of(s.Grow(1), s.Height(s.Fill))).Children(func() {
				ui.Box().Style(s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(10))).Children(func() {
					ui.For(shown, func(entry catalog.GalleryEntry) string { return entry.Name }, func(entry catalog.GalleryEntry) {
						ui.Box().Style(cardStyle).Children(func() {
							ui.Text(entry.Name).Style(s.FontSize(12), s.TextColor(accent))
							ui.Text(entry.Title).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(ink))
							ui.Text(entry.Description).Style(s.FontSize(12), s.TextColor(muted), s.MaxLines(2))
							ui.Box().Style(previewBox).Children(func() {
								if fn := previews.Make(entry.Name); fn != nil {
									fn()
								}
							})
							ui.Row().Style(s.Of(s.Gap(8), s.PaddingTop(8))).Children(func() {
								ui.Text(entry.Symbol).Style(s.Grow(1), s.FontSize(11), s.TextColor(success))
								ui.Button("详情").OnClick(func() {
									selected.Set(entry)
									detailOpen.Set(true)
								}).Style(chipStyle)
							})
						})
					})
				})
			})
		})
	})

	ui.Dialog(detailOpen, func(panel ui.Element) {
		panel.Style(s.Of(s.Width(480), s.Padding(24), s.Radius(14), s.Background(paper)))
		ui.Text(func() string { return selected.Get().Name }).Style(s.FontSize(12), s.TextColor(accent))
		ui.Text(func() string { return selected.Get().Title }).Style(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(ink))
		ui.Text(func() string { return selected.Get().Description }).Style(s.TextColor(muted))
		ui.DynamicOn(func() string { return selected.Get().Name }, func(name string) {
			ui.Box().Style(s.Of(previewBox, s.MinHeight(120))).Children(func() {
				if fn := previews.Make(name); fn != nil {
					fn()
				}
			})
		})

		detailRow("类别", func() string {
			key := selected.Get().Category
			if label := categoryLabels[key]; label != "" {
				return label
			}
			return key
		})
		detailRow("Go 符号", func() string { return selected.Get().Symbol })
		detailRow("源码文件", func() string { return selected.Get().Source })
		detailRow("导入", func() string {
			entry := selected.Get()
			return fmt.Sprintf("import %s \"%s\"", entry.PackageName, entry.Package)
		})

		ui.Row().Style(s.Of(s.Gap(8), s.Justify(s.End), s.PaddingTop(16))).Children(func() {
			ui.Button("复制导入语句").OnClick(func() {
				entry := selected.Peek()
				ui.Current().WriteClipboard(fmt.Sprintf("import %s \"%s\"", entry.PackageName, entry.Package))
			})
			ui.Button("查看源码").OnClick(func() { ui.Current().OpenURL(selected.Peek().SourceURL) })
			ui.PrimaryButton("关闭").OnClick(func() { detailOpen.Set(false) })
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "MyArc Gallery", Width: 1180, Height: 760, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
