package ant

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Form 表单（antd Form）：标签在上、控件在下的纵向表单容器，内部用
// FormItem 排布：
//
//	ant.Form(c, func() {
//	    ant.FormItem(c, "用户名", func() { ant.TextInput(c, &app.name) },
//	        ant.FormItemRequired())
//	    ant.FormItem(c, "邮箱", func() { ant.TextInput(c, &app.email) },
//	        ant.FormItemHelp("用于接收通知"))
//	})
func Form(fn func(), opts ...FormOption) ui.Element {
	c := ui.Current()
	t := c.Theme()
	cfg := &formConfig{labelWidth: 24}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	formLayoutsPush(cfg)
	defer formLayoutsPop()
	if cfg.layout == FormLayoutInline {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(3)), style.Align(style.End))
		row.Children(fn)
		return row
	}
	return ui.Form(fn).Style(style.Width(style.Fill))
}

// FormOption 定制表单布局。
type FormOption func(*formConfig)

// FormLayoutKind 表单布局（antd layout）。
type FormLayoutKind string

const (
	// FormLayoutVertical 纵向（默认）：标签在上、控件在下。
	FormLayoutVertical FormLayoutKind = ""
	// FormLayoutHorizontal 水平：标签右对齐占固定宽度（FormLabelWidth，默认
	// 24 单位），控件占剩余宽度。
	FormLayoutHorizontal FormLayoutKind = "horizontal"
	// FormLayoutInline 行内：字段横向排列并自动换行，适合工具条式的筛选条件。
	FormLayoutInline FormLayoutKind = "inline"
)

type formConfig struct {
	layout     FormLayoutKind
	labelWidth float32 // 标签列宽（主题单位），水平布局时生效
}

// FormLayout 设置表单布局（antd layout）：FormLayoutVertical（默认）/
// FormLayoutHorizontal / FormLayoutInline。
func FormLayout(l FormLayoutKind) FormOption { return func(c *formConfig) { c.layout = l } }

// FormLabelWidth 水平布局时标签列的宽度（主题单位数，默认 24）。
func FormLabelWidth(units float32) FormOption {
	return func(c *formConfig) { c.labelWidth = units }
}

// formLayouts 表单布局栈：FormItem 在构建期间读取栈顶配置。与
// sidebarSel / sidebarDepth 一样带锁——虽然构建期约定在 UI 线程，统一
// 加锁避免「同一种栈语义一边加锁一边不加」的并发契约分歧。
var formLayouts struct {
	mu      sync.Mutex
	layouts []*formConfig
}

func formLayoutsPush(cfg *formConfig) {
	formLayouts.mu.Lock()
	formLayouts.layouts = append(formLayouts.layouts, cfg)
	formLayouts.mu.Unlock()
}

func formLayoutsPop() {
	formLayouts.mu.Lock()
	formLayouts.layouts = formLayouts.layouts[:len(formLayouts.layouts)-1]
	formLayouts.mu.Unlock()
}

// currentForm 取当前表单配置（未在 Form 内调用时返回纵向默认）。
func currentForm() *formConfig {
	formLayouts.mu.Lock()
	defer formLayouts.mu.Unlock()
	if n := len(formLayouts.layouts); n > 0 {
		return formLayouts.layouts[n-1]
	}
	return &formConfig{}
}

// FormItemOption 定制 FormItem。
type FormItemOption func(*formItemConfig)

type formItemConfig struct {
	required bool
	help     string
	err      string
	value    func() string
	rules    []FormRule
	// depends 跨字段依赖（antd dependencies + validator 的轻量等价物）：
	// deps 为字段名 → 取值函数，dependFn 在当前值与依赖值下返回错误文案。
	depends  map[string]func() string
	dependFn func(cur string, deps map[string]string) string
}

// FormRule 一条校验规则（antd Form rules 的轻量模型）：各字段可组合，
// 按声明顺序取第一条不通过的规则作为错误文案。即时模式下每帧校验。
type FormRule struct {
	// Required 必填（去掉首尾空白后非空）。
	Required bool
	// MinLen / MaxLen 字符数（按 rune 计，0 表示不限制）。
	MinLen, MaxLen int
	// Pattern 正则匹配；不匹配时的文案用 Message（留空时用默认提示）。
	Pattern *regexp.Regexp
	// Check 自定义判定；返回 false 即失败。
	Check func(string) bool
	// Message 统一错误文案（留空时按规则生成默认文案）。
	Message string
}

// validate 返回错误文案；通过时为空串。
func (r FormRule) validate(v string) string {
	msg := r.Message
	s := strings.TrimSpace(v)
	if r.Required && s == "" {
		if msg == "" {
			msg = loc().FormRequired
		}
		return msg
	}
	if s == "" {
		return ""
	}
	if r.MinLen > 0 && utf8.RuneCountInString(s) < r.MinLen {
		if msg == "" {
			msg = sprintf(loc().FormMinLenFormat, r.MinLen)
		}
		return msg
	}
	if r.MaxLen > 0 && utf8.RuneCountInString(s) > r.MaxLen {
		if msg == "" {
			msg = sprintf(loc().FormMaxLenFormat, r.MaxLen)
		}
		return msg
	}
	if r.Pattern != nil && !r.Pattern.MatchString(s) {
		if msg == "" {
			msg = loc().FormPattern
		}
		return msg
	}
	if r.Check != nil && !r.Check(s) {
		if msg == "" {
			msg = loc().FormCheck
		}
		return msg
	}
	return ""
}

// FormItemRequired 显示必填标记「*」（antd required，红色）。同时提供
// FormItemValue 时还执行必填校验：值为空显示「必填」错误文案（antd 中
// required 属于 rules）。
func FormItemRequired() FormItemOption {
	return func(c *formItemConfig) { c.required = true }
}

// FormItemHelp 控件下方的帮助文字（antd extra / help）。
func FormItemHelp(s string) FormItemOption {
	return func(c *formItemConfig) { c.help = s }
}

// FormItemErrorText 控件下方的错误文字（antd validateStatus="error"）。
// 优先级最高：设置了它时 FormItemRules 的失败文案与「必填」默认文案都不
// 再显示（值为空且 Required 时同样被本选项覆盖）。
func FormItemErrorText(s string) FormItemOption {
	return func(c *formItemConfig) { c.err = s }
}

// FormItemValue 提供该字段当前值，用于按 FormItemRules 即时校验：
//
//	ant.FormItem(c, "邮箱", func() { ant.TextInput(c, &app.email) },
//	    ant.FormItemRequired(),
//	    ant.FormItemValue(func() string { return app.email }),
//	    ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "邮箱格式不正确"}))
func FormItemValue(get func() string) FormItemOption {
	return func(c *formItemConfig) { c.value = get }
}

// FormItemRules 逐帧校验规则（按顺序取第一条失败文案，替代 help 显示）。
// 需同时提供 FormItemValue 提供当前值，否则规则不执行（仅 Required 星号
// 的必填校验不受此限制）。
func FormItemRules(rules ...FormRule) FormItemOption {
	return func(c *formItemConfig) { c.rules = append(c.rules, rules...) }
}

// FormItemDepends 跨字段校验（antd dependencies + validator）：deps 为
// 「字段名 → 取值函数」，fn 在当前值与依赖值下返回错误文案（空串通过）。
// 在必填与 Rules 之后执行，适合「结束日期 ≥ 开始日期」「两次密码一致」
// 这类联动判定。需同时提供 FormItemValue 提供当前值，否则不执行：
//
//	ant.FormItem(c, "结束日期", func() { … },
//	    ant.FormItemValue(func() string { return app.end }),
//	    ant.FormItemDepends(
//	        map[string]func() string{"start": func() string { return app.start }},
//	        func(cur string, deps map[string]string) string {
//	            if deps["start"] > cur {
//	                return "结束日期不能早于开始日期"
//	            }
//	            return ""
//	        }))
func FormItemDepends(deps map[string]func() string, fn func(cur string, deps map[string]string) string) FormItemOption {
	return func(c *formItemConfig) { c.depends, c.dependFn = deps, fn }
}

// FormItem 表单项（antd Form.Item，纵向布局）：标签（+ 红色必填星号）+
// 控件（+ 帮助/错误文字），项间距 24px：
//
//	ant.FormItem(c, "用户名", func() { ant.TextInput(c, &app.name) })
func FormItem(label string, fn func(), opts ...FormItemOption) ui.Element {
	c := ui.Current()
	cfg := &formItemConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// 即时校验：有取值函数时每帧计算，错误优先于帮助文字。FormItemRequired
	// 的星号同时也是「必填」校验（对齐 antd：required 是 rules 的一项，
	// 只显示星号不校验会让「标了必填却放行空值」）。
	errText := cfg.err
	if cfg.value != nil {
		v := cfg.value()
		if cfg.required && strings.TrimSpace(v) == "" {
			errText = loc().FormRequired
		} else if errText == "" {
			for _, r := range cfg.rules {
				if msg := r.validate(v); msg != "" {
					errText = msg
					break
				}
			}
		}
		if errText == "" && len(cfg.depends) > 0 && cfg.dependFn != nil {
			deps := make(map[string]string, len(cfg.depends))
			for k, get := range cfg.depends {
				deps[k] = get()
			}
			errText = cfg.dependFn(v, deps)
		}
	}

	fc := currentForm()

	// 标签行：水平表单右对齐并定宽；纵向表单靠左、占满一行。
	labelRow := func() ui.Element {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1)))
		if fc.layout == FormLayoutHorizontal {
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			row.Width(t.Space(fc.labelWidth)).Height(internal.ControlHeight(t, Middle)).Justify(style.End)
		}
		row.Children(func() {
			// antd 必填星号在标签文字之前（label 的 ::before），星号后留
			// 4px 间距；顺序反了会渲染成「用户名 *」。
			if cfg.required {
				ui.Text("*").Style(style.TextColor(style.Palette.Danger), style.FontSize(t.FontSize), style.SingleLine(true))
			}
			ui.Text(label).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
		})
		return row
	}

	// 控件在校验失败的 FormItem 内时自动显示错误描边（antd validateStatus 传递）。
	run := func() {
		prev := formItemInvalidGet()
		formItemInvalidSet(errText != "")
		// defer 恢复：用户内容闭包 panic 时错误标志不得残留到同帧 / 后续帧。
		defer formItemInvalidSet(prev)
		fn()
	}

	messages := func() {
		// antd help / extra：12px、colorTextDescription。
		if cfg.help != "" && errText == "" {
			ui.Text(cfg.help).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(internal.FontText(t, 0.86)))
		}
		if errText != "" {
			ui.Text(errText).Style(style.TextColor(style.Palette.Danger), style.FontSize(internal.FontText(t, 0.86)))
		}
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if fc.layout == FormLayoutInline {
		// 行内：每个字段是一个自适应宽度的小行，外层 Form 用 Wrap 排列。
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(2)))
		field.Children(func() {
			labelRow()
			// TODO(mygo 1.0): .Width(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ctrl := ui.Column().Style(style.Width(t.Space(40)), style.Gap(t.Space(1)))
			ctrl.Children(func() {
				run()
				messages()
			})
		})
		return field
	}

	// 纵向 / 水平布局的字段容器（行内布局不用它——此前它建在 inline 分支之前，
	// 空的 FillWidth 列留在 Form 的 Wrap 行里，把每个字段挤成独占一行并多出空行）。
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Margin(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	item := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Margin(0, 0, t.Space(3), 0)) // 与 ui.Form 的 Gap(12) 合计 24px（antd marginBottom LG）

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if fc.layout == FormLayoutHorizontal {
		// 水平：左标签 + 右侧控件列；标签行高 = 控件高度并垂直居中（antd label
		// height: controlHeight），与控件对齐而不随帮助文字下沉。
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		item.Gap(t.Space(0))
		item.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(t.Space(2)))
			row.Children(func() {
				labelRow()
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				right := ui.Column().Style(style.Grow(1), style.Gap(t.Space(1)))
				right.Children(func() {
					run()
					messages()
				})
			})
		})
		return item
	}

	item.Children(func() {
		labelRow()
		run()
		messages()
	})
	return item
}

// Fieldset 字段分组（antd Form 内的分组 / Fieldset）。
func Fieldset(legend string, fn func()) ui.Element {
	return ui.Fieldset(legend, fn)
}
