package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Form / FormItem（antd-mobile v5.43.0 自建，docs/design/16 §6.5）。
//
// 视觉规格（form.css / form-item.css）：Form 内部由 List 承载（行左内边距
// 16px、content 右内边距 12px、body 仅上下 1px 边）；每项 content 顶边为
// 1px 分隔线（首项与 body 上边合并）；主区上下 12px。水平布局 label 作
// prefix：宽 6.8em（17px 字号下 115.6px）、右内边距 12px、上下 12px、
// TextSecondary 色、行高 1.5；必填星号绝对定位 left -0.6em、Danger 色、
// SimSun。垂直布局 label 在主区顶部：15px、下边距 4px。child 区为
// flex 且子项 flex:auto；错误文案 Danger、警告 Warning，均上边距 4px；
// footer 内边距 20px 12px。校验状态由应用侧信号驱动（Invalid 高亮+文案）。

// FormItemConfig 描述一个表单项。
type FormItemConfig struct {
	// Label 左侧标签（水平布局作 prefix，垂直布局作标题）。
	Label string
	// Required 必填标记（label 前红色星号）。
	Required bool
	// Invalid 错误态（输入高亮 + 错误文案红字）。
	Invalid bool
	// InvalidText 错误文案（Invalid 时显示）。
	InvalidText string
	// Help 帮助文案（错误文案优先于它）。
	Help string
	// Child 控件区内容闭包（Input / Picker 行等）。
	Child func()
}

// FormOption 定制表单容器。
type FormOption func(*formConfig)

type formConfig struct {
	header   string
	footer   func()
	onSubmit func()
	vertical bool
}

// FormHeader 表单头文案。
func FormHeader(text string) FormOption { return func(c *formConfig) { c.header = text } }

// FormFooter 底部区闭包（提交按钮等）。
func FormFooter(fn func()) FormOption { return func(c *formConfig) { c.footer = fn } }

// FormOnSubmit 提交回调（footer 里的按钮触发）。
func FormOnSubmit(fn func()) FormOption { return func(c *formConfig) { c.onSubmit = fn } }

// FormVertical 垂直布局（label 在控件上方，15px + 4px 下边距；默认水平
// 布局 label 在左侧作 prefix，宽 6.8em）。
func FormVertical(b bool) FormOption { return func(c *formConfig) { c.vertical = b } }

// Form 表单容器（项切片驱动；提交按钮由 FormFooter 提供）：
//
//	antmobile.Form([]antmobile.FormItemConfig{
//	    {Label: "姓名", Required: true, Child: func() { antmobile.Input(name) }},
//	}, antmobile.FormFooter(func() { antmobile.Button("提交", ...) }))
func Form(items []FormItemConfig, opts ...FormOption) ui.Element {
	cfg := formConfig{}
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
	font15 := tok.FontSize7

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
	root.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(font15),
				s.Padding(dip8, dip12, dip8, dip16),
				s.AlignSelf(s.Stretch),
			)
		}
		if len(items) > 0 {
			// List body：仅上下 1px 边、背景 Background、裁切圆角/内线。
			body := ui.Column().Style(
				s.AlignSelf(s.Stretch),
				s.Background(tok.Background),
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Overflow(s.Clip),
			)
			body.Children(func() {
				for i := range items {
					formItem(&items[i], tok, cfg.vertical, i > 0)
				}
			})
		}
		if cfg.footer != nil {
			footer := ui.Column().Style(
				s.Padding(dip20, dip12),
				s.AlignSelf(s.Stretch),
			)
			footer.Children(cfg.footer)
			if cfg.onSubmit != nil {
				// 子按钮会消费自己的点击（不冒泡），用 ObserveInput 在捕获相
				// 监看 footer 内的按下 / 释放在其内，模拟提交按钮的点击。
				pressed := false
				footer.ObserveInput(func(ev ui.InputEvent) {
					switch ev.Kind {
					case ui.InputPointerDown:
						if ev.Button == 0 {
							pressed = true
						}
					case ui.InputPointerUp:
						b := footer.Bounds()
						inside := ev.X >= 0 && ev.Y >= 0 && ev.X <= b.W && ev.Y <= b.H
						if pressed && inside && !ev.Canceled {
							cfg.onSubmit()
						}
						pressed = false
					}
				})
			}
		}
	})
	return root
}

// formItemLabel 渲染 label 文本与必填星号。
func formItemLabel(text string, required bool, fontSize float32, tok *MobileToken) ui.Element {
	box := ui.Box().Style(
		s.Position(s.Relative),
		s.TextColor(tok.TextSecondary),
		s.FontSize(fontSize),
		s.LineHeight(1.5),
		s.AlignSelf(s.Start),
	)
	box.Children(func() {
		if required {
			ui.Text("*").Style(
				s.Position(s.Absolute),
				s.Left(-fontSize*0.6),
				s.Top(0),
				s.TextColor(tok.Danger),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
			)
		}
		ui.Text(text).Style(
			s.TextColor(tok.TextSecondary),
			s.FontSize(fontSize),
			s.LineHeight(1.5),
		)
	})
	return box
}

// formItem 渲染一行表单项（label 列 + 控件列，或垂直布局的 label + 控件）。
func formItem(item *FormItemConfig, tok *MobileToken, vertical bool, withTopBorder bool) {
	font17, font13, font15 := tok.FontSize9, tok.FontSizeMain, tok.FontSize7
	row := ui.Box().Style(
		s.PaddingStart(dip16),
		s.Background(tok.Background),
		s.LineHeight(1.5),
		s.Position(s.Relative),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		content := ui.Row().Style(
			s.Align(s.Stretch),
			s.PaddingEnd(dip12),
			s.BorderColor(tok.Border),
		)
		if withTopBorder {
			content.Style(s.BorderWidth(1, 0, 0, 0))
		}
		content.Children(func() {
			if !vertical && item.Label != "" {
				// 水平布局：label 作 prefix，内容宽 6.8em + 右内边距 12px。
				labelCol := ui.Box().Style(
					s.Width(font17*6.8+12),
					s.Shrink(0),
					s.Padding(dip12, dip12, dip12, 0),
				)
				labelCol.Children(func() {
					formItemLabel(item.Label, item.Required, font17, tok)
				})
			}
			main := ui.Column().Style(
				s.Grow(1), s.Shrink(1),
				s.Padding(dip12, 0),
				s.MinWidth(0),
			)
			main.Children(func() {
				if vertical {
					if item.Label != "" {
						label := formItemLabel(item.Label, item.Required, font15, tok)
						label.Style(s.MarginBottom(dip4))
					}
				}
				if item.Child != nil {
					// child 区 display:flex，普通位置子项 flex:auto。
					childWrap := ui.Row().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch), s.Align(s.Center))
					childWrap.Children(item.Child)
				}
				// 错误文案优先于帮助文案。
				text := item.Help
				helpColor := tok.Weak
				if item.Invalid {
					text = item.InvalidText
					helpColor = tok.Danger
				}
				if text != "" {
					ui.Text(text).Style(
						s.TextColor(helpColor),
						s.FontSize(font13),
						s.LineHeight(1.5),
						s.MarginTop(dip4),
					)
				}
			})
		})
	})
}
