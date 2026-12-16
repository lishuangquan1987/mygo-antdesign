// Package theme 提供主题 / Token / 本地化的示例。
package theme

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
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
				Description: "PresetColor 按当前主题返回预设色基色（暗色主题下紫 / 幻蓝 / 青的基色与亮色不同）。", Code: samples.Extract(demoSrc, "preset"),
				View: PresetDemo,
				Page: "Theme",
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
func SubDemo() {
	// 左：固定亮色 + 标准密度；右：局部暗色 + 紧凑密度。
	// Stretch + FillHeight：两张卡片等高，右卡内容多时不会出现一高一低。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)), s.Align(s.Stretch))
	row.Children(func() {
		ant.Sub(ant.Light()).FillWidth().Grow(1).Children(func() {
			ant.Card("亮色主题", func() {
				ant.Paragraph("这一列固定为亮色主题。")
				ant.Button("确定", ant.Primary())
			}).FillHeight()
		})
		ant.Sub(ant.Dark(ant.WithDensity(ant.Compact))).FillWidth().Grow(1).Children(func() {
			ant.Card("局部主题", func() {
				ant.Paragraph("这一列用 Sub 指定暗色 + 紧凑密度。")
				ant.Button("确定", ant.Primary())
			}).FillHeight()
		})
	})
}

// /sample

// sample:highcontrast
func HighContrastDemo() {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	name := ui.Local(ui.Column(), "ant.sample.theme.hc", func() string { return "" })
	ant.Sub(ant.HighContrast()).FillWidth().Children(func() {
		ant.Card("高对比预设", func() {
			ant.Paragraph("纯黑正文、加深的次要文字与描边。")
			ant.TextInput(name, ant.Placeholder("输入"))
			ant.Tag("高对比", ant.TagPrimary())
		})
	})
}

// /sample

// sample:follow
func FollowDemo() {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	on := ui.Local(ui.Column(), "ant.sample.theme.follow", func() bool { return false })
	ant.Sub(ant.Light(ant.WithFollowSystem())).FillWidth().Children(func() {
		ant.Card("跟随系统偏好", func() {
			ant.Paragraph("强调色 / 高对比 / 文字缩放叠加自桌面设置（无偏好时与默认主题一致）。")
			ant.Button("主按钮", ant.Primary())
			ant.Switch(on)
		})
	})
}

// /sample

// sample:preset
func PresetDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(3)))
	presets := []struct {
		name string
		p    ant.Preset
	}{
		{"蓝", ant.PresetBlue}, {"红", ant.PresetRed}, {"绿", ant.PresetGreen},
		{"金", ant.PresetGold}, {"紫", ant.PresetPurple}, {"幻蓝", ant.PresetGeekblue},
		{"青", ant.PresetCyan}, {"洋红", ant.PresetMagenta},
	}
	row.Children(func() {
		for _, pr := range presets {
			ui.Column().Style(s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Size(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(ant.PresetColor(t, pr.p)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6)), s.Radius(t.Radius), s.Background(ant.PresetColor(t, pr.p))).Children(func() {})
				ant.TextMuted(pr.name)
			})
		}
	})
}

// /sample

// sample:locale
func LocaleDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	english := ui.Local(col, "ant.sample.theme.locale", func() bool { return false })
	// SetLocale 是进程级状态：开关打开时替换确认按钮文案，关闭时恢复默认。
	l := ant.DefaultLocale()
	if *english {
		l.Ok, l.Cancel = "OK", "Cancel"
	}
	ant.SetLocale(l)
	col.Children(func() {
		ant.Switch(english)
		ant.TextMuted("打开后确认类按钮显示 OK / Cancel")
		ant.Popconfirm("确定删除这一项？", func() ui.Element {
			return ant.Button("删除", ant.Danger())
		})
	})
}

// /sample

// sample:focus
func FocusDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	noFocus := ui.Local(col, "ant.sample.theme.nofocus", func() string { return "" })
	col.Children(func() {
		// 无焦点环：截图 / 录屏场景（antd 的焦点环只在键盘导航时出现）。
		ant.Sub(ant.Light(ant.WithoutFocusRing())).FillWidth().Children(func() {
			ant.TextInput(noFocus, ant.Placeholder("此输入框不绘制焦点环"))
		})
		// 反色文字：Tooltip 底色上的文字改为主色（演示用）。
		ant.Sub(ant.Light(ant.WithTextInverse(s.Palette.Accent))).FillWidth().Children(func() {
			ant.Tooltip("反色底上的文字取自 WithTextInverse", func() {
				ant.Button("悬停查看提示")
			})
		})
	})
}

// /sample
