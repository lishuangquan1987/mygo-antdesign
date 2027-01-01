package ant

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Segmented 分段控制器（antd Segmented）。selected 为选中下标。与原生
// ui.Segmented(c, &sel, labels...) 的映射：变参标签收敛为 []string，位置参数顺序不变：
//
//	ant.Segmented(c, &tab, []string{"全部", "进行中", "已完成"}, ant.OnChange(app.filter))
//
// 整组是单一 Tab 停留点，Right/Left 循环、Home/End 跳端点、焦点跟随选中项；
// 无障碍角色为 radiogroup/radio，Space/Enter 可激活当前焦点项。OnChange
// 仅在真正换值时触发（重复点击当前项不触发）；*selected 越界保持原值
// （无选中项），不静默改写调用方状态。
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
	itemMotion := internal.MotionSegmentedItem()
	thumbMotion := internal.MotionSegmentedThumb()
	itemRadius := t.Radius * 0.67
	// 用 v0.11.1 的 SegmentedBase 提供 role=RadioGroup、多项共用一个 Tab
	// 停留点、方向键 / Home / End roving 与只在真正换值时的 Changed；
	// 外观仍按 antd（灰轨道、白 thumb），由本控件自绘。
	origSelected := *selected
	parts := ui.SegmentedBase(c, selected, len(labels))
	// v0.11.1 SegmentedBase 会夹取越界 *selected，但 v2 main 和旧 v1
	// Segmented 都不夹。恢复原值保持「无效下标 → 无选中项」且不改写调用方。
	if len(labels) > 0 && (origSelected < 0 || origSelected >= len(labels)) {
		*selected = origSelected
	}
	group := parts.Track.
		Shrink(0).
		AlignSelf(ui.Start). // antd Segmented 默认行内宽度（block 属性才撑满）
		Padding(t.Space(0.5)).
		Radius(internal.ControlRadius(t, size)). // antd 容器圆角 = borderRadius（6；large 为 8）
		Background(internal.LayoutBg(t)).
		AlignItems(ui.Center)
	if cfg.disabled {
		// 构建子项前禁用整组，使 radio 子项也得到 Disabled；同时关闭 MyGo
		// 的 50% 自动淡出：禁用态配色已显式按 antd 绘制。
		group.Disabled(true).DimDisabled(false)
	}
	var items []ui.Element
	texts := make([]ui.Element, len(labels))
	prevSelected := ui.Local(group, "ant.segmented.selected", func() int { return *selected })
	prevGeom := ui.Local(group, "ant.segmented.geometry", func() string { return "" })
	group.Children(func() {
		for i, lb := range labels {
			// SegmentedBase 的 Segment 已初始化 widget，构造后不能再 .Key；
			// 在构造前用同一构建上下文给 key，coreRadioBase 会消费它。
			c.Key("ant.segmented.item." + fmt.Sprint(i))
			it := parts.Segment(i).
				Height(h-t.Space(1)).
				Padding(0, padX).
				Radius(itemRadius).
				Center()
			items = append(items, it)
			it.Children(func() { texts[i] = ui.Text(c, lb).FontSize(font) })
		}
	})
	// antd Segmented 的 thumb 只在选中值变化时移动（transform / width 300ms
	// motionEaseInOut）；同一选中下 Size / 密度 / labels 宽度等布局变化应即时
	// 重排到新 bounds。keyed item 在第 2 帧起能读到上一帧布局；本帧先记下
	// 影响尺寸的输入（字号 / 行高 / 内边距 / 字体 / labels），变化时请求下一
	// 帧来拿新 bounds，否则窗口静止时 thumb 会停用旧几何。选中未变而目标
	// 变化就在下一帧 Jump，不让布局变化误播 300ms 手势。
	geomSig := fmt.Sprintf("%d|%.3f|%.3f|%.3f|%.3f|%q|%s|%.3f",
		int(size), h, font, padX, itemRadius, labels, t.Font, t.Spacing)
	if old := *prevGeom; old != "" && old != geomSig {
		c.AnimationFrame()
	}
	*prevGeom = geomSig
	thumbReady := false
	var thumbX, thumbW, thumbY, thumbH float32
	if idx := *selected; idx >= 0 && idx < len(items) {
		b := items[idx].Bounds()
		gb := group.Bounds()
		if b.W > 0 && b.H > 0 && gb.W > 0 {
			tx, tw := b.X-gb.X, b.W
			prevTX := ui.Local(group, "ant.segmented.thumb.targetX", func() float32 { return -1 })
			prevTW := ui.Local(group, "ant.segmented.thumb.targetW", func() float32 { return -1 })
			switch {
			case *prevSelected != idx:
				// 选中变化：同一个 group 的 AnimateTo 通道从当前几何补间到新目标。
				// 真实启动首帧没有 bounds，因此上一帧的 fallback thumb 还
				// 没建立通道；第一次交互若在首帧后立刻改选中，先用上一帧
				// 被选中项的几何 Jump 建立起点，再从该点补向新目标，不能
				// 让首次 AnimateTo 直接返回新目标（会瞬移）。
				if *prevTX < 0 {
					if pidx := *prevSelected; pidx >= 0 && pidx < len(items) {
						if pb := items[pidx].Bounds(); pb.W > 0 && gb.W > 0 {
							group.Jump("ant.segmented.thumb.x", pb.X-gb.X)
							group.Jump("ant.segmented.thumb.w", pb.W)
						}
					}
				}
				thumbX = group.AnimateTo("ant.segmented.thumb.x", tx, thumbMotion)
				thumbW = group.AnimateTo("ant.segmented.thumb.w", tw, thumbMotion)
			case *prevTX != tx || *prevTW != tw:
				// 仅布局变化：即时落到新几何（首次有 bounds 时也走这里）。
				group.Jump("ant.segmented.thumb.x", tx)
				group.Jump("ant.segmented.thumb.w", tw)
				thumbX, thumbW = tx, tw
			default:
				thumbX = group.AnimateTo("ant.segmented.thumb.x", tx, thumbMotion)
				thumbW = group.AnimateTo("ant.segmented.thumb.w", tw, thumbMotion)
			}
			*prevTX, *prevTW = tx, tw
			thumbY, thumbH = b.Y-gb.Y, b.H
			thumbReady = true
		}
	}
	*prevSelected = *selected
	drawThumbFallback := func(it ui.Element) {
		// 首帧尚无上一帧 bounds 时用 item.Draw 回退（不再写 item
		// Background，使颜色 Transition 的首帧目标保持透明，下一帧
		// thumb 接管不会触发白底淡出）。绘制结果与旧选中底一致。
		it.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Shadow(r, itemRadius, 0, t.Space(0.5), t.Space(2), -t.Space(0.5), t.Text.Alpha(0.05))
			p.Fill(r, internal.BgElevated(t), itemRadius) // antd itemSelectedBg = colorBgElevated，无描边
		})
	}
	for i, it := range items {
		// antd `.ant-segmented-item` 的 color 与 ::after 的 opacity /
		// background-color 均为 200ms CSS ease。颜色 Transition 从首帧起
		// 无条件注册；v0.11.1 的 Colors 不补间文字，所以文字色用
		// AnimateColor 走同一曲线（未选中默认 TextMuted=0.65，hover /
		// pressed / 选中为 Text=0.88）。disabled 仍保留该 transition，
		// 运行中切 Disabled 时文字色也按 antd 从当前色补间到 TextDisabled。
		it.Transition(ui.ElementTransition{
			Duration: itemMotion.Duration,
			Ease:     itemMotion.Ease,
			Colors:   true,
		})
		// antd `.ant-segmented-item { cursor: pointer }` 是基础规则，
		// 禁用 item 再由 item-disabled 规则覆盖为 not-allowed。
		it.Cursor(ui.CursorPointer)
		if cfg.disabled {
			// antd 禁用只有文字统一 colorTextDisabled；选中 thumb（白底
			// + 轻阴影）仍由上方统一层绘制，item 本身透明（不能铺
			// LayoutBg，否则盖住 thumb）。v2 Segmented 同口径。
			it.Cursor(ui.CursorNotAllowed)
			texts[i].TextColor(it.AnimateColor("ant.segmented.item.fg", internal.TextDisabled(t), itemMotion))
			it.Background(ui.Transparent)
			if *selected == i && !thumbReady {
				drawThumbFallback(it)
			}
			continue
		}
		fg := t.TextMuted
		if *selected == i || it.Hovered() || it.Pressed() {
			fg = t.Text
		}
		texts[i].TextColor(it.AnimateColor("ant.segmented.item.fg", fg, itemMotion))
		if *selected != i {
			bg := ui.Transparent
			if it.Hovered() {
				bg = internal.FillSecondary(t)
			}
			if it.Pressed() {
				bg = internal.Fill(t)
			}
			it.Background(bg)
			continue
		}
		if !thumbReady {
			drawThumbFallback(it)
		}
	}
	if thumbReady {
		group.Draw(func(p *ui.Painter, r ui.Rect) {
			if thumbW <= 0 {
				return
			}
			tr := ui.Rect{X: r.X + thumbX, Y: r.Y + thumbY, W: thumbW, H: thumbH}
			p.Shadow(tr, itemRadius, 0, t.Space(0.5), t.Space(2), -t.Space(0.5), t.Text.Alpha(0.05))
			p.Fill(tr, internal.BgElevated(t), itemRadius)
		})
	}
	if cfg.label != "" {
		group.Label(cfg.label)
	}
	applyControl(group, cfg)
	if cfg.disabled {
		// 构建期已关闭自动淡出，这里保留原有末尾调用（幂等）。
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
	radioMotion := internal.MotionRadioButton()
	// 自绘 antd 外观（MyGo 原生 Toggle 按下为 SurfacePressed 灰底，
	// 与 antd 的主色高亮不一致），用 ToggleBase 保留点击/键盘语义。
	var el ui.Element
	host := ui.Row(c).AlignItems(ui.Center)
	host.Children(func() {
		el = ui.ToggleBase(c, on).Height(internal.ControlHeight(t, cfg.controlSize())).
			Padding(0, t.Space(3)).
			Radius(t.Radius).
			Center()
		el.Cursor(choiceCursor(cfg))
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
		} else {
			// Toggle 是 antd Radio.Button 的 solid 选中态（v2 同口径）：
			// 选中时主色实底 + 反白字，hover → colorPrimaryHover、按下 →
			// colorPrimaryActive；未选中 hover / pressed 只改文字主色，
			// 描边保持 colorBorder（原实现 hover 误改描边）。
			bg, border, fg := t.Surface, t.Border, t.Text
			if *on {
				bg = t.Accent
				if el.Hovered() {
					bg = HoverColor(t, t.Accent)
				}
				if el.Pressed() {
					bg = ActiveColor(t, t.Accent)
				}
				border, fg = bg, t.AccentText
			} else if el.Hovered() || el.Pressed() {
				fg = t.Accent
			}
			// antd Radio.Button wrapper 的 transition-property 只有 color /
			// background-color / box-shadow（不含 border-color）：用
			// AnimateColor 分别补背景下和文字，描边按目标色立即取色。
			bg = el.AnimateColor("ant.toggle.bg", bg, radioMotion)
			fg = el.AnimateColor("ant.toggle.fg", fg, radioMotion)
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

// ToggleGroupSolid 把 ToggleGroup 切到 antd Radio.Group 的
// buttonStyle="solid"：选中项主色实底 + 反色文字，悬停 / 按下取
// colorPrimaryHover / colorPrimaryActive。只对 ToggleGroup 生效，其它控件
// 忽略；不传时 ToggleGroup 保持默认 outline 外观。
func ToggleGroupSolid() ControlOption {
	return func(c *controlConfig) { c.toggleGroupSolid = true }
}

// ToggleGroup 连体状态按钮组（antd Radio.Button 组）：外侧圆角、内侧 1px
// 分隔。默认 outline（选中项主色描边 + 主色文字）；传 ToggleGroupSolid()
// 切到 antd Radio.Group 的 buttonStyle="solid"（选中项主色实底 + 反色文字，
// hover / 按下取 colorPrimaryHover / colorPrimaryActive）。*selected 为选中下标。
//
// 注意：与 MyGo 原生 ui.ToggleGroup（无选中态的开关按钮闭包组）同名不同义——
// 本控件是 antd Radio.Button 单选语义，*selected 指向选中项下标。
//
//	ant.ToggleGroup(c, &app.align, []string{"左", "中", "右"}, ant.OnChange(app.save))
//	ant.ToggleGroup(c, &app.align, []string{"左", "中", "右"}, ant.ToggleGroupSolid())
//
// 整组是单一 Tab 停留点，Right/Left 循环、Home/End 跳端点，焦点跟随选中项；
// 无障碍角色为 radiogroup/radio。OnChange 仅在真正换项时触发（重复点击当前
// 项不触发）；*selected 越界保持原值（无选中项），不静默改写调用方状态。
//
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效；其余共享选项不生效
// （ToggleGroupSolid 是 ToggleGroup 专属的外观选项）。
func ToggleGroup(c *ui.Context, selected *int, labels []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	radioMotion := internal.MotionRadioButton()
	hoverFg, activeFg := HoverColor(t, t.Accent), ActiveColor(t, t.Accent)
	solid := cfg.toggleGroupSolid
	// 自绘 antd Radio.Button：用 MyGo 的 SegmentedBase 提供 role=RadioGroup、
	// 单一 Tab 停留、方向键 / Home / End roving 以及只在真正换值时的
	// Changed(); 外观默认按 antd outline（ToggleGroupSolid 时 solid，不是
	// 原生灰槽）。
	origSelected := *selected
	parts := ui.SegmentedBase(c, selected, len(labels))
	// v0.11.1 SegmentedBase 会把越界 *selected 夹到 [0,n-1]；v2 不夹，旧
	// v1 ToggleGroup 也不夹。为免冻结 API 静默改写调用方状态，越界时恢复
	// 原值，保持「无选中项」（不触发 OnChange）。
	if len(labels) > 0 && (origSelected < 0 || origSelected >= len(labels)) {
		*selected = origSelected
	}
	group := parts.Track.Shrink(0).AlignSelf(ui.Start).Gap(0).Radius(t.Radius).AlignItems(ui.Center)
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
			it := parts.Segment(i).
				Height(internal.ControlHeight(t, cfg.controlSize())).
				Padding(0, t.Space(4)).
				Center()
			it.Cursor(choiceCursor(cfg))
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
			} else {
				// antd Radio.Button outline：未选中底色 colorBgContainer、描边
				// colorBorder、字 colorText，hover / pressed 只把字变主色；
				// 选中项描边+字为主色，hover → colorPrimaryHover、按下 →
				// colorPrimaryActive（::before 接缝也同步取色）。
				// solid 时选中项底色变主色、文字用反色 AccentText，hover /
				// 按下底色及描边同步取 hoverFg / activeFg；未选中态同 outline。
				bg, border, fg := t.Surface, t.Border, t.Text
				if picked {
					border, fg = t.Accent, t.Accent
					if solid {
						bg, fg = t.Accent, t.AccentText
					}
					if it.Hovered() {
						if solid {
							bg, border = hoverFg, hoverFg
						} else {
							border, fg = hoverFg, hoverFg
						}
					}
					if it.Pressed() {
						if solid {
							bg, border = activeFg, activeFg
						} else {
							border, fg = activeFg, activeFg
						}
					}
				} else if it.Hovered() || it.Pressed() {
					fg = t.Accent
				}
				// wrapper transition 的 transition-property 不含 border-color；
				// outline 组只有文字（color）走 200ms，描边取目标色立即更新。
				// solid 选中项还要补间 background-color（Toggle 同款
				// ant.toggle.bg 语义），border 仍立即切到目标色。
				fg = it.AnimateColor("ant.togglegroup.fg", fg, radioMotion)
				if solid {
					bg = it.AnimateColor("ant.togglegroup.bg", bg, radioMotion)
				}
				it.Background(bg).Border(1, border)
				it.Children(func() {
					ui.Text(c, lb).TextColor(fg).FontSize(t.FontSize).SingleLine()
				})
			}
			// 连体按钮（antd Radio.Button）：首项四边描边，其余项不画左边框——
			// 前一项的右边框就是接缝分隔线，组内无间隙（Gap(0)），接缝始终 1px；
			// 选中项在左接缝画 1px 主色阴影盖住前一项的灰边，四边等宽无双线。
			if i > 0 {
				it.BorderWidth(1, 1, 1, 0)
			}
			if picked && i > 0 && !cfg.disabled {
				seam := t.Accent
				if it.Hovered() {
					seam = hoverFg
				}
				if it.Pressed() {
					seam = activeFg
				}
				it.Shadow(-1, 0, 0, 0, seam)
			}
		}
	})
	applyControl(group, cfg)
	return group
}
