// Package theme 提供主题 / Token / 本地化的示例。
package theme

import (
	_ "embed"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回主题与本地化的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "主题与本地化",
		Package:  "ant",
		Category: samples.CatGeneral,
		Summary:  "Apply 全局主题与 Sub 局部主题、高对比预设、跟随系统偏好、预设色板与 Locale 文案替换。",
		Samples: []samples.Sample{
			{
				Title:       "局部主题 Sub",
				Description: "Apply 设定整个窗口的主题；Sub 返回一个局部主题容器，内部控件用另一套 Token（亮 / 暗、密度可不同），适合并排预览。",
				Code:        samples.Extract(demoSrc, "sub"),
				View:        SubDemo,
				Page:        "Theme",
			},
			{
				Title:       "高对比预设",
				Description: "HighContrast：亮色底 + 纯黑正文 + 加深描边，用于无障碍 / 强光场景。",
				Code:        samples.Extract(demoSrc, "highcontrast"),
				View:        HighContrastDemo,
				Page:        "Theme",
			},
			{
				Title:       "跟随系统偏好",
				Description: "WithFollowSystem 让主题叠加桌面的强调色、高对比与文字缩放（默认关闭，见 ADR 0002）。",
				Code:        samples.Extract(demoSrc, "follow"),
				View:        FollowDemo,
				Page:        "Theme",
			},
			{
				Title:       "预设色板 PresetColor",
				Description: "PresetColor 按当前主题返回预设色基色（暗色主题下紫 / 幻蓝 / 青的基色与亮色不同）。",
				Code:        samples.Extract(demoSrc, "preset"),
				View:        PresetDemo,
				Page:        "Theme",
			},
			{
				Title:       "Locale 文案替换",
				Description: "DefaultLocale 取默认文案，SetLocale 整体替换：开关打开后确认类按钮变为 OK / Cancel（进程级，关闭后恢复）。",
				Code:        samples.Extract(demoSrc, "locale"),
				View:        LocaleDemo,
				Page:        "Theme",
			},
			{
				Title:       "焦点环与反色文字",
				Description: "WithoutFocusRing 用于截图 / 录屏等无键盘交互场景；WithTextInverse 设置 Tooltip / Toast 等反色底上的文字色。",
				Code:        samples.Extract(demoSrc, "focus"),
				View:        FocusDemo,
				Page:        "Theme",
			},
		},
	}
}

// sample:sub
func SubDemo(c *ui.Context) {
	// 左：固定亮色 + 标准密度；右：局部暗色 + 紧凑密度。
	// Stretch + FillHeight：两张卡片等高，右卡内容多时不会出现一高一低。
	row := ui.Row(c).FillWidth().Gap(c.Theme().Space(3)).AlignItems(ui.Stretch)
	row.Children(func() {
		ant.Sub(c, ant.Light()).FillWidth().Grow(1).Children(func() {
			ant.Card(c, "亮色主题", func() {
				ant.Paragraph(c, "这一列固定为亮色主题。")
				ant.Button(c, "确定", ant.Primary())
			}).FillHeight()
		})
		ant.Sub(c, ant.Dark(ant.WithDensity(ant.Compact))).FillWidth().Grow(1).Children(func() {
			ant.Card(c, "局部主题", func() {
				ant.Paragraph(c, "这一列用 Sub 指定暗色 + 紧凑密度。")
				ant.Button(c, "确定", ant.Primary())
			}).FillHeight()
		})
	})
}

// /sample

// sample:highcontrast
func HighContrastDemo(c *ui.Context) {
	name := ui.Local(ui.Column(c), "ant.sample.theme.hc", func() string { return "" })
	ant.Sub(c, ant.HighContrast()).FillWidth().Children(func() {
		ant.Card(c, "高对比预设", func() {
			ant.Paragraph(c, "纯黑正文、加深的次要文字与描边。")
			ant.TextInput(c, name, ant.Placeholder("输入"))
			ant.Tag(c, "高对比", ant.TagPrimary())
		})
	})
}

// /sample

// sample:follow
func FollowDemo(c *ui.Context) {
	on := ui.Local(ui.Column(c), "ant.sample.theme.follow", func() bool { return false })
	ant.Sub(c, ant.Light(ant.WithFollowSystem())).FillWidth().Children(func() {
		ant.Card(c, "跟随系统偏好", func() {
			ant.Paragraph(c, "强调色 / 高对比 / 文字缩放叠加自桌面设置（无偏好时与默认主题一致）。")
			ant.Button(c, "主按钮", ant.Primary())
			ant.Switch(c, on)
		})
	})
}

// /sample

// sample:preset
func PresetDemo(c *ui.Context) {
	t := c.Theme()
	row := ui.Row(c).Gap(c.Theme().Space(3))
	presets := []struct {
		name string
		p    ant.Preset
	}{
		{"蓝", ant.PresetBlue}, {"红", ant.PresetRed}, {"绿", ant.PresetGreen},
		{"金", ant.PresetGold}, {"紫", ant.PresetPurple}, {"幻蓝", ant.PresetGeekblue}, {"青", ant.PresetCyan},
	}
	row.Children(func() {
		for _, pr := range presets {
			pr := pr
			ui.Column(c).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(t.Space(6), t.Space(6)).Radius(t.Radius).
					Background(ant.PresetColor(t, pr.p)).Children(func() {})
				ant.TextMuted(c, pr.name)
			})
		}
	})
}

// /sample

// sample:locale
func LocaleDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	english := ui.Local(col, "ant.sample.theme.locale", func() bool { return false })
	// SetLocale 是进程级状态：开关打开时替换确认按钮文案，关闭时恢复默认。
	l := ant.DefaultLocale()
	if *english {
		l.Ok, l.Cancel = "OK", "Cancel"
	}
	ant.SetLocale(l)
	col.Children(func() {
		ant.Switch(c, english)
		ant.TextMuted(c, "打开后确认类按钮显示 OK / Cancel")
		ant.Popconfirm(c, "确定删除这一项？", func(c *ui.Context) ui.Element {
			return ant.Button(c, "删除", ant.Danger())
		})
	})
}

// /sample

// sample:focus
func FocusDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	noFocus := ui.Local(col, "ant.sample.theme.nofocus", func() string { return "" })
	col.Children(func() {
		// 无焦点环：截图 / 录屏场景（antd 的焦点环只在键盘导航时出现）。
		ant.Sub(c, ant.Light(ant.WithoutFocusRing())).FillWidth().Children(func() {
			ant.TextInput(c, noFocus, ant.Placeholder("此输入框不绘制焦点环"))
		})
		// 反色文字：Tooltip 底色上的文字改为主色（演示用）。
		ant.Sub(c, ant.Light(ant.WithTextInverse(c.Theme().Accent))).FillWidth().Children(func() {
			ant.Tooltip(c, "反色底上的文字取自 WithTextInverse", func() {
				ant.Button(c, "悬停查看提示")
			})
		})
	})
}

// /sample
