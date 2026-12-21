package ant

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Form 表单（antd Form）：标签在上、控件在下的纵向表单容器，内部用
// FormItem 排布：
//
//	name, email := ui.NewSignal(""), ui.NewSignal("")
//	ant.Form(func() {
//	    ant.FormItem("用户名", func() { ant.TextInput(name) },
//	        ant.FormItemRequired())
//	    ant.FormItem("邮箱", func() { ant.TextInput(email) },
//	        ant.FormItemHelp("用于接收通知"))
//	})
//
// 布局与校验上下文会跨 ant.Sub 以及 ui.Show / ui.Dynamic 延迟构建的子树
// 继承。注意：在 Form 子树里直接用 ui.Themed 换到另一主题（不经 ant.Sub）
// 会切断这份主题作用域——同步构建的 FormItem 仍由内部栈兜底，但之后延迟
// 重建的 FormItem 会退回纵向默认布局与静态初始校验态。需要局部主题时请用
// ant.Sub。
func Form(fn func(), opts ...FormOption) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	cfg := &formConfig{labelWidth: 24}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	formLayoutsPush(cfg)
	defer formLayoutsPop()
	// 表单布局上下文随局部主题作用域传下去：ui.Show / ui.Dynamic 在之后重建
	// 的 FormItem 仍能读到当前表单的布局与标签列宽，而不是退回纵向默认。
	scope := childScopeTheme(t, func(sc *buildScope) { sc.form = cfg })
	if cfg.layout == FormLayoutInline {
		row := scopeThemed(scope).Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.End),
			s.Background(s.Transparent),
		)
		row.Children(fn)
		return row
	}
	form := scopeThemed(scope).Style(s.Width(s.Fill), s.Background(s.Transparent))
	form.Children(func() {
		ui.Form(fn).Style(s.Width(s.Fill))
	})
	return form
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
// sidebarSel / sidebarDepth / checkboxGroup / formItemState 等构建期全局
// 状态统一带锁，避免「同一种栈语义一边加锁一边不加」的契约分歧。
//
// 模型说明：这些栈是进程级、单线程构建模型的一部分——与 MyGo 的 UI/信号图
// 一致（非窗口线程构建元素会在 ui.Current panic，并行测试需先 ui.TakeTurn）。
// 锁保护的是 -race 视角的数据竞争与测试并行边界，不提供「多 goroutine 同时
// 构建不同视图时的会话隔离」；契约测试见 ant/concurrency_contract_test.go。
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
// 按声明顺序取第一条不通过的规则作为错误文案。提供 FormItemValue 时随其
// 读取的信号即时校验（v2 用 ui.NewMemo + ui.Show 刷新错误文案）。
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

// FormItemValue 提供该字段当前值，用于按 FormItemRules 即时校验。v2 传入
// 读取信号的函数即可让校验实时跟随（如 sig.Get）；FormItem 用 ui.NewMemo
// 跟随它读到的信号，错误文案经 ui.Show 实时刷新：
//
//	ant.FormItem("邮箱", func() { ant.TextInput(email) },
//	    ant.FormItemRequired(),
//	    ant.FormItemValue(email.Get),
//	    ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "邮箱格式不正确"}))
func FormItemValue(get func() string) FormItemOption {
	return func(c *formItemConfig) { c.value = get }
}

// FormItemRules 即时校验规则（按顺序取第一条失败文案，替代 help 显示；
// 随 FormItemValue 读取的信号刷新）。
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
//	ant.FormItem("结束日期", func() { ant.TextInput(end) },
//	    ant.FormItemValue(end.Get),
//	    ant.FormItemDepends(
//	        map[string]func() string{"start": start.Get},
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
//	ant.FormItem("用户名", func() { ant.TextInput(name) })
func FormItem(label string, fn func(), opts ...FormItemOption) ui.Element {
	c := ui.Current()
	cfg := &formItemConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	// 即时校验：有取值函数时按当前值计算错误文案——调用方传读取信号的函数
	// （如 sig.Get）即可让错误实时跟随（v2 用 ui.NewMemo 跟随它读到的信号，
	// 不再每帧轮询）；错误优先于帮助文字。FormItemRequired 的星号同时也是
	// 「必填」校验（对齐 antd：required 是 rules 的一项，只显示星号不校验会
	// 让「标了必填却放行空值」）。
	errOf := func() string {
		errText := cfg.err
		if cfg.value != nil {
			v := cfg.value()
			if errText == "" && cfg.required && strings.TrimSpace(v) == "" {
				errText = loc().FormRequired
			}
			if errText == "" {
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
		return errText
	}
	// errMemo 只在提供了 FormItemValue 时创建：memo 跟随取值 / 依赖函数读到的
	// 信号，错误文案经 ui.Show + ui.Text(memo.Get) 响应式刷新。
	var errMemo *ui.Memo[string]
	if cfg.value != nil {
		errMemo = ui.NewMemo(errOf)
	}

	fc := (*formConfig)(nil)
	if sc := buildScopeOf(t); sc != nil && sc.form != nil {
		fc = sc.form
	}
	if fc == nil {
		fc = currentForm()
	}

	// 标签行：水平表单右对齐并定宽；纵向表单靠左、占满一行。
	labelRow := func() ui.Element {
		rowAttrs := []s.Attr{s.Align(s.Center), s.Gap(t.Space(1))}
		if fc.layout == FormLayoutHorizontal {
			// 水平：标签右对齐、定宽且与控件同高。
			rowAttrs = append(rowAttrs,
				s.Width(t.Space(fc.labelWidth)),
				s.Height(internal.ControlHeight(t, Middle)),
				s.Justify(s.End),
			)
		}
		row := ui.Row().Style(rowAttrs...)
		row.Children(func() {
			// antd 必填星号在标签文字之前（label 的 ::before），星号后留
			// 4px 间距；顺序反了会渲染成「用户名 *」。
			if cfg.required {
				ui.Text("*").Style(s.TextColor(s.Palette.Danger), s.FontSize(t.FontSize), s.SingleLine(true))
			}
			ui.Text(label).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
		})
		return row
	}

	// 控件在校验失败的 FormItem 内时自动显示错误描边（antd validateStatus 传递）。
	// 有 FormItemValue 时同时把实时校验结果以 live 形式挂到构建上下文，子控件
	// 将其绑定到 Invalid 状态 / 动态样式，错误描边随输入即时更新；无取值函数
	// 时保持创建期快照。
	invalidState := formItemInvalidState{static: cfg.err != ""}
	if errMemo != nil {
		// 创建时快照：Untrack 只读一次，不建立绑定（也不计为未跟踪读取）。
		invalidState = formItemInvalidState{
			static: ui.Untrack(errOf) != "",
			live:   func() bool { return errMemo.Get() != "" },
		}
	}
	// 校验态的构建上下文同样随局部主题作用域传递：FormItem 的内容经 ui.Show /
	// ui.Dynamic 延迟重建时，子控件仍能读到这里的 live 校验结果。
	invScope := childScopeTheme(t, func(sc *buildScope) {
		st := invalidState
		sc.invalid = &st
	})
	run := func() {
		prev := formItemInvalidPush(invalidState)
		// defer 恢复：用户内容闭包 panic 时错误标志不得残留到后续构建。
		defer formItemInvalidPush(prev)
		scopeThemed(invScope).Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Background(s.Transparent)).Children(fn)
	}

	messages := func() {
		// antd help / extra：12px、colorTextDescription；校验失败时错误替代帮助。
		fontSize := internal.FontText(t, 0.86)
		if errMemo == nil {
			if cfg.help != "" && cfg.err == "" {
				ui.Text(cfg.help).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(fontSize))
			}
			if cfg.err != "" {
				ui.Text(cfg.err).Style(s.TextColor(s.Palette.Danger), s.FontSize(fontSize))
			}
			return
		}
		ui.Show(
			func() bool { return errMemo.Get() != "" },
			func() {
				ui.Text(errMemo.Get).Style(s.TextColor(s.Palette.Danger), s.FontSize(fontSize))
			},
			func() {
				if cfg.help != "" {
					ui.Text(cfg.help).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(fontSize))
				}
			},
		)
	}

	if fc.layout == FormLayoutInline {
		// 行内：每个字段是一个自适应宽度的小行，外层 Form 用 Wrap 排列。
		field := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)))
		field.Children(func() {
			labelRow()
			ctrl := ui.Column().Style(s.Width(t.Space(40)), s.Gap(t.Space(1)))
			ctrl.Children(func() {
				run()
				messages()
			})
		})
		return field
	}

	// 纵向 / 水平布局的字段容器（行内布局不用它——此前它建在 inline 分支之前，
	// 空的 FillWidth 列留在 Form 的 Wrap 行里，把每个字段挤成独占一行并多出空行）。
	itemAttrs := []s.Attr{
		s.Width(s.Fill),
		s.Gap(t.Space(1)),
		s.Margin(0, 0, t.Space(3), 0), // 与 ui.Form 的 Gap(12) 合计 24px（antd marginBottom LG）
	}
	if fc.layout == FormLayoutHorizontal {
		// 水平：左标签 + 右侧控件列；标签行高 = 控件高度并垂直居中（antd label
		// height: controlHeight），与控件对齐而不随帮助文字下沉。
		// 字段容器本身不设内间距（v1 item.Gap(0)）。
		itemAttrs = append(itemAttrs, s.Gap(0))
	}
	item := ui.Column().Style(itemAttrs...)

	if fc.layout == FormLayoutHorizontal {
		item.Children(func() {
			row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(t.Space(2)))
			row.Children(func() {
				labelRow()
				right := ui.Column().Style(s.Grow(1), s.Gap(t.Space(1)))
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
