package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// segmentedItemRadius 分段项圆角（antd segmented/style）：middle 取
// borderRadiusSM（4）、large 取 borderRadius（6）、small 取 borderRadiusXS（2）。
// 轨道圆角另由 internal.ControlRadius 给（6 / 8 / 4）。
func segmentedItemRadius(t *ui.Theme, size internal.SizeKind) float32 {
	switch size {
	case internal.SizeLarge:
		return t.Radius
	case internal.SizeSmall:
		return internal.ControlRadius(t, internal.SizeSmall) / 2
	default:
		return internal.ControlRadius(t, internal.SizeSmall)
	}
}

// toggleFontSize 单选按钮态（Toggle / ToggleGroup，映射 antd Radio.Button）的
// 字号：small 取 fontSizeSM（12）、middle 取 fontSize（14）、large 取
// fontSizeLG（16）。internal.ControlFont 的 small 仍是 14（输入类语义），
// 这里按 antd Radio.Button 单独取 12。
func toggleFontSize(t *ui.Theme, size internal.SizeKind) float32 {
	if size == internal.SizeSmall {
		return internal.FontText(t, 0.86)
	}
	return internal.ControlFont(t, size)
}

// Segmented 分段控制器（antd Segmented）。selected 为选中下标的信号。与原生
// ui.Segmented(selected, labels...) 的映射：变参标签收敛为 []string，首参为
// *ui.Signal[int]，位置参数顺序不变：
//
//	ant.Segmented(tab, []string{"全部", "进行中", "已完成"}, ant.OnChange(app.filter))
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效；Loading / Placeholder /
// AllowClear / Invalid / OnClick 不生效。OnChange 只在用户切换到不同分段时触发；
// 键盘方向键、Home / End 由 MyGo 的 SegmentedBase 提供。
func Segmented(selected *ui.Signal[int], labels []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	// 自绘 antd Segmented：灰底承托容器、选中项白底 + 轻阴影
	// （MyGo 原生 Segmented 为系统样式：白底容器、选中灰底，与 antd 相反）。
	// 尺寸档按 antd controlHeight 缩放：large 40 / middle 32 / small 24，
	// 项高 = 档高 - 2×容器内边距，字号同步（否则 Size 对分段无效）。
	t := ui.Untrack(c.Theme)
	size := cfg.controlSize()
	h := internal.ControlHeight(t, size)
	font := internal.ControlFont(t, size)
	// 项内边距 11px（antd segmented itemPaddingInline，与输入框一致）；字号随尺寸档。
	padX := internal.InputPaddingX(t, size)
	parts := ui.SegmentedBase(selected)
	group := parts.Group
	group.Style(
		s.AlignSelf(s.Start), s.Padding(t.Space(0.5)),
		s.Radius(internal.ControlRadius(t, size)),
		s.Background(internal.LayoutBg(t)), s.Align(s.Center),
	)
	if cfg.label != "" {
		group.Label(cfg.label)
	}
	group.Children(func() {
		for _, lb := range labels {
			it := parts.Segment()
			base := []s.Attr{
				s.Height(h - t.Space(1)),
				s.Padding(0, padX),
				s.Radius(segmentedItemRadius(t, size)),
				s.Align(s.Center), s.Justify(s.Center),
				ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true}),
			}
			if cfg.disabled {
				// 禁用：选中项保留白色 thumb（antd 禁用 Segment 仍有 thumb），
				// 但 antd 的 `.ant-segmented-disabled .ant-segmented-item` 把选中
				// 文字也统一成 colorTextDisabled，且选中 thumb 没有描边——不再给
				// 选中项单独加 1px 边框 / 0.45 文字色，只用白底区分选中。
				base = append(base,
					s.Background(internal.LayoutBg(t)),
					s.TextColor(internal.TextDisabled(t)),
					s.Checked(s.Background(s.Palette.Surface)),
				)
			} else {
				base = append(base,
					s.TextColor(s.Palette.Text),
					// antd 未选中项：hover 出 colorFillSecondary 整块底，按下出
					// colorFill；选中项的 Checked 底合并顺序在 Hover / Pressed 之后，
					// 因此选中项不会跟着变灰。
					s.Hover(s.Background(internal.FillSecondary(t))),
					s.Pressed(s.Background(internal.Fill(t))),
					s.Checked(
						s.Background(internal.BgElevated(t)), // antd itemSelectedBg = colorBgElevated（亮 #FFF / 暗 #1F1F1F），无描边
						s.Shadow(s.BoxShadow{
							Y: t.Space(0.5), Blur: t.Space(2), Spread: -t.Space(0.5),
							Color: s.Palette.Text.Alpha(0.05),
						}),
					),
				)
			}
			it.Style(base...)
			it.Children(func() {
				ui.Text(lb).Style(s.FontSize(font)) // antd 选中项只改底色不改字重；字号随尺寸档
			})
		}
	})
	applyControl(group, cfg)
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：禁用态的显式配色（禁用文字、0.45 选中
		// 文字、白色 thumb）已按 antd 绘制，级联淡出会把 0.45 洗成约 0.225。
		group.DimDisabled(false)
	}
	if cfg.onChg != nil {
		group.OnChange(cfg.onChg)
	}
	return group
}

// Toggle 保持按下的按钮（antd 编辑器工具条场景，例如加粗、斜体）：按下时
// 主色实底 + 反色文字，未按下为常规描边按钮。它是单个按钮式开关；多个互斥
// 的请用 ToggleGroup（antd Radio.Button 默认 outline：白底主色描边 / 主色字）。
// 与原生 ui.Toggle(on, label) 的
// 位置参数一致：
//
//	ant.Toggle(app.bold, "B", ant.OnChange(app.save))
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效（如只用图标作文案时
// 给出朗读名）；其余共享选项不生效。状态绑定为 *ui.Signal[bool]。
func Toggle(on *ui.Signal[bool], label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	if label != "" {
		markSelfNamedControl()
	}
	size := cfg.controlSize()
	fontSize := toggleFontSize(t, size)
	// 自绘 antd 外观（MyGo 原生 Toggle 按下为 SurfacePressed 灰底，
	// 与 antd 的主色高亮不一致），用 ToggleBase 保留点击/键盘语义。
	hover := ui.NewSignal(false)
	var el ui.Element
	host := ui.Row().Style(s.Align(s.Center))
	host.Children(func() {
		el = ui.ToggleBase(on).Style(
			s.Height(internal.ControlHeight(t, size)),
			s.Padding(0, internal.ButtonPaddingX(t, size)), s.Radius(internal.ControlRadius(t, size)),
			s.Align(s.Center), s.Justify(s.Center),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true, Shadow: true}),
			s.Dynamic(func() s.Attr {
				switch {
				case cfg.disabled:
					// 禁用 + 选中若继续用主色，会被引擎的 50% 淡出洗成「浅蓝描边」，
					// 比旁边完全灰化的未选项更抢眼，看起来仍可点；这里显式灰化。
					bg := internal.FillDisabled(t) // antd 禁用未选中：底 colorBgContainerDisabled（不是容器白）
					if on.Get() {
						// antd Radio.Button checked+disabled：controlItemBgActiveDisabled（colorFill）
						bg = internal.Fill(t)
					}
					return s.Of(
						s.Background(bg), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						s.TextColor(internal.TextDisabled(t)),
					)
				case on.Get():
					// Toggle 按下态：主色实底 + 反色文字（悬停取 colorPrimaryHover）；
					// 连体 ToggleGroup 另按 Radio.Button 默认 outline 实现。
					bg := s.Palette.Accent
					if hover.Get() {
						bg = HoverColor(t, s.Palette.Accent)
					}
					return s.Of(
						s.Background(bg), s.BorderWidth(1), s.BorderColor(bg),
						s.TextColor(s.Palette.AccentText),
					)
				default:
					bg, fg, border := s.Palette.Surface, s.Palette.Text, s.Palette.Border
					if hover.Get() {
						border, fg = inputStatusColor(t, ""), s.Palette.Accent
					}
					return s.Of(
						s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
						s.TextColor(fg),
					)
				}
			}),
		)
		if cfg.label != "" {
			el.Label(cfg.label)
		}
		if !cfg.disabled {
			el.OnHover(func(in bool) { hover.Set(in) })
		}
		el.Children(func() {
			ui.Text(label).Style(s.FontSize(fontSize), s.SingleLine(true))
		})
		applyControl(el, cfg)
		if cfg.disabled {
			// 禁用配色已显式给出，关闭 MyGo 的 50% 自动淡出（同 Segmented / ToggleGroup）。
			el.DimDisabled(false)
		}
		if cfg.onChg != nil {
			el.OnChange(cfg.onChg)
		}
	})
	return host
}

// ToggleGroup 连体状态按钮组（antd Radio.Button 组）：外侧圆角、内侧 1px
// 分隔，选中项主色描边 + 主色文字。selected 为选中下标的信号。
//
// 注意：与 MyGo 原生 ui.ToggleGroup（无选中态的开关按钮闭包组）同名不同义——
// 本控件是 antd Radio.Button 单选语义，selected 指向选中项下标。
//
//	ant.ToggleGroup(app.align, []string{"左", "中", "右"}, ant.OnChange(app.save))
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效；其余共享选项不生效。
// OnChange 只在用户切换到不同按钮时触发；键盘方向键由 SegmentedBase 提供。
func ToggleGroup(selected *ui.Signal[int], labels []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	size := cfg.controlSize()
	fontSize := toggleFontSize(t, size)
	itemRadius := internal.ControlRadius(t, size)
	// 自绘 antd Radio.Button：MyGo 原生 ToggleGroup 的槽为浅灰承托容器、
	// 按下为灰底且随父容器撑满宽度，与 antd 的连体按钮组不一致。
	parts := ui.SegmentedBase(selected)
	group := parts.Group
	group.Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Gap(0), s.Radius(itemRadius), s.Align(s.Center))
	if cfg.label != "" {
		group.Label(cfg.label)
	}
	group.Children(func() {
		for i, lb := range labels {
			last := i == len(labels)-1
			picked := func() bool { return selected.Get() == i }
			it := parts.Segment()
			style := []s.Attr{
				s.Height(internal.ControlHeight(t, size)),
				s.Padding(0, internal.ButtonPaddingX(t, size)),
				s.Align(s.Center), s.Justify(s.Center),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true, Shadow: true}),
				s.TextColor(func() s.Color {
					if cfg.disabled {
						return internal.TextDisabled(t)
					}
					if picked() {
						return s.Palette.Accent
					}
					return s.Palette.Text
				}),
			}
			// 连体按钮：只有首尾外角是圆角，中间项保持直角，接缝才连贯。
			switch {
			case i == 0 && last:
				style = append(style, s.Radius(itemRadius))
			case i == 0:
				style = append(style, s.Radius(itemRadius, 0, 0, itemRadius))
			case last:
				style = append(style, s.Radius(0, itemRadius, itemRadius, 0))
			default:
				style = append(style, s.Radius(0))
			}
			if cfg.disabled {
				// 禁用组整体降级：灰底灰字，选中项也不再出主色（否则看起来仍可点）。
				style = append(style,
					s.Background(func() s.Color {
						if picked() {
							return internal.Fill(t) // antd 选中且禁用：controlItemBgActiveDisabled = colorFill
						}
						return internal.FillDisabled(t) // antd 禁用未选中：底 colorBgContainerDisabled（不是容器白）
					}),
					s.BorderColor(s.Palette.Border),
				)
			} else {
				style = append(style,
					s.Background(s.Palette.Surface),
					s.BorderColor(func() s.Color {
						if picked() {
							return s.Palette.Accent
						}
						return s.Palette.Border
					}),
					s.Shadow(func() s.BoxShadow {
						// 选中项在左接缝画 1px 主色阴影盖住前一项的灰边，四边等宽无双线。
						if picked() && i > 0 {
							return s.BoxShadow{X: -1, Color: s.Palette.Accent}
						}
						return s.BoxShadow{}
					}),
				)
				// antd Radio.Button（outline）：未选中 hover 只把文字变主色；
				// 选中 hover 的文字 / 描边（及左侧接缝的 1px 阴影）取
				// colorPrimaryHover，按下取 colorPrimaryActive。When 排在基础
				// 状态之后，选中项以 When 里的 Hover / Pressed 为准。
				hoverFg := HoverColor(t, s.Palette.Accent)
				activeFg := ActiveColor(t, s.Palette.Accent)
				style = append(style,
					s.Hover(s.TextColor(s.Palette.Accent)),
					s.Pressed(s.TextColor(s.Palette.Accent)),
					s.When(picked, s.Of(
						s.Hover(s.TextColor(hoverFg), s.BorderColor(hoverFg)),
						s.Pressed(s.TextColor(activeFg), s.BorderColor(activeFg)),
					)),
				)
				if i > 0 {
					style = append(style, s.When(picked, s.Of(
						s.Hover(s.Shadow(s.BoxShadow{X: -1, Color: hoverFg})),
						s.Pressed(s.Shadow(s.BoxShadow{X: -1, Color: activeFg})),
					)))
				}
			}
			// 连体按钮（antd Radio.Button）：首项四边描边，其余项不画左边框——
			// 前一项的右边框就是接缝分隔线，组内无间隙（Gap(0)），接缝始终 1px。
			if i > 0 {
				style = append(style, s.BorderWidth(1, 1, 1, 0))
			} else {
				style = append(style, s.BorderWidth(1))
			}
			it.Style(style...)
			it.Children(func() {
				ui.Text(lb).Style(s.FontSize(fontSize), s.SingleLine(true))
			})
		}
	})
	applyControl(group, cfg)
	if cfg.disabled {
		// 关闭自动淡出：禁用配色已显式绘制（理由同 Segmented）。
		group.DimDisabled(false)
	}
	if cfg.onChg != nil {
		group.OnChange(cfg.onChg)
	}
	return group
}
