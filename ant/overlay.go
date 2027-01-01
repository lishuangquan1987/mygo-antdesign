package ant

import (
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ---------- Tooltip ----------

// TooltipOption 定制 Tooltip。
type TooltipOption func(*tooltipConfig)

type tooltipConfig struct {
	maxWidth float32
	color    *ui.Color
}

// TooltipMaxWidthDIP 气泡最大宽度（裸 DIP）；超出时文字换行（默认单行）。
// 气泡宽度没有 SizeKind 档位，因此直接以 DIP 给值并以 DIP 后缀标明单位。
func TooltipMaxWidthDIP(dip float32) TooltipOption {
	return func(c *tooltipConfig) { c.maxWidth = dip }
}

// TooltipColor 自定义气泡底色（antd color 预设，如深蓝、红色）；文字自动
// 使用主题反差色。
func TooltipColor(col ui.Color) TooltipOption {
	return func(c *tooltipConfig) { c.color = &col }
}

// Tooltip 文字提示（antd Tooltip）：悬停或键盘聚焦锚点时显示反色小气泡。
// 复用 MyGo 的 TooltipBase（0.6s 延迟、键盘聚焦立即显示、Esc 关闭），
// 外观按 antd 的「反色底 + 反色文字」绘制：
//
//	ant.Tooltip(c, "删除后不可恢复", func() {
//	    ant.Button(c, "删除", ant.Danger())
//	})
func Tooltip(c *ui.Context, text string, anchor func(), opts ...TooltipOption) ui.Element {
	cfg := &tooltipConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Row(c)
	var anchorEl ui.Element
	host.Children(func() {
		anchorEl = ui.Row(c)
		anchorEl.Children(anchor)
	})
	ui.TooltipBase(c, anchorEl, func(tip ui.Element) {
		// 反色小气泡；箭头在无头 Tester 中无法稳定绘制（见 docs/09），暂不实现。
		tip.Padding(t.Space(1.5), t.Space(2)). // antd Tooltip：内边距 6px 8px、圆角 6
							Radius(t.Radius)
		bg := internal.InverseFill(t)
		fg := internal.InverseText(t)
		if cfg.color != nil {
			bg = *cfg.color
			// 自定义底色可能是浅色（如主色浅色阶），此时反色文字会看不清：
			// 按底色亮度切到正文色，保证对比度。
			if internal.Luma(bg) > 0.6 {
				fg = t.Text
			}
		}
		tip.Background(bg)
		if cfg.maxWidth > 0 {
			tip.MaxWidth(cfg.maxWidth)
		}
		tip.Children(func() {
			txt := ui.Text(c, text).TextColor(fg).FontSize(t.FontSize)
			if cfg.maxWidth == 0 {
				txt.SingleLine()
			}
		})
	})
	return host
}

// ---------- Popconfirm ----------

// PopconfirmOption 定制 Popconfirm。
type PopconfirmOption func(*popconfirmConfig)

type popconfirmConfig struct {
	message   string
	onConfirm func()
	danger    bool
	title     string
	okText    string
	canText   string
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
	return func(c *popconfirmConfig) { c.canText = s }
}

// Popconfirm 气泡确认（antd Popconfirm）：点击触发器弹出确认气泡，
// 确认后执行 PopconfirmOnConfirm。message 为必填正文（antd description），
// 位置参数顺序与 Tooltip(c, text, anchor) 一致；确认按钮默认主色，
// PopconfirmDanger 显式开红色。trigger 与 Tooltip 的 anchor（func()）不同，
// 必须返回触发器元素本身：实现靠读取它的 Clicked() 开合气泡，因此触发器须是
// 可点击元素（Button / ButtonBase），返回纯文本或图片时气泡不会打开：
//
//	ant.Popconfirm(c, "确定删除这一项？", func(c *ui.Context) ui.Element {
//	    return ant.Button(c, "删除")
//	}, ant.PopconfirmOnConfirm(app.remove))
func Popconfirm(c *ui.Context, message string, trigger func(*ui.Context) ui.Element,
	opts ...PopconfirmOption) ui.Element {
	cfg := &popconfirmConfig{message: message, okText: loc().Ok, canText: loc().Cancel}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Row(c)
	var anchor, trig ui.Element
	host.Children(func() {
		anchor = ui.Row(c)
		anchor.Children(func() { trig = trigger(c) })
	})
	open := ui.Local(host, "ant.popconfirm.open", func() bool { return false })
	if trig.Clicked() {
		*open = !*open
	}

	ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		var cancel, ok bool
		box := ui.Column(c).MinWidth(t.Space(44)).Gap(t.Space(2)).
			Padding(t.Space(3))
		box.Children(func() {
			if cfg.title != "" {
				ui.Text(c, cfg.title).TextColor(t.Text).FontSize(t.FontSize).FontWeight(600)
			}
			// antd Popover / Popconfirm：描述 14px colorTextDescription。
			ui.Text(c, cfg.message).TextColor(internal.TextTertiary(t)).FontSize(t.FontSize)
			row := ui.Row(c).Gap(t.Space(2)).Justify(ui.End)
			row.Children(func() {
				Button(c, cfg.canText, Size(Small), OnClick(func() { cancel = true }))
				// antd okType 默认 primary；danger 由 PopconfirmDanger 显式开启。
				if cfg.danger {
					Button(c, cfg.okText, Primary(), Danger(), Size(Small),
						OnClick(func() { ok = true }))
				} else {
					Button(c, cfg.okText, Primary(), Size(Small),
						OnClick(func() { ok = true }))
				}
			})
		})
		if cancel {
			*open = false
		}
		if ok {
			*open = false
			if cfg.onConfirm != nil {
				cfg.onConfirm()
			}
		}
	})
	return host
}

// PopoverOption 定制 Popover。
type PopoverOption func(*popoverConfig)

type popoverConfig struct{ title string }

// PopoverTitle 气泡标题（antd Popover 的 title）：600 字重，标题与内容之间以 1px
// 分隔线断开；不传时只有内容（与 antd 省略 title 时一致）：
//
//	ant.Popover(c, func() { ant.Button(c, "详情") }, &open, func() {
//	    ant.Paragraph(c, "内容")
//	}, ant.PopoverTitle("标题"))
func PopoverTitle(s string) PopoverOption {
	return func(c *popoverConfig) { c.title = s }
}

// Popover 通用气泡卡片（antd Popover）：完全由 *open 控制的锚定浮层（本控件
// 不处理点击，点击开合请在 anchor 闭包里自己置位），内容与触发器都可由调用方
// 构建。open 须是跨帧存活的状态（App 字段或 ui.Local），不要用 view 函数内的
// 局部变量（即时模式下每帧重置）：
//
//	app.detailOpen = false // App 字段
//	ant.Popover(c, func() {
//	    if ant.Button(c, "详情").Clicked() {
//	        app.detailOpen = !app.detailOpen
//	    }
//	}, &app.detailOpen, func() {
//	    ant.Paragraph(c, "气泡内容")
//	}, ant.PopoverTitle("标题"))
//
// anchor 用闭包而非原生 ui.Popover 的静态 Element：即时模式下触发器每帧
// 重建，闭包保证浮层始终锚定当前帧的元素。
func Popover(c *ui.Context, anchor func(), open *bool, body func(), opts ...PopoverOption) ui.Element {
	cfg := &popoverConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	host := ui.Row(c)
	var anchorEl ui.Element
	host.Children(func() {
		anchorEl = ui.Row(c)
		anchorEl.Children(anchor)
	})
	ui.PopoverBase(c, anchorEl, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column(c).MinWidth(t.Space(44)).Gap(t.Space(2)).
			Padding(t.Space(3))
		box.Children(func() {
			if cfg.title != "" {
				head := ui.Row(c).FillWidth().Padding(0, 0, t.Space(2), 0)
				head.Border(1, internal.SplitColor(t)).BorderWidth(0, 0, 1, 0)
				head.Children(func() {
					ui.Text(c, cfg.title).TextColor(t.Text).FontWeight(600).FontSize(t.FontSize).SingleLine()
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
//	ant.ContextMenu(c, func() {
//	    ant.Paragraph(c, "右键这一行")
//	}, []ant.ContextMenuItem{
//	    {ID: "rename", Label: "重命名"},
//	    {ID: "delete", Label: "删除", Danger: true},
//	}, ant.ContextMenuOnSelect(app.handleMenu))
func ContextMenu(c *ui.Context, target func(),
	items []ContextMenuItem, opts ...ContextMenuOption) ui.Element {
	cfg := &contextMenuConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// 宿主与目标行都撑满宽度：右键菜单的目标通常是一整行（列表行、卡片），
	// 不撑满时子元素的 FillWidth 失效、可右键区域缩成内容宽。
	host := ui.Row(c).FillWidth()
	var targetEl ui.Element
	host.Children(func() {
		targetEl = ui.Row(c).FillWidth()
		targetEl.Children(target)
	})
	open := ui.Local(host, "ant.contextmenu.open", func() bool { return false })
	m := ui.ContextMenuBase(c, targetEl, open)
	m.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).Radius(t.Radius).
			Background(t.Surface).Border(1, t.Border)
		for _, it := range items {
			fg := t.Text
			if it.Danger {
				fg = t.Danger
			}
			item := m.Item().Padding(t.Space(1), t.Space(2)).Radius(t.Radius * 0.67).
				Cursor(ui.CursorPointer)
			// antd 菜单项悬停：colorBgTextHover 浅底（危险项同样浅底、文字保持 colorError）。
			if item.Hovered() {
				item.Background(internal.FillSecondary(t))
			}
			item.Children(func() {
				ui.Text(c, it.Label).TextColor(fg).FontSize(internal.FontText(t, 0.9)).SingleLine()
			})
			if item.Clicked() {
				*open = false
				if cfg.onSelect != nil {
					id := it.ID
					if id == "" {
						id = it.Label
					}
					cfg.onSelect(id)
				}
			}
		}
	})
	return host
}
