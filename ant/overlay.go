package ant

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// ---------- Tooltip ----------

// TooltipOption 定制 Tooltip。
type TooltipOption func(*tooltipConfig)

type tooltipConfig struct {
	maxWidth float32
	color    *style.Color
}

// TooltipMaxWidthDIP 气泡最大宽度（裸 DIP，默认 250，同 antd Tooltip 的
// tooltipMaxWidth）；超出时文字换行。传 <= 0 表示不限制宽度。
// 气泡宽度没有 SizeKind 档位，因此直接以 DIP 给值并以 DIP 后缀标明单位。
func TooltipMaxWidthDIP(dip float32) TooltipOption {
	return func(c *tooltipConfig) { c.maxWidth = dip }
}

// TooltipColor 自定义气泡底色（antd color 预设，如深蓝、红色）；文字自动
// 使用主题反差色。
func TooltipColor(col style.Color) TooltipOption {
	return func(c *tooltipConfig) { c.color = &col }
}

// Tooltip 文字提示（antd Tooltip）：悬停或键盘聚焦锚点时显示反色小气泡。
// 复用 MyGo 的 TooltipBase（键盘聚焦立即显示、Esc 关闭），默认最大宽度 250
// 并换行。外观按 antd 的「反色底 + 反色文字」绘制：
//
//	ant.Tooltip("删除后不可恢复", func() {
//	    ant.Button("删除", ant.Danger())
//	})
func Tooltip(text string, anchor func(), opts ...TooltipOption) ui.Element {
	c := ui.Current()
	cfg := &tooltipConfig{maxWidth: 250}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	var anchorEl ui.Element
	host.Children(func() {
		anchorEl = ui.Row()
		anchorEl.Children(anchor)
	})
	// 反色小气泡：主体 + 朝向锚点的小三角箭头。默认 maxWidth=250 由
	// antd tooltipMaxWidth 复刻；超长文案在宽度内换行。
	bg := internal.InverseFill(t)
	fg := internal.InverseText(t)
	if cfg.color != nil {
		bg = *cfg.color
		// 自定义底色可能是浅色（如主色浅色阶），此时反色文字会看不清：
		// 按底色亮度切到正文色，保证对比度。
		if internal.Luma(bg) > 0.6 {
			fg = style.Palette.Text
		}
	}
	ui.TooltipBase(anchorEl, text, func(tip ui.Element) {
		// 1.0 提示文本同时用作锚点的无障碍名称（TooltipBase 的第二个参数）。
		// antd Tooltip：内边距 6px 8px、圆角 6。
		attrs := []style.Attr{
			style.Padding(t.Space(1.5), t.Space(2)),
			style.Radius(t.Radius),
			style.Background(bg),
			// antd Tooltip：zoom-big-fast 100ms scale(0.8)→1 + 淡入；入场
			// EaseOutCirc、退场 EaseInOutCirc（style/motion/zoom.js）。
			ui.Animate(&ui.Transition{Animation: internal.MotionZoomFastIn(), ExitEase: internal.EaseInOutCirc, Pose: true, Opacity: true}),
			style.Enter(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
			style.Exit(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
		}
		if cfg.maxWidth > 0 {
			attrs = append(attrs, style.MaxWidth(cfg.maxWidth))
		}
		tip.Style(attrs...)
		// 箭头用 DrawOver 画在气泡外侧（锚点与气泡间 6 DIP 的间隙里），不占用
		// 文本布局宽度；实际方向取该浮层布局后的 AttachedPlacement（空间不足
		// 时 MyGo 会把气泡翻到另一侧），水平方向跟随锚点中心并夹在气泡边缘内。
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			ab := anchorEl.Bounds()
			side := tip.AttachedPlacement().Side
			if side == 0 {
				if r.Y >= ab.Y+ab.H {
					side = ui.SideBottom
				} else {
					side = ui.SideTop
				}
			}
			const half, arrow = float32(6), float32(5)
			drawTri := func(ax, ay, bx, by, cx, cy float32) {
				var tri ui.Path
				tri.MoveTo(ax, ay).LineTo(bx, by).LineTo(cx, cy).Close()
				p.FillPath(&tri, bg)
			}
			switch side {
			case ui.SideBottom: // 气泡在锚点下方，箭头在顶边向上
				x := clampF(ab.X+ab.W/2, r.X+half+2, r.X+r.W-half-2)
				drawTri(x-half, r.Y+1, x+half, r.Y+1, x, r.Y-arrow)
			case ui.SideTop: // 气泡在锚点上方，箭头在底边向下
				x := clampF(ab.X+ab.W/2, r.X+half+2, r.X+r.W-half-2)
				drawTri(x-half, r.Y+r.H-1, x+half, r.Y+r.H-1, x, r.Y+r.H+arrow)
			case ui.SideLeft: // 气泡在锚点左侧，箭头在右边向右
				y := clampF(ab.Y+ab.H/2, r.Y+half+2, r.Y+r.H-half-2)
				drawTri(r.X+r.W-1, y-half, r.X+r.W-1, y+half, r.X+r.W+arrow, y)
			case ui.SideRight: // 气泡在锚点右侧，箭头在左边向左
				y := clampF(ab.Y+ab.H/2, r.Y+half+2, r.Y+r.H-half-2)
				drawTri(r.X+1, y-half, r.X+1, y+half, r.X-arrow, y)
			}
		})
		tip.Children(func() {
			ui.Text(text).Style(style.TextColor(fg), style.FontSize(t.FontSize))
		})
	})
	return host
}

// clampF 把 v 夹到 [lo, hi]；lo > hi（气泡比箭头还窄）时返回中点。
func clampF(v, lo, hi float32) float32 {
	if lo > hi {
		return (lo + hi) / 2
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ---------- Popconfirm ----------

// PopconfirmOption 定制 Popconfirm。
type PopconfirmOption func(*popconfirmConfig)

type popconfirmConfig struct {
	message        string
	onConfirm      func()
	onTrigger      func()
	onTriggerClick bool
	danger         bool
	title          string
	okText         string
	cancelText     string
}

// PopconfirmOnConfirm 确认回调（antd onConfirm）。
func PopconfirmOnConfirm(fn func()) PopconfirmOption {
	return func(c *popconfirmConfig) { c.onConfirm = fn }
}

// PopconfirmOnTriggerClick 显式启用 Popconfirm 对 trigger.OnClick 的独占，并在
// 气泡开合状态切换之后调用 fn（可为 nil）。该模式让鼠标、Enter/Space 与辅助技术
// AccessPress 共用 OnClick 路径，但会替换 trigger 闭包内已有的 OnClick；仅适用于
// 没有自带点击处理的触发器，不要用于 Switch / Checkbox / Link 等自带行为的控件。
func PopconfirmOnTriggerClick(fn func()) PopconfirmOption {
	return func(c *popconfirmConfig) {
		c.onTrigger = fn
		c.onTriggerClick = true
	}
}

// PopconfirmDanger 确认按钮用危险色（antd okButtonProps danger 的等价物）。
// 默认确认按钮是主色（antd okType 默认 primary，非 danger）。
func PopconfirmDanger() PopconfirmOption {
	return func(c *popconfirmConfig) { c.danger = true }
}

// PopconfirmTitle 气泡内的标题（antd title）。
func PopconfirmTitle(s string) PopconfirmOption {
	return func(c *popconfirmConfig) { c.title = s }
}

// PopconfirmOkText 确认按钮文字（默认「确定」）。
func PopconfirmOkText(s string) PopconfirmOption {
	return func(c *popconfirmConfig) { c.okText = s }
}

// PopconfirmCancelText 取消按钮文字（默认「取消」）。
func PopconfirmCancelText(s string) PopconfirmOption {
	return func(c *popconfirmConfig) { c.cancelText = s }
}

// Popconfirm 气泡确认（antd Popconfirm）：点击触发器弹出确认气泡，
// 确认后执行 PopconfirmOnConfirm。message 为必填正文（antd description），
// 位置参数顺序与 Tooltip(text, anchor) 一致；确认按钮默认主色，
// PopconfirmDanger 显式开红色。trigger 必须返回触发器元素本身。
//
// 默认保留 trigger 自身的 OnClick：Popconfirm 通过指针释放与 Enter/Space 开合，
// 所以 Button、Switch、Checkbox、Link 等控件原有的点击行为照常执行。默认路径
// 不接管 OnClick；触发器已有自己的 OnClick 时，辅助技术的 AccessPress 只会执行
// 那个回调，不会开合气泡。
//
// 只有显式传入 PopconfirmOnTriggerClick 才改走 trigger.OnClick 这条统一激活路径；
// 此模式会替换 trigger 闭包内已有的 OnClick，仅适用于无自带点击处理的触发器。
// 点击触发器时要执行的非破坏性附带逻辑，在该模式下也改由该选项的 fn 提供：
//
//	ant.Popconfirm("确定删除这一项？", func() ui.Element {
//	    return ant.Button("删除")
//	}, ant.PopconfirmOnConfirm(app.remove))
//
// 气泡的开关由内部 *ui.Signal[bool] 持有：点击触发器开合，点击外部或按 Esc
// 由 MyGo 1.0 的 PopoverBase 关闭。
//
// 重要：真实动作只放 PopconfirmOnConfirm，由气泡确认后调用。默认路径会同时
// 执行 trigger 自己的 OnClick（如直接删除），因此不要在那里挂真实动作；opt-in
// 路径则会把该 OnClick 整个替换，不能在 Switch / Checkbox / Link 上使用。
func Popconfirm(message string, trigger func() ui.Element,
	opts ...PopconfirmOption) ui.Element {
	c := ui.Current()
	cfg := &popconfirmConfig{message: message, okText: loc().Ok, cancelText: loc().Cancel}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	open := ui.NewSignal(false)
	var anchor, trig ui.Element
	host.Children(func() {
		anchor = ui.Row()
		anchor.Children(func() { trig = trigger() })
	})
	if cfg.onTriggerClick {
		// 显式 opt-in：MyGo 的 OnClick 单槽同时承担鼠标、键盘与 AccessPress。
		// 这会取代 trigger 内已有的点击处理，调用方改用 onTrigger 提供附带逻辑。
		trig.OnClick(func() {
			open.Set(!open.Peek())
			if cfg.onTrigger != nil {
				cfg.onTrigger()
			}
		})
		// OnClick 路径本身没有旧 OnKey 路径的 repeat 过滤；按住 Enter 会反复
		// 激活并来回开合气泡。重复键在到达默认激活前消费掉，首次按键不受影响。
		trig.OnKey(func(k ui.KeyEvent) bool {
			return k.Repeat && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace)
		})
	} else {
		// 默认路径不覆盖 OnClick，保留 Switch / Checkbox / Link / 带 OnClick 的
		// Button 等控件自己的点击行为。
		pressed := false
		trig.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				pressed = true
			case ui.PointerRelease:
				if pressed {
					pressed = false
					if trig.Bounds().Contains(ev.Window) {
						open.Set(!open.Peek())
					}
				}
			case ui.PointerCancel:
				pressed = false
			}
		})
		trig.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods == 0 && !k.Repeat && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
				open.Set(!open.Peek())
			}
			return false
		})
	}

	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column().Style(style.MinWidth(t.Space(44)), style.Padding(t.Space(3)))
		box.Children(func() {
			// antd 6.7.2 Popconfirm：message 行 = 警告图标（ExclamationCircleFilled，
			// 14px、colorWarning、与文字间距 8px）+ [title 600 / description 正文色]；
			// description 与 title 间距 marginXXS 4px；message 行下留 marginXS 8px 再放按钮。
			msgRow := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Start), style.MarginBottom(t.Space(2)))
			msgRow.Children(func() {
				iconBox := ui.Box().Style(style.Width(t.Space(3.5)), style.Height(t.Space(3.5)), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
				iconBox.Children(func() {
					alertGlyph(StatusWarning, alertColor(t, StatusWarning), t.Space(3.5))
				})
				textCol := ui.Column().Style(style.Grow(1), style.Gap(t.Space(1)))
				textCol.Children(func() {
					if cfg.title != "" {
						weight := 600
						if cfg.message == "" {
							weight = 400 // antd：title 是唯一子节点时字重 400
						}
						ui.Text(cfg.title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.FontWeight(weight))
					}
					// antd 6.7.2 Popconfirm 的 description 是 colorText（不是 0.45 灰）。
					ui.Text(cfg.message).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
				})
			})
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Justify(style.End))
			row.Children(func() {
				Button(cfg.cancelText, Size(Small), OnClick(func() {
					open.Set(false)
				}))
				// antd okType 默认 primary；danger 由 PopconfirmDanger 显式开启。
				okClick := func() {
					open.Set(false)
					if cfg.onConfirm != nil {
						cfg.onConfirm()
					}
				}
				if cfg.danger {
					Button(cfg.okText, Primary(), Danger(), Size(Small), OnClick(okClick))
				} else {
					Button(cfg.okText, Primary(), Size(Small), OnClick(okClick))
				}
			})
		})
	})
	return host
}

// PopoverOption 定制 Popover。
type PopoverOption func(*popoverConfig)

type popoverConfig struct{ title string }

// PopoverTitle 气泡标题（antd Popover 的 title）：600 字重，标题与内容之间以 1px
// 分隔线断开；不传时只有内容（与 antd 省略 title 时一致）：
//
//	open := ui.NewSignal(false)
//	ant.Popover(func() {
//	    ant.Button("详情", ant.OnClick(func() { open.Set(!open.Peek()) }))
//	}, open, func() {
//	    ant.Paragraph("内容")
//	}, ant.PopoverTitle("标题"))
func PopoverTitle(s string) PopoverOption {
	return func(c *popoverConfig) { c.title = s }
}

// Popover 通用气泡卡片（antd Popover）：完全由 open 信号控制的锚定浮层（本控件
// 不处理点击，点击开合请在 anchor 闭包里自己置位），内容与触发器都可由调用方
// 构建。open 由调用方用 ui.NewSignal 创建并持有：
//
//	detailOpen := ui.NewSignal(false)
//	ant.Popover(func() {
//	    ant.Button("详情", ant.OnClick(func() { detailOpen.Set(!detailOpen.Peek()) }))
//	}, detailOpen, func() {
//	    ant.Paragraph("气泡内容")
//	}, ant.PopoverTitle("标题"))
//
// 1.0 的 ui.PopoverBase 直接接收锚点元素与开关信号，弹出的面板由 MyGo 管理
// 生命周期；点击面板外部或按 Esc 会把 open 置 false。
func Popover(anchor func(), open *ui.Signal[bool], body func(), opts ...PopoverOption) ui.Element {
	c := ui.Current()
	cfg := &popoverConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	host := ui.Row()
	var anchorEl ui.Element
	host.Children(func() {
		anchorEl = ui.Row()
		anchorEl.Children(anchor)
	})
	ui.PopoverBase(anchorEl, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column().Style(style.MinWidth(t.Space(44)), style.Gap(t.Space(2)), style.Padding(t.Space(3)))
		box.Children(func() {
			if cfg.title != "" {
				// antd 6.7.2 Popover（非 wireframe）：标题下无分割线、无额外 padding，
				// 只有 titleMarginBottom 8px——由外层 Column 的 Gap(8) 承担。
				head := ui.Row().Style(style.Width(style.Fill))
				head.Children(func() {
					ui.Text(cfg.title).Style(style.TextColor(style.Palette.Text), style.FontWeight(600), style.FontSize(t.FontSize), style.SingleLine(true))
				})
			}
			body()
		})
	})
	return host
}

// ContextMenuItem 右键菜单项。
type ContextMenuItem struct {
	// ID 选择回调的标识（留空用 Label）。
	ID string
	// Label 显示文字。
	Label string
	// Danger 危险项（红色文字，如删除）。
	Danger bool
}

// ContextMenuOption 定制 ContextMenu。
type ContextMenuOption func(*contextMenuConfig)

type contextMenuConfig struct{ onSelect func(id string) }

// ContextMenuOnSelect 选择菜单项后的回调，参数为 ContextMenuItem.ID（留空时
// 为 Label）。
func ContextMenuOnSelect(fn func(id string)) ContextMenuOption {
	return func(c *contextMenuConfig) { c.onSelect = fn }
}

// ContextMenu 右键菜单（antd Dropdown trigger="contextMenu"）：在目标元素上
// 右键或按菜单键弹出，选择后经 ContextMenuOnSelect 回调：
//
//	ant.ContextMenu(func() {
//	    ant.Paragraph("右键这一行")
//	}, []ant.ContextMenuItem{
//	    {ID: "rename", Label: "重命名"},
//	    {ID: "delete", Label: "删除", Danger: true},
//	}, ant.ContextMenuOnSelect(app.handleMenu))
func ContextMenu(target func(),
	items []ContextMenuItem, opts ...ContextMenuOption) ui.Element {
	c := ui.Current()
	cfg := &contextMenuConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	// 宿主与目标行都撑满宽度：右键菜单的目标通常是一整行（列表行、卡片），
	// 不撑满时子元素的 FillWidth 失效、可右键区域缩成内容宽。
	host := ui.Row().Style(style.Width(style.Fill))
	var targetEl ui.Element
	host.Children(func() {
		targetEl = ui.Row().Style(style.Width(style.Fill))
		targetEl.Children(target)
	})
	open := ui.NewSignal(false)
	m := ui.ContextMenuBase(targetEl, open)
	m.Popup(func(panel ui.Element) {
		// antd 6.7.2 Dropdown 菜单：内边距 4、圆角 borderRadiusLG(8)、
		// boxShadowSecondary，无描边（此前 1px border + radius 6 且无投影）。
		panel.Style(
			style.Padding(t.Space(1)),
			style.Radius(internal.ControlRadius(t, Large)),
			style.Background(style.Palette.Surface),
			style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t)}),
		)
		for _, it := range items {
			fg := style.Palette.Text
			if it.Danger {
				fg = style.Palette.Danger
			}
			// antd 菜单项：padding 5×12、字号 14、lineHeight 22 → 32 高，圆角
			// borderRadiusSM(4)，悬停 controlItemBgHover=colorFillTertiary(0.04)
			//（危险项同样浅底、文字保持 colorError）。
			item := m.Item().Style(
				style.Padding(t.Space(1.25), t.Space(3)),
				style.Radius(internal.ControlRadius(t, Small)),
				style.Hover(style.Background(internal.FillTertiary(t))),
			)
			item.Children(func() {
				ui.Text(it.Label).Style(
					style.TextColor(fg),
					style.FontSize(t.FontSize),
					style.FixedLineHeight(t.Space(5.5)), // antd lineHeight 22 → 条目 32 高
					style.SingleLine(true),
				)
			})
			// MenuParts.Item 被选中时会先关闭弹层再运行 OnClick（MyGo 1.0 行为）。
			item.OnClick(func() {
				if cfg.onSelect != nil {
					id := it.ID
					if id == "" {
						id = it.Label
					}
					cfg.onSelect(id)
				}
			})
		}
	})
	return host
}
