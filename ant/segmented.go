package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Segmented 分段控制器（antd Segmented）。selected 为选中下标。与原生
// ui.Segmented(c, &sel, labels...) 的映射：变参标签收敛为 []string，位置参数顺序不变：
//
//	ant.Segmented(c, &tab, []string{"全部", "进行中", "已完成"}, ant.OnChange(app.filter))
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效；Loading / Placeholder /
// AllowClear / Invalid / OnClick 不生效。
func Segmented(selected *int, labels []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	// 自绘 antd Segmented：灰底承托容器、选中项白底 + 描边 + 轻阴影
	// （MyGo 原生 Segmented 为系统样式：白底容器、选中灰底，与 antd 相反）。
	// 尺寸档按 antd controlHeight 缩放：large 40 / middle 32 / small 24，
	// 项高 = 档高 - 2×容器内边距，字号同步（否则 Size 对分段无效）。
	t := c.Theme()
	size := cfg.controlSize()
	h := internal.ControlHeight(t, size)
	font := internal.ControlFont(t, size)
	// 项内边距 11px（antd segmented itemPaddingInline，与输入框一致）；字号随尺寸档。
	padX := internal.InputPaddingX(t, size)
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(internal.ControlRadius(t, size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	group := ui.Row().
		Style(s.AlignSelf(s.Start), s.Padding(t.Space(0.5)), s.Radius(internal.ControlRadius(t, size)), s.Background(internal.LayoutBg(t)), s.Align(s.Center))
	group.Children(func() {
		for i, lb := range labels {
			// TODO(mygo 1.0): .Height(h - t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(padX) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			it := ui.ButtonBase().
				Style(s.Height(h-t.Space(1)), s.Padding(0, padX), s.Radius(t.Radius*0.67), s.Align(s.Center), s.Justify(s.Center))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if cfg.disabled {
				// 禁用：选中项保留白色 thumb（antd 禁用 Segment 仍有 thumb），
				// 否则白底与承托灰底只差 1/255、选中不可辨；文字统一禁用色，
				// 选中项再深一档以便区分。
				bg := internal.LayoutBg(t)
				textColor := internal.TextDisabled(t)
				if *selected == i {
					bg = s.Palette.Surface
					// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
					it.Border(1, s.Palette.Border)
					textColor = s.Palette.Text.Alpha(0.45)
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				it.Background(bg)
				it.Children(func() {
					// TODO(mygo 1.0): .FontSize(font) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(lb).Style(s.TextColor(textColor), s.FontSize(font))
				})
			} else if *selected == i {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				it.Background(internal.BgElevated(t)) // antd itemSelectedBg = colorBgElevated（亮 #FFF / 暗 #1F1F1F），无描边
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
				it.Shadow(0, t.Space(0.5), t.Space(2), -t.Space(0.5), s.Palette.Text.Alpha(0.05))
				it.Children(func() {
					// TODO(mygo 1.0): .FontSize(font) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(lb).Style(s.TextColor(s.Palette.Text), s.FontSize(font)) // antd 选中项只改底色不改字重
				})
			} else {
				it.Children(func() {
					// TODO(mygo 1.0): .FontSize(font) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(lb).Style(s.TextColor(s.Palette.Text), s.FontSize(font))
				})
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if it.Clicked() && !cfg.disabled {
				*selected = i
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
	})
	if cfg.label != "" {
		group.Label(cfg.label)
	}
	applyControl(group, cfg)
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：禁用态的显式配色（禁用文字、0.45 选中
		// 文字、白色 thumb）已按 antd 绘制，级联淡出会把 0.45 洗成约 0.225。
		group.DimDisabled(false)
	}
	return group
}

// Toggle 保持按下的按钮（antd 编辑器工具条场景，例如加粗、斜体）：按下时
// 主色浅底 + 主色文字，未按下为常规描边按钮。它就是单个 antd Radio.Button
// 风格的开关；多个互斥的请用 ToggleGroup。与原生 ui.Toggle(c, on, label) 的
// 位置参数一致：
//
//	ant.Toggle(c, &app.bold, "B", ant.OnChange(app.save))
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效（如只用图标作文案时
// 给出朗读名）；其余共享选项不生效。
func Toggle(on *bool, label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	// 自绘 antd 外观（MyGo 原生 Toggle 按下为 SurfacePressed 灰底，
	// 与 antd 的主色高亮不一致），用 ToggleBase 保留点击/键盘语义。
	var el ui.Element
	host := ui.Row().Style(s.Align(s.Center))
	host.Children(func() {
		// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		el = ui.ToggleBase(on).Style(s.Height(internal.ControlHeight(t, cfg.controlSize())), s.Padding(0, t.Space(3)), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center))
		if cfg.label != "" {
			el.Label(cfg.label)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if cfg.disabled {
			// 禁用 + 选中若继续用主色，会被引擎的 50% 淡出洗成「浅蓝描边」，
			// 比旁边完全灰化的未选项更抢眼，看起来仍可点；这里显式灰化。
			bg := internal.FillDisabled(t) // antd 禁用未选中：底 colorBgContainerDisabled（不是容器白）
			if *on {
				// antd Radio.Button checked+disabled：controlItemBgActiveDisabled（colorFill）
				// + colorTextDisabled，按下态仍可辨识。
				bg = internal.Fill(t) // antd 选中且禁用：controlItemBgActiveDisabled = colorFill
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Background(bg).Border(1, s.Palette.Border)
			el.Children(func() {
				ui.Text(label).Style(s.TextColor(internal.TextDisabled(t)), s.FontSize(t.FontSize), s.SingleLine(true))
			})
		} else if *on {
			// antd Radio.Button 选中态：主色实底 + 白字（悬停取 colorPrimaryHover）。
			bg := s.Palette.Accent
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if el.Hovered() {
				bg = HoverColor(t, s.Palette.Accent)
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Background(bg).Border(1, bg)
			el.Children(func() {
				ui.Text(label).Style(s.TextColor(s.Palette.AccentText), s.FontSize(t.FontSize), s.SingleLine(true))
			})
		} else {
			bg, fg, border := s.Palette.Surface, s.Palette.Text, s.Palette.Border
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if el.Hovered() {
				border, fg = inputStatusColor(t, ""), s.Palette.Accent
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Background(bg).Border(1, border)
			el.Children(func() {
				ui.Text(label).Style(s.TextColor(fg), s.FontSize(t.FontSize), s.SingleLine(true))
			})
		}
		applyControl(el, cfg)
		if cfg.disabled {
			// 禁用配色已显式给出，关闭 MyGo 的 50% 自动淡出（同 Segmented / ToggleGroup）。
			el.DimDisabled(false)
		}
	})
	return host
}

// ToggleGroup 连体状态按钮组（antd Radio.Button 组）：外侧圆角、内侧 1px
// 分隔，选中项主色描边 + 主色文字。*selected 为选中下标。
//
// 注意：与 MyGo 原生 ui.ToggleGroup（无选中态的开关按钮闭包组）同名不同义——
// 本控件是 antd Radio.Button 单选语义，*selected 指向选中项下标。
//
//	ant.ToggleGroup(c, &app.align, []string{"左", "中", "右"}, ant.OnChange(app.save))
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效；其余共享选项不生效。
func ToggleGroup(selected *int, labels []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	// 自绘 antd Radio.Button：MyGo 原生 ToggleGroup 的槽为浅灰承托容器、
	// 按下为灰底且随父容器撑满宽度，与 antd 的连体按钮组不一致。
	group := ui.Row().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Gap(0), s.Radius(t.Radius), s.Align(s.Center))
	if cfg.label != "" {
		group.Label(cfg.label)
	}
	if cfg.disabled {
		// 关闭自动淡出：禁用配色已显式绘制（理由同 Segmented）。
		group.Disabled(true).DimDisabled(false)
	}
	group.Children(func() {
		for i, lb := range labels {
			last := i == len(labels)-1
			picked := *selected == i
			// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			it := ui.ToggleBase(new(bool)).
				Style(s.Height(internal.ControlHeight(t, cfg.controlSize())), s.Padding(0, t.Space(4)), s.Align(s.Center), s.Justify(s.Center))
			// 连体按钮：只有首尾外角是圆角，中间项保持直角，接缝才连贯。
			switch {
			case i == 0 && last:
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				it.Radius(t.Radius)
			case i == 0:
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				it.Radius(t.Radius, 0, 0, t.Radius)
			case last:
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				it.Radius(0, t.Radius, t.Radius, 0)
			default:
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				it.Radius(0)
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if cfg.disabled {
				// 禁用组整体降级：灰底灰字，选中项也不再出主色（否则看起来仍可点）。
				bg := internal.FillDisabled(t) // antd 禁用未选中：底 colorBgContainerDisabled（不是容器白）
				if picked {
					bg = internal.Fill(t) // antd 选中且禁用：controlItemBgActiveDisabled = colorFill
				}
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				it.Background(bg).Border(1, s.Palette.Border)
				it.Children(func() {
					ui.Text(lb).Style(s.TextColor(internal.TextDisabled(t)), s.FontSize(t.FontSize), s.SingleLine(true))
				})
			} else if picked {
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				it.Background(s.Palette.Surface).Border(1, s.Palette.Accent)
				it.Children(func() {
					ui.Text(lb).Style(s.TextColor(s.Palette.Accent), s.FontSize(t.FontSize), s.SingleLine(true))
				})
			} else {
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				it.Background(s.Palette.Surface).Border(1, s.Palette.Border)
				it.Children(func() {
					ui.Text(lb).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
				})
			}
			// 连体按钮（antd Radio.Button）：首项四边描边，其余项不画左边框——
			// 前一项的右边框就是接缝分隔线，组内无间隙（Gap(0)），接缝始终 1px；
			// 选中项在左接缝画 1px 主色阴影盖住前一项的灰边，四边等宽无双线。
			if i > 0 {
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				it.BorderWidth(1, 1, 1, 0)
			}
			if picked && i > 0 && !cfg.disabled {
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
				it.Shadow(-1, 0, 0, 0, s.Palette.Accent)
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if it.Clicked() && !cfg.disabled {
				*selected = i
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
	})
	return group
}
