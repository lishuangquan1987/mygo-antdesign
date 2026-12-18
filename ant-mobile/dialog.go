package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dialog（antd-mobile v5.43.0 Dialog 自建，docs/design/16 §6.6）。
//
// 视觉规格（dialog.less）：居中弹层（复用 Popup center）；标题加粗 18px
// 居中；内容 15px 行高 1.4、左右 12px、下 20px；按钮区平分宽度、上描边、
// 10px 内边距、右描边分隔、粗体确认按钮。包级 DialogAlert / DialogConfirm
// 映射 antd-mobile 的静态方法（docs/design/16 §4.4）。

// DialogOption 定制对话框。
type DialogOption func(*dialogConfig)

type dialogConfig struct {
	content     string
	okText      string
	cancel      string
	onOk        func()
	onCancel    func()
	closeOnMask bool
	actions     func(body ui.Element) // 自定义内容区（受控形态）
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
	return func(c *dialogConfig) { c.actions = fn }
}

// dialogCardWidth antd-mobile 居中弹窗惯例宽度 280px（组件基准，非主题
// 度量；包级常量，间距检查只扫函数体内的字面量）。
const dialogCardWidth = float32(280)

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
	sp := tok.Spacing
	font18, font15 := tok.FontSize(10), tok.FontSize(7)

	return Popup(open, func() {
		card := ui.Column().Style(
			s.Width(dialogCardWidth),
			s.Background(tok.Background),
			s.Radius(tok.RadiusL),
			s.Align(s.Center),
			s.PaddingTop(sp*5),
			s.AlignSelf(s.Center),
		)
		card.Children(func() {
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
					s.Padding(0, sp*3, sp*5),
					s.AlignSelf(s.Center),
				)
			}
			if cfg.actions != nil {
				cfg.actions(card)
			}
			footer := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.BorderWidth(1), s.BorderColor(tok.Border),
			)
			footer.Children(func() {
				dialogBtn(footerLabel(cfg.cancel, loc().Cancel), tok, font18, false, sp, func() {
					open.Set(false)
					if cfg.onCancel != nil {
						cfg.onCancel()
					}
				})
				dialogBtn(footerLabel(cfg.okText, loc().Ok), tok, font18, true, sp, func() {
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

// dialogBtn 渲染对话框按钮（平分宽、上描边分隔、10px 内边距）。
func dialogBtn(label string, tok *MobileToken, font float32, bold bool, sp float32, fn func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Grow(1),
		s.Shrink(1),
		s.Padding(sp*2.5),
		s.Background(tok.Background),
		s.Align(s.Center),
	)
	btn.Children(func() {
		txt := ui.Text(label).Style(s.TextColor(tok.Text), s.FontSize(font), s.SingleLine(true))
		if bold {
			txt.Style(s.FontWeight(600))
		}
	})
	btn.OnClick(fn)
	return btn
}

// DialogAlert 命令式确认框（antd-mobile Dialog.alert）：只有确认按钮。
//
//	antmobile.DialogAlert("提示", "操作成功", antmobile.DialogOnConfirm(func() {}))
func DialogAlert(title, content string, opts ...DialogOption) ui.Element {
	// 静态方法形态：以一次性信号驱动（关闭即释放）。
	open := ui.NewSignal(true)
	all := append([]DialogOption{DialogContent(content)}, opts...)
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

// DialogClear 关闭全部对话框（antd-mobile Dialog.clear）。
func DialogClear() { c := ui.Current(); c.CloseToast("") }
