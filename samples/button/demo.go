// Package button 提供 Button 控件的示例。
// 本文件的示例函数是 Gallery 实时渲染的代码，也是用户复制粘贴的源码——
// 展示片段由 // sample: 标记与 go:embed 提取，二者同源（docs/design/07 第 6 节）。
// 示例清单对齐 antd 6.7.2 Button 文档的「代码演示」：语法糖 / 颜色与变体 /
// 按钮图标 / 图标位置 / 尺寸 / 不可用 / 加载中 / 危险 / 幽灵 / Block / 自动插入空格。
package button

import (
	_ "embed"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// 包名约定：目录 samples/ 的包名是 sample，本文件统一以别名 samples 引用。

//go:embed demo.go
var demoSrc string

// Demo 返回 Button 的示例集合（Gallery 启动时注册）。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "Button",
		Package:  "ant",
		Category: samples.CatGeneral,
		Summary:  "按钮：五种 type × danger × 三档尺寸，支持图标 / 形状 / 幽灵 / Block / Loading。",
		Samples: []samples.Sample{
			{
				Title:       "基础用法",
				Description: "点击「保存」后出现反馈，演示 OnClick 与 ui.Local 状态。",
				Code:        samples.Extract(demoSrc, "basic"),
				View:        Basic,
			},
			{
				Title:       "按钮类型",
				Description: "五种 type 对应 antd 的 primary / default / dashed / text / link。",
				Code:        samples.Extract(demoSrc, "variants"),
				View:        Variants,
			},
			{
				Title:       "颜色与变体",
				Description: "同时设置 color 与 variant，可派生出更多变体按钮。",
				Code:        samples.Extract(demoSrc, "colorVariant"),
				View:        ColorVariant,
			},
			{
				Title:       "按钮图标",
				Description: "通过 ButtonIcon 添加图标；仅图标按钮为正方形，配 ButtonShape(ShapeCircle) 即圆形图标按钮。",
				Code:        samples.Extract(demoSrc, "icon"),
				View:        Icon,
			},
			{
				Title:       "图标位置",
				Description: "通过 ButtonIconPlacement 设置图标在文字前（start，默认）或文字后（end）。",
				Code:        samples.Extract(demoSrc, "iconPlacement"),
				View:        IconPlacement,
			},
			{
				Title:       "尺寸",
				Description: "大 / 中 / 小三档，随密度（标准/紧凑）自动缩放；圆形与胶囊形状同样随尺寸缩放。",
				Code:        samples.Extract(demoSrc, "sizes"),
				View:        Sizes,
			},
			{
				Title:       "不可用状态",
				Description: "添加 Disabled 即为不可用状态：浅灰底、25% 文字、灰描边，各类型一致。",
				Code:        samples.Extract(demoSrc, "disabled"),
				View:        Disabled,
			},
			{
				Title:       "加载中状态",
				Description: "添加 Loading 即为加载状态；后两个按钮演示点击后进入加载、3 秒后自动恢复。",
				Code:        samples.Extract(demoSrc, "loading"),
				View:        Loading,
			},
			{
				Title:       "危险按钮",
				Description: "危险成为一种按钮属性而不是按钮类型，可与各 type 组合。",
				Code:        samples.Extract(demoSrc, "danger"),
				View:        Danger,
			},
			{
				Title:       "幽灵按钮",
				Description: "幽灵按钮把背景变为透明，文字与描边保留变体色，常用在有色背景上。",
				Code:        samples.Extract(demoSrc, "ghost"),
				View:        Ghost,
			},
			{
				Title:       "Block 按钮",
				Description: "Block 属性使按钮撑满父容器宽度。",
				Code:        samples.Extract(demoSrc, "block"),
				View:        Block,
			},
			{
				Title:       "自动插入空格",
				Description: "两个汉字的按钮文案之间默认留出空隙（antd autoInsertSpace），可用 ButtonAutoInsertSpace(false) 关闭。",
				Code:        samples.Extract(demoSrc, "autoInsertSpace"),
				View:        AutoInsertSpace,
			},
		},
	}
}

// sample:basic
func Basic() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Align(style.Center))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	saved := ui.Local(row, "ant.sample.button.saved", func() bool { return false })
	row.Children(func() {
		ant.Button("保存", ant.Primary(), ant.OnClick(func() { *saved = true }))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *saved {
			ui.Text("已保存").Style(style.TextColor(style.Palette.Success))
		}
	})
}

// /sample

// sample:variants
func Variants() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Wrap(true)).Children(func() {
		ant.Button("默认按钮")
		ant.Button("主要按钮", ant.Primary())
		ant.Button("虚线按钮", ant.Dashed())
		ant.Button("文字按钮", ant.ButtonText())
		ant.Button("链接按钮", ant.ButtonLink())
	})
}

// /sample

// sample:colorVariant
// ColorVariant 对齐 antd Button 文档的 Color & Variant 矩阵：
// 六种变体（实心/描边/虚线/填充/文字/链接）× 六种色彩
// （默认/主要/危险/紫/幽蓝/青），color 与 variant 组合派生全部变体。
func ColorVariant() {
	c := ui.Current()
	variants := []struct {
		label string
		opt   ant.ControlOption
	}{
		{"实心 Solid", ant.ButtonVariant(ant.VariantSolid)},
		{"描边 Outlined", nil},
		{"虚线 Dashed", ant.ButtonVariant(ant.VariantDashed)},
		{"填充 Filled", ant.ButtonVariant(ant.VariantFilled)},
		{"文字 Text", ant.ButtonVariant(ant.VariantText)},
		{"链接 Link", ant.ButtonVariant(ant.VariantLink)},
	}
	colors := []struct {
		label string
		color ant.ButtonColorKind
	}{
		{"默认", ant.ColorDefault},
		{"主要", ant.ColorPrimary},
		{"危险", ant.ColorDanger},
		{"紫", ant.ColorPurple},
		{"幽蓝", ant.ColorGeekblue},
		{"青", ant.ColorCyan},
	}

	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Gap(c.Theme().Space(3)))
	col.Children(func() {
		for _, v := range variants {
			// Wrap：画布不够宽时整列换行，避免第 6 列（青）被裁掉。
			// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Align(style.Center), style.Wrap(true))
			row.Children(func() {
				// 标签列定宽右对齐：各变体名称长短不一，不定宽会让每行首列
				// 按钮左边缘左右跳动，矩阵看起来是歪的。
				// TODO(mygo 1.0): .Width(c.Theme().Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				label := ui.Row().Style(style.Width(c.Theme().Space(30)), style.Justify(style.End))
				label.Children(func() {
					ui.Text(v.label).
						Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
				})
				for _, cl := range colors {
					opts := []ant.ControlOption{ant.ButtonColor(cl.color)}
					if v.opt != nil {
						opts = append(opts, v.opt)
					}
					ant.Button(cl.label, opts...)
				}
			})
		}
	})
}

// /sample

// sample:icon
func Icon() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Wrap(true), style.Align(style.Center)).Children(func() {
		// 仅图标：正方形；圆形图标按钮配 Tooltip 说明用途。
		ant.Tooltip("搜索", func() {
			ant.Button("", ant.Primary(), ant.ButtonIcon(ant.Search), ant.ButtonShape(ant.ShapeCircle))
		})
		ant.Button("A", ant.Primary(), ant.ButtonShape(ant.ShapeCircle))
		ant.Button("搜索", ant.Primary(), ant.ButtonIcon(ant.Search))
		ant.Tooltip("搜索", func() {
			ant.Button("", ant.ButtonIcon(ant.Search), ant.ButtonShape(ant.ShapeCircle))
		})
		ant.Button("搜索", ant.ButtonIcon(ant.Search))
		ant.Button("下载", ant.Dashed(), ant.ButtonIcon(ant.Download), ant.ButtonShape(ant.ShapeRound))
	})
}

// /sample

// sample:iconPlacement
func IconPlacement() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Wrap(true), style.Align(style.Center)).Children(func() {
		ant.Button("搜索", ant.Primary(), ant.ButtonIcon(ant.Search))
		ant.Button("搜索", ant.Primary(), ant.ButtonIcon(ant.Search), ant.ButtonIconPlacement(ant.IconPlacementEnd))
		ant.Button("搜索", ant.ButtonText(), ant.ButtonIcon(ant.Search), ant.ButtonIconPlacement(ant.IconPlacementEnd))
		ant.Button("下一步", ant.ButtonIcon(ant.Right), ant.ButtonIconPlacement(ant.IconPlacementEnd))
	})
}

// /sample

// sample:sizes
func Sizes() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Gap(c.Theme().Space(2)))
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Align(style.Center)).Children(func() {
			ant.Button("大按钮", ant.Size(ant.Large))
			ant.Button("中按钮")
			ant.Button("小按钮", ant.Size(ant.Small))
			ant.Button("链接", ant.ButtonLink(), ant.Size(ant.Small))
		})
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Wrap(true), style.Align(style.Center)).Children(func() {
			// 图标按钮随尺寸缩放：圆形仅图标 + 胶囊带文字，三档各一组。
			for _, s := range []ant.SizeKind{ant.Large, ant.Middle, ant.Small} {
				ant.Button("", ant.Primary(), ant.ButtonIcon(ant.Download), ant.Size(s), ant.ButtonShape(ant.ShapeCircle))
				ant.Button("下载", ant.Primary(), ant.ButtonIcon(ant.Download), ant.Size(s), ant.ButtonShape(ant.ShapeRound))
			}
		})
	})
}

// /sample

// sample:disabled
func Disabled() {
	// 每行一对：正常态 + 禁用态；nil 表示默认 type。
	c := ui.Current()
	rows := [][]ant.ControlOption{
		{ant.Primary()},
		{},
		{ant.Dashed()},
		{ant.ButtonText()},
		{ant.ButtonLink()},
		{ant.Primary(), ant.Danger()},
		{ant.ButtonText(), ant.Danger()},
		{ant.ButtonLink(), ant.Danger()},
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Gap(c.Theme().Space(2)))
	col.Children(func() {
		for _, opts := range rows {
			// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(c.Theme().Space(2))).Children(func() {
				ant.Button("按钮", opts...)
				ant.Button("按钮（禁用）", append(opts, ant.Disabled(true))...)
			})
		}
	})
}

// /sample

// sample:loading
func Loading() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Gap(c.Theme().Space(2)))
	// 点击后进入加载 3 秒：loading 与恢复时刻都放在视图本地状态里。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	loading := ui.Local(col, "ant.sample.button.loading", func() bool { return false })
	until := ui.Local(col, "ant.sample.button.until", func() time.Time { return time.Time{} })
	if *loading && !c.Now().Before(*until) {
		*loading = false
	}
	if *loading {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Until(*until))
	}
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Align(style.Center)).Children(func() {
			ant.Button("加载中", ant.Primary(), ant.Loading(true))
			ant.Button("加载中", ant.Primary(), ant.Size(ant.Small), ant.Loading(true))
			ant.Button("", ant.Primary(), ant.ButtonIcon(ant.Download), ant.Loading(true))
		})
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(c.Theme().Space(2))).Children(func() {
			ant.Button("点击加载", ant.Primary(), ant.ButtonIcon(ant.Download), ant.Loading(*loading),
				ant.OnClick(func() {
					*loading = true
					*until = c.Now().Add(3 * time.Second)
				}))
			ant.Button("图标在后", ant.Primary(), ant.ButtonIcon(ant.Download), ant.Loading(*loading),
				ant.ButtonIconPlacement(ant.IconPlacementEnd))
		})
	})
}

// /sample

// sample:danger
func Danger() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Wrap(true)).Children(func() {
		ant.Button("危险", ant.Primary(), ant.Danger())
		ant.Button("危险", ant.Danger())
		ant.Button("危险", ant.Dashed(), ant.Danger())
		ant.Button("危险", ant.ButtonText(), ant.Danger())
		ant.Button("危险", ant.ButtonLink(), ant.Danger())
	})
}

// /sample

// sample:ghost
func Ghost() {
	c := ui.Current()
	t := c.Theme()
	// 幽灵按钮用于有色背景：示例用中性灰底承托（antd 官网同为灰色底）。
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(t.Border.Mix(t.Text, 0.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Padding(t.Space(4)), style.Radius(t.Radius), style.Background(t.Border.Mix(t.Text, 0.2))).
		Children(func() {
			ant.Button("主要", ant.Primary(), ant.Ghost())
			ant.Button("默认", ant.Ghost())
			ant.Button("虚线", ant.Dashed(), ant.Ghost())
			ant.Button("危险", ant.Primary(), ant.Danger(), ant.Ghost())
		})
}

// /sample

// sample:block
func Block() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Gap(c.Theme().Space(2)), style.Width(style.Fill))
	col.Children(func() {
		ant.Button("主要", ant.Primary(), ant.Block())
		ant.Button("默认", ant.Block())
		ant.Button("虚线", ant.Dashed(), ant.Block())
		ant.Button("禁用", ant.Disabled(true), ant.Block())
		ant.Button("文字", ant.ButtonText(), ant.Block())
		ant.Button("链接", ant.ButtonLink(), ant.Block())
	})
}

// /sample

// sample:autoInsertSpace
func AutoInsertSpace() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Gap(c.Theme().Space(2))).Children(func() {
		ant.Button("确定", ant.Primary(), ant.ButtonAutoInsertSpace(false))
		ant.Button("确定", ant.Primary())
		ant.Button("取消")
		ant.Button("提交", ant.ButtonIcon(ant.Check)) // 带图标时不插入空格
	})
}

// /sample
