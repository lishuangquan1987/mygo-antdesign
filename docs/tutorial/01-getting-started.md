# 从零开始：用 mygo-antdesign 写一个桌面应用

本教程面向第一次接触 MyGo 与本库的开发者，从"一个空白窗口"一步步做到"带主题、表单校验与表格的小工具"。每一步都是**完整可编译**的程序，复制即可运行（代码块由 `docs/tutorial/tutorial_test.go` 在 CI 中逐个编译，保证不过期）。

前置条件：Go 1.27.3+，桌面环境（Windows 10+ / macOS 11+ / Linux X11 或 Wayland）。不需要 cgo。

## 0. 核心概念：`view = f(state)`

MyGo 是**即时模式** UI 框架：每一帧调用一次 `ui.View` 里的函数，用当前状态画出界面。因此：

- **状态放在 `View` 外面**（闭包变量或结构体字段），每帧只读它、按需修改。放在 `View` 里面会在每帧被重新创建，输入框会被清空。
- 需要在组件内部跨帧保存的小状态，用 `ui.Local(el, key, init)` 拿一个稳定的指针。
- 控件函数直接返回 `ui.Element`，用 `ui.Column(c).Children(func(){...})` 组合布局，像写声明式 UI 一样。

## 1. 第一个窗口：主题 + 按钮

```go
package main

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/theme"
	ant "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

func main() {
	count := 0 // 状态放在 View 外，跨帧保留

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Step 1 · Hello",
			Width:  480,
			Height: 320,
			Content: ui.View(func(c *ui.Context) {
				// 一行接入 antd 主题：亮色 + 品牌色。换成 theme.Dark() 即为暗色。
				theme.Apply(c, theme.Light(theme.WithPrimary(ui.Hex("#1677ff"))))

				t := c.Theme()
				ui.Column(c).Gap(t.Space(4)).Padding(t.Space(6)).Children(func() {
					ant.Title(c, "Hello mygo-antdesign", ant.H2)
					ant.Paragraph(c, "点击按钮试试：计数状态保存在 View 外面。")
					ant.Button(c, fmt.Sprintf("点了 %d 次", count), ant.Primary(), ant.OnClick(func() {
						count++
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

- `theme.Apply(c, ...)` 必须在根布局**之前**调用，所有子控件都会读到同一套 Token。
- 间距不要写裸数字，用 `t.Space(n)` / `t.Rem(n)`；切到紧凑密度时整页自动缩放。

## 2. 布局与表单校验

```go
package main

import (
	"fmt"
	"regexp"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/theme"
	ant "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

var emailPattern = regexp.MustCompile(`^[\w.+-]+@[\w-]+(\.[\w-]+)+$`)

// 表单状态：普通结构体即可。
type form struct {
	name    string
	email   string
	remember bool
}

func main() {
	f := &form{}
	submitted := ""

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Step 2 · Form",
			Width:  560,
			Height: 420,
			Content: ui.View(func(c *ui.Context) {
				theme.Apply(c, theme.Light())

				t := c.Theme()
				ant.Card(c, "注册", func() {
					ant.Form(c, func() {
						ant.FormItem(c, "用户名", func() {
							ant.Input(c, &f.name, ant.PlaceholderText("2–20 个字符"))
						},
							ant.FormItemValue(func() string { return f.name }), // 校验读取的当前值
							ant.FormItemRules(ant.FormRule{Required: true, MinLen: 2, MaxLen: 20}))
						ant.FormItem(c, "邮箱", func() {
							ant.Input(c, &f.email, ant.PlaceholderText("name@example.com"))
						},
							ant.FormItemValue(func() string { return f.email }),
							ant.FormItemRules(ant.FormRule{Required: true, Pattern: emailPattern, PatternHint: "邮箱格式不正确"}))
						ant.FormItem(c, "", func() {
							ant.Checkbox(c, &f.remember, "记住我")
						})
						ant.FormItem(c, "", func() {
							ant.Button(c, "提交", ant.Primary(), ant.OnClick(func() {
								// 这里只演示把状态读出来；校验由 FormItemRules 即时完成，
								// 提交前可按同样的规则再检查一遍 f.name / f.email。
								submitted = fmt.Sprintf("%s <%s>", f.name, f.email)
							}))
						})
					}, ant.FormLayoutHorizontal(72))

					if submitted != "" {
						ant.Alert(c, "提交成功："+submitted, ant.AlertTypeOpt(ant.AlertSuccess))
					}
					_ = t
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

- `ant.FormItemValue` 告诉表单这一项的当前值（即时校验据此读取），`ant.FormItemRules` 接受多条规则，错误文案由控件画在输入框下方；自定义判定用 `FormRule.Check`（返回 `false` 即不通过）。
- 布局用 `Card` / `Space` / `Flex` / `Row` / `Column` 组合，不要手算像素。

## 3. 表格与汇总行

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/theme"
	ant "github.com/lishuangquan1987/mygo-antdesign/widgets"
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
			Content: ui.View(func(c *ui.Context) {
				theme.Apply(c, theme.Light())

				ant.Card(c, "成员", func() {
					ant.Table(c, []ant.TableColumn{
						{Title: "姓名", Sortable: true},
						{Title: "部门", Sortable: true},
						{Title: "年龄", Sortable: true, Align: ui.End},
					}, people,
						ant.TableVirtual(240),
						ant.TableBordered(true),
						ant.TableSummary(func(c *ui.Context) {
							row := ui.Row(c).FillWidth().Justify(ui.SpaceBetween)
							row.Children(func() {
								ui.Text(c, "合计").FontWeight(600)
								ui.Text(c, "4 人").FontWeight(600)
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
- `TableVirtual(height)` 限高滚动（等价 antd 的 `scroll.y`）；`TableSummary` 画 antd 的汇总行（summary）。
- 行多选用 `ant.TableSelection(&ui.Selection[int]{...})`，自定义单元格用 `ant.TableRender`，示例见 [控件文档 · Table](https://lishuangquan1987.github.io/mygo-antdesign/controls/table.html)。

## 接下来

- 全部控件的用法在 [在线预览](https://lishuangquan1987.github.io/mygo-antdesign/) 与 [控件文档](https://lishuangquan1987.github.io/mygo-antdesign/controls/)，每页代码可直接复制。
- 主题 / 密度 / 品牌色的完整说明见 [docs/04 主题系统](../04-theme-system.md)。
- 从 MyGo 原生控件迁移见 [docs/08 迁移指南](../08-migration.md)。
- 打包发布：`go build -trimpath -ldflags "-s -w" -o app .`，Linux / macOS / Windows 之间直接交叉编译（无 cgo）。
