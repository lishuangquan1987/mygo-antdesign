package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionSheet（antd-mobile v5.43.0 ActionSheet 封装，docs/design/16 §6.6）。
//
// 视觉规格（action-sheet.css）：底部 Popup 顶部两角 8px 圆角并裁切；
// extra 居中弱色 15px、18px 12px 内边距、下 1px 描边；动作项块级居中白底、
// 16px 内边距、名称 18px（危险项 Danger、粗体项加粗）、描述 14px 弱色
// 上边距 4px、每项下 1px 描边、按压底色 Border、禁用 40%；取消区
// FillContent 灰底、上内边距 8px，内部取消按钮白底 16px 内边距（仅
// ActionSheetCancelText 非空时显示）；底部默认 SafeArea。动作点击默认不
// 自动关闭（antd closeOnAction=false，需 ActionSheetCloseOnAction(true)）。

// ActionSheetAction 描述一个动作项。
type ActionSheetAction struct {
	// Text 动作文字。
	Text string
	// Description 次行描述（可省）。
	Description string
	// Danger 危险动作（文字 Danger 色）。
	Danger bool
	// Bold 文字加粗（antd-mobile 常把确定项加粗）。
	Bold bool
	// Disabled 禁用（40%、不响应）。
	Disabled bool
	// Key 点击回调（弹层是否自动关闭由 ActionSheetCloseOnAction 决定，默认否）。
	Key func()
}

// ActionSheetOption 定制动作面板。
type ActionSheetOption func(*actionSheetConfig)

type actionSheetConfig struct {
	extra         string
	cancelText    string
	onClose       func()
	closeOnAction bool
	safeArea      bool
}

// ActionSheetExtra 顶部描述行。
func ActionSheetExtra(text string) ActionSheetOption {
	return func(c *actionSheetConfig) { c.extra = text }
}

// ActionSheetCancelText 取消按钮文字（默认空 = 不显示取消区，与 antd-mobile 同）。
func ActionSheetCancelText(text string) ActionSheetOption {
	return func(c *actionSheetConfig) { c.cancelText = text }
}

// ActionSheetCloseOnAction 点击动作后自动关闭（antd-mobile 默认 false）。
func ActionSheetCloseOnAction(b bool) ActionSheetOption {
	return func(c *actionSheetConfig) { c.closeOnAction = b }
}

// ActionSheetSafeArea 底部垫出系统安全区（默认 true，与 antd-mobile 同）。
func ActionSheetSafeArea(b bool) ActionSheetOption {
	return func(c *actionSheetConfig) { c.safeArea = b }
}

// ActionSheetOnClose 关闭回调（选动作 / 点遮罩 / 点取消都会触发）。
func ActionSheetOnClose(fn func()) ActionSheetOption {
	return func(c *actionSheetConfig) { c.onClose = fn }
}

// ActionSheet 受控动作面板（开合由信号绑定，内容切片驱动）：
//
//	open := ui.NewSignal(false)
//	antmobile.ActionSheet(open, []antmobile.ActionSheetAction{
//	    {Text: "拍照", Key: func() {}},
//	    {Text: "从相册选择", Key: func() {}},
//	    {Text: "删除", Danger: true, Key: func() {}},
//	}, antmobile.ActionSheetExtra("选择操作"))
func ActionSheet(open *ui.Signal[bool], actions []ActionSheetAction, opts ...ActionSheetOption) ui.Element {
	if open == nil {
		panic("antmobile.ActionSheet: open signal must not be nil")
	}
	cfg := actionSheetConfig{safeArea: true}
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
	font18, font14, font15 := tok.FontSize10, tok.FontSize6, tok.FontSize7

	close := func(fn func()) {
		open.Set(false)
		if cfg.onClose != nil {
			cfg.onClose()
		}
		if fn != nil {
			fn()
		}
	}
	closeOnAction := func(fn func()) {
		if fn != nil {
			fn()
		}
		if cfg.closeOnAction {
			close(nil)
		}
	}

	return Popup(open, func() {
		root := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.Background(tok.Background),
		).Role(ui.RoleDialog)
		if cfg.extra != "" {
			root.Label(cfg.extra)
		}
		root.OverlayShortcut(0, ui.KeyEscape, func() { close(nil) })
		root.Children(func() {
			if cfg.extra != "" {
				row := ui.Row().Style(
					s.AlignSelf(s.Stretch),
					s.Justify(s.Center),
					s.Padding(dip18, dip12),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(tok.Border),
				)
				row.Children(func() {
					ui.Text(cfg.extra).Style(
						s.TextColor(tok.Weak),
						s.FontSize(font15),
					)
				})
			}
			for i := range actions {
				a := &actions[i]
				item := ui.ButtonBase().Style(
					s.Direction(s.Vertical),
					s.Padding(dip16),
					s.AlignSelf(s.Stretch),
					s.Background(tok.Background),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(tok.Border),
				)
				if !a.Disabled {
					item.Style(s.Pressed(s.Background(tok.Border)))
				} else {
					item.Style(s.Opacity(0.4))
				}
				item.Children(func() {
					color := tok.Text
					if a.Danger {
						color = tok.Danger
					}
					txt := ui.Text(a.Text).Style(
						s.TextColor(color),
						s.FontSize(font18),
						s.SingleLine(true),
					)
					if a.Bold {
						txt.Style(s.FontWeight(700))
					}
					if a.Description != "" {
						ui.Text(a.Description).Style(
							s.TextColor(tok.Weak),
							s.FontSize(font14),
							s.PaddingTop(dip4),
						)
					}
				})
				item.Disabled(a.Disabled).DimDisabled(false)
				item.Label(a.Text)
				if a.Description != "" {
					item.Description(a.Description)
				}
				if !a.Disabled {
					item.OnClick(func() { closeOnAction(a.Key) })
				}
			}
			// 取消区：仅 cancelText 非空时出现（FillContent 灰底、上 8px 间隙、白色按钮）。
			if cfg.cancelText != "" {
				cancelWrap := ui.Column().Style(
					s.AlignSelf(s.Stretch),
					s.Background(tok.FillContent),
					s.PaddingTop(dip8),
				)
				cancelWrap.Children(func() {
					btn := ui.ButtonBase().Style(
						s.Padding(dip16),
						s.AlignSelf(s.Stretch),
						s.Background(tok.Background),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Pressed(s.Background(tok.Border)),
					)
					btn.Children(func() {
						ui.Text(cfg.cancelText).Style(
							s.TextColor(tok.Text),
							s.FontSize(font18),
							s.SingleLine(true),
						)
					})
					btn.OnClick(func() { close(nil) })
				})
			}
			if cfg.safeArea {
				SafeArea(SafeAreaBottom)
			}
		})
	},
		PopupPositionOf(PopupBottom),
		popupTopRadius(8),
		PopupCloseOnMaskClick(true),
		PopupOnClose(cfg.onClose),
	)
}
