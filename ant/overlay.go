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

// TooltipMaxWidthDIP 气泡最大宽度（裸 DIP）；超出时文字换行（默认单行）。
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
// 复用 MyGo 的 TooltipBase（0.6s 延迟、键盘聚焦立即显示、Esc 关闭），
// 外观按 antd 的「反色底 + 反色文字」绘制：
//
//	ant.Tooltip("删除后不可恢复", func() {
//	    ant.Button("删除", ant.Danger())
//	})
func Tooltip(text string, anchor func(), opts ...TooltipOption) ui.Element {
	c := ui.Current()
	cfg := &tooltipConfig{}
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
	// 反色小气泡；箭头在无头 Tester 中无法稳定绘制（见 docs/09），暂不实现。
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
			// antd Tooltip 入场：zoom-big-fast 100ms scale(0.8)→1 + 淡入。
			ui.Animate(&ui.Transition{Animation: internal.MotionFast(), Pose: true, Opacity: true}),
			style.Enter(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
			style.Exit(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
		}
		if cfg.maxWidth > 0 {
			attrs = append(attrs, style.MaxWidth(cfg.maxWidth))
		}
		tip.Style(attrs...)
		tip.Children(func() {
			txtAttrs := []style.Attr{style.TextColor(fg), style.FontSize(t.FontSize)}
			if cfg.maxWidth == 0 {
				txtAttrs = append(txtAttrs, style.SingleLine(true))
			}
			ui.Text(text).Style(txtAttrs...)
		})
	})
	return host
}

// ---------- Popconfirm ----------

// PopconfirmOption 定制 Popconfirm。
type PopconfirmOption func(*popconfirmConfig)

type popconfirmConfig struct {
	message    string
	onConfirm  func()
	danger     bool
	title      string
	okText     string
	cancelText string
}

// PopconfirmOnConfirm 确认回调（antd onConfirm）。
func PopconfirmOnConfirm(fn func()) PopconfirmOption {
	return func(c *popconfirmConfig) { c.onConfirm = fn }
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
// PopconfirmDanger 显式开红色。trigger 必须返回触发器元素本身：触点落在
// 该元素上时由内部切换气泡开关；触发器自身已有的 OnClick 会被保留并正常
// 触发（内部通过指针事件与 Enter/Space 键开合，不覆盖 OnClick）：
//
//	ant.Popconfirm("确定删除这一项？", func() ui.Element {
//	    return ant.Button("删除")
//	}, ant.PopconfirmOnConfirm(app.remove))
//
// 气泡的开关由内部 *ui.Signal[bool] 持有：点击触发器开合，点击外部或按 Esc
// 由 MyGo 1.0 的 PopoverBase 关闭。
//
// 重要：触发器闭包里不要给触发器挂真实动作的 OnClick（如直接执行删除）——
// 内部不覆盖 OnClick，同一手势会「弹出确认气泡 + 执行 OnClick」同时发生，
// 确认流形同虚设。动作只放 PopconfirmOnConfirm，由气泡确认后调用。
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
	// 不用 trig.OnClick 覆盖：MyGo 的 OnClick 是单处理器，直接挂会吃掉调用方
	// 写在触发器上的回调。改用指针释放（主键按下并在触发器上抬起）与
	// Enter/Space 键切换气泡，OnClick 保持给调用方。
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
				// 与 MyGo 的点击语义一致：按下后拖出触发器再释放不算点击，
				// 不切换气泡（系统取消走 PointerCancel 分支）。
				if trig.Bounds().Contains(ev.Window) {
					open.Set(!open.Peek())
				}
			}
		case ui.PointerCancel:
			pressed = false
		}
	})
	// OnKey 在 MyGo 中可组合：返回 false 让默认的按钮激活继续触发 OnClick。
	trig.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && !k.Repeat && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
			open.Set(!open.Peek())
		}
		return false
	})

	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column().Style(style.MinWidth(t.Space(44)), style.Gap(t.Space(2)), style.Padding(t.Space(3)))
		box.Children(func() {
			if cfg.title != "" {
				ui.Text(cfg.title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.FontWeight(600))
			}
			// antd Popover / Popconfirm：描述 14px colorTextDescription。
			ui.Text(cfg.message).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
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
				head := ui.Row().Style(
					style.Width(style.Fill),
					style.Padding(0, 0, t.Space(2), 0),
					style.BorderWidth(0, 0, 1, 0),
					style.BorderColor(internal.SplitColor(t)),
				)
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
		panel.Style(
			style.Padding(t.Space(1)),
			style.Radius(t.Radius),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
		)
		for _, it := range items {
			fg := style.Palette.Text
			if it.Danger {
				fg = style.Palette.Danger
			}
			// antd 菜单项悬停：colorBgTextHover 浅底（危险项同样浅底、文字保持 colorError）。
			item := m.Item().Style(
				style.Padding(t.Space(1), t.Space(2)),
				style.Radius(t.Radius*0.67),
				style.Hover(style.Background(internal.FillSecondary(t))),
			)
			item.Children(func() {
				ui.Text(it.Label).Style(style.TextColor(fg), style.FontSize(internal.FontText(t, 0.9)), style.SingleLine(true))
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
