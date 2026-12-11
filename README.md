# MyGo UI 组件库

面向 [MyGo](https://github.com/egoist/mygo) 原生 UI 的组件库文档与示例索引。组件以纯 Go 绘制在 GPU 上，不依赖 HTML、JavaScript 或 WebView；设计语言来自 [Lobe UI](https://github.com/lobehub/lobe-ui)，明暗主题与设计 token 内置。

> **仓库现状**：本仓库目前只包含文档，尚无组件源码。下文的组件清单与代码示例来自上游实现 [lobehub/lobe-mygo](https://github.com/lobehub/lobe-mygo)（基于 `github.com/egoist/mygo` v0.10.0，Go 1.27.3）；可运行 Demo 也在该仓库的 [`catalog/`](https://github.com/lobehub/lobe-mygo/tree/main/catalog) 目录中。

## 环境要求

- Go 1.27 及以上
- `github.com/egoist/mygo` v0.10.0
- 组件库 `github.com/lobehub/lobe-mygo`

## 安装

```bash
go get github.com/lobehub/lobe-mygo
```

## 第一个窗口

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var count int

func view(c *ui.Context) {
	theme.Apply(c)
	ui.Column(c).Fill().Center().Gap(12).Background(theme.TokensOf(c).BgContainer).Children(func() {
		if action.Button(c, "Hello Lobe", action.ButtonProps{Variant: action.Primary}).Clicked() {
			count++
		}
		ui.Text(c, fmt.Sprintf("Clicked %d times", count))
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Hello Lobe", Width: 480, Height: 320, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

要点：

- `view` 是每帧调用的视图函数，状态放在你自己的变量里（如 `count`），通过 `Clicked()` 等返回值处理交互。
- 每个视图顶部调用 `theme.Apply(c)`，跟随系统切换明暗主题；用 `theme.TokensOf(c)` 读取当前 token（如 `BgContainer`、`TextSecondary`）。
- 布局使用 `ui.Column` / `ui.Row` / `ui.Text` 等 MyGo 原生 UI 组件，链式设置 `Gap`、`Fill`、`Center`、`Width` 等属性。

## 组件索引

| 包 | 组件 |
| --- | --- |
| `pkg/action` | Button、ActionIcon、ActionIconGroup、CopyButton、Segmented |
| `pkg/field` | Input、TextArea、InputNumber、InputPassword、InputOTP、Select、AutoComplete、SearchBar、HotkeyInput、EditableText、DatePicker、Calendar、Upload |
| `pkg/choice` | Checkbox、RadioGroup、Switch、Slider、Rate、ToggleGroup、ColorSwatches、ColorPicker、ImageSelect |
| `pkg/display` | Text、Tag、Avatar、GroupAvatar、AgentAvatar、Icon、Hotkey、Image、List、Accordion、Empty、Skeleton |
| `pkg/feedback` | Alert、Badge、Progress、Spin、Result、Modal、Drawer、Toast、FloatingPanel、FloatingSheet |
| `pkg/overlay` | Tooltip、Popover、DropdownMenu、ContextMenu |
| `pkg/nav` | Tabs、Pagination、Breadcrumb、Steps、Burger |
| `pkg/layout` | Block、Grid、Divider、ScrollArea、DraggablePanel、Header、SideNav、DraggableSideNav、Layout、GuideCard、SortableList |
| `pkg/code` | Highlighter、Snippet、QRCode |
| `pkg/markdown` | Markdown（支持流式输出） |
| `pkg/theme` | 明暗主题 token、尺寸、阴影 |
| `pkg/motion` | 弹簧动画、缓动、过渡 |
| `pkg/lucide` | Lucide 图标（2,300+ 个） |

## 常用模式

### 输入绑定

`field` 包组件通过指针绑定状态，每帧读取变量即可：

```go
func Basic(c *ui.Context) {
	ui.Column(c).Gap(12).Width(320).Children(func() {
		field.Input(c, &query, field.InputProps{Placeholder: "Search", Prefix: lucide.Search()})
		field.Input(c, &email, field.InputProps{Placeholder: "Email", Invalid: email != "" && !validEmail(email)})
	})
}
```

### 组件文案与国际化

组件自带英文和简体中文文案，随应用的 MyGo catalog 语言设置切换；自定义文案使用 `lobe.<key>` 覆盖，参见上游 `pkg/internal/l10n/messages/en.json`。

### 本地查看 Demo

在 lobe-mygo 仓库中可运行原生组件目录与文档站：

```bash
go run ./catalog            # 原生组件目录窗口
go run ./catalog button/basic
go run ./examples/desktop   # 桌面应用示例
bun install && bun run dev  # 文档站（WebAssembly 实时 Demo）
```

## 链接

- [MyGo](https://github.com/egoist/mygo) — 原生 UI 框架
- [Lobe MyGo](https://github.com/lobehub/lobe-mygo) — 组件库实现与 Catalog
- [在线文档](https://mygo.lobehub.com) — 组件 Demo 与 API 表
- [Lobe UI](https://github.com/lobehub/lobe-ui) — 设计语言来源
