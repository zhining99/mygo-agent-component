# AGENTS.md

MyArc 是 MyGo 1.0 retained UI 上的 Arc Free 组件库。仓库结构与公开 API 见 `README.md`；本文件只规定改代码时的工作顺序和护栏。

## 改组件的顺序

1. **先写用例**：在所属包的 `_test.go` 里用 `ui.NewTester` 写出组件的目标行为，至少覆盖一次交互（点击、输入、切换）和一次状态跟随；用例以 `t.Cleanup(tt.Close)` 收尾。
   - 完成判据：用例能在改动前失败、改动后通过，且断言的是用户可见结果或 signal 值，不是实现细节。
2. **实现组件**：按 Arc 同名条目的行为实现真实功能，放在对应的 `components/<类别>/` 或 `blocks/`；复用 `foundation.go` 的变体、尺寸与样式属性。
   - 完成判据：该条目的公开函数可从包外调用，交互与用例一致，没有占位实现、空函数或 `TODO`。
3. **登记清单**：把条目名加入 `catalog/status.json`，运行 `go generate ./catalog` 更新 `Ready` 标记。
   - 完成判据：`catalog/catalog.go` 中该条目 `Ready: true`，且 `catalog` 包能编译。
4. **本地验证**：依次运行 `gofmt -w` 改动文件、`go test ./...`、`go build ./...`。
   - 完成判据：三项都通过，且用例检查过 `tt.Untracked()` 为空。
5. **提交**：说明哪个 Arc 条目落地、验证命令与结果。
   - 完成判据：提交只包含本任务涉及的目录与清单更新。

## 护栏

- **绑定纪律**：视图 `func()` 只运行一次；会变的值通过函数、signal 或 memo 传给属性。在视图体里读取 signal 只能发生在绑定内部，测试用 `tt.Untracked()` 守住这条线。
- **状态归属**：组件状态用 `*ui.Signal[T]` 或 `*ui.Store[T]`；调用方拥有的状态由参数传入，组件内部状态随组件生命周期存在。
- **结构变化**：条件、列表、动态内容用 `ui.Show`、`ui.For`、`ui.Dynamic`，不用运行一次的 `if`/`for` 假装响应式。
- **样式来源**：颜色、圆角、间距、焦点态走 `s.Of` 与 `foundation.go` 的共享属性；组件自己的 `Style` 合并到调用方的覆盖之下。
- **无障碍**：交互元素保留 MyGo 的 `Label`、键盘激活与角色；图标按钮必须有可读名称。
- **动效**：时长与过渡用 `motion.go` 的共享常量；尊重系统的减少动效设置。
- **范围**：只实现 Arc Free 条目；Pro 条目不进入仓库。衍生代码保留 `LICENSE` 与 `NOTICE` 中的 MIT 署名。
- **真实性**：每个公开组件都要有用例能证明它做了事。视觉相近但无行为的空壳不算完成；无法一一对应 MyGo 控件时，实现功能等价的原生组件，并在文档注释里写明适配方式。

## 用例写法

按行为组织，不按函数组织。优先断言 signal 的最终值、`tt.HasText` / `tt.Texts()`、辅助树或点击是否被禁用。状态跟随用例先改变 signal，再 `tt.Frame()`，然后断言界面结果。需要并行时用 `ui.TakeTurn(t)`。

## 详细参考

- MyGo 1.0 的 signal、绑定和结构变化：`https://mygo.run/zh/docs/ui/views`
- Arc Free 条目来源与许可：`catalog/registry.json`、`NOTICE`
