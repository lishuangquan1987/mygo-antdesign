package ant

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Status 共享的语义状态（antd 的 type / status：info / success / warning /
// error）。Alert / Message / Notify / 输入校验态共用这一组常量，避免各控件
// 自定义裸字符串：
type Status string

const (
	StatusInfo    Status = "info"
	StatusSuccess Status = "success"
	StatusWarning Status = "warning"
	StatusError   Status = "error"
)

// Alert 的级别直接用 ant.Status（StatusInfo / StatusSuccess / StatusWarning /
// StatusError），与 Message / Notify 共用同一组常量。

// alertPalette 级别 → 主题语义色。
func alertColor(t *ui.Theme, typ Status) style.Color {
	switch typ {
	case StatusSuccess:
		return t.Success
	case StatusWarning:
		return t.Warning
	case StatusError:
		return t.Danger
	default:
		return t.Accent
	}
}

// alertGlyph 绘制级别图标（antd Alert 默认 Filled 图标：CheckCircleFilled 等）：
// 语义色实心圆 + 白色勾 / 叉 / 感叹号 / 信息点。
func alertGlyph(typ Status, fg style.Color, size float32) {
	g := ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/2), style.Background(fg), style.Align(style.Center), style.Justify(style.Center))
	g.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Border(ui.Rect{X: r.X + 0.75, Y: r.Y + 0.75, W: r.W - 1.5, H: r.H - 1.5}, fg, 1.5, r.W/2)
	})
	g.Children(func() {
		switch typ {
		case StatusSuccess:
			Icon(Check, IconSizeDIP(size*0.5), IconColor(white))
		case StatusError:
			Icon(Close, IconSizeDIP(size*0.45), IconColor(white))
		case StatusWarning:
			g2 := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				w := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.2, W: w, H: r.H * 0.38}, white, w/2)
				d := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + r.H*0.7, W: d, H: d}, white, d/2)
			})
			g2.Children(func() {})
		default:
			g2 := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				d := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + r.H*0.22, W: d, H: d}, white, d/2)
				w := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.44, W: w, H: r.H * 0.34}, white, w/2)
			})
			g2.Children(func() {})
		}
	})
}

// AlertOption 定制 Alert。
type AlertOption func(*alertConfig)

type alertConfig struct {
	typ         Status
	description string
	closable    bool
	onClose     func()
	showIcon    bool
	banner      bool
}

// AlertBanner 横幅样式（antd banner）：去圆角与描边（内边距与常规 Alert 一致，
// 可无缝堆叠），适合贴容器顶边。
func AlertBanner() AlertOption { return func(c *alertConfig) { c.banner = true } }

// AlertShowIcon 是否显示语义图标（antd showIcon）。本库默认显示；antd 的默认值
// 是不显示（banner 模式才显示），这是有意的差异。
func AlertShowIcon(b bool) AlertOption { return func(c *alertConfig) { c.showIcon = b } }

// AlertType 设置级别（antd type）：StatusInfo（默认）/ StatusSuccess /
// StatusWarning / StatusError。
func AlertType(typ Status) AlertOption { return func(c *alertConfig) { c.typ = typ } }

// AlertDescription 补充说明（第二行小字）。
func AlertDescription(s string) AlertOption { return func(c *alertConfig) { c.description = s } }

// AlertClosable 显示关闭按钮（antd closable）；关闭时的回调用 AlertOnClose。
func AlertClosable() AlertOption { return func(c *alertConfig) { c.closable = true } }

// AlertOnClose 点击关闭按钮时的回调（antd onClose；需同时 AlertClosable）。
func AlertOnClose(fn func()) AlertOption { return func(c *alertConfig) { c.onClose = fn } }

// Alert 提示条（antd Alert）：淡底、彩色图标与标题，可带说明与关闭：
//
//	ant.Alert(c, "保存成功", ant.AlertType(ant.StatusSuccess), ant.AlertDescription("配置已写入 server.json"))
func Alert(title string, opts ...AlertOption) ui.Element {
	c := ui.Current()
	cfg := &alertConfig{typ: StatusInfo, showIcon: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	color := alertColor(t, cfg.typ)

	// 即时模式关闭状态：关闭后本帧起不再渲染。
	host := ui.Column().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	closed := ui.Local(host, "ant.alert.closed", func() bool { return false })

	if *closed {
		host.Children(func() {})
		return host
	}

	host.Children(func() {
		padV, padH := t.Space(2), t.Space(3) // antd 默认内边距 8px 12px
		radius := t.Radius + t.Space(0.5)
		borderW := float32(1)
		if cfg.banner {
			// antd banner：无描边、无圆角，内边距与常规 Alert 一致（可无缝堆叠）。
			radius, borderW = 0, 0
		}
		// antd Alert：内边距 8px 12px、圆角 8、底色 colorXxxBg（色板 1 号）、
		// 描边 colorXxxBorder（色板 3 号）、16px outlined 语义色图标。
		// 带描述时（with-description）：图标与关闭按钮顶对齐（flex-start），
		// 标题 fontSizeLG 16px、图标 20px。
		align, titleSize, iconSize := style.Center, t.FontSize, t.Space(4)
		if cfg.description != "" {
			align, titleSize, iconSize = style.Start, internal.Rem(t, 1.14), t.Space(5)
			padV, padH = t.Space(3), t.Space(4) // antd withDescriptionPadding 12px 16px
		}
		// TODO(mygo 1.0): .Padding(padV) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(BgColor(t, color)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(BorderColor(t, color)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		el := ui.Row().Style(style.Width(style.Fill), style.Padding(padV, padH), style.Gap(t.Space(2)), style.Radius(radius), style.Background(BgColor(t, color)), style.BorderWidth(borderW), style.BorderColor(BorderColor(t, color)), style.Align(align))
		el.Children(func() {
			if cfg.showIcon {
				// 语义色字形（实心圆内的白色勾 / 叉 / 感叹号 / 信息点）。
				// TODO(mygo 1.0): .Size(iconSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				badge := ui.Box().Style(style.Width(iconSize), style.Height(iconSize), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
				badge.Children(func() {
					alertGlyph(cfg.typ, color, iconSize)
				})
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			body := ui.Column().Style(style.Grow(1), style.Gap(t.Space(2))) // antd 带描述时标题与描述间距 8px
			body.Children(func() {
				ui.Text(title).Style(style.TextColor(style.Palette.Text), style.FontSize(titleSize))
				if cfg.description != "" {
					// antd：描述 14px colorTextDescription。
					ui.Text(cfg.description).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
				}
			})
			if cfg.closable {
				// antd 关闭图标 colorIcon，悬停 colorTextHeading。
				// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				x := ui.ButtonBase().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Align(style.Center), style.Justify(style.Center)).Label(loc().Close)
				iconColor := internal.TextTertiary(t)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if x.Hovered() {
					iconColor = style.Palette.Text
				}
				x.Children(func() {
					Icon(Close, IconSizeDIP(t.Space(3)), IconColor(iconColor))
				})
				// TODO(mygo 1.0): this handler changes *closed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				x.OnClick(func() {
					*closed = true
					if cfg.onClose != nil {
						cfg.onClose()
					}
				})
			}
		})
	})
	return host
}

// ModalOption 定制 Modal。
type ModalOption func(*modalConfig)

type modalConfig struct {
	okText     string
	cancelText string
	onOk       func()
	onCancel   func()
	showCancel bool    // 默认 true（取消按钮默认显示）
	content    string  // Confirm 的正文（ConfirmContent）；Modal 不使用
	width      float32 // 面板宽度（主题单位数，默认 130 = antd 520px）
	dangerOk   bool    // 确认按钮用危险色（ConfirmDanger）
}

// ModalOkText 确认按钮文字（默认「确定」）。
func ModalOkText(s string) ModalOption { return func(c *modalConfig) { c.okText = s } }

// ModalCancelText 取消按钮文字（默认「取消」）。
func ModalCancelText(s string) ModalOption { return func(c *modalConfig) { c.cancelText = s } }

// ModalOnOk 点击确认回调。先关闭对话框（*open 置 false）再回调；回调里把
// *open 置回 true 可保持打开（antd onOk 的受控语义）。
func ModalOnOk(fn func()) ModalOption { return func(c *modalConfig) { c.onOk = fn } }

// ModalOnCancel 取消回调：点击取消按钮、右上角关闭按钮、遮罩或按 Esc 都会触发。
func ModalOnCancel(fn func()) ModalOption { return func(c *modalConfig) { c.onCancel = fn } }

// ModalShowCancel 是否显示取消按钮（默认显示）；只要确认按钮的对话框传
// ModalShowCancel(false)。
func ModalShowCancel(b bool) ModalOption { return func(c *modalConfig) { c.showCancel = b } }

// ConfirmContent 确认框的补充说明文字（次要正文，antd Modal.confirm 的
// content，可省略——只有一句话时直接放在 title 里）。
func ConfirmContent(s string) ModalOption { return func(c *modalConfig) { c.content = s } }

// ModalWidth 对话框面板宽度（主题单位数，默认 130 = antd 520px；随密度缩放，
// 用法同 DrawerWidth）。最大宽度取宽度本身与默认上限（160）的较大者，传大宽度
// 不会被钳回默认上限。
func ModalWidth(units float32) ModalOption { return func(c *modalConfig) { c.width = units } }

// ConfirmDanger 确认按钮用危险色（antd Modal.confirm 的
// okButtonProps danger）：删除等破坏性操作的确认框请开它。
func ConfirmDanger() ModalOption { return func(c *modalConfig) { c.dangerOk = true } }

// Modal 模态对话框（antd Modal）。open 由调用方持有；点击遮罩或 Esc 由
// MyGo 原语自动关闭（*open 置 false 并触发 ModalOnCancel）。与原生
// ui.Modal(c, &open, fn) 的差异：标题为位置参数（antd title），内容闭包在其后：
//
//	ant.Modal(c, &app.confirmOpen, "确认删除", func() {
//	    ant.Paragraph(c, "删除后不可恢复。")
//	}, ant.ModalOnOk(app.doRemove), ant.ModalOkText("删除"), ant.ModalWidth(160))
func Modal(open *bool, title string, body func(), opts ...ModalOption) ui.Element {
	c := ui.Current()
	cfg := &modalConfig{okText: loc().Ok, cancelText: loc().Cancel, showCancel: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Row()
	// 打开首帧记录一次：面板从 0.92 缩放 + 淡入（antd Modal 的 open 动效）。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	opened := ui.Local(host, "ant.modal.opened", func() bool { return false })
	if !*open {
		*opened = false
	}
	host.Children(func() {
		// 直接用 DialogBase 的 panel 作对话框面板：此前在 ui.Modal 的原生面板
		// 里再套一层 Column，原生面板自带的 20px 内边距与更重的阴影会露在
		// 内层面板外，形成「对话框外还有一圈底色」的接缝（圆角也一大一小）。
		// DialogBase 的面板无预设外观，这里按 antd Modal 一次性画全。
		dialog := ui.DialogBase(open, func(backdrop, panel ui.Element) {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			backdrop.Background(internal.Mask())

			// 面板：宽 520（130×4）、圆角 8、colorBgElevated；内容区内边距由
			// 头 / 身 / 脚各自给（20px 24px），面板本身不留 padding。
			width := t.Space(130)
			if cfg.width > 0 {
				width = t.Space(cfg.width) // ModalWidth 与默认值同为主题单位，须走 t.Space 换算
			}
			maxWidth := t.Space(160)
			if width > maxWidth {
				maxWidth = width
			}
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .MaxHeightPercent is an attribute now: put s.MaxHeight(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .MaxWidth is an attribute now: put s.MaxWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			panel.Width(width).
				MaxWidth(maxWidth).
				MaxHeightPercent(90).
				Padding(0).
				Gap(0).
				Radius(t.Radius + t.Space(0.5)).
				Background(style.Palette.Surface)

			if !*opened {
				// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
				panel.Jump("ant.modal.scale", 0.92)
				panel.Jump("ant.modal.opacity", 0)
				*opened = true
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			scale := panel.AnimateTo("ant.modal.scale", 1, ui.Animation{Duration: 200 * time.Millisecond})
			fade := panel.AnimateTo("ant.modal.opacity", 1,
				ui.Animation{Duration: 200 * time.Millisecond, NonMotion: true})
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			panel.Scale(scale, scale).Style(ui.LiveOpacity(fade))
			// 阴影按矩形绘制、不跟随圆角：暗色下会留方角黑块（PanelShadow 在暗色
			// 返回全透明），且开场缩放期间阴影比面板大一圈，故缩放结束后再画。
			if !internal.IsDark(t) && scale > 0.995 {
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
				panel.Shadow(0, 6, 16, 0, internal.PanelShadow(t))
			}
			panel.Children(func() {
				// antd Modal：内容区内边距 20px 24px；头部下留 16px、底部操作区上留 12px；
				// 关闭按钮 32px 见方、悬停出浅底、图标 colorTextTertiary。
				// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				head := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(5), t.Space(6), t.Space(4), t.Space(6)), style.Justify(style.SpaceBetween), style.Align(style.Center))
				head.Children(func() {
					ui.Text(title).Style(style.FontSize(internal.ControlFont(t, Large)), style.LineHeight(1.4), style.FontWeight(600), style.TextColor(style.Palette.
						Text))
					// TODO(mygo 1.0): .Size(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					x := ui.ButtonBase().Style(style.Width(t.Space(8)), style.Height(t.Space(8)), style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Center)).Label(loc().Close)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if x.Hovered() {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						x.Background(internal.FillSecondary(t))
					}
					x.Children(func() {
						Icon(Close, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
					})
					// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					x.OnClick(func() {
						*open = false
						if cfg.onCancel != nil {
							cfg.onCancel()
						}
					})
				})
				// 内容：左右 24px，不再额外加上下内边距（头 / 脚已留白）。
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				content := ui.Column().Style(style.Width(style.Fill), style.Padding(0, t.Space(6)), style.Gap(t.Space(2)))
				content.Children(body)
				// 底部操作区。
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				foot := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(3), t.Space(6), t.Space(5), t.Space(6)), style.Gap(t.Space(2)), style.Justify(style.End))
				foot.Children(func() {
					if cfg.showCancel {
						Button(cfg.cancelText, OnClick(func() {
							*open = false
							if cfg.onCancel != nil {
								cfg.onCancel()
							}
						}))
					}
					okOpts := []ControlOption{Primary()}
					if cfg.dangerOk {
						okOpts = append(okOpts, Danger())
					}
					okOpts = append(okOpts, OnClick(func() {
						*open = false
						if cfg.onOk != nil {
							cfg.onOk()
						}
					}))
					Button(cfg.okText, okOpts...)
				})
			})
		})
		// 遮罩点击与 Esc 由 DialogBase 置 *open=false 并标记 Dismissed；这里补上
		// ModalOnCancel 的回调（此前只有取消按钮与关闭按钮两条路径触发，
		// godoc 声称的四条路径有一半静默失效）。未打开时返回零值 Element，
		// Dismissed 恒为 false，无需判空。
		if dialog.Dismissed() && cfg.onCancel != nil {
			cfg.onCancel()
		}
	})
	return host
}

// MessageOption 定制 Message。
type MessageOption func(*messageConfig)

type messageConfig struct {
	typ     Status
	key     string
	timeout time.Duration
}

// MessageType 消息类型（决定图标与色调），语义常量见 Status。
func MessageType(typ Status) MessageOption {
	return func(c *messageConfig) { c.typ = typ }
}

// MessageKey 消息标识（antd message 的 key）：相同 key 的消息会就地更新
// 而不是叠加；配合 MessageDismiss 可手动关闭，配合再次 Message 可实现
// 「上传中 → 上传完成」的就地更新。缺省时用单调递增序号。
func MessageKey(key string) MessageOption {
	return func(c *messageConfig) { c.key = key }
}

// MessageDuration 显示时长（默认 4 秒；负数表示常驻直到手动关闭）。
func MessageDuration(d time.Duration) MessageOption {
	return func(c *messageConfig) { c.timeout = d }
}

// toastSeq 单调递增的 Toast 序号：调用方未指定 key 时避免「同文案互相
// 覆盖」（此前 ID 直接用文案，两条「已保存」会顶掉彼此）。UI 线程使用。
var toastSeq uint64

// Message 轻提示（antd message）：窗口顶部居中短暂出现的全局消息，白底胶囊 +
// 语义色图标（success / warning / error / info）：
//
//	ant.Message(c, "已保存", ant.MessageType(ant.StatusSuccess))
//	ant.Message(c, "上传中…", ant.MessageKey("upload")) // 就地更新 / MessageDismiss
//
// 返回该条提示的 key（发送后可用于 MessageDismiss 精确关闭；未指定 MessageKey 时
// 为自动分配的单调序号）。Message 是命令式的「发送一次」：请在事件回调里调用，
// 不要在 view 顶层每帧调用（否则每帧都会弹一条）。
func Message(text string, opts ...MessageOption) string {
	c := ui.Current()
	cfg := &messageConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	id := cfg.key
	if id == "" {
		toastSeq++
		id = strconv.FormatUint(toastSeq, 10)
	}
	c.AddToast(ui.Toast{ID: id, Title: text, Type: string(cfg.typ), Timeout: cfg.timeout})
	return id
}

// MessageDismiss 手动关闭一条 Message / Notify（antd message.destroy(key)）；
// key 为发送时的 MessageKey / NotifyKey 或 Message / Notify 的返回值。
// 空串等价于 MessageDismissAll（关闭全部提示）。
func MessageDismiss(key string) {
	c := ui.Current()
	c.CloseToast(key)
}

// MessageDismissAll 关闭全部 Message / Notify。
func MessageDismissAll() { c := ui.Current(); c.CloseToast("") }

// antToastViewport 渲染窗口内的 MyGo 轻提示（AddToast），外观对齐 antd message /
// notification：顶部居中、白底、圆角 8、二级阴影、内边距 9px 12px、16px 语义色图标 +
// 8px 间距、14px 文字。有描述时标题加粗、描述用次要文字色（antd notification），
// 有操作按钮时在右侧渲染文字按钮，点击执行 OnAction 并关闭该条。
// 由 Apply 每帧调用一次，所有使用 ant 主题的应用自动获得。
func antToastViewport() {
	c := ui.Current()
	t := c.Theme()
	ui.ToastViewportBase(func(viewport ui.Element, toasts []ui.Toast) {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		viewport.Padding(t.Space(2), 0).AlignItems(style.Center).Justify(style.Start).Gap(t.Space(2))
		for _, msg := range toasts {
			// TODO(mygo 1.0): ui.ToastBase is gone: ToastViewportBase's toast function gets each toast's ToastParts, and c.AddToast adds one
			toast := ui.ToastBase(msg)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Shadow(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Row is an attribute now: put s.Direction(s.Horizontal) in the element's Style, given a signal or a function of the state
			toast.Root.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(2.25), t.Space(3)), style.Radius(internal.ControlRadius(t, Large)), style.Background(style.Palette.
				Surface), style.BorderWidth(1), style.BorderColor(internal.BorderSecondary(t)), style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t)}), style.Align(style.Center))
			toast.Root.Children(func() {
				// 语义色图标（antd message 的 CheckCircleOutlined 等）。
				color, typ := style.Palette.Accent, StatusInfo
				switch msg.Type {
				case string(StatusSuccess):
					color, typ = style.Palette.Success, StatusSuccess
				case string(StatusError):
					color, typ = style.Palette.Danger, StatusError
				case string(StatusWarning):
					color, typ = style.Palette.Warning, StatusWarning
				}
				alertGlyph(typ, color, t.Space(4))
				if msg.Description == "" {
					ui.Text(msg.Title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
				} else {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					col := ui.Column().Style(style.Shrink(1), style.Gap(t.Space(0.5)))
					col.Children(func() {
						ui.Text(msg.Title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.FontWeight(600), style.SingleLine(true))
						ui.Text(msg.Description).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(t.FontSize))
					})
				}
				if msg.Action != "" {
					Button(msg.Action, ButtonText(), Size(Small), OnClick(func() {
						if msg.OnAction != nil {
							msg.OnAction()
						}
						c.CloseToast(msg.ID)
					}))
				}
			})
		}
	})
}

// NotifyOption 定制 Notify。
type NotifyOption func(*notifyConfig)

type notifyConfig struct {
	typ         Status
	key         string
	timeout     time.Duration
	description string
	action      string
	onAction    func()
}

// NotifyType 通知类型（语义常量见 Status）。
func NotifyType(typ Status) NotifyOption {
	return func(c *notifyConfig) { c.typ = typ }
}

// NotifyDescription 通知的补充描述（次要文字色，可省略——一行提示不要传它）。
func NotifyDescription(s string) NotifyOption {
	return func(c *notifyConfig) { c.description = s }
}

// NotifyKey 通知标识（antd notification 的 key）：相同 key 的通知就地更新；
// 缺省时用单调递增序号。
func NotifyKey(key string) NotifyOption {
	return func(c *notifyConfig) { c.key = key }
}

// NotifyDuration 通知显示时长（默认 4 秒；负数表示常驻）。
func NotifyDuration(d time.Duration) NotifyOption {
	return func(c *notifyConfig) { c.timeout = d }
}

// NotifyAction 通知上的操作按钮（antd notification 的 btn）。
func NotifyAction(text string, fn func()) NotifyOption {
	return func(c *notifyConfig) { c.action, c.onAction = text, fn }
}

// Notify 通知（antd notification 的轻量形态）：与 Message 同在窗口顶部居中自动消失，
// 可带描述与操作按钮（描述用次要文字色，按钮点击后执行回调并关闭该条）。
// 一行提示直接给文案，需要补充说明再加 NotifyDescription：
//
//	ant.Notify(c, "这是一个错误", ant.NotifyType(ant.StatusError))
//	ant.Notify(c, "部署完成", ant.NotifyDescription("v0.3.1 已上线"),
//	    ant.NotifyAction("查看", app.openLog))
//
// 需要右上角常驻、受控关闭的通知卡片请用 Notification。
//
// 返回该条通知的 key（语义同 Message：可用于 MessageDismiss / NotifyKey 就地更新）。
func Notify(title string, opts ...NotifyOption) string {
	c := ui.Current()
	cfg := &notifyConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	id := cfg.key
	if id == "" {
		toastSeq++
		id = strconv.FormatUint(toastSeq, 10)
	}
	c.AddToast(ui.Toast{
		ID:          id,
		Title:       title,
		Description: cfg.description,
		Action:      cfg.action,
		OnAction:    cfg.onAction,
		Type:        string(cfg.typ),
		Timeout:     cfg.timeout,
	})
	return id
}

// ProgressOption 定制 Progress。
type ProgressOption func(*progressConfig)

type progressConfig struct {
	showText  bool
	status    Status
	statusSet bool // 显式设置过状态；否则 value ≥ 100 自动进入 success（antd）
}

// ProgressShowText 是否显示条尾百分比（antd showInfo，默认显示）；Progress 与
// ProgressCircle 共用。
func ProgressShowText(b bool) ProgressOption { return func(c *progressConfig) { c.showText = b } }

// progressStatus 生效的状态：未显式设置时 value ≥ 100 自动为 success（antd）。
func progressStatus(cfg *progressConfig, value float64) Status {
	if !cfg.statusSet && value >= 100 {
		return StatusSuccess
	}
	return cfg.status
}

// statusBadge 线形进度条的状态图标：实心圆 + 白色勾 / 叉（CheckCircleFilled /
// CloseCircleFilled），14px。图标固定白色（与 alertGlyph 一致）：暗色主题下
// t.Surface 是深色，用它会在语义色底上画出深色勾叉。
func statusBadge(ok bool, color style.Color) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Size(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Space(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(t.Space(3.5)), style.Height(t.Space(3.5)), style.Radius(t.Space(1.75)), style.Background(color), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		glyph := Check
		if !ok {
			glyph = Close
		}
		Icon(glyph, IconSizeDIP(t.Space(2)), IconColor(white))
	})
}

// Progress 线形进度条（antd Progress）。value 0–100（超出部分按 0 / 100 截断；
// 与原生 ui.Progress 取 0..1、负值表示活动条不同）：
//
//	ant.Progress(c, 68).FillWidth()
func Progress(value float64, opts ...ProgressOption) ui.Element {
	c := ui.Current()
	cfg := &progressConfig{showText: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	frac := value / 100
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	// 状态色（antd status）：成功绿 / 异常红 / 默认主色。轨道用浅填充色。
	barColor := style.Palette.Accent
	switch progressStatus(cfg, value) {
	case StatusSuccess:
		barColor = style.Palette.Success
	case StatusError:
		barColor = style.Palette.Danger
	}

	// antd 线形进度条默认高 8px（= Space(2)）。
	h := t.Space(2)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
	row.Children(func() {
		// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		track := ui.Row().Style(style.Grow(1), style.Height(h), style.Radius(h), style.Background(style.Palette.SurfacePressed))
		track.Children(func() {
			if frac > 0 {
				// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Radius(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Height(h), style.Radius(h), style.Basis(style.Percent(float32(frac*100))), style.Background(barColor))
			}
		})
		if cfg.showText {
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch progressStatus(cfg, value) {
			case StatusSuccess:
				// antd：状态为 success / error 时以实心圆图标代替百分比文字。
				statusBadge(true, style.Palette.Success)
			case StatusError:
				statusBadge(false, style.Palette.Danger)
			default:
				// 百分比文字与条形填充同样钳制 0–100（此前 value=150 会显示
				//「150%」，与 godoc 的截断声称不符）。
				pct := int(value + 0.5)
				if pct < 0 {
					pct = 0
				}
				if pct > 100 {
					pct = 100
				}
				ui.Textf("%d%%", pct).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
			}
		}
	})
	return row
}

// Confirm 确认对话框的便捷封装（antd Modal.confirm 观感，与 ant.Modal
// 同一套自绘样式）：取消 + 确认两个按钮。只给标题即可弹出；补充说明用
// ConfirmContent。返回 Modal 的元素，便于调用方继续组合（不需要时可忽略返回值）：
//
//	ant.Confirm(c, &open, "确定删除？", ant.ConfirmContent("此操作不可撤销"),
//	    ant.ConfirmDanger(), ant.ModalOnOk(app.doDelete))
func Confirm(open *bool, title string, opts ...ModalOption) ui.Element {
	c := ui.Current()
	cfg := &modalConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	return Modal(open, title, func() {
		if cfg.content != "" {
			ui.Text(cfg.content).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
		}
	}, opts...)
}

// SpinnerOption 定制 Spinner。
type SpinnerOption func(*spinConfig)

type spinConfig struct {
	tip    string
	center bool
}

// SpinnerTip 加载提示文字（antd tip）。
func SpinnerTip(s string) SpinnerOption { return func(c *spinConfig) { c.tip = s } }

// SpinnerCenter 在容器内居中（antd 的居中加载态）。
func SpinnerCenter() SpinnerOption { return func(c *spinConfig) { c.center = true } }

// Spinner 加载中（antd Spin）。与原生 ui.Spinner(c) 同义，按 antd 外观绘制：
// 旋转指示器 + 可选提示文字。
//
//	ant.Spinner(c, ant.SpinnerTip("加载中…"))
//	ant.Spinner(c, ant.SpinnerCenter(), ant.SpinnerTip("正在保存"))
func Spinner(opts ...SpinnerOption) ui.Element {
	c := ui.Current()
	cfg := &spinConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// antd Spin：指示器在上、提示文字在下（纵向排布，间距 12px），文字 14px 且
	// 与指示器同为主色（此前横向排布 + 次要色小字）。
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Gap(t.Space(3)), style.Align(style.Center))
	if cfg.center {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
		col.FillWidth()
	}
	col.Children(func() {
		ui.Spinner().Style(style.TextColor(style.Palette.Accent))
		if cfg.tip != "" {
			ui.Text(cfg.tip).Style(style.TextColor(style.Palette.Accent), style.FontSize(t.FontSize), style.SingleLine(true))
		}
	})
	return col
}

// ProgressStatus 设置进度条状态（antd status）：StatusSuccess / StatusError 使用
// 语义色并以图标代替百分比，其余（含零值 StatusInfo）为默认主色。
func ProgressStatus(s Status) ProgressOption {
	return func(c *progressConfig) { c.status, c.statusSet = s, true }
}

// ProgressCircle 环形进度条（antd Progress type="circle"）：用 Canvas
// 风格的 Draw 回调绘制底环 + 进度弧，中心显示百分比：
//
//	ant.ProgressCircle(c, 68)
//	ant.ProgressCircle(c, 100, ant.ProgressStatus(ant.StatusSuccess))
func ProgressCircle(value float64, opts ...ProgressOption) ui.Element {
	c := ui.Current()
	cfg := &progressConfig{showText: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	col := style.Palette.Accent
	switch progressStatus(cfg, value) {
	case StatusSuccess:
		col = style.Palette.Success
	case StatusError:
		col = style.Palette.Danger
	}
	size := t.Space(30)
	thick := t.Space(1.5) // antd circle: max(size*0.05, 6) = 6px

	// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(size), style.Height(size), style.Align(style.Center), style.Justify(style.Center))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := (r.W - thick) / 2
		bg := (&ui.Path{}).Circle(cx, cy, radius).Cap(ui.RoundCap)
		p.StrokePath(bg, thick, internal.FillSecondary(t)) // 轨道 colorFillSecondary
		frac := float32(value / 100)
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		if frac > 0 {
			// 进度弧从 12 点钟起、顺时针：ui.Path.Circle 的起点在 3 点钟方向
			// （Trim 只能从那里开始），所以这里按角度自建折线（1° 一段，
			// 半径 60px 级别看不出棱角），与 antd Progress 的起点一致。
			arc := (&ui.Path{})
			steps := int(frac * 360)
			if steps < 1 {
				steps = 1
			}
			for i := 0; i <= steps; i++ {
				a := -math.Pi/2 + 2*math.Pi*float64(frac)*float64(i)/float64(steps)
				x := cx + radius*float32(math.Cos(a))
				y := cy + radius*float32(math.Sin(a))
				if i == 0 {
					arc.MoveTo(x, y)
				} else {
					arc.LineTo(x, y)
				}
			}
			arc.Cap(ui.RoundCap)
			p.StrokePath(arc, thick, col)
		}
	})
	box.Children(func() {
		if cfg.showText {
			// antd circle 文字：width*0.15+6 ≈ 24px 常规字重；success / error 态以
			// 状态色的勾 / 叉图标代替（环形不用线形的实心圆徽标）。
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch progressStatus(cfg, value) {
			case StatusSuccess:
				Icon(Check, IconSizeDIP(t.Space(6)), IconColor(style.Palette.Success))
			case StatusError:
				Icon(Close, IconSizeDIP(t.Space(6)), IconColor(style.Palette.Danger))
			default:
				// 与线形 Progress 一致：文字同样钳制 0–100。
				pct := int(value + 0.5)
				if pct < 0 {
					pct = 0
				}
				if pct > 100 {
					pct = 100
				}
				ui.Textf("%d%%", pct).
					Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.7)))
			}
		}
	})
	return box
}
