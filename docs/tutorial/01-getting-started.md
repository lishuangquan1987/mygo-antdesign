# 从零开始：用 mygo-antdesign 写一个桌面应用

本教程面向第一次接触 MyGo 与本库的开发者，从"一个空白窗口"一步步做到"带主题、表单校验与表格的小工具"。每一步都是**完整可编译**的程序，复制即可运行（代码块由 `docs/tutorial/tutorial_test.go` 在 CI 中逐个编译，保证不过期）。

> 本教程基于 **v2（MyGo 1.x 保留模式 + 信号）**。仍在使用 v1.x（MyGo v0.11.1 即时模式）的项目请参考文末「v1.x 对照」与 README 的 v1 使用节；两套 API 依赖不同 MyGo 版本，不能混用。
>
> 模块路径说明：v2 的模块路径带 `/v2` 后缀，`import` 写作 `github.com/lishuangquan1987/mygo-antdesign/v2/ant`；v1.x 是 `github.com/lishuangquan1987/mygo-antdesign/ant`（Go 只允许 v2+ 带 `/vN` 后缀，`/v1` 不是合法模块路径）。两个主版本可被不同模块同时依赖，但**不能混进同一个二进制**（它们依赖不同 MyGo 引擎）。

## 0. 核心概念：视图只跑一次，状态放进信号

MyGo 1.x 是**保留模式 + 信号**的 UI 框架：`ui.View` 里的视图函数签名是 `func()`，窗口打开时**只运行一次**；创建出来的元素只要保持挂载就一直在，只有绑定了信号的部分会随信号更新。因此：

- **状态放在信号里**：用 `ui.NewSignal(初始值)` 创建，事件回调里用 `Set` / `Update` 修改，显示端用 `ui.Textf`、`ui.Show`、`ui.Dynamic` 等跟随信号。信号要在视图函数顶层或事件处理器里创建，不要放进每次都会重新执行的绑定里。
- **控件接收信号**：有状态控件的绑定参数从 v1 的指针改成了 `*ui.Signal[T]`（输入类 `*ui.Signal[string]`、勾选 `*ui.Signal[bool]` 等），由调用方创建并持有；例如 `ant.TextInput(name)`、`ant.Checkbox(remember, "记住我")`。
- **控件不再接收 `c`**：`ui.Column()`、`ant.Button("保存", …)` 直接调用；需要窗口上下文（`c.Theme()`、`c.OpenURL(...)` 等）时在视图里 `c := ui.Current()`。
- **样式走 style 属性**：用 `s.Padding(...)`、`s.Gap(...)` 等传给 `.Style(...)`（导入 `s "github.com/egoist/mygo/style"`），不再有 `.Padding(...)` 链式方法。
- **事件走回调**：例如 `ant.OnClick(func() { ... })`；交互视觉状态由 `s.Hover` / `s.Pressed` / `s.Disabled` 等样式属性表达，不再轮询 `Clicked()` / `Hovered()`。
- **按信号切换显示**：视图函数只运行一次，直接写在视图里的 `if` / `for` 不会随状态重跑；改用 `ui.Show`、`ui.Dynamic` 或 `ui.For`。
- v1.x 的即时模式写法（每帧调用 `func(c *ui.Context)`、`ui.Local`、指针绑定、链式样式）见文末「v1.x 对照」；两套 API 不要混用。

## 1. 第一个窗口：主题 + 按钮

```go
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func main() {
	count := ui.NewSignal(0) // 状态放在信号里，跨帧与事件回调保留

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Step 1 · Hello",
			Width:  480,
			Height: 320,
			Content: ui.View(func() {
				// 一行接入 antd 主题：亮色 + 品牌色。换成 ant.Dark() 即为暗色。
				ant.Apply(ant.Light(ant.WithPrimary(s.Hex("#1677ff"))))

				c := ui.Current()
				t := c.Theme()
				ui.Column().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6))).Children(func() {
					ant.Title("Hello mygo-antdesign", ant.H2)
					ant.Paragraph("点击按钮试试：计数保存在信号里。")
					ui.Textf("点了 %d 次", count)
					ant.Button("点我 +1", ant.Primary(), ant.OnClick(func() {
						count.Update(func(n int) int { return n + 1 })
					}))
				})
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
```

运行：`go mod init example && go mod tidy && go run .`

要点：

- `ant.Apply(ant.Light(...))` 在创建根布局**之前**调用，让根布局里的控件都读到这套 Token；换成 `ant.Dark()` 即为暗色。若要运行时切换主题，需要再次 `ant.Apply(...)` 并重建根视图（Gallery 的 `refreshTheme` 即这样做）。
- `ui.View(func() { ... })` 只运行一次；`ui.Textf("点了 %d 次", count)` 绑定信号，按钮回调里的 `count.Update(...)` 修改信号后文本自动刷新，无需重建整棵视图。
- 间距不要写裸数字，用 `t.Space(n)` / `t.Rem(n)`（主题单位）；切到紧凑密度时整页自动缩放。

## 2. 布局与表单校验

```go
package main

import (
	"fmt"
	"regexp"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

var emailPattern = regexp.MustCompile(`^[\w.+-]+@[\w-]+(\.[\w-]+)+$`)

func main() {
	// 表单状态：每个字段一个信号，由调用方创建并持有。
	name := ui.NewSignal("")
	email := ui.NewSignal("")
	remember := ui.NewSignal(false)
	submitted := ui.NewSignal("")

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Step 2 · Form",
			Width:  560,
			Height: 420,
			Content: ui.View(func() {
				ant.Apply(ant.Light())

				ant.Card("注册", func() {
					ant.Form(func() {
						ant.FormItem("用户名", func() {
							ant.TextInput(name, ant.Placeholder("2–20 个字符"))
						},
							ant.FormItemRequired(),
							ant.FormItemValue(name.Get), // 校验读取的当前值
							ant.FormItemRules(ant.FormRule{MinLen: 2, MaxLen: 20}))
						ant.FormItem("邮箱", func() {
							ant.TextInput(email, ant.Placeholder("name@example.com"))
						},
							ant.FormItemRequired(),
							ant.FormItemValue(email.Get),
							ant.FormItemRules(ant.FormRule{Pattern: emailPattern, Message: "邮箱格式不正确"}))
						ant.FormItem("", func() {
							ant.Checkbox(remember, "记住我")
						})
						ant.FormItem("", func() {
							ant.Button("提交", ant.Primary(), ant.OnClick(func() {
								// 这里只演示把状态读出来；校验由 FormItemRules 即时完成，
								// 提交前可按同样的规则再检查一遍 name.Get() / email.Get()。
								submitted.Set(fmt.Sprintf("%s <%s>", name.Get(), email.Get()))
							}))
						})
					}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(12))

					// 视图只运行一次：靠 ui.Dynamic 读取 submitted，提交后创建（并按新内容重建）提示条。
					ui.Dynamic(func() {
						if msg := submitted.Get(); msg != "" {
							ant.Alert("提交成功："+msg, ant.AlertType(ant.StatusSuccess))
						}
					})
				})
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
```

要点：

- `ant.FormItemValue(name.Get)` 告诉表单这一项的当前值（即时校验据此读取）；`ant.FormItemRules` 接受多条规则，错误文案由控件画在输入框下方；`ant.FormItemRequired()` 同时显示必填星号并执行必填校验。自定义判定用 `FormRule.Check`（返回 `false` 即不通过）。
- 输入框、复选框绑定 `*ui.Signal[T]`：`ant.TextInput(name, ...)` 的输入直接写入 `name`，`ant.Checkbox(remember, "记住我")` 写入 `remember`。
- 视图只运行一次：提交前 `submitted` 为空，不创建提示条；`ui.Dynamic` 读取 `submitted.Get()`，提交后出现 `Alert`，再次提交会按新内容重建。
- 布局用 `Card` / `Space` / `Flex` / `Row` / `Column` 组合，不要手算像素。

## 3. 表格与汇总行

```go
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

var people = [][]string{
	{"张三", "研发部", "34"},
	{"李四", "产品部", "28"},
	{"王五", "运营部", "42"},
	{"赵六", "研发部", "25"},
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Step 3 · Table",
			Width:  640,
			Height: 400,
			Content: ui.View(func() {
				ant.Apply(ant.Light())

				ant.Card("成员", func() {
					ant.Table([]ant.TableColumn{
						{Title: "姓名", Sortable: true},
						{Title: "部门", Sortable: true},
						{Title: "年龄", Sortable: true, Align: s.End},
					}, people,
						ant.TableVirtualHeightDIP(240),
						ant.TableBordered(),
						ant.TableSummary(func() {
							row := ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween))
							row.Children(func() {
								ui.Text("合计").Style(s.FontWeight(600))
								ui.Text("4 人").Style(s.FontWeight(600))
							})
						}))
				})
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
```

要点：

- `TableColumn.Sortable` 打开表头排序；需要自定义顺序时给 `Comparator`。
- `TableVirtualHeightDIP(height)` 限高滚动（等价 antd 的 `scroll.y`）；`TableSummary` 画 antd 的汇总行（summary）。
- 行多选用 `ant.TableSelection(ui.NewSet[int]())`（v2 的选中集是 `*ui.Set[int]`），自定义单元格用 `ant.TableRender`，示例见 [控件文档 · Table](https://lishuangquan1987.github.io/mygo-antdesign/controls/table.html)。

## 附：v1.x 对照

v2 与 v1.x 依赖不同的 MyGo 引擎：v2 用 MyGo 1.x（保留模式 + 信号），v1.x 用 MyGo v0.11.1（即时模式），**不能在同一个二进制里混用**（见 [README](https://github.com/lishuangquan1987/mygo-antdesign#readme) 与 [v2 迁移台账](../design/15-v2-migration.md)）。下面这些是 **v1.x 的旧写法，仅供对照**，不参与本教程的 v2 编译：

| 场景 | v2（本教程正文） | v1.x（旧写法，仅对照） |
| --- | --- | --- |
| 视图 | `ui.View(func() { ... })`，只运行一次 | `ui.View(func(c *ui.Context) { ... })`，每帧运行 |
| 主题 | `ant.Apply(ant.Light())` | `ant.Apply(c, ant.Light())` |
| 构造函数 | `ant.Button("保存", ...)` | `ant.Button(c, "保存", ...)` |
| 状态 | `count := ui.NewSignal(0)`；`count.Update(...)` | `count := 0`；`count++` |
| 输入绑定 | `ant.TextInput(name)`（`*ui.Signal[string]`） | `ant.TextInput(c, &name)` |
| 组件内小状态 | 在视图顶层 `ui.NewSignal` | `ui.Local(el, key, init)` |
| 样式 | `.Style(s.Gap(t.Space(4)), s.Padding(t.Space(6)))` | `ui.Column(c).Gap(t.Space(4)).Padding(t.Space(6))` |
| 事件 | `ant.OnClick(func() { ... })` | `ant.OnClick(func() { ... })` 或 `.Clicked()` 轮询 |
| 条件显示 | `ui.Dynamic` / `ui.Show` 跟随信号 | 视图里直接 `if`，每帧重跑 |
| 表格多选 | `ant.TableSelection(ui.NewSet[int]())` | `ant.TableSelection(&ui.Selection[int]{})` |

一个 v1.x 的最小计数窗口（**不参与 CI 编译**，因为 v1.x 依赖 MyGo v0.11.1）：

```go-v1
// v1.x（MyGo v0.11.1，即时模式）——仅供对照，省略 import 与错误处理
func main() {
	count := 0 // 状态放在 View 外，每帧读取
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Step 1 · Hello (v1.x)",
			Content: ui.View(func(c *ui.Context) {
				ant.Apply(c, ant.Light(ant.WithPrimary(ui.Hex("#1677ff"))))
				t := c.Theme()
				ui.Column(c).Gap(t.Space(4)).Padding(t.Space(6)).Children(func() {
					ant.Button(c, fmt.Sprintf("点了 %d 次", count), ant.Primary(), ant.OnClick(func() {
						count++
					}))
				})
			}),
		})
	})
	_ = mygo.App.Run()
}
```

## 接下来

- 全部控件的用法在 [在线预览](https://lishuangquan1987.github.io/mygo-antdesign/) 与 [控件文档](https://lishuangquan1987.github.io/mygo-antdesign/controls/)，每页代码可直接复制。
- 主题 / 密度 / 品牌色的完整说明见 [docs/04 主题系统](../design/04-theme-system.md)。
- v2 的签名变化与已知行为差异见 [v2 迁移台账](../design/15-v2-migration.md)；v1.x 从 MyGo 原生控件迁移的旧指南已归档于 [docs/08 迁移指南](../design/08-migration.md)（其中的 v1 签名不要照抄到 v2）。
- 打包发布：`go build -trimpath -ldflags "-s -w" -o app .`，Linux / macOS / Windows 之间直接交叉编译（无 cgo）。
