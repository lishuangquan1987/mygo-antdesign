package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// segmentedItemColorMotion 对齐 antd 6.7.2 segmented/style/index.js:76-107：
// `.ant-segmented-item` 的 color 与 ::after 的 opacity/background-color 都是
// 200ms transition（motionDurationMid，未写 timing-function → CSS 默认 ease）。
// 选中 thumb 的 transform/width 300ms 另走 motionEaseInOut（segmented.go 的
// thumbAnim），不在本变量内。
var segmentedItemColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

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
	pad := t.Space(0.5)
	itemH := h - t.Space(1)
	thumbRadius := segmentedItemRadius(t, size)
	// 选中 thumb 画在容器背景之上、item 文字之下：位置 / 宽度 300ms EaseAntdInOut
	// 缓动（antd segmented thumb-motion: transform / width 300ms motionEaseInOut）。
	// 首次布局 Jump 到位、不播动画；之后选中变化才 Set 过渡。
	thumbAnim := ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseAntdInOut}
	thumbX := ui.NewAnimated(0, thumbAnim)
	thumbW := ui.NewAnimated(0, thumbAnim)
	group.Draw(func(p *ui.Painter, r ui.Rect) {
		w := thumbW.Peek()
		if w <= 0 {
			return
		}
		tr := ui.Rect{X: r.X + thumbX.Peek(), Y: r.Y + pad, W: w, H: itemH}
		p.Shadow(tr, thumbRadius, 0, t.Space(0.5), t.Space(2), -t.Space(0.5), s.Palette.Text.Alpha(0.05))
		p.Fill(tr, internal.BgElevated(t), thumbRadius)
	})
	group.Children(func() {
		items := make([]ui.Element, 0, len(labels))
		for i, lb := range labels {
			it := parts.Segment()
			base := []s.Attr{
				s.Height(itemH),
				s.Padding(0, padX),
				s.Radius(thumbRadius),
				s.Align(s.Center), s.Justify(s.Center),
				ui.Animate(&ui.Transition{Animation: segmentedItemColorMotion, Colors: true}),
			}
			if cfg.disabled {
				// 禁用：选中 thumb 仍由上面的选中层画（antd 禁用分段仍有 thumb），
				// 文字统一 colorTextDisabled；item 本身透明（不能铺 LayoutBg，否则
				// 会盖住容器 Draw 里画的 thumb）。
				base = append(base, s.TextColor(internal.TextDisabled(t)))
			} else {
				notPicked := func() bool { return selected.Get() != i }
				base = append(base,
					s.TextColor(s.Palette.Text),
					// antd 未选中项：hover 出 colorFillSecondary 整块底，按下出
					// colorFill。选中项不参与（antd 规则排除 selected）；它的底由
					// 独立的滑动 thumb 层画，避免切换时背景在两点间跳变。
					s.When(notPicked, s.Of(
						s.Hover(s.Background(internal.FillSecondary(t))),
						s.Pressed(s.Background(internal.Fill(t))),
					)),
				)
			}
			it.Style(base...)
			it.Children(func() {
				ui.Text(lb).Style(s.FontSize(font)) // antd 选中项只改底色不改字重；字号随尺寸档
			})
			items = append(items, it)
		}
		if len(items) > 0 {
			// Effect 里读 item 宽度（订阅 Size）：窗口 / 密度变化后 thumb 尺寸跟上。
			inited := false
			ui.Effect(func() {
				idx := selected.Get()
				if idx < 0 {
					idx = 0
				}
				if idx >= len(items) {
					idx = len(items) - 1
				}
				x := pad
				w := float32(0)
				for i := range items {
					iw := items[i].Size().Get().Width
					if i < idx {
						x += iw
					}
					if i == idx {
						w = iw
					}
				}
				if w <= 0 {
					return // 还没布局
				}
				if !inited {
					inited = true
					thumbX.Jump(x)
					thumbW.Jump(w)
					return
				}
				thumbX.Set(x)
				thumbW.Set(w)
			})
			ui.Effect(func() {
				thumbX.Get()
				thumbW.Get()
				group.Repaint()
			})
		}
	})
	applyControl(group, cfg)
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：禁用态的显式配色（禁用文字、选中 thumb）
		// 已按 antd 绘制，级联淡出会把禁用文字洗成约 0.125。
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
	pressed := ui.NewSignal(false)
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
					// Toggle 按下态：主色实底 + 反色文字（悬停取 colorPrimaryHover，
					// 按压取 colorPrimaryActive，对齐 antd Radio.Button solid 的
					// checked hover / active）；连体 ToggleGroup 默认 outline。
					bg := s.Palette.Accent
					switch {
					case pressed.Get():
						bg = ActiveColor(t, t.Accent)
					case hover.Get():
						bg = HoverColor(t, t.Accent)
					}
					return s.Of(
						s.Background(bg), s.BorderWidth(1), s.BorderColor(bg),
						s.TextColor(s.Palette.AccentText),
					)
				default:
					// 未选中：antd Radio.Button 的 hover 只把文字变主色，描边保持
					// colorBorder；按下沿用主色文字（antd 未选中无单独 active 底）。
					bg, border := s.Palette.Surface, s.Palette.Border
					fg := s.Palette.Text
					if hover.Get() || pressed.Get() {
						fg = s.Palette.Accent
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
			el.OnPress(func(down bool) { pressed.Set(down) })
		}
		el.Children(func() {
			ui.Text(label).Style(s.FontSize(fontSize), s.SingleLine(true))
		})
		applyControl(el, cfg)
		if cfg.disabled {
			// 禁用配色已显式给出，关闭 MyGo 的 50% 自动淡出（同 Segmented / ToggleGroup）。
			el.DimDisabled(false)
		}
		if !cfg.disabled {
			// antd Radio.Button 的 TARGET_CLS 只在普通 Radio 上；按钮式由
			// Wave 包整颗按钮，走普通 400ms / 2s 时长，颜色取点击后的描边
			// 或底色（关闭后的 outline 是灰边，按下后是主色实底）。
			wave := attachClickWave(el, clickWaveConfig{
				radius: internal.ControlRadius(t, size),
				color: func() s.Color {
					if on.Peek() {
						if hover.Peek() {
							return HoverColor(t, t.Accent)
						}
						return t.Accent
					}
					return s.Palette.Border
				},
				fallback: t.Accent,
			})
			el.OnChange(wave.start)
		}
		if cfg.onChg != nil {
			el.OnChange(cfg.onChg)
		}
	})
	return host
}

// ToggleGroup 连体状态按钮组（antd Radio.Button 组）：外侧圆角、内侧 1px
// 分隔，默认 outline（选中项主色描边 + 主色文字）；传 ToggleGroupSolid() 则
// 切到 antd Radio.Group 的实底按钮组（buttonStyle="solid"，选中项主色实底 +
// 反色文字）。selected 为选中下标的信号。
//
// 注意：与 MyGo 原生 ui.ToggleGroup（无选中态的开关按钮闭包组）同名不同义——
// 本控件是 antd Radio.Button 单选语义，selected 指向选中项下标。
//
//	ant.ToggleGroup(app.align, []string{"左", "中", "右"}, ant.OnChange(app.save))
//	ant.ToggleGroup(app.align, []string{"左", "中", "右"}, ant.ToggleGroupSolid())
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效；其余共享选项不生效
// （ToggleGroupSolid 是 ToggleGroup 专属的外观选项）。
// OnChange 只在用户切换到不同按钮时触发；键盘方向键、Home / End 由
// SegmentedBase 提供。
//
// ToggleGroupSolid 把 ToggleGroup 切成实底按钮组（antd Radio.Group
// buttonStyle="solid"）：选中项主色实底 + 反色文字，悬停 / 按下取
// colorPrimaryHover / colorPrimaryActive；不传时是默认 outline（白底 + 主色
// 描边 + 主色文字）。只对 ToggleGroup 生效，其它控件忽略。
func ToggleGroupSolid() ControlOption {
	return func(c *controlConfig) { c.variant = VariantSolid }
}

func ToggleGroup(selected *ui.Signal[int], labels []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	size := cfg.controlSize()
	fontSize := toggleFontSize(t, size)
	itemRadius := internal.ControlRadius(t, size)
	solid := cfg.variant == VariantSolid
	// 自绘 antd Radio.Button：MyGo 原生 ToggleGroup 的槽为浅灰承托容器、
	// 按下为灰底且随父容器撑满宽度，与 antd 的连体按钮组不一致。
	parts := ui.SegmentedBase(selected)
	group := parts.Group
	group.Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Gap(0), s.Radius(itemRadius), s.Align(s.Center))
	if cfg.label != "" {
		group.Label(cfg.label)
	}
	var waves []*clickWave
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
						if solid {
							return s.Palette.AccentText
						}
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
				if solid {
					// 实底按钮组：选中项背景用主色；hover / pressed 在下方 When 覆盖。
					style = append(style, s.When(picked, s.Background(s.Palette.Accent)))
				}
				// antd Radio.Button：未选中 hover 只把文字变主色；选中 hover 的
				// 文字 / 描边（及左侧接缝的 1px 阴影）取 colorPrimaryHover，按下取
				// colorPrimaryActive；solid 选中项的背景同步变色、文字保持反色。
				// When 排在基础状态之后，选中项以 When 里的 Hover / Pressed 为准。
				hoverFg := HoverColor(t, t.Accent)
				activeFg := ActiveColor(t, t.Accent)
				style = append(style,
					s.Hover(s.TextColor(s.Palette.Accent)),
					s.Pressed(s.TextColor(s.Palette.Accent)),
				)
				if solid {
					style = append(style, s.When(picked, s.Of(
						s.Hover(s.Background(hoverFg), s.BorderColor(hoverFg), s.TextColor(s.Palette.AccentText)),
						s.Pressed(s.Background(activeFg), s.BorderColor(activeFg), s.TextColor(s.Palette.AccentText)),
					)))
				} else {
					style = append(style, s.When(picked, s.Of(
						s.Hover(s.TextColor(hoverFg), s.BorderColor(hoverFg)),
						s.Pressed(s.TextColor(activeFg), s.BorderColor(activeFg)),
					)))
				}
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
			if !cfg.disabled {
				hover := ui.NewSignal(false)
				wave := attachClickWave(it, clickWaveConfig{
					radii: func(ui.Rect) [4]float32 {
						switch {
						case i == 0 && last:
							return [4]float32{itemRadius, itemRadius, itemRadius, itemRadius}
						case i == 0:
							return [4]float32{itemRadius, 0, 0, itemRadius}
						case last:
							return [4]float32{0, itemRadius, itemRadius, 0}
						}
						return [4]float32{}
					},
					color: func() s.Color {
						// 被点的项随后就是选中项（或本来就是当前项）；antd 在
						// click 后的 rAF 读 :hover 样式，outline 的描边与
						// solid 的底色此时同为 colorPrimaryHover。
						if hover.Peek() {
							return HoverColor(t, t.Accent)
						}
						return t.Accent
					},
					fallback: t.Accent,
				})
				waves = append(waves, wave)
				it.OnHover(func(in bool) { hover.Set(in) })
				// Radio.Button 点击的是整颗按钮；OnPointer 在 release 且仍
				// 在本项内时补鼠标反馈（含重复点当前项，Radio 原生也会
				// 发 click）。改选新值的键盘路径由 group.OnChange 触发。
				wave.watchPointer()
			}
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
	if !cfg.disabled && len(waves) > 0 {
		group.OnChange(func() {
			idx := selected.Peek()
			if idx >= 0 && idx < len(waves) {
				waves[idx].start()
			}
		})
	}
	if cfg.onChg != nil {
		group.OnChange(cfg.onChg)
	}
	return group
}
