package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionSheet（antd-mobile v5.43.0 ActionSheet 封装，docs/design/16 §6.6）。
//
// 视觉规格（action-sheet.less）：底部弹层、顶部两角 8px 圆角；extra 描述行
// 弱色 15px、18px 12px 内边距、下描边；动作项白底 16px 内边距、文字 18px、
// 描述 14px 弱色、危险项文字 Danger、按压底色 Border；取消区 FillContent
// 灰底。Mask 点击关闭。复用 ui/mobile 的手势能力不由 Sheet 承担——这里用
// ui.Show + ui.Overlay 自绘以完全控制 antd-mobile 外观。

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
	// Key 点击回调；点击后弹层自动关闭。
	Key func()
}

// ActionSheetOption 定制动作面板。
type ActionSheetOption func(*actionSheetConfig)

type actionSheetConfig struct {
	extra      string
	cancelText string
	onClose    func()
}

// ActionSheetExtra 顶部描述行。
func ActionSheetExtra(text string) ActionSheetOption {
	return func(c *actionSheetConfig) { c.extra = text }
}

// ActionSheetCancelText 取消按钮文字（空 = Locale 默认「取消」）。
func ActionSheetCancelText(text string) ActionSheetOption {
	return func(c *actionSheetConfig) { c.cancelText = text }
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
	cfg := actionSheetConfig{cancelText: loc().Cancel}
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
	font18, font14, font15 := tok.FontSize(10), tok.FontSize(6), tok.FontSize(7)
	radius8 := tok.RadiusM

	ui.Show(open, func() {
		ui.Overlay(func() {
			Mask(MaskOnClick(func() {
				open.Set(false)
				if cfg.onClose != nil {
					cfg.onClose()
				}
			}))
			panel := ui.Column().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
				s.Radius(radius8, radius8, 0, 0), // 顶部两角圆（底部弹层）
				s.Background(tok.Background),
				s.AlignSelf(s.Stretch),
			)
			panel.Children(func() {
				if cfg.extra != "" {
					ui.Text(cfg.extra).Style(
						s.TextColor(tok.Weak),
						s.FontSize(font15),
						s.Padding(sp*4.5, sp*3),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border),
						s.AlignSelf(s.Stretch),
					)
				}
				for i := range actions {
					a := &actions[i]
					row := ui.ButtonBase().Style(
						s.Padding(sp*4),
						s.Background(tok.Background),
						s.AlignSelf(s.Stretch),
						s.Pressed(s.Background(tok.Border)),
					)
					row.Children(func() {
						col := ui.Column().Style(s.Align(s.Center), s.AlignSelf(s.Stretch))
						col.Children(func() {
							nameColor := tok.Text
							if a.Danger {
								nameColor = tok.Danger
							}
							txt := ui.Text(a.Text).Style(s.TextColor(nameColor), s.FontSize(font18), s.SingleLine(true))
							if a.Bold {
								txt.Style(s.FontWeight(600))
							}
							if a.Description != "" {
								ui.Text(a.Description).Style(
									s.TextColor(tok.Weak),
									s.FontSize(font14),
									s.PaddingTop(sp),
								)
							}
						})
					})
					row.Disabled(a.Disabled).DimDisabled(false)
					if a.Disabled {
						row.Style(s.Opacity(0.4))
					} else {
						row.OnClick(func() {
							open.Set(false)
							if cfg.onClose != nil {
								cfg.onClose()
							}
							if a.Key != nil {
								a.Key()
							}
						})
					}
					// 动作项之间 1px 分隔（首项无，其余顶边线）。
					if i > 0 {
						row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tok.Border))
					}
				}
				cancel := ui.Column().Style(
					s.Padding(sp*2, 0, sp*4),
					s.Background(tok.FillContent),
					s.AlignSelf(s.Stretch),
				)
				cancel.Children(func() {
					btn := ui.ButtonBase().Style(
						s.Padding(sp*4),
						s.Background(s.Transparent),
						s.AlignSelf(s.Stretch),
					)
					btn.Children(func() {
						ui.Text(cfg.cancelText).Style(s.TextColor(tok.Text), s.FontSize(font18), s.SingleLine(true))
					})
					btn.OnClick(func() {
						open.Set(false)
						if cfg.onClose != nil {
							cfg.onClose()
						}
					})
				})
			})
		})
	})
	// 返回一个不可见的触发锚（MyGo 的 Show 要求在视图内注册）；语义占位。
	return ui.Box()
}
