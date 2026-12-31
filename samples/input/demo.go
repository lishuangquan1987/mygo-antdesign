// Package input 提供文本录入类控件的示例。
package input

import (
	_ "embed"
	"fmt"
	"regexp"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回文本录入控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "输入框",
		Package:  "ant",
		Category: samples.CatInput,
		Summary:  "Input / TextArea / SearchInput / NumberInput / DateInput / TimeInput：聚焦描边、禁用、前缀后缀；TimeInput 可点时钟按钮打开 HH/MM 面板。",
		Samples: []samples.Sample{
			{
				Title:       "基础输入框",
				Description: "单行输入，占位提示；聚焦时描边切换为焦点色。",
				Code:        samples.Extract(demoSrc, "basic"),
				View:        Basic,
			},
			{
				Title:       "多行文本",
				Description: "默认行数与占位提示。",
				Code:        samples.Extract(demoSrc, "textarea"),
				View:        TextAreaDemo,
			},
			{
				Title:       "搜索框与数字输入",
				Description: "SearchInput 回车提交：默认白底描边图标按钮，SearchEnterButton 切主色实底；NumberInput 限定范围与步长。",
				Code:        samples.Extract(demoSrc, "search"),
				View:        SearchDemo,
			},
			{
				Title:       "尺寸与状态",
				Description: "大 / 中 / 小三档；密码、禁用、带前缀。",
				Code:        samples.Extract(demoSrc, "states"),
				View:        States,
			},
			{
				Title:       "日期与时间",
				Description: "DateInput 日期选择与 TimeInput 时间选择：点击右侧时钟按钮打开 HH/MM 面板；仍可键盘分段输入、↑↓ 步进。",
				Code:        samples.Extract(demoSrc, "picker"),
				View:        PickerDemo,
			},
			{
				Title:       "表单",
				Description: "纵向标签 + 必填星号 + 非必填字段的可选文案（FormRequiredMarkOptional）+ 错误文字。",
				Code:        samples.Extract(demoSrc, "form"),
				View:        FormDemo,
			},
			{
				Title:       "表单即时校验",
				Description: "表单级 FormValidateMessages 模板（${label}/${min}/${max}/${pattern}）驱动 Required/MinLen/MaxLen/Pattern 文案；FormItemRules 随输入即时校验，错误替代帮助文字。",
				Code:        samples.Extract(demoSrc, "formrules"),
				View:        FormRulesDemo,
				Page:        "Form",
			},
			{
				Title:       "自动补全",
				Description: "Autocomplete 保留键入内容，同时给出候选建议。",
				Code:        samples.Extract(demoSrc, "autocomplete"),
				View:        AutoCompleteDemo,
			},
			{
				Title:       "颜色选择",
				Description: "ColorPicker 色块 + 展开面板，也可直接用常驻 ColorPanel。",
				Code:        samples.Extract(demoSrc, "color"),
				View:        ColorDemo,
			},
			{
				Title:       "取色块",
				Description: "ColorPicker 触发器（32px 描边框 + 24px 色块），点击展开取色面板。",
				Code:        samples.Extract(demoSrc, "colorwell"),
				View:        ColorWellDemo,
			},
			{
				Title:       "数字步进（NumberInput）",
				Description: "NumberInput 按钮按 NumberStep 步进，可用 Up/DownIcon 自定义字形；HandleVisible() 让按钮常显，controls(false) 隐藏按钮后键盘 ↑/↓ 仍可调。",
				Code:        samples.Extract(demoSrc, "stepper"),
				View:        NumberStepperDemo,
				Page:        "NumberInput",
			},
			{
				Title:       "提及（Mentions）",
				Description: "Mentions 输入 @ 弹出候选，选中后插入。",
				Code:        samples.Extract(demoSrc, "mentions"),
				View:        MentionsDemo,
			},
			{
				Title:       "多行禁用",
				Description: "禁用的多行文本，保持内容不可编辑。",
				Code:        samples.Extract(demoSrc, "textareadisabled"),
				View:        TextAreaDisabledDemo,
				Page:        "TextArea",
			},
			{
				Title:       "输入尺寸",
				Description: "Size 三档尺寸：小 / 中 / 大。",
				Code:        samples.Extract(demoSrc, "inputsize"),
				View:        InputSizeDemo,
				Page:        "TextInput",
			},
			{
				Title:       "只读输入",
				Description: "InputReadOnly 只读态，内容可选中不可编辑。",
				Code:        samples.Extract(demoSrc, "readonly"),
				View:        ReadOnlyDemo,
				Page:        "TextInput",
			},
			{
				Title:       "单行字数上限",
				Description: "InputMaxLength 限定单行输入长度；InputShowCount 在框内右侧显示 n / max。",
				Code:        samples.Extract(demoSrc, "maxlen1"),
				View:        MaxLenInputDemo,
				Page:        "TextInput",
			},
			{
				Title:       "多行行数",
				Description: "TextAreaRows 控制 TextArea 初始高度。",
				Code:        samples.Extract(demoSrc, "rows"),
				View:        RowsDemo,
				Page:        "TextArea",
			},
			{
				Title:       "数字禁用",
				Description: "禁用的数字输入框，当前值保持可见。",
				Code:        samples.Extract(demoSrc, "numberdisabled"),
				View:        NumberDisabledDemo,
				Page:        "NumberInput",
			},
			{
				Title:       "日期禁用",
				Description: "禁用的日期选择器，选中日期保持可见。",
				Code:        samples.Extract(demoSrc, "datedisabled"),
				View:        DateDisabledDemo,
				Page:        "DateInput",
			},
			{
				Title:       "日期校验态",
				Description: "Invalid(true) 显示错误描边；TimeInput / DateRangePicker 同样支持，Warning() 为警告色。",
				Code:        samples.Extract(demoSrc, "dateinvalid"),
				View:        DateInvalidDemo,
				Page:        "DateInput",
			},
			{
				Title:       "时间禁用",
				Description: "禁用的时间选择器，选中时间保持可见；不显示时钟按钮，点击右侧也不会展开面板。",
				Code:        samples.Extract(demoSrc, "timedisabled"),
				View:        TimeDisabledDemo,
				Page:        "TimeInput",
			},
			{
				Title:       "自动补全禁用",
				Description: "禁用的自动补全输入框。",
				Code:        samples.Extract(demoSrc, "autocompletedisabled"),
				View:        AutoCompleteDisabledDemo,
				Page:        "Autocomplete",
			},
			{
				Title:       "前缀与后缀",
				Description: "InputPrefix / InputSuffix 在输入框两端放图标或文字。",
				Code:        samples.Extract(demoSrc, "presuffix"),
				View:        PreSuffixDemo,
				Page:        "TextInput",
			},
			{
				Title:       "密码框",
				Description: "PasswordInput 掩码显示，聚焦可编辑。",
				Code:        samples.Extract(demoSrc, "password"),
				View:        PasswordDemo,
				Page:        "TextInput",
			},
			{
				Title:       "字数限制",
				Description: "InputMaxLength 限定字数，多行文本同样适用。",
				Code:        samples.Extract(demoSrc, "maxlength"),
				View:        MaxLengthDemo,
				Page:        "TextArea",
			},
			{
				Title:       "必填与帮助",
				Description: "FormItemRequired 星号 + FormItemHelp 帮助文字 + FormItemExtraContent 富内容（链接）+ FormItemErrorText 错误。",
				Code:        samples.Extract(demoSrc, "formhelp"),
				View:        FormHelpDemo,
				Page:        "Form",
			},
			{
				Title:       "数字输入尺寸",
				Description: "NumberInput 小 / 大两档尺寸与禁用（中档为默认）。",
				Code:        samples.Extract(demoSrc, "numsize"),
				View:        NumSizeDemo,
				Page:        "NumberInput",
			},
			{
				Title:       "基础日历",
				Description: "Calendar 月历浏览与选择，受控 *ui.Signal[time.Time]。",
				Code:        samples.Extract(demoSrc, "calendarbasic"),
				View:        CalendarBasicDemo,
				Page:        "Calendar",
			},
			{
				Title:       "日期尺寸",
				Description: "DateInput 小 / 大两档尺寸（中档为默认）。",
				Code:        samples.Extract(demoSrc, "datesize"),
				View:        DateSizeDemo,
				Page:        "DateInput",
			},
			{
				Title:       "时间尺寸",
				Description: "TimeInput 小 / 大两档尺寸（中档为默认）；点击右侧时钟按钮打开 HH/MM 面板，仍可键盘分段输入、↑↓ 步进。",
				Code:        samples.Extract(demoSrc, "timesize"),
				View:        TimeSizeDemo,
				Page:        "TimeInput",
			},
			{
				Title:       "搜索框尺寸",
				Description: "SearchInput 小 / 大两档尺寸（中档为默认）。",
				Code:        samples.Extract(demoSrc, "searchsize"),
				View:        SearchSizeDemo,
				Page:        "SearchInput",
			},
			{
				Title:       "内联标签",
				Description: "AriaLabel 提供无障碍名称，可见标签用 Text 内联显示。",
				Code:        samples.Extract(demoSrc, "inputlabel"),
				View:        InputLabelDemo,
				Page:        "TextInput",
			},
			{
				Title:       "变更回调",
				Description: "OnChange 在内容变化时触发回调。",
				Code:        samples.Extract(demoSrc, "onchanged"),
				View:        OnChangedDemo,
				Page:        "TextInput",
			},
			{
				Title:       "标签输入",
				Description: "TokenField 输入后回车成标签，带候选与占位文案。",
				Code:        samples.Extract(demoSrc, "tokenfield"),
				View:        TokenFieldDemo,
				Page:        "TokenField",
			},
			{
				Title:       "就地编辑",
				Description: "EditableText 点击文字或铅笔图标进入编辑，Enter / 失焦保存，Esc 取消。",
				Code:        samples.Extract(demoSrc, "editable"),
				View:        EditableDemo,
				Page:        "EditableText",
			},
			{
				Title:       "小数步长",
				Description: "DecimalInput 以 0.5 为步长递增。",
				Code:        samples.Extract(demoSrc, "decimalstep"),
				View:        DecimalStepDemo,
				Page:        "DecimalInput",
			},
			{
				Title:       "日历禁用",
				Description: "Calendar 禁用后仅浏览不可改。",
				Code:        samples.Extract(demoSrc, "caldisabled"),
				View:        CalendarDisabledDemo,
				Page:        "Calendar",
			},
			{
				Title:       "水平表单",
				Description: "FormLayoutHorizontal 标签右对齐定宽，控件占剩余宽度（antd 默认形态）。",
				Code:        samples.Extract(demoSrc, "formhorizontal"),
				View:        FormHorizontalDemo,
				Page:        "Form",
			},
			{
				Title:       "行内表单",
				Description: "FormLayoutInline 字段横向排列、自动换行，适合筛选条。",
				Code:        samples.Extract(demoSrc, "forminline"),
				View:        FormInlineDemo,
				Page:        "Form",
			},
			{
				Title:       "失焦校验",
				Description: "FormValidateTriggerOnBlur：邮箱/密码显式声明 FormItemValidateTriggerOnBlur，输入后点击别处才校验；确认密码用 FormItemValidateTriggerOnChange 逐项覆盖为即时校验，并经 FormItemDepends 与密码字段联动。",
				Code:        samples.Extract(demoSrc, "formrules2"),
				View:        FormRulesDemo2,
				Page:        "Form",
			},
			{
				Title:       "字段分组",
				Description: "Fieldset 用 Fieldset 把表单字段分成两组。",
				Code:        samples.Extract(demoSrc, "formgroups"),
				View:        FormGroupsDemo,
				Page:        "Form",
			},
			{
				Title:       "动态增删",
				Description: "表单字段可动态添加与删除，值保存在切片里。",
				Code:        samples.Extract(demoSrc, "formdynamic"),
				View:        FormDynamicDemo,
				Page:        "Form",
			},
			{
				Title:       "可清除输入",
				Description: "AllowClear 有内容时显示清除按钮。",
				Code:        samples.Extract(demoSrc, "inputclear"),
				View:        InputClearDemo,
				Page:        "TextInput",
			},
			{
				Title:       "可清除文本域",
				Description: "TextArea 同样支持清除。",
				Code:        samples.Extract(demoSrc, "textareaclear"),
				View:        TextAreaClearDemo,
				Page:        "TextArea",
			},
			{
				Title:       "数字带单位",
				Description: "NumberInput 用 InputSuffix 显示单位。",
				Code:        samples.Extract(demoSrc, "numunit"),
				View:        NumUnitDemo,
				Page:        "NumberInput",
			},
			{
				Title:       "前置/后置标签",
				Description: "InputAddonBefore / InputAddonAfter 在输入框两侧加灰色标签块，首尾相接成一组（antd addonBefore / addonAfter）。",
				Code:        samples.Extract(demoSrc, "inputaddon"),
				View:        InputAddonDemo,
				Page:        "TextInput",
			},
			{
				Title:       "校验状态",
				Description: "Invalid(true) / Warning 把描边与焦点环切换为错误 / 警告色（antd status）。",
				Code:        samples.Extract(demoSrc, "inputstatus"),
				View:        InputStatusDemo,
				Page:        "TextInput",
			},
			{
				Title:       "字数统计",
				Description: "TextArea 的 TextAreaShowCount 在右下角显示「当前 / 上限」（antd showCount）。",
				Code:        samples.Extract(demoSrc, "textareacount"),
				View:        TextAreaCountDemo,
				Page:        "TextArea",
			},
			{
				Title:       "表单内上传",
				Description: "FormItem 内嵌图片卡片上传，作为附件字段。",
				Code:        samples.Extract(demoSrc, "formupload"),
				View:        FormUploadDemo,
				Page:        "Form",
			},
			{
				Title:       "表单内日期",
				Description: "FormItem 内嵌日期与时间选择，水平布局。",
				Code:        samples.Extract(demoSrc, "formdate"),
				View:        FormDateDemo,
				Page:        "Form",
			},
			{
				Title:       "日期范围",
				Description: "DateRangePicker 两个日期框并排，起止倒挂时自动交换。",
				Code:        samples.Extract(demoSrc, "daterange"),
				View:        DateRangeDemo,
				Page:        "DateInput",
			},
			{
				Title:       "搜索框禁用",
				Description: "Disabled(true)：浅灰底、不可输入、搜索按钮同时禁用。",
				Code:        samples.Extract(demoSrc, "searchdisabled"),
				View:        SearchInputDisabledDemo,
				Page:        "SearchInput",
			},
			{
				Title:       "提及禁用",
				Description: "Disabled(true) 后不可输入，也不弹出候选。",
				Code:        samples.Extract(demoSrc, "mentionsdisabled"),
				View:        MentionsDisabledDemo,
				Page:        "Mentions",
			},
			{
				Title:       "标签输入禁用",
				Description: "Disabled(true)：已有标签仍显示，但不能新增或删除。",
				Code:        samples.Extract(demoSrc, "tokenfielddisabled"),
				View:        TokenFieldDisabledDemo,
				Page:        "TokenField",
			},
			{
				Title:       "就地编辑禁用",
				Description: "Disabled(true) 后点击不再进入编辑态。",
				Code:        samples.Extract(demoSrc, "editabledisabled"),
				View:        EditableTextDisabledDemo,
				Page:        "EditableText",
			},
			{
				Title:       "金额输入禁用",
				Description: "Disabled(true)：保持精度显示，不可编辑。",
				Code:        samples.Extract(demoSrc, "decimaldisabled"),
				View:        DecimalInputDisabledDemo,
				Page:        "DecimalInput",
			},
			{
				Title:       "取色器禁用",
				Description: "Disabled(true)：触发器底色变为 colorBgContainerDisabled、不可打开取色面板（色块仍显示当前颜色）。",
				Code:        samples.Extract(demoSrc, "colorpickerdisabled"),
				View:        ColorPickerDisabledDemo,
				Page:        "ColorPicker",
			},
			{
				Title:       "文本域三档尺寸",
				Description: "Size 三档：Small / Middle / Large；三个 TextArea 各用独立信号，可分别输入对照。",
				Code:        samples.Extract(demoSrc, "textareasizes"),
				View:        TextAreaSizesDemo,
			},
			{
				Title:       "自动补全三档尺寸",
				Description: "Size 三档：Small / Middle / Large；三个 Autocomplete 各用独立信号与独立候选。",
				Code:        samples.Extract(demoSrc, "autocompletesizes"),
				View:        AutoCompleteSizesDemo,
			},
			{
				Title:       "提及三档尺寸",
				Description: "Size 三档：Small / Middle / Large；三个 Mentions 各用独立信号。",
				Code:        samples.Extract(demoSrc, "mentionssizes"),
				View:        MentionsSizesDemo,
			},
		},
	}
}

// sample:basic
func Basic() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	name := ui.NewSignal("")
	col.Children(func() {
		ant.TextInput(name,
			ant.Placeholder("请输入姓名"),
			// 需要更高对比度时可用 ant.PlaceholderColor(c.Theme().TextMuted)。
			ant.AriaLabel("姓名"))
		ant.TextInput(name, ant.Disabled(true), ant.Placeholder("禁用状态"))
	})
}

// /sample

// sample:textarea
func TextAreaDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	bio := ui.NewSignal("")
	col.Children(func() {
		// 不传 TextAreaRows：使用默认的 3 行高度（行数见「多行行数」示例）。
		ant.TextArea(bio, ant.Placeholder("介绍一下自己"))
	})
}

// /sample

// sample:search
func SearchDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	q := ui.NewSignal("")
	q2 := ui.NewSignal("")
	port := ui.NewSignal(float64(8080))
	col.Children(func() {
		ant.SearchInput(q, ant.Placeholder("搜索…"), ant.OnSubmit(func() {
			ant.Message("搜索：" + q.Get())
		}))
		ant.SearchInput(q2, ant.SearchEnterButton(), ant.Placeholder("主色 Enter 按钮"))
		ant.NumberInput(port, ant.NumberRange(1, 65535), ant.InputPrefix(func() {
			ui.Text("端口").Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}))
	})
}

// /sample

// sample:states
func States() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	large, normal, password, amount := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	// 禁用态单独绑定一个空值：占位文字「禁用状态」不会与其他框共享的内容冲突。
	disabled := ui.NewSignal("")
	col.Children(func() {
		ant.TextInput(large, ant.Size(ant.Large), ant.Placeholder("大号"))
		ant.TextInput(normal, ant.Placeholder("默认"))
		ant.PasswordInput(password, ant.Size(ant.Small), ant.Placeholder("密码"))
		ant.TextInput(disabled, ant.Disabled(true), ant.Placeholder("禁用状态"))
		ant.TextInput(amount, ant.Placeholder("金额"), ant.InputPrefix(func() {
			ui.Text("¥").Style(s.TextColor(s.Palette.TextMuted))
		}))
	})
}

// /sample

// sample:picker
func PickerDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	date := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	start := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	col.Children(func() {
		ant.DateInput(date, ant.AriaLabel("日期"))
		ant.TimeInput(start, ant.AriaLabel("开始时间"),
			ant.TimeInputSteps(1, 1, 1), ant.TimeInputShowSecond(), ant.TimeInputShowNow(),
			ant.TimeInputNeedConfirm(), ant.TimeInputHideDisabledOptions(), ant.TimeInputUse12Hours(),
			ant.TimeInputDisabledHours(func() []int { return []int{0, 1, 2, 3, 4, 5, 6} }),
			ant.TimeInputDisabledMinutes(func(hour int) []int {
				if hour == 14 {
					return []int{0, 10, 20}
				}
				return nil
			}),
			ant.TimeInputDisabledSeconds(func(hour, minute int) []int {
				if hour == 14 && minute == 30 {
					return []int{1, 2, 3}
				}
				return nil
			}))
	})
}

// /sample

// sample:form
func FormDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	// 输入值放在信号里：视图只运行一次，信号让输入内容在更新之间保持。
	name := ui.NewSignal("")
	email := ui.NewSignal("")
	form := ant.NewFormInstance()
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("用户名", func() {
				ant.TextInput(name, ant.Placeholder("请输入用户名"))
			}, ant.FormItemRequired(),
				// label 旁的帮助图标：hover 或键盘聚焦图标显示说明，不影响输入/校验。
				ant.FormItemTooltip("支持中文、字母、数字，3–12 个字符"),
				ant.FormItemValueBinding(func() string { return name.Get() }, name.Set))
			ant.FormItem("邮箱", func() {
				ant.TextInput(email, ant.Placeholder("name@example.com"))
			}, ant.FormItemHelp("用于接收通知"), ant.FormItemErrorText("邮箱格式不正确"),
				// 常驻说明：即使静态错误覆盖了 help，extra 仍显示在错误下方。
				ant.FormItemExtra("仅用于登录与找回密码，不会公开显示"),
				ant.FormItemValueBinding(func() string { return email.Get() }, email.Set))
		}, ant.FormRequiredMark(ant.FormRequiredMarkOptional),
			ant.FormController(form), ant.FormOnFinish(nil),
			ant.FormOnFinishFailed(nil), ant.FormOnValidateFailed(nil))
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ant.Button("填入示例", ant.OnClick(func() {
				form.SetFieldValue("用户名", "张三")
				form.SetFieldsValue(map[string]string{"邮箱": "zhang@example.com"})
			}))
			ant.Button("重置校验", ant.OnClick(form.ResetFields))
		})
	})
}

// /sample

// sample:formrules
func FormRulesDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	user := ui.NewSignal("")
	mail := ui.NewSignal("")
	mailRe := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("用户名", func() {
				ant.TextInput(user, ant.Placeholder("3–12 个字符"))
			},
				ant.FormItemRequired(),
				ant.FormItemValue(func() string { return user.Get() }),
				// 不设 FormRule.Message：失败文案由 Form 级模板生成。
				ant.FormItemRules(ant.FormRule{MinLen: 3, MaxLen: 12}),
			)
			ant.FormItem("邮箱", func() {
				ant.TextInput(mail, ant.Placeholder("name@example.com"))
			},
				ant.FormItemRequired(),
				ant.FormItemValue(func() string { return mail.Get() }),
				ant.FormItemRules(ant.FormRule{Pattern: mailRe}),
				ant.FormItemHelp("校验通过时显示这段帮助文字"),
			)
		}, ant.FormValidateMessages(map[string]string{
			"required":   "请输入${label}",
			"string.min": "${label}至少 ${min} 个字符",
			"string.max": "${label}最多 ${max} 个字符",
			"pattern":    "${label}格式不正确",
			"default":    "${label}未通过校验",
		}))
	})
}

// /sample

// sample:autocomplete
func AutoCompleteDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	city := ui.NewSignal("")
	host.Children(func() {
		ant.Autocomplete(city, []string{"北京", "上海", "广州", "深圳"})
		// 空值不能渲染成「当前值：」这种悬空冒号，看起来像文字被裁掉。
		// 当前值随输入实时刷新：ant.Paragraph 只收静态文案，交给 ui.Dynamic 按信号重建。
		ui.Dynamic(func() {
			val := city.Get()
			if val == "" {
				val = "—"
			}
			ant.Paragraph("当前值："+val, ant.TextSecondary())
		})
	})
}

// /sample

// sample:color
func ColorDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(3) }))
	// 初始值取主题主色：亮色 #1677ff、暗色 #1668dc，避免暗色下演示
	// 硬编码亮色品牌色。
	// 取色面板按具体 RGB 工作，不认色板占位（s.Palette.Accent 直接放进信号会显示为黑色），
	// 初始化时解析成当前主题的主色；用 Untrack 做一次性快照读取。
	col := ui.NewSignal(ui.Untrack(func() s.Color { return c.Theme().Resolve(s.Palette.Accent) }))
	host.Children(func() {
		ant.ColorPicker(col)
		ant.Paragraph("色块可展开取色面板；也可直接使用常驻面板：", ant.TextSecondary())
		// 常驻面板靠左：与同页其它示例共用左对齐基准。
		panel := ui.Row().Style(s.Width(s.Fill))
		panel.Children(func() { ant.ColorPanel(col) })
	})
}

// /sample

// sample:mentions
func MentionsDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	reply := ui.NewSignal("")
	host.Children(func() {
		ant.Mentions(reply, []string{"张三", "李四", "王五"})
		// 空值显示「—」，避免出现「当前值：」这种悬空冒号。
		// 当前值随输入实时刷新：ant.Paragraph 只收静态文案，交给 ui.Dynamic 按信号重建。
		ui.Dynamic(func() {
			val := reply.Get()
			if val == "" {
				val = "—"
			}
			ant.Paragraph("输入 @ 触发候选；当前值："+val, ant.TextSecondary())
		})
	})
}

// /sample

// sample:textareadisabled
func TextAreaDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	bio := ui.NewSignal("这是一段禁用的自我介绍。")
	col.Children(func() {
		ant.TextArea(bio, ant.TextAreaRows(3), ant.Disabled(true))
	})
}

// /sample

// sample:numberdisabled
func NumberDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal(float64(42))
	col.Children(func() {
		ant.NumberInput(v, ant.Disabled(true))
	})
}

// /sample

// sample:daterange
func DateRangeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	from := ui.NewSignal(time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	to := ui.NewSignal(time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local))
	col.Children(func() {
		ant.DateRangePicker(from, to, ant.AriaLabel("日期范围"))
		ui.Text(func() string {
			return fmt.Sprintf("查询区间：%s ~ %s", from.Get().Format("2006-01-02"), to.Get().Format("2006-01-02"))
		}).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:datedisabled
func DateDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	date := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	col.Children(func() {
		ant.DateInput(date, ant.Disabled(true))
	})
}

// /sample

// sample:dateinvalid
func DateInvalidDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	date := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	col.Children(func() {
		ant.DateInput(date, ant.Invalid(true))
		ant.TimeInput(tm, ant.Warning())
	})
}

// /sample

// sample:timedisabled
func TimeDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	col.Children(func() {
		ant.TimeInput(tm, ant.Disabled(true))
	})
}

// /sample

// sample:autocompletedisabled
func AutoCompleteDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("上海")
	col.Children(func() {
		ant.Autocomplete(v, []string{"北京", "上海", "广州"}, ant.Disabled(true))
	})
}

// /sample

// sample:presuffix
func PreSuffixDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	site := ui.NewSignal("mygo.dev")
	price := ui.NewSignal("128")
	col.Children(func() {
		ant.TextInput(site,
			ant.InputPrefix(func() {
				ui.Text("https://").Style(s.TextColor(s.Palette.TextMuted))
			}),
			ant.InputSuffix(func() {
				ui.Text(".cn").Style(s.TextColor(s.Palette.TextMuted))
			}),
		)
		ant.TextInput(price,
			ant.InputPrefix(func() {
				ui.Text("¥").Style(s.TextColor(s.Palette.TextMuted))
			}),
			ant.InputSuffix(func() {
				ui.Text("RMB").Style(s.TextColor(s.Palette.TextMuted))
			}),
		)
	})
}

// /sample

// sample:password
func PasswordDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	pwd := ui.NewSignal("mygo-2026")
	col.Children(func() {
		ant.PasswordInput(pwd, ant.Placeholder("请输入密码"))
	})
}

// /sample

// sample:maxlength
func MaxLengthDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	bio := ui.NewSignal("")
	col.Children(func() {
		ant.TextArea(bio, ant.TextAreaRows(3), ant.InputMaxLength(120), ant.Placeholder("最多 120 字"))
	})
}

// /sample

// sample:inputsize
func InputSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal("小")
	b := ui.NewSignal("中")
	d := ui.NewSignal("大")
	col.Children(func() {
		ant.TextInput(a, ant.Size(ant.Small))
		ant.TextInput(b, ant.Size(ant.Middle))
		ant.TextInput(d, ant.Size(ant.Large))
	})
}

// /sample

// sample:readonly
func ReadOnlyDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("只读内容，可选中复制")
	col.Children(func() {
		ant.TextInput(v, ant.InputReadOnly(), ant.AriaLabel("只读"))
	})
}

// /sample

// sample:maxlen1
func MaxLenInputDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("")
	counted := ui.NewSignal("")
	col.Children(func() {
		ant.TextInput(v, ant.InputMaxLength(12), ant.Placeholder("最多 12 个字符"))
		ant.TextInput(counted, ant.InputMaxLength(12), ant.InputShowCount(), ant.Placeholder("带字数统计"))
	})
}

// /sample

// sample:rows
func RowsDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal("")
	b := ui.NewSignal("")
	col.Children(func() {
		ant.TextArea(a, ant.TextAreaRows(2), ant.Placeholder("两行"))
		ant.TextArea(b, ant.TextAreaRows(6), ant.Placeholder("六行"))
	})
}

// /sample

// sample:formhelp
func FormHelpDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	name := ui.NewSignal("")
	mail := ui.NewSignal("")
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("用户名", func() {
				ant.TextInput(name, ant.Placeholder("必填项"))
			}, ant.FormItemRequired(), ant.FormItemHelp("4-16 个字符"),
				// 富 extra：在帮助文字下方常驻一行可点击链接（由闭包构建，不参与校验）。
				ant.FormItemExtraContent(func() { ant.Link("查看用户名规则", "https://ant.design") }))
			ant.FormItem("邮箱", func() {
				ant.TextInput(mail, ant.Placeholder("name@example.com"))
			}, ant.FormItemRequired(), ant.FormItemErrorText("邮箱格式不正确"))
		})
	})
}

// /sample

// sample:numsize
func NumSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal(float64(12))
	b := ui.NewSignal(float64(24))
	col.Children(func() {
		ant.NumberInput(a, ant.Size(ant.Small))
		ant.NumberInput(b, ant.Size(ant.Large), ant.Disabled(true))
	})
}

// /sample

// sample:calendarbasic
func CalendarBasicDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// 日期取一个固定且不在「今天」附近的过去月份：Calendar 会给今天描边，
	// 若示例展示当前月份，截图基线会随日期漂移（每天都要重拍）。
	date := ui.NewSignal(time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local))
	col.Children(func() {
		ant.Calendar(date)
	})
}

// /sample

// sample:datesize
func DateSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	b := ui.NewSignal(time.Date(2026, 11, 28, 0, 0, 0, 0, time.Local))
	col.Children(func() {
		ant.DateInput(a, ant.Size(ant.Small))
		ant.DateInput(b, ant.Size(ant.Large))
	})
}

// /sample

// sample:timesize
func TimeSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal(time.Date(2026, 11, 27, 9, 0, 0, 0, time.Local))
	b := ui.NewSignal(time.Date(2026, 11, 27, 18, 30, 0, 0, time.Local))
	col.Children(func() {
		ant.TimeInput(a, ant.Size(ant.Small))
		ant.TimeInput(b, ant.Size(ant.Large))
	})
}

// /sample

// sample:searchsize
func SearchSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal("")
	b := ui.NewSignal("")
	col.Children(func() {
		// 固定宽度（40 单位）：两档尺寸只比高度差不比宽度，并排时一眼可辨。
		ant.SearchInput(a, ant.Size(ant.Small), ant.Placeholder("小搜索框")).Style(s.Width(func() float32 { return c.Theme().Space(40) }))
		ant.SearchInput(b, ant.Size(ant.Large), ant.Placeholder("大搜索框")).Style(s.Width(func() float32 { return c.Theme().Space(40) }))
	})
}

// /sample

// sample:inputlabel
func InputLabelDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("")
	col.Children(func() {
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(func() float32 { return c.Theme().Space(2) }))
		row.Children(func() {
			// AriaLabel 只提供给屏幕阅读器；可见标签用 Text 显式绘制。
			ui.Text("用户名").Style(s.TextColor(s.Palette.Text), s.FontSize(func() float32 { return c.Theme().FontSize }), s.NoShrink(true))
			ant.TextInput(v, ant.AriaLabel("用户名"), ant.Placeholder("请输入")).Style(s.Grow(1))
		})
	})
}

// /sample

// sample:onchanged
func OnChangedDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(1) }))
	v := ui.NewSignal("")
	hits := ui.NewSignal(0)
	col.Children(func() {
		ant.TextInput(v, ant.Placeholder("输入试试"), ant.OnChange(func() {
			hits.Update(func(n int) int { return n + 1 })
		}))
		ui.Textf("变更 %d 次", hits).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:stepper
func NumberStepperDemo() {
	// 不 FillWidth：数字输入框保持自然宽度。
	col := ui.Column().Style(s.Gap(8))
	n := ui.NewSignal(float64(3))
	plain := ui.NewSignal(float64(7))
	col.Children(func() {
		ant.NumberInput(
			n,
			ant.NumberRange(0, 10),
			ant.NumberStep(1),
			ant.NumberInputUpIcon(ant.Plus),
			ant.NumberInputDownIcon(ant.Minus),
			ant.NumberInputHandleVisible(),
		)
		ant.NumberInput(
			plain,
			ant.NumberRange(0, 10),
			ant.NumberStep(1),
			ant.NumberInputControls(false),
			ant.AriaLabel("无步进按钮的数字输入"),
		)
	})
}

// /sample

// sample:hyperlink
func HyperlinkDemo2() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Link("查看文档", "https://ant.design")
	})
}

// /sample

// sample:tokenfield
func TokenFieldDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	tokens := ui.NewSignalFunc([]string{"mygo"}, nil)
	col.Children(func() {
		ant.TokenField(tokens, []string{"mygo", "antd", "golang"}, ant.Placeholder("输入后回车添加标签"))
	})
}

// /sample

// sample:editable
func EditableDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("点击编辑这段文字")
	col.Children(func() {
		ant.EditableText(v)
	})
}

// /sample

// sample:decimalstep
func DecimalStepDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("1.00")
	col.Children(func() {
		ant.DecimalInput(v, ant.DecimalBounds("0.0", "9.5", "0.5"))
	})
}

// /sample

// sample:caldisabled
func CalendarDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// 同 CalendarBasicDemo：固定在过去月份，避免「今天」描边导致基线随日期变化。
	date := ui.NewSignal(time.Date(2026, 6, 18, 0, 0, 0, 0, time.Local))
	col.Children(func() {
		ant.Calendar(date, ant.Disabled(true))
	})
}

// /sample

// sample:formhorizontal
func FormHorizontalDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	name := ui.NewSignal("")
	mail := ui.NewSignal("")
	dept := ui.NewSignal("研发")
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("用户名", func() {
				ant.TextInput(name, ant.Placeholder("请输入用户名"))
			}, ant.FormItemRequired())
			ant.FormItem("邮箱", func() {
				ant.TextInput(mail, ant.Placeholder("name@example.com"))
			}, ant.FormItemHelp("用于接收通知"))
			ant.FormItem("部门", func() {
				ant.Select(dept, []string{"研发", "设计", "运营"})
			})
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(22))
	})
}

// /sample

// sample:forminline
func FormInlineDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	kw := ui.NewSignal("")
	st := ui.NewSignal("全部")
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("关键字", func() {
				ant.TextInput(kw, ant.Placeholder("用户名 / 手机号"))
			})
			ant.FormItem("状态", func() {
				ant.Select(st, []string{"全部", "启用", "停用"})
			})
			ant.Button("查询", ant.Primary())
		}, ant.FormLayout(ant.FormLayoutInline))
	})
}

// /sample

// sample:formrules2
func FormRulesDemo2() {
	host := ui.Column().Style(s.Width(s.Fill))
	mail := ui.NewSignal("")
	pwd := ui.NewSignal("")
	confirm := ui.NewSignal("")
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("邮箱", func() {
				ant.TextInput(mail, ant.Placeholder("name@example.com"))
			}, ant.FormItemValue(func() string { return mail.Get() }),
				ant.FormItemValidateTriggerOnBlur(),
				ant.FormItemRules(ant.FormRule{
					Required: true,
					Pattern:  regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[A-Za-z]{2,}$`),
					Message:  "请输入有效的邮箱地址",
				}))
			ant.FormItem("密码", func() {
				ant.PasswordInput(pwd, ant.Placeholder("8-20 位"))
			}, ant.FormItemValue(func() string { return pwd.Get() }),
				ant.FormItemValidateTriggerOnBlur(),
				ant.FormItemRules(ant.FormRule{MinLen: 8, MaxLen: 20, Message: "密码需 8-20 位"}))
			// FormItemDepends：跨字段联动校验，deps 以「字段名 → 取值函数」声明依赖，
			// 回调拿到当前值与依赖值，返回错误文案（空串通过）。
			ant.FormItem("确认密码", func() {
				ant.PasswordInput(confirm, ant.Placeholder("再次输入密码"))
			}, ant.FormItemValue(func() string { return confirm.Get() }),
				ant.FormItemValidateTriggerOnChange(),
				ant.FormItemDepends(map[string]func() string{"pwd": func() string { return pwd.Get() }},
					func(cur string, deps map[string]string) string {
						if cur != deps["pwd"] {
							return "两次输入的密码不一致"
						}
						return ""
					}))
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(22),
			ant.FormValidateTriggerOnBlur())
	})
}

// /sample

// sample:formgroups
func FormGroupsDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	name := ui.NewSignal("")
	city := ui.NewSignal("上海")
	// 备注单独一个信号：与姓名共用时，两处输入会互相同步。
	note := ui.NewSignal("")
	host.Children(func() {
		ant.Form(func() {
			ant.Fieldset("基本信息", func() {
				ant.FormItem("姓名", func() {
					ant.TextInput(name, ant.Placeholder("请输入"))
				}, ant.FormItemRequired())
				ant.FormItem("城市", func() {
					ant.Select(city, []string{"北京", "上海", "广州"})
				})
			})
			ant.Fieldset("偏好设置", func() {
				ant.FormItem("备注", func() {
					ant.TextInput(note, ant.Placeholder("可选"))
				}, ant.FormItemHelp("最多 200 字"))
			})
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(20))
	})
}

// /sample

// sample:formdynamic
func FormDynamicDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill))
	// 每行姓名各有一个信号；行列表变化时由 ui.Dynamic 重建表单，已输入的内容保存在行信号里。
	names := ui.NewSignalFunc([]*ui.Signal[string]{ui.NewSignal("张三"), ui.NewSignal("李四")}, nil)
	host.Children(func() {
		ui.Dynamic(func() {
			rows := names.Get()
			ant.Form(func() {
				for i, name := range rows {
					ant.FormItem(fmt.Sprintf("成员 %d", i+1), func() {
						ant.TextInput(name, ant.Placeholder("姓名"))
					})
				}
				row := ui.Row().Style(s.Gap(func() float32 { return c.Theme().Space(2) }))
				row.Children(func() {
					ant.Button("添加成员", ant.Dashed(), ant.OnClick(func() {
						names.Update(func(cur []*ui.Signal[string]) []*ui.Signal[string] {
							return append(cur, ui.NewSignal(""))
						})
					}))
					if len(rows) > 1 {
						ant.Button("删除末项", ant.Danger(), ant.ButtonText(), ant.OnClick(func() {
							names.Update(func(cur []*ui.Signal[string]) []*ui.Signal[string] {
								if len(cur) <= 1 {
									return cur
								}
								return cur[:len(cur)-1]
							})
						}))
					}
				})
			}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(18))
		})
	})
}

// /sample

// sample:inputclear
func InputClearDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal("带内容的输入框")
	b := ui.NewSignal("")
	col.Children(func() {
		ant.TextInput(a, ant.AllowClear(), ant.Placeholder("输入后右侧出现清除按钮"))
		ant.TextInput(b, ant.AllowClear(), ant.Placeholder("空值时不显示"))
	})
}

// /sample

// sample:textareaclear
func TextAreaClearDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("多行文本也可以清除")
	col.Children(func() {
		ant.TextArea(v, ant.TextAreaRows(3), ant.AllowClear())
	})
}

// /sample

// sample:numunit
func NumUnitDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	a := ui.NewSignal(float64(80))
	b := ui.NewSignal(float64(500))
	col.Children(func() {
		ant.NumberInput(a, ant.InputSuffix(func() {
			ui.Text("%").Style(s.TextColor(s.Palette.TextMuted))
		}))
		ant.NumberInput(b, ant.NumberRange(0, 9999), ant.NumberStep(10), ant.InputSuffix(func() {
			ui.Text("ms").Style(s.TextColor(s.Palette.TextMuted))
		}))
	})
}

// /sample

// sample:inputaddon
func InputAddonDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	host := ui.NewSignal("mygo-antdesign")
	path := ui.NewSignal("docs")
	col.Children(func() {
		ant.TextInput(host, ant.InputAddonBefore("https://"), ant.InputAddonAfter(".com"))
		ant.TextInput(path, ant.InputAddonBefore("仓库 /"))
	})
}

// /sample

// sample:inputstatus
func InputStatusDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	err := ui.NewSignal("无效的邮箱")
	warn := ui.NewSignal("Warning")
	col.Children(func() {
		ant.TextInput(err, ant.Placeholder("请输入邮箱"), ant.Invalid(true))
		ant.TextInput(warn, ant.Warning())
	})
}

// /sample

// sample:textareacount
func TextAreaCountDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	v := ui.NewSignal("介绍一下自己")
	col.Children(func() {
		ant.TextArea(v, ant.TextAreaRows(3), ant.InputMaxLength(50), ant.TextAreaShowCount())
	})
}

// /sample

// sample:formupload
func FormUploadDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	// 切片信号不可比较，用 ui.NewSignalFunc 创建（nil 相等函数：每次 Set 都通知）。
	files := ui.NewSignalFunc([]ant.UploadFile(nil), nil)
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("附件", func() {
				ant.Upload(files,
					ant.UploadPictureCard(),
					ant.UploadAcceptHint("图片"),
					ant.UploadHint("支持 PNG / JPG"),
					ant.UploadBeforeUpload(nil), ant.UploadOnRemove(nil), ant.UploadShowUploadList(true),
					ant.UploadShowRemoveIcon(true),
					ant.UploadRemoveIcon(""), ant.UploadPreviewIcon(""), ant.UploadDownloadIcon(""),
				)
			}, ant.FormItemHelp("最多 3 张，单张不超过 5 MB"))
		})
	})
}

// /sample

// sample:formdate
func FormDateDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	day := ui.NewSignal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	at := ui.NewSignal(time.Date(2026, 12, 1, 9, 30, 0, 0, time.Local))
	host.Children(func() {
		ant.Form(func() {
			ant.FormItem("开始日期", func() {
				ant.DateInput(day)
			}, ant.FormItemRequired())
			ant.FormItem("开始时间", func() {
				ant.TimeInput(at)
			})
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(20))
	})
}

// /sample

// sample:colorwell
func ColorWellDemo() {
	c := ui.Current()
	// 取色面板按具体 RGB 工作：初始值解析当前主题主色，不能把色板占位直接放进信号（会显示为黑色）。
	color := ui.NewSignal(ui.Untrack(func() s.Color { return c.Theme().Resolve(s.Palette.Accent) }))
	ui.Row().Style(s.Gap(func() float32 { return c.Theme().Space(3) }), s.Align(s.Center)).Children(func() {
		ant.ColorPicker(color)
		ui.Text("点击色块打开取色器").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(func() float32 { return c.Theme().FontSize }))
	})
}

// /sample

// sample:searchdisabled
func SearchInputDisabledDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	q := ui.NewSignal("")
	ok := ui.NewSignal("")
	col.Children(func() {
		// 禁用：浅灰底、不可输入，右侧搜索按钮同步禁用（禁用配色、不可点击）。
		ant.SearchInput(q, ant.Disabled(true), ant.Placeholder("搜索…"))
		// 对照：正常态。
		ant.SearchInput(ok, ant.Placeholder("搜索…"))
	})
}

// /sample

// sample:mentionsdisabled
func MentionsDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	reply := ui.NewSignal("")
	col.Children(func() {
		ant.Mentions(reply, []string{"张三", "李四"}, ant.Disabled(true))
	})
}

// /sample

// sample:tokenfielddisabled
func TokenFieldDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	tokens := ui.NewSignalFunc([]string{"mygo"}, nil)
	col.Children(func() {
		ant.TokenField(tokens, []string{"mygo", "antd"}, ant.Disabled(true))
	})
}

// /sample

// sample:editabledisabled
func EditableTextDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	name := ui.NewSignal("不可编辑的标题")
	col.Children(func() {
		ant.EditableText(name, ant.Disabled(true))
	})
}

// /sample

// sample:decimaldisabled
func DecimalInputDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	amount := ui.NewSignal("12.30")
	col.Children(func() {
		ant.DecimalInput(amount, ant.DecimalBounds("0", "1000", "0.01"), ant.Disabled(true))
	})
}

// /sample

// sample:colorpickerdisabled
func ColorPickerDisabledDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill))
	// 初始值取当前主题主色（解析成具体色值），避免暗色下演示硬编码的亮色品牌色。
	color := ui.NewSignal(ui.Untrack(func() s.Color { return c.Theme().Resolve(s.Palette.Accent) }))
	host.Children(func() {
		ant.ColorPicker(color, ant.Disabled(true))
	})
}

// /sample

// sample:textareasizes
func TextAreaSizesDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	small, mid, large := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	col.Children(func() {
		ant.TextArea(small, ant.Size(ant.Small), ant.TextAreaRows(2), ant.Placeholder("小号 Small"))
		ant.TextArea(mid, ant.Size(ant.Middle), ant.TextAreaRows(2), ant.Placeholder("中号 Middle"))
		ant.TextArea(large, ant.Size(ant.Large), ant.TextAreaRows(2), ant.Placeholder("大号 Large"))
	})
}

// /sample

// sample:autocompletesizes
func AutoCompleteSizesDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	small, mid, large := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	col.Children(func() {
		ant.Autocomplete(small, []string{"北京", "上海", "广州", "深圳"}, ant.Size(ant.Small), ant.Placeholder("小号 Small"))
		ant.Autocomplete(mid, []string{"北京", "上海", "广州", "深圳"}, ant.Size(ant.Middle), ant.Placeholder("中号 Middle"))
		ant.Autocomplete(large, []string{"北京", "上海", "广州", "深圳"}, ant.Size(ant.Large), ant.Placeholder("大号 Large"))
	})
}

// /sample

// sample:mentionssizes
func MentionsSizesDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(func() float32 { return c.Theme().Space(2) }))
	small, mid, large := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	col.Children(func() {
		ant.Mentions(small, []string{"张三", "李四", "王五"}, ant.Size(ant.Small), ant.Placeholder("小号 Small：@ 提及"))
		ant.Mentions(mid, []string{"张三", "李四", "王五"}, ant.Size(ant.Middle), ant.Placeholder("中号 Middle：@ 提及"))
		ant.Mentions(large, []string{"张三", "李四", "王五"}, ant.Size(ant.Large), ant.Placeholder("大号 Large：@ 提及"))
	})
}

// /sample
