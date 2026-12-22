package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Modal（antd-mobile v5.43.0 Modal 自建，docs/design/16 §6.6）。
//
// 视觉规格（modal.css）：内容直接放进 CenterPopup 卡片（圆角 8、顶部 20px
// 内边距）；标题 18px 粗体/25px 行高、居中左右 12px、下 8px；正文 15px
// 行高 1.4、左右 12px 下 12px；按钮区纵向排列上下间距 20px、内边距
// 8px 12px 12px：主按钮实心主色、大号（11px 上下内边距 + 18px/25px 白字、
// 圆角 4px），次按钮无底无边主色文字（18px/25px，按压 70% 透明）；可选
// 右上关闭图标（18px Weak、padding 4、距角 8px）。

// ModalOption 定制模态框。
type ModalOption func(*modalConfig)

type modalConfig struct {
	content     string
	okText      string
	cancel      string
	closeIcon   bool
	onOk        func()
	onCancel    func()
	closeOnMask bool
	onClose     func() // 用户关闭（确认 / 取消 / Esc / 遮罩 / 关闭图标）
	afterClose  func() // 窗口级宿主的内部回收钩子，不对外
}

// ModalContent 正文文案。
func ModalContent(text string) ModalOption { return func(c *modalConfig) { c.content = text } }

// ModalOkText 主按钮文字（空 = Locale「确定」）。
func ModalOkText(text string) ModalOption { return func(c *modalConfig) { c.okText = text } }

// ModalCancelText 次按钮文字（设置了才显示次按钮）。
func ModalCancelText(text string) ModalOption { return func(c *modalConfig) { c.cancel = text } }

// ModalCloseIcon 显示右上关闭图标。
func ModalCloseIcon(b bool) ModalOption { return func(c *modalConfig) { c.closeIcon = b } }

// ModalOnConfirm 确认回调（点击后自动关闭）。
func ModalOnConfirm(fn func()) ModalOption { return func(c *modalConfig) { c.onOk = fn } }

// ModalOnCancel 取消回调。
func ModalOnCancel(fn func()) ModalOption { return func(c *modalConfig) { c.onCancel = fn } }

// ModalCloseOnMaskClick 点击遮罩关闭（默认 false，同 antd-mobile）。
func ModalCloseOnMaskClick(b bool) ModalOption { return func(c *modalConfig) { c.closeOnMask = b } }

// ModalOnClose 用户关闭模态框时回调：确认、取消、Esc、点遮罩、关闭图标均
// 触发（应用自己把 open 置 false 不触发）。
func ModalOnClose(fn func()) ModalOption { return func(c *modalConfig) { c.onClose = fn } }

// modalAfterClose 窗口级宿主的内部回收钩子（模态框关闭后收回条目）。
func modalAfterClose(fn func()) ModalOption { return func(c *modalConfig) { c.afterClose = fn } }

// Modal 受控模态框（开合由信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Modal(open, "标题", antmobile.ModalContent("正文"),
//	    antmobile.ModalOnConfirm(func() {}))
func Modal(open *ui.Signal[bool], title string, opts ...ModalOption) ui.Element {
	if open == nil {
		panic("antmobile.Modal: open signal must not be nil")
	}
	cfg := modalConfig{okText: loc().Ok}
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

	// 所有用户关闭路径共用：先关弹层，再回收宿主条目，然后回调应用。
	dismiss := func(cancel bool, action func()) {
		open.Set(false)
		if cfg.afterClose != nil {
			cfg.afterClose()
		}
		if cancel && cfg.onCancel != nil {
			cfg.onCancel()
		}
		if action != nil {
			action()
		}
		if cfg.onClose != nil {
			cfg.onClose()
		}
	}

	return Popup(open, func() {
		if cfg.closeIcon {
			icon := ui.ButtonBase().Style(
				s.Position(s.Absolute), s.Right(dip8), s.Top(dip8),
				s.Padding(dip4),
				s.Background(s.Transparent),
				s.Align(s.Center), s.Justify(s.Center),
			)
			icon.Label(loc().Close)
			icon.Children(func() {
				Icon(IconCloseOutline, IconColor(tok.Weak), IconSizeDIP(18))
			})
			icon.OnClick(func() {
				dismiss(true, nil)
			})
		}
		body := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.PaddingTop(dip20),
			// modal.css: max-height 70vh（相对窗口，而不是相对自适应内容高度；
			// Percent(70) 在 CenterPopup 的 auto 高度里会把正文/按钮裁掉约 30%，
			// 恰好裁没次按钮「取消」）。
			s.MaxHeight(func() float32 {
				h := c.Size().Get().Height
				if h <= 0 {
					return 600
				}
				return h * 0.7
			}),
			s.Overflow(s.Clip),
		).Role(ui.RoleDialog)
		if title != "" {
			body.Label(title)
		} else if cfg.content != "" {
			body.Label(cfg.content)
		}
		if cfg.content != "" {
			body.Description(cfg.content)
		}
		body.OverlayShortcut(0, ui.KeyEscape, func() {
			dismiss(true, nil)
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
					s.Shrink(0),
				)
			}
			if cfg.content != "" {
				// 正文是弹层里唯一的可滚动区（modal.css：.adm-modal-content
				// max-height:70vh; overflow-y:auto）：标题、按钮区不参与收缩，
				// 超出 70vh 的内容滚动而不是被 Clip 裁掉。
				scroll := ui.ScrollView().Style(
					s.AlignSelf(s.Stretch),
					s.Grow(1),
					s.Shrink(1),
					s.MinHeight(0),
				)
				scroll.Children(func() {
					row := ui.Row().Style(
						s.AlignSelf(s.Stretch),
						s.Justify(s.Center),
						s.Padding(0, dip12, dip12, dip12),
					)
					row.Children(func() {
						ui.Text(cfg.content).Style(
							s.TextColor(tok.Text),
							s.FontSize(font15),
							s.LineHeight(1.4),
						)
					})
				})
			}
			// 按钮区：纵向堆叠，间距 20px，内边距 8px 12px 12px。
			footer := ui.Column().Style(
				s.Padding(dip8, dip12, dip12, dip12),
				s.Gap(dip20),
				s.AlignSelf(s.Stretch),
				s.Shrink(0),
			)
			footer.Children(func() {
				primary := ui.ButtonBase().Style(
					s.Padding(dip11, dip12),
					s.Background(tok.Primary),
					s.Radius(tok.RadiusS),
					s.BorderWidth(1),
					s.BorderColor(tok.Primary),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.AlignSelf(s.Stretch),
					s.Pressed(s.Background(darken(tok.Primary, 0.08))),
				)
				primary.Children(func() {
					ui.Text(cfg.okText).Style(
						s.TextColor(tok.TextLightSolid),
						s.FontSize(font18),
						s.LineHeight(25.0/18.0),
						s.SingleLine(true),
					)
				})
				primary.OnClick(func() {
					dismiss(false, cfg.onOk)
				})
				if cfg.cancel != "" {
					secondary := ui.ButtonBase().Style(
						s.Padding(0, dip12),
						s.Background(s.Transparent),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.AlignSelf(s.Stretch),
						s.Pressed(s.Opacity(0.7)),
					)
					secondary.Children(func() {
						ui.Text(cfg.cancel).Style(
							s.TextColor(tok.Primary),
							s.FontSize(font18),
							s.LineHeight(25.0/18.0),
							s.SingleLine(true),
						)
					})
					secondary.OnClick(func() {
						dismiss(true, nil)
					})
				}
			})
		})
	}, PopupPositionOf(PopupCenter), PopupCloseOnMaskClick(cfg.closeOnMask), PopupOnClose(func() {
		dismiss(true, nil)
	}))
}

// imperativeModal 是 ModalShow / ModalAlert / ModalConfirm 的窗口级宿主
// 入口：窗口内惰性确保宿主（Apply/Sub 预装或首次调用补装），事件回调也能弹；
// 窗口上下文意外缺失时保留组件 fallback。
func imperativeModal(title string, opts []ModalOption) ui.Element {
	c := dialogCurrentContext()
	if c != nil {
		if h := ensureDialogHost(c); h != nil {
			theme := dialogCallTheme(c, h)
			open := ui.NewSignal(true)
			req := &dialogRequest{open: open, modal: true, theme: theme}
			req.mount = func() {
				all := make([]ModalOption, 0, len(opts)+1)
				all = append(all, opts...)
				all = append(all, modalAfterClose(func() { h.removeRequest(req) }))
				mountDialogRequest(req.theme, func() { Modal(open, title, all...) })
			}
			c.After(0, func() {
				h.addRequest(req)
				if !h.rendering {
					installDialogHost()
				}
			})
			return ui.Element{}
		}
	}
	return Modal(ui.NewSignal(true), title, opts...)
}

// ModalShow 命令式模态框（antd-mobile Modal.show）。窗口内可从事件回调
// 直接调用（Apply/Sub 预装宿主或首次调用惰性安装）。主题取调用处的窗口
// 主题；仅在 Sub 内由输入事件同步触发的回调里调用时捕获 Sub 的局部主题，
// 异步回调（c.After / goroutine）里只有窗口主题。
func ModalShow(title, content string, opts ...ModalOption) ui.Element {
	all := append([]ModalOption{ModalContent(content)}, opts...)
	return imperativeModal(title, all)
}

// ModalAlert 命令式确认模态框（antd-mobile Modal.alert）。
func ModalAlert(title, content string, opts ...ModalOption) ui.Element {
	return ModalShow(title, content, opts...)
}

// ModalConfirm 命令式确认 + 取消模态框（antd-mobile Modal.confirm）。
func ModalConfirm(title, content string, opts ...ModalOption) ui.Element {
	all := append([]ModalOption{ModalContent(content), ModalCancelText(loc().Cancel)}, opts...)
	return imperativeModal(title, all)
}
