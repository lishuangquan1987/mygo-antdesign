// Package theme 提供主题 / Token / 本地化的示例。
package theme

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
				Description: "默认 3px 焦点环只在键盘聚焦时出现；WithoutFocusRing 用于截图 / 录屏。WithTextInverse 可改反色底文字色，示例用浅暖色保证对比。",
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
	// Stretch + Height(Fill)：两张卡片等高，右卡内容多时不会出现一高一低。
	c := ui.Current()
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)), s.Align(s.Stretch))
	row.Children(func() {
		ant.Sub(ant.Light()).Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ant.Card("亮色主题", func() {
				ant.Paragraph("这一列固定为亮色主题。")
				ant.Button("确定", ant.Primary())
			}).Style(s.Height(s.Fill))
		})
		ant.Sub(ant.Dark(ant.WithDensity(ant.Compact))).Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ant.Card("局部主题", func() {
				ant.Paragraph("这一列用 Sub 指定暗色 + 紧凑密度。")
				ant.Button("确定", ant.Primary())
			}).Style(s.Height(s.Fill))
		})
	})
}

// /sample

// sample:highcontrast
func HighContrastDemo() {
	name := ui.NewSignal("")
	ant.Sub(ant.HighContrast()).Style(s.Width(s.Fill)).Children(func() {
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
	ant.Sub(ant.Light(ant.WithFollowSystem())).Style(s.Width(s.Fill)).Children(func() {
		ant.Card("跟随系统偏好", func() {
			ant.Paragraph("强调色 / 高对比 / 文字缩放叠加自桌面设置（无偏好时与默认主题一致）。")
			ant.Button("主按钮", ant.Primary())
			ant.TextMuted("切换系统外观 / 高对比 / 文字大小后，此卡片自动跟随；应用内没有额外开关。")
		})
	})
}

// /sample

// sample:preset
func PresetDemo() {
	presets := []struct {
		name string
		p    ant.Preset
	}{
		{"蓝", ant.PresetBlue}, {"红", ant.PresetRed}, {"绿", ant.PresetGreen},
		{"金", ant.PresetGold}, {"紫", ant.PresetPurple}, {"幻蓝", ant.PresetGeekblue},
		{"青", ant.PresetCyan}, {"洋红", ant.PresetMagenta},
	}
	// PresetColor 按当前主题取色：放进 ui.Dynamic，切换主题后色块随之重建。
	ui.Dynamic(func() {
		t := ui.Current().Theme()
		row := ui.Row().Style(s.Gap(t.Space(3)))
		row.Children(func() {
			for _, pr := range presets {
				ui.Column().Style(s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6)), s.Radius(t.Radius), s.Background(ant.PresetColor(t, pr.p))).Children(func() {})
					ant.TextMuted(pr.name)
				})
			}
		})
	})
}

// /sample

// sample:locale
func LocaleDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	english := ui.NewSignal(false)
	// SetLocale 是进程级状态；演示页离开时恢复默认 Locale，避免残留到其它
	// 控件页（此前切页后 Popconfirm 会继续显示 OK / Cancel）。
	ui.OnCleanup(func() { ant.SetLocale(ant.DefaultLocale()) })
	col.Children(func() {
		// SetLocale 是进程级状态：开关切换时整体替换文案，关闭后恢复默认。
		// 事件处理器内的信号写入会批处理，OnChange 返回后才重建下方 Dynamic。
		ant.Switch(english, ant.OnChange(func() {
			l := ant.DefaultLocale()
			if english.Peek() {
				l.Ok, l.Cancel = "OK", "Cancel"
			}
			ant.SetLocale(l)
		}))
		ant.TextMuted("打开后确认类按钮显示 OK / Cancel")
		// 控件的默认按钮文案在创建时读取 Locale：跟随开关重建 Popconfirm，
		// 否则只调用 SetLocale 不会刷新已创建的按钮。
		ui.Dynamic(func() {
			_ = english.Get()
			ant.Popconfirm("确定删除这一项？", func() ui.Element {
				return ant.Button("删除", ant.Danger())
			})
		})
	})
}

// /sample

// sample:focus
func FocusDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	noFocus := ui.NewSignal("")
	col.Children(func() {
		// 正向展示焦点环：Tab 聚焦按钮后出现 3px colorPrimaryBorder 外环与
		// 1px 偏移（antd genFocusOutline），而不是只演示「没有焦点环」。
		ant.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Align(s.Center)).Children(func() {
			ant.Button("Tab 聚焦：查看焦点环")
			ant.TextMuted("键盘焦点环 3px · offset 1px")
		})
		// 无焦点环：截图 / 录屏场景（antd 的焦点环只在键盘导航时出现）。
		ant.Sub(ant.Light(ant.WithoutFocusRing())).Style(s.Width(s.Fill)).Children(func() {
			ant.TextInput(noFocus, ant.Placeholder("此输入框不绘制焦点环"))
		})
		// 反色文字：Tooltip 的深色底上改用浅暖色，对比度远高于主色蓝
		// （antd colorBgSpotlight 上 #1677ff 约 3.7:1，浅暖色约 8:1）。
		ant.Sub(ant.Light(ant.WithTextInverse(s.Palette.Warning))).Style(s.Width(s.Fill)).Children(func() {
			ant.Tooltip("反色底上的文字取 WithTextInverse 设置的浅暖色", func() {
				ant.Button("悬停查看提示")
			})
		})
		ant.TextMuted("截图 / 录屏时可用 WithoutFocusRing 关闭焦点环；常规应用请保留。")
	})
}

// /sample
