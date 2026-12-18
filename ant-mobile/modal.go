package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Modal（antd-mobile v5.43.0 Modal 自建，docs/design/16 §6.6）。
//
// 与 Dialog 语义不同：Modal 的按钮区纵向堆叠（主按钮整宽 + 可选次按钮），
// 关闭图标可选；Dialog 是横排平分按钮。包级 ModalShow/ModalAlert/
// ModalConfirm 映射 antd-mobile 静态方法（docs/design/16 §4.4）。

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

// modalCardWidth 居中弹窗宽度（与 Dialog 同基准）。
const modalCardWidth = float32(280)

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
	sp := tok.Spacing
	font18, font15 := tok.FontSize(10), tok.FontSize(7)

	return Popup(open, func() {
		card := ui.Column().Style(
			s.Width(modalCardWidth),
			s.Background(tok.Background),
			s.Radius(tok.RadiusL),
			s.Align(s.Center),
			s.PaddingTop(sp*5),
			s.AlignSelf(s.Center),
		)
		card.Children(func() {
			if cfg.closeIcon {
				icon := ui.ButtonBase().Style(
					s.Position(s.Absolute), s.Right(sp*2), s.Top(sp*2),
					s.Background(s.Transparent),
				)
				icon.Children(func() {
					Icon(IconCloseOutline, IconColor(tok.Weak), IconSizeDIP(18))
				})
				icon.OnClick(func() {
					open.Set(false)
					if cfg.onCancel != nil {
						cfg.onCancel()
					}
				})
			}
			if title != "" {
				ui.Text(title).Style(
					s.TextColor(tok.Text),
					s.FontSize(font18),
					s.FontWeight(600),
					s.Padding(0, sp*3),
					s.MarginBottom(sp*2),
					s.AlignSelf(s.Center),
				)
			}
			if cfg.content != "" {
				ui.Text(cfg.content).Style(
					s.TextColor(tok.Text),
					s.FontSize(font15),
					s.Padding(0, sp*3, sp*3),
					s.AlignSelf(s.Center),
				)
			}
			// 按钮区：纵向堆叠（modal.less footer）。
			footer := ui.Column().Style(
				s.Padding(sp*2, sp*3, sp*3),
				s.Gap(sp*2),
				s.AlignSelf(s.Stretch),
			)
			footer.Children(func() {
				primary := ui.ButtonBase().Style(
					s.Height(sp*6.5),
					s.Background(tok.Primary),
					s.Radius(tok.RadiusM),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.AlignSelf(s.Stretch),
					s.Pressed(s.Background(tok.Primary)),
				)
				primary.Children(func() {
					ui.Text(cfg.okText).Style(
						s.TextColor(tok.TextLightSolid),
						s.FontSize(font18),
						s.SingleLine(true),
					)
				})
				primary.OnClick(func() {
					open.Set(false)
					if cfg.onOk != nil {
						cfg.onOk()
					}
				})
				if cfg.cancel != "" {
					secondary := ui.ButtonBase().Style(
						s.Height(sp*6.5),
						s.Background(s.Transparent),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.AlignSelf(s.Stretch),
					)
					secondary.Children(func() {
						ui.Text(cfg.cancel).Style(s.TextColor(tok.Text), s.FontSize(font18), s.SingleLine(true))
					})
					secondary.OnClick(func() {
						open.Set(false)
						if cfg.onCancel != nil {
							cfg.onCancel()
						}
					})
				}
			})
		})
	}, PopupPositionOf(PopupCenter), PopupCloseOnMaskClick(cfg.closeOnMask))
}

// ModalShow 命令式模态框（antd-mobile Modal.show）。
func ModalShow(title, content string, opts ...ModalOption) ui.Element {
	open := ui.NewSignal(true)
	all := append([]ModalOption{ModalContent(content)}, opts...)
	return Modal(open, title, all...)
}

// ModalAlert 命令式确认模态框（antd-mobile Modal.alert）。
func ModalAlert(title, content string, opts ...ModalOption) ui.Element {
	return ModalShow(title, content, opts...)
}

// ModalConfirm 命令式确认 + 取消模态框（antd-mobile Modal.confirm）。
func ModalConfirm(title, content string, opts ...ModalOption) ui.Element {
	open := ui.NewSignal(true)
	all := append([]ModalOption{ModalContent(content), ModalCancelText(loc().Cancel)}, opts...)
	return Modal(open, title, all...)
}
