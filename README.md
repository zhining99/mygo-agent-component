# MyArc

Arc 的 Free 组件在 [MyGo](https://mygo.run) 1.0 原生 UI 上的 Go 实现。名字取 **MyGo + Arc**；设计、交互与文案结构参考 [Arc UI](https://uiarc.dev)，底层完全使用 MyGo 1.0 的 retained UI：视图只运行一次，状态由 signal 驱动。

[在线组件目录](https://zhining99.github.io/mygo-agent-component/) 列出全部 143 项，按类别筛选，点击可查看 Go 包、符号和源码位置。

![MyArc 组件目录](./docs/preview.png)

原生窗口会直接渲染每个组件的实时效果：

![MyArc 原生 Gallery](./docs/native-gallery.png)

> 当前阶段：Arc Free 全量清单（121 个组件 + 22 个 blocks）均已落地为 MyGo 1.0 组件，并用 `ui.NewTester` 覆盖交互与 signal 跟随；清单见 [`catalog/`](./catalog)。

## 为什么是 1.0

MyGo 1.0 beta 把 0.x 的立即模式视图（`func(c *ui.Context)` 每帧重跑）换成了 retained + signals：

- 视图是 `func()`，只在窗口打开时运行一次；
- 状态放进 `ui.NewSignal` / `ui.NewMemo`；
- 属性可以传值，也可以传函数、signal 或 memo，只有读取了变化 signal 的绑定会重新求值；
- 结构变化用 `ui.Show`、`ui.For`、`ui.Dynamic`；
- 外观由 `style` 包的属性描述，用 `s.Of` 组合复用。

MyArc 的组件全部遵循这套模型：不会在视图体里读取 signal，也不会依赖每帧重建。

## 依赖

- Go 1.27.3+
- `github.com/egoist/mygo v1.0.0-beta.11`（1.0 正式版尚未发布）

```bash
go get github.com/zhining99/mygo-agent-component
```

## 快速开始

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	s "github.com/egoist/mygo/style"
	myarc "github.com/zhining99/mygo-agent-component"
)

func view() {
	count := ui.NewSignal(0)
	ui.Column().Style(s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12),
	)).Children(func() {
		ui.Textf("%d", count)
		myarc.Button("Increment", myarc.ButtonProps{
			Variant: myarc.VariantDefault,
			Size:    myarc.SizeMD,
			OnClick: func() { count.Update(func(n int) int { return n + 1 }) },
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "MyArc", Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`count` 变化时只有 `ui.Textf` 的绑定重新运行；按钮本身不会重建。

## 目录

| 路径 | 内容 |
| --- | --- |
| `foundation.go` | 变体、尺寸、圆角、焦点环、卡片等共享样式属性 |
| `motion.go` | Arc 的动效时长与过渡 |
| `components/` | 按类别划分的组件实现 |
| `blocks/` | 完整页面块 |
| `catalog/` | Arc Free 全量清单、上游 `registry.json` 与生成工具 |
| `cmd/gallery/` | 与网页目录一致的原生窗口：搜索、分类、143 项实时组件预览与详情弹窗 |
| `docs/` | GitHub Pages 静态组件目录与预览图 |
| `AGENTS.md` | 改组件时必须遵守的用例与护栏 |

## 组件清单

Arc Free 的 121 个组件与 22 个 blocks 全部登记在 `catalog/catalog.go`，由上游 MIT 仓库的 `registry.json` 生成，当前全部标记为 `Ready`。可用下面的命令刷新：

```bash
go generate ./catalog
```

新增或改动组件时，先按 `AGENTS.md` 写用例，再更新 `catalog/status.json` 并重新生成清单。

## 在线目录发布

`docs/` 是静态站点源码；每次推送到 `main` 都会由 `.github/workflows/pages.yml` 发布到 `gh-pages` 分支。首次使用需在仓库 Settings → Pages → Build and deployment，把 Source 设为 “Deploy from a branch”，分支选 `gh-pages`、目录选 `/ (root)`。

## 验证

```bash
go build ./...
go test ./...
go run ./cmd/gallery
```

## 许可与来源

Arc Free 源码为 MIT（Copyright © 2026 Elia Kuratli）。MyArc 保留其许可声明与署名，见 [`NOTICE`](./NOTICE) 与 [`LICENSE`](./LICENSE)。Pro 组件不在本仓库范围内。
