package antmobile

import (
	"sync"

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
	header       string
	footer       func()
	footerSubmit func(submit func())
	onSubmit     func()
	vertical     bool
}

// FormHeader 表单头文案。
func FormHeader(text string) FormOption { return func(c *formConfig) { c.header = text } }

// FormFooter 底部区闭包（提交按钮等）。
//
// 旧式用法下，若 footer 内的 Button 没有自己的 ButtonOnClick，Form 会把
// FormOnSubmit 自动接到这个按钮的点击 / 键盘激活上；按钮自带 OnClick 的
// 常规按钮（如「重置」）不会触发提交。footer 内放多个按钮或需要把提交
// 接到自定义控件时，请改用 FormFooterSubmit 显式传入 submit。
func FormFooter(fn func()) FormOption { return func(c *formConfig) { c.footer = fn } }

// FormFooterSubmit 显式构建底部区并把 submit 回调交给闭包：提交按钮直接
// 用 ButtonOnClick(submit)（键盘 Enter 同样有效），重置按钮只绑定自己的
// 回调，互不干扰：
//
//	antmobile.Form(items,
//	    antmobile.FormFooterSubmit(func(submit func()) {
//	        antmobile.Button("重置", antmobile.ButtonOnClick(reset))
//	        antmobile.Button("提交", antmobile.ButtonColor(antmobile.ColorPrimary),
//	            antmobile.ButtonBlock(), antmobile.ButtonOnClick(submit))
//	    }),
//	    antmobile.FormOnSubmit(save))
//
// 同时设置 FormFooterSubmit 与 FormFooter 时以 FormFooterSubmit 为准。
func FormFooterSubmit(build func(submit func())) FormOption {
	return func(c *formConfig) { c.footerSubmit = build }
}

// FormOnSubmit 提交回调：由 FormFooterSubmit 显式传入的 submit 触发；旧式
// FormFooter 中无自身 OnClick 的提交按钮也会自动绑定（见 FormFooter）。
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
		if cfg.footer != nil || cfg.footerSubmit != nil {
			footer := ui.Column().Style(
				s.Padding(dip20, dip12),
				s.AlignSelf(s.Stretch),
			)
			submit := func() {
				if cfg.onSubmit != nil {
					cfg.onSubmit()
				}
			}
			footer.Children(func() {
				if cfg.footerSubmit != nil {
					cfg.footerSubmit(submit)
					return
				}
				// 旧式 FormFooter：无自身 OnClick 的 Button 在构建期自动继承
				// 提交回调（Button 优先读取该作用域；多个按钮互不影响，键盘
				// 激活也走 Button 的 OnClick，不再用 footer 级指针监听——那会
				// 把重置按钮和空白区点击也算成提交）。
				if cfg.onSubmit != nil {
					pushFormSubmitScope(c, submit)
					defer popFormSubmitScope(c)
				}
				cfg.footer()
			})
		}
	})
	return root
}

// formSubmitScopes 记录当前正在构建的旧式 Form footer 的提交回调。以
// *ui.Context 分桶（一个窗口一个上下文），构建期同步 push/pop；Button 只在
// 自己的 ButtonOnClick 未设置时继承，避免干扰 footer 内的重置 / 取消按钮。
var formSubmitScopes = struct {
	sync.Mutex
	byContext map[*ui.Context][]func()
}{byContext: map[*ui.Context][]func(){}}

func pushFormSubmitScope(c *ui.Context, submit func()) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	formSubmitScopes.byContext[c] = append(formSubmitScopes.byContext[c], submit)
}

func popFormSubmitScope(c *ui.Context) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) <= 1 {
		delete(formSubmitScopes.byContext, c)
		return
	}
	formSubmitScopes.byContext[c] = stack[:len(stack)-1]
}

func activeFormSubmit(c *ui.Context) func() {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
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
