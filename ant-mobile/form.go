package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Form / FormItem（antd-mobile v5.43.0 Form 自建，docs/design/16 §6.5）。
//
// 视觉规格（form.less）：复用 List 行样式（行内 16/12px 内边距、1px 行分隔）；
// FormItem 是「左侧 label + 右侧控件」的行；footer 20px 12px 内边距放提交区。
// 校验状态由应用侧信号驱动（Invalid 高亮 + 错误文案）。

// FormItemConfig 描述一个表单项。
type FormItemConfig struct {
	// Label 左侧标签。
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
}

// FormHeader 表单头文案。
func FormHeader(text string) FormOption { return func(c *formConfig) { c.header = text } }

// FormFooter 底部区闭包（提交按钮等）。
func FormFooter(fn func()) FormOption { return func(c *formConfig) { c.footer = fn } }

// FormOnSubmit 提交回调（footer 里的按钮触发）。
func FormOnSubmit(fn func()) FormOption { return func(c *formConfig) { c.onSubmit = fn } }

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
	sp := tok.Spacing
	font17, font13, font15 := tok.FontSize(9), tok.FontSizeMain, tok.FontSize(7)

	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(font15),
				s.Padding(sp*2, sp*3),
				s.AlignSelf(s.Start),
			)
		}
		body := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.Background(tok.Background),
			s.BorderWidth(1), s.BorderColor(tok.Border),
		)
		body.Children(func() {
			for i := range items {
				item := &items[i]
				formItem(item, tok, sp, font17, font13, i > 0)
			}
		})
		if cfg.footer != nil {
			footer := ui.Column().Style(
				s.Padding(sp*5, sp*3),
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

// formItem 渲染一行表单项（label 列 + 控件列）。
func formItem(item *FormItemConfig, tok *MobileToken, sp, font17, font13 float32, withTopBorder bool) {
	row := ui.Row().Style(
		s.Padding(sp*3, sp*3, sp*3, sp*4),
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
	)
	if withTopBorder {
		row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tok.Border))
	}
	row.Children(func() {
		// label 列：固定宽（form.less --prefix-width: 6.8em ≈ 6.8 × 13px）。
		labelCol := ui.Row().Style(s.Shrink(0), s.Width(sp*22), s.Align(s.Center))
		labelCol.Children(func() {
			ui.Row().Style(s.Gap(sp * 0.5)).Children(func() {
				if item.Required {
					ui.Text("*").Style(s.TextColor(tok.Danger), s.FontSize(font17))
				}
				ui.Text(item.Label).Style(
					s.TextColor(tok.Text),
					s.FontSize(font17),
					s.SingleLine(true),
				)
			})
		})
		// 控件列。
		childCol := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(sp*0.5))
		childCol.Children(func() {
			if item.Child != nil {
				item.Child()
			}
			// 错误态：Invalid 时显示 InvalidText（或回退 Help）红字；
			// 无错误时 Help 作灰色辅助说明。
			text := item.Help
			helpColor := tok.Weak
			if item.Invalid {
				text = item.InvalidText
				helpColor = tok.Danger
			}
			if text != "" {
				ui.Text(text).Style(s.TextColor(helpColor), s.FontSize(font13))
			}
		})
	})
}
