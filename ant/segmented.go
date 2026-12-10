package ant

import (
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
func Segmented(c *ui.Context, selected *int, labels []string, opts ...ControlOption) ui.Element {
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
	group := ui.Row(c).
		AlignSelf(ui.Start). // antd Segmented 默认行内宽度（block 属性才撑满）
		Padding(t.Space(0.5)).
		Radius(internal.ControlRadius(t, size)). // antd 容器圆角 = borderRadius（6；large 为 8）
		Background(internal.LayoutBg(t)).
		AlignItems(ui.Center)
	group.Children(func() {
		for i, lb := range labels {
			it := ui.ButtonBase(c).
				Height(h-t.Space(1)).
				Padding(0, padX).
				Radius(t.Radius * 0.67).
				Center()
			if cfg.disabled {
				// 禁用：选中项保留白色 thumb（antd 禁用 Segment 仍有 thumb），
				// 否则白底与承托灰底只差 1/255、选中不可辨；文字统一禁用色，
				// 选中项再深一档以便区分。
				bg := internal.LayoutBg(t)
				textColor := internal.TextDisabled(t)
				if *selected == i {
					bg = t.Surface
					it.Border(1, t.Border)
					textColor = t.Text.Alpha(0.45)
				}
				it.Background(bg)
				it.Children(func() {
					ui.Text(c, lb).TextColor(textColor).FontSize(font)
				})
			} else if *selected == i {
				it.Background(internal.BgElevated(t)) // antd itemSelectedBg = colorBgElevated（亮 #FFF / 暗 #1F1F1F），无描边
				it.Shadow(0, t.Space(0.5), t.Space(2), -t.Space(0.5), t.Text.Alpha(0.05))
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.Text).FontSize(font) // antd 选中项只改底色不改字重
				})
			} else {
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.Text).FontSize(font)
				})
			}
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
func Toggle(c *ui.Context, on *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	// 自绘 antd 外观（MyGo 原生 Toggle 按下为 SurfacePressed 灰底，
	// 与 antd 的主色高亮不一致），用 ToggleBase 保留点击/键盘语义。
	var el ui.Element
	host := ui.Row(c).AlignItems(ui.Center)
	host.Children(func() {
		el = ui.ToggleBase(c, on).Height(internal.ControlHeight(t, cfg.controlSize())).
			Padding(0, t.Space(3)).
			Radius(t.Radius).
			Center()
		if cfg.label != "" {
			el.Label(cfg.label)
		}
		if cfg.disabled {
			// 禁用 + 选中若继续用主色，会被引擎的 50% 淡出洗成「浅蓝描边」，
			// 比旁边完全灰化的未选项更抢眼，看起来仍可点；这里显式灰化。
			bg := internal.FillDisabled(t) // antd 禁用未选中：底 colorBgContainerDisabled（不是容器白）
			if *on {
				// antd Radio.Button checked+disabled：controlItemBgActiveDisabled（colorFill）
				// + colorTextDisabled，按下态仍可辨识。
				bg = internal.Fill(t) // antd 选中且禁用：controlItemBgActiveDisabled = colorFill
			}
			el.Background(bg).Border(1, t.Border)
			el.Children(func() {
				ui.Text(c, label).TextColor(internal.TextDisabled(t)).FontSize(t.FontSize).SingleLine()
			})
		} else if *on {
			// antd Radio.Button 选中态：主色实底 + 白字（悬停取 colorPrimaryHover）。
			bg := t.Accent
			if el.Hovered() {
				bg = HoverColor(t, t.Accent)
			}
			el.Background(bg).Border(1, bg)
			el.Children(func() {
				ui.Text(c, label).TextColor(t.AccentText).FontSize(t.FontSize).SingleLine()
			})
		} else {
			bg, fg, border := t.Surface, t.Text, t.Border
			if el.Hovered() {
				border, fg = inputStatusColor(t, ""), t.Accent
			}
			el.Background(bg).Border(1, border)
			el.Children(func() {
				ui.Text(c, label).TextColor(fg).FontSize(t.FontSize).SingleLine()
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
func ToggleGroup(c *ui.Context, selected *int, labels []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	// 自绘 antd Radio.Button：MyGo 原生 ToggleGroup 的槽为浅灰承托容器、
	// 按下为灰底且随父容器撑满宽度，与 antd 的连体按钮组不一致。
	group := ui.Row(c).Shrink(0).AlignSelf(ui.Start).Gap(0).Radius(t.Radius).AlignItems(ui.Center)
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
			it := ui.ToggleBase(c, new(bool)).
				Height(internal.ControlHeight(t, cfg.controlSize())).
				Padding(0, t.Space(4)).
				Center()
			// 连体按钮：只有首尾外角是圆角，中间项保持直角，接缝才连贯。
			switch {
			case i == 0 && last:
				it.Radius(t.Radius)
			case i == 0:
				it.Radius(t.Radius, 0, 0, t.Radius)
			case last:
				it.Radius(0, t.Radius, t.Radius, 0)
			default:
				it.Radius(0)
			}
			if cfg.disabled {
				// 禁用组整体降级：灰底灰字，选中项也不再出主色（否则看起来仍可点）。
				bg := internal.FillDisabled(t) // antd 禁用未选中：底 colorBgContainerDisabled（不是容器白）
				if picked {
					bg = internal.Fill(t) // antd 选中且禁用：controlItemBgActiveDisabled = colorFill
				}
				it.Background(bg).Border(1, t.Border)
				it.Children(func() {
					ui.Text(c, lb).TextColor(internal.TextDisabled(t)).FontSize(t.FontSize).SingleLine()
				})
			} else if picked {
				it.Background(t.Surface).Border(1, t.Accent)
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.Accent).FontSize(t.FontSize).SingleLine()
				})
			} else {
				it.Background(t.Surface).Border(1, t.Border)
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.Text).FontSize(t.FontSize).SingleLine()
				})
			}
			// 连体按钮（antd Radio.Button）：首项四边描边，其余项不画左边框——
			// 前一项的右边框就是接缝分隔线，组内无间隙（Gap(0)），接缝始终 1px；
			// 选中项在左接缝画 1px 主色阴影盖住前一项的灰边，四边等宽无双线。
			if i > 0 {
				it.BorderWidth(1, 1, 1, 0)
			}
			if picked && i > 0 && !cfg.disabled {
				it.Shadow(-1, 0, 0, 0, t.Accent)
			}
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
