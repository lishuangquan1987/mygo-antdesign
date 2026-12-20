package antmobile

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dialog（antd-mobile v5.43.0 Dialog 自建，docs/design/16 §6.6）。
//
// 视觉规格（dialog.css）：内容直接放进 CenterPopup 卡片（min-width 280 /
// max-width 75vw / 圆角 8，内边距顶部 20px）；标题加粗 18px、行高 25px、
// 居中、左右 12px、下边距 8px；正文 15px 行高 1.4、左右 12px、下 20px
// （无内容时高 12px）；按钮区平分宽、上 0.5px 描边、按钮 10px 内边距、
// 18px/25px 主色文字、右侧 0.5px 分隔、确认粗体。默认不点遮罩关闭。

// DialogOption 定制对话框。
type DialogOption func(*dialogConfig)

type dialogConfig struct {
	content     string
	okText      string
	cancel      string
	onOk        func()
	onCancel    func()
	closeOnMask bool
	hideCancel  bool                  // DialogAlert：仅确认按钮
	body        func(body ui.Element) // 自定义内容区（受控形态）
}

// DialogContent 正文文案。
func DialogContent(text string) DialogOption { return func(c *dialogConfig) { c.content = text } }

// DialogOkText 确认按钮文字（空 = Locale「确定」）。
func DialogOkText(text string) DialogOption { return func(c *dialogConfig) { c.okText = text } }

// DialogCancelText 取消按钮文字（空 = Locale「取消」；confirm 形态才有）。
func DialogCancelText(text string) DialogOption { return func(c *dialogConfig) { c.cancel = text } }

// DialogOnConfirm 确认回调（点击后自动关闭）。
func DialogOnConfirm(fn func()) DialogOption { return func(c *dialogConfig) { c.onOk = fn } }

// DialogOnCancel 取消回调（点击后自动关闭）。
func DialogOnCancel(fn func()) DialogOption { return func(c *dialogConfig) { c.onCancel = fn } }

// DialogCloseOnMaskClick 点击遮罩关闭（antd-mobile 默认 false）。
func DialogCloseOnMaskClick(b bool) DialogOption { return func(c *dialogConfig) { c.closeOnMask = b } }

// DialogBody 自定义内容区闭包（受控形态插入正文区）。
func DialogBody(fn func(body ui.Element)) DialogOption {
	return func(c *dialogConfig) { c.body = fn }
}

// dialogRegistry 登记每个受控 Dialog 的 open 信号，供 DialogClear 整体
// 关闭（本包 Dialog 基于 Popup + Overlay，不经过 Toast 视口，MyGo 的
// CloseToast 关不掉它们）。锁保护并发构建。
var dialogRegistry struct {
	mu    sync.Mutex
	opens []*ui.Signal[bool]
}

// Dialog 受控对话框（开合由信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Dialog(open, "提示", antmobile.DialogContent("确定删除吗？"),
//	    antmobile.DialogOnConfirm(func() {}))
func Dialog(open *ui.Signal[bool], title string, opts ...DialogOption) ui.Element {
	if open == nil {
		panic("antmobile.Dialog: open signal must not be nil")
	}
	cfg := dialogConfig{okText: loc().Ok}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	font18, font15 := tok.FontSize10, tok.FontSize7
	dialogRegistry.mu.Lock()
	dialogRegistry.opens = append(dialogRegistry.opens, open)
	dialogRegistry.mu.Unlock()

	return Popup(open, func() {
		body := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.PaddingTop(dip20),
		).Role(ui.RoleDialog)
		if title != "" {
			body.Label(title)
		}
		if cfg.content != "" {
			body.Description(cfg.content)
		}
		// Esc 关闭（等价取消）：与 Popover 一样挂在 overlay 快捷键上，
		// 不要求焦点在某个按钮上。
		body.OverlayShortcut(0, ui.KeyEscape, func() {
			open.Set(false)
			if cfg.onCancel != nil {
				cfg.onCancel()
			}
		})
		body.Children(func() {
			if title != "" {
				ui.Text(title).Style(
					s.TextColor(tok.Text),
					s.FontSize(font18),
					s.FontWeight(700),
					s.LineHeight(25.0/18.0),
					s.Padding(0, dip12),
					s.MarginBottom(dip8),
					s.AlignSelf(s.Stretch),
					s.TextAlign(s.Center),
				)
			}
			empty := cfg.content == "" && cfg.body == nil
			content := ui.Column().Style(s.AlignSelf(s.Stretch))
			if empty {
				content.Style(s.Height(dip12))
			} else {
				content.Style(s.Padding(0, dip12, dip20, dip12))
				content.Children(func() {
					if cfg.content != "" {
						row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Justify(s.Center))
						row.Children(func() {
							ui.Text(cfg.content).Style(
								s.TextColor(tok.Text),
								s.FontSize(font15),
								s.LineHeight(1.4),
							)
						})
					}
					if cfg.body != nil {
						cfg.body(content)
					}
				})
			}
			footer := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Align(s.Stretch),
				s.BorderWidth(0.5, 0, 0, 0),
				s.BorderColor(tok.Border),
			)
			footer.Children(func() {
				if !cfg.hideCancel {
					dialogBtn(footerLabel(cfg.cancel, loc().Cancel), tok, font18, false, true, func() {
						open.Set(false)
						if cfg.onCancel != nil {
							cfg.onCancel()
						}
					})
				}
				dialogBtn(footerLabel(cfg.okText, loc().Ok), tok, font18, true, !cfg.hideCancel, func() {
					open.Set(false)
					if cfg.onOk != nil {
						cfg.onOk()
					}
				})
			})
		})
	}, PopupPositionOf(PopupCenter), PopupCloseOnMaskClick(cfg.closeOnMask))
}

// footerLabel 空文案回退默认。
func footerLabel(text, fallback string) string {
	if text == "" {
		return fallback
	}
	return text
}

// dialogBtn 渲染对话框按钮（平分宽、18px/25px 主色文字、右侧 0.5px 分隔）。
func dialogBtn(label string, tok *MobileToken, font float32, bold, divider bool, fn func()) ui.Element {
	attrs := []s.Attr{
		s.Grow(1),
		s.Shrink(1),
		s.Basis(0),
		s.Padding(dip10),
		s.Radius(0),
		s.Background(tok.Background),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Pressed(s.Background(darken(tok.Background, 0.08))),
	}
	if divider {
		attrs = append(attrs, s.BorderWidth(0, 0.5, 0, 0), s.BorderColor(tok.Border))
	}
	btn := ui.ButtonBase().Style(attrs...)
	btn.Children(func() {
		txt := ui.Text(label).Style(
			s.TextColor(tok.Primary),
			s.FontSize(font),
			s.LineHeight(25.0/18.0),
			s.SingleLine(true),
		)
		if bold {
			txt.Style(s.FontWeight(700))
		}
	})
	btn.OnClick(fn)
	return btn
}

// DialogAlert 命令式确认框（antd-mobile Dialog.alert）：只有确认按钮。
//
//	antmobile.DialogAlert("提示", "操作成功", antmobile.DialogOnConfirm(func() {}))
func DialogAlert(title, content string, opts ...DialogOption) ui.Element {
	open := ui.NewSignal(true)
	// antd-mobile Dialog.alert 只有确认按钮。
	single := DialogOption(func(c *dialogConfig) { c.hideCancel = true })
	all := append([]DialogOption{DialogContent(content), single}, opts...)
	return Dialog(open, title, all...)
}

// DialogConfirm 命令式确认框（antd-mobile Dialog.confirm）：确认 + 取消。
//
//	antmobile.DialogConfirm("确认", "继续操作？",
//	    antmobile.DialogOnConfirm(func() {}), antmobile.DialogOnCancel(func() {}))
func DialogConfirm(title, content string, opts ...DialogOption) ui.Element {
	open := ui.NewSignal(true)
	all := append([]DialogOption{DialogContent(content)}, opts...)
	return Dialog(open, title, all...)
}

// DialogClear 关闭全部对话框（antd-mobile Dialog.clear）：把登记在注册表
// 里的每个 open 信号置为 false 并清空登记（此前实现误调 CloseToast——
// 本包 Dialog 不经过 Toast 视口，实际关不掉任何对话框）。
func DialogClear() {
	dialogRegistry.mu.Lock()
	opens := dialogRegistry.opens
	dialogRegistry.opens = nil
	dialogRegistry.mu.Unlock()
	for _, open := range opens {
		open.Set(false)
	}
}
