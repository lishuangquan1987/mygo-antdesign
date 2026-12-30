package ant

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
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
	cfg := &formConfig{
		labelWidth:       24,
		labelColNeed:     ui.NewSignal[float32](0).OwnedWrite(),
		labelColAdaptive: ui.NewSignal(false).OwnedWrite(),
	}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 仅当 FormController 选中了非 nil 实例时创建本次构建的校验绑定：绑定
	// 在此处安装，FormItem 构建时向它注册字段；Form 所在作用域清理（隐藏 /
	// 重建替换 / 窗口关闭）时按绑定身份自动解绑。未绑定时 FormItem 走旧路径。
	if inst := cfg.instance; inst != nil {
		b := &formInstanceBinding{
			onFinish:         cfg.onFinish,
			onFinishFailed:   cfg.onFinishFailed,
			onValidateFailed: cfg.onValidateFailed,
			byLabel:          map[string]*formField{},
		}
		cfg.val = b
		inst.bind(b)
		ui.OnCleanup(func() { inst.unbind(b) })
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
	// FormLayoutHorizontal 水平：标签右对齐（默认 FormLabelWidth 24 单位），
	// 控件占剩余宽度。默认 Asterisk 且无 tooltip 时保持旧的固定宽度/像素；
	// 带 tooltip 或 Optional 可选文案的富标签按本表最宽需要扩宽并统一对齐，
	// 上限为表单行宽 65%，详见 FormRequiredMark / FormItemTooltip。
	FormLayoutHorizontal FormLayoutKind = "horizontal"
	// FormLayoutInline 行内：字段横向排列并自动换行，适合工具条式的筛选条件。
	FormLayoutInline FormLayoutKind = "inline"
)

type formConfig struct {
	layout       FormLayoutKind
	labelWidth   float32 // 标签列宽（主题单位），水平布局时生效
	requiredMark FormRequiredMarkKind
	// validateMessages 是 FormValidateMessages 在本 Form 构建期拷贝的平铺模板
	// 快照（nil 表示未设置）。只在 FormItem 求值错误文案时读取；不改 Locale、
	// 不产生节点/布局。FormItem 构建时把该快照记入未导出的 formItemConfig，
	// Dynamic/主题重建沿用；整 Form 重建随新 Form Option。
	validateMessages map[string]string
	// labelColNeed / labelColAdaptive 只用于水平布局的富标签（FormItemTooltip
	// 或 Optional 可选文案）：记录本 Form 各 labelRow 为完整显示星号、label、
	// 可选文案、图标与冒号所需的最大 DIP 宽度；有任一富标签时才启用统一列宽，
	// 无 tooltip 且默认 Asterisk 的旧表单始终按 labelWidth 定宽，像素不变。
	// 二者随本次 formConfig 存活，Dynamic/主题重建复用；整 Form 重建重置。
	labelColNeed     *ui.Signal[float32]
	labelColAdaptive *ui.Signal[bool]
	// touched 按 FormItem 的 label 记忆「已触碰」：FormItem 被 ui.Show / ui.Dynamic
	// 整体重建后仍保留校验时机（antd Form 的字段 touched 状态不随渲染重建丢失）。
	// FormItem 没有 name 字段，故用 label 作键；同一 Form 内重复 label 的字段共享
	// touched。整个 Form 被重建时随新的 formConfig 重置（等同表单状态重置）。
	touched map[string]*ui.Signal[bool]
	// validateTriggerOnBlur 是 FormValidateTriggerOnBlur() 的 Form 级开关：默认
	// false 保持旧 onChange 实时校验；true 时该 Form 的所有 FormItem 只在控件根
	// 失焦（OnFocusLeave）或显式控制器校验/提交时求值并显示错误快照。
	validateTriggerOnBlur bool
	// blurErrs 仅在 onBlur 模式且字段没有 FormController 槽位时保存最近一次失焦
	// 校验结果（label→错误信号）。有控制器时结果写入 formInstanceBinding 的共享
	// 规则错误快照，不使用本表。无控制器时由 noCtrlBlur 的活动注册门控，错误
	// 信号只由该 label 最后活动的注册显示（见 formBlurState）。Dynamic/主题重建
	// 复用同一信号；整个 Form 重建时随新的 formConfig 重置。
	blurErrs map[string]*ui.Signal[string]
	// noCtrlBlur 是无控制器 onBlur 路径的活动注册表（R15-03）：按 label 维护按
	// 构建顺序的存活注册栈，栈顶（最后构建/重建的存活 FormItem）为活动注册。
	// 仅所在 Form 为 onBlur、本项 onBlur 覆盖或该 label 已有注册时按需创建；纯
	// onChange 的默认 Form 不创建，旧路径零额外开销。整个 Form 重建时随新
	// formConfig 重置。
	noCtrlBlur *formBlurState
	// instance 是 FormController 选中的控制器（同一 Form 多个选项最后生效）；
	// val 是该次构建的校验绑定，仅 instance != nil 时创建，nil 时 FormItem
	// 完全不注册、不创建额外信号，旧表单行为与像素保持不变。
	instance         *FormInstance
	onFinish         func()
	onFinishFailed   func()
	onValidateFailed func(errors []string)
	val              *formInstanceBinding
}

// FormLayout 设置表单布局（antd layout）：FormLayoutVertical（默认）/
// FormLayoutHorizontal / FormLayoutInline。
func FormLayout(l FormLayoutKind) FormOption { return func(c *formConfig) { c.layout = l } }

// FormLabelWidth 水平布局时标签列的宽度（主题单位数，默认 24）。默认
// Asterisk 且无 tooltip 的表单严格按此定宽（旧像素不变）；带 tooltip 或
// Optional 可选文案的富标签会以本表实际需要（含可选文案/图标/星号/冒号与
// 间距的保守上界估算）统一扩宽，上限行宽 65%，此下限/基础宽度仍生效。
func FormLabelWidth(units float32) FormOption {
	return func(c *formConfig) { c.labelWidth = units }
}

// FormRequiredMarkKind 是 FormRequiredMark 的三态必填标记模式。
type FormRequiredMarkKind int

const (
	// FormRequiredMarkAsterisk 是零值默认，保持旧行为：仅 FormItemRequired()
	// 的字段在 label 前显示 Danger 色星号；仅 FormRule{Required: true} 不画
	// 星号（但仍照旧校验）；非必填字段不追加可选文案。
	FormRequiredMarkAsterisk FormRequiredMarkKind = iota
	// FormRequiredMarkOptional 给非必填字段在 label 文本之后显示弱色
	// Locale.FormOptional 文案；必填字段（FormItemRequired() 或任一
	// FormRule.Required）仍显示 label 前的 Danger 星号，不显示可选文案。
	//
	// 与上游 antd 的差异：antd 的 requiredMark="optional" 会隐藏全部必填星号
	// 而只显示可选文案；本地按 Lead 契约保留必填红星，让必填/非必填两类字段
	// 的视觉提示同时明确。该模式只改标记视觉，不改任何必填/规则校验。
	FormRequiredMarkOptional
	// FormRequiredMarkHidden 隐藏所有必填星号，也不追加可选文案；label/冒号/
	// tooltip 图标与旧间距保持，校验、提交、Invalid、RoleAlert、错误快照及
	// 可访问控件名/Description 完全不变。
	FormRequiredMarkHidden
)

// FormRequiredMark 选择本次 Form 构建的必填标记模式（桌面 Form 的
// requiredMark=false / "optional" 轻量等价物）：
//
//   - FormRequiredMarkAsterisk（零值，省略即默认）：旧行为逐字节不变；只有
//     FormItemRequired() 画红星，仅 FormRule.Required 不画星。
//   - FormRequiredMarkOptional：必填判定为 FormItemRequired() 或任一
//     FormRule.Required；必填仍显示红星（本地差异，见 FormRequiredMarkKind），
//     非必填且 label 非空时在 label 之后、FormItemTooltip 图标之前、水平冒号
//     之前追加 Locale.FormOptional 文案（默认「（可选）」），弱色、与 label
//     同字号/行高、左侧由 labelRow 的 t.Space(1) 间距提供。可选文案是
//     视觉-only（AccessHidden），不并入 LabelledBy(labelText)/控件可访问名/
//     Description/descOf，不参与校验/提交/Reset/Set/Get/错误快照。空/仅空白的
//     label 不追加可选文案（保留旧空标签占位；必填星号规则仍按必填判定）。
//   - FormRequiredMarkHidden：所有星号与可选文案均不渲染，不留星号占位；其余
//     视觉、读屏名、校验/提交/Invalid 全部与旧行为一致。
//
// 未知值/负数统一归一为 FormRequiredMarkAsterisk；nil 选项跳过；同一 Form
// 多次调用按选项顺序最后者生效。只作用于本次 Form 构建配置（formConfig），
// 不写全局、不影响其它 Form/控件；Dynamic/主题重建沿用所在 Form 的选项，
// 整个 Form 重建随新选项。不改 FormItemRequired/FormRule/Depends 的校验
// 语义，也不改 FormItemHelp/Extra/Error 的顺序、Form 的 onBlur/逐项 trigger、
// Get/Set/Submit/Reset 行为。
//
// 水平布局（FormLayoutHorizontal）：只要本 Form 有 tooltip 或 Optional 可选
// 文案这类富标签，label 列统一按本表最宽所需宽度（星号+label+可选文案+图标+
// 冒号及间距的分档字体上界估算）扩宽，控件列起点在各字段间仍对齐；上限为表单
// 行宽 65%。估算规则：空格/制表 0.3em；ASCII 1.08em（覆盖 W/M/@/%/&）；CJK/
// 全角/韩文/假名/全角标点 1em；其余非 ASCII（Latin 扩展 Ǆ、☺/⌫ 等符号、emoji/
// 🚀/👍、ZWJ/变体选择符等）按 1.45em 高上界（默认字体实测最宽约 1.373em；
// 多码点 emoji 序列会高估）。这是字体相关估算，不承诺任意字体/字形绝不截断。
// 若估算需要超过 65% 上限或极窄窗仍不足：可选文案先单行收缩/省略，label 以
// 很小的 shrink 权重保持完整并至少保留约半个字号宽度（非空 label 不会被压到
// 0）；固定星号/图标/冒号不收缩、不越过 label 行右缘，也不与输入控件重叠；
// 超长 label 只做单行裁剪、不换行不算坏控件列。默认 Asterisk 且无 tooltip 的
// 旧表单不进入自适应，保持旧固定 FormLabelWidth 与像素；空 label 不设最小宽，
// 不留占位。纵向/行内不固定宽度，长 label 由父宽约束裁剪。自定义
// Locale.FormOptional／FormItemTooltip 文案同样按保守上界预留宽度。桌面
// FormItem 没有自定义 label/LabelContent 节点，也不提供自定义 requiredMark
// renderer。
func FormRequiredMark(kind FormRequiredMarkKind) FormOption {
	return func(c *formConfig) { c.requiredMark = normalizeFormRequiredMark(kind) }
}

func normalizeFormRequiredMark(kind FormRequiredMarkKind) FormRequiredMarkKind {
	if kind == FormRequiredMarkOptional || kind == FormRequiredMarkHidden {
		return kind
	}
	return FormRequiredMarkAsterisk
}

// FormValidateMessages 设置本次 Form 构建期使用的校验错误文案模板
// （antd Form validateMessages 的平铺点号键轻量等价物）。只影响错误字符串的
// 生成，不改变任何校验规则、触发时机、必填判定、Invalid/RoleAlert/Description
// 逻辑或控件节点/布局；不新增 Locale 字段，也不解析既有 Locale 字段里的 ${}。
//
// 支持 5 个平铺点号键（其他键忽略；map 中的键和值均为字符串，无嵌套对象）：
//
//	required     FormItemRequired() 空值，或任一 FormRule{Required:true} 空值
//	             （trim 后为空；按规则顺序首个失败时）。可用 ${label}。
//	string.min   FormRule.MinLen 不满足（值非空时按 rune 数比较）。${label}、${min}。
//	string.max   FormRule.MaxLen 不满足（值非空时按 rune 数比较）。${label}、${max}。
//	pattern      FormRule.Pattern 不匹配。${label}、${pattern}。
//	default      FormRule.Check 返回 false 的通用失败。${label}。这是本地对
//	             「自定义校验失败」的泛化键，不是上游 async-validator 的 JS
//	             LogicError（本地无异常/类型体系，也没有 validateFirst）。
//
// 变量替换只做 ${name} 文本替换（不再次 fmt 格式化、不执行表达式）：
//   - ${label}：传给 FormItem 的 label 字符串；空串或仅空白的 label 保持空串，
//     不回退字段名；不是 AriaLabel、FormItemRequired、视觉可选文案或 tooltip
//     文案；重复 label 的多个字段使用同一 label 字符串。
//   - ${min}/${max}：规则 MinLen/MaxLen 的十进制 int（仅对应模板键可用；无该
//     限制时该变量视为未知）。
//   - ${pattern}："/" + FormRule.Pattern.String() + "/"（与上游 JS RegExp 的
//     字符串化 /.../ 对齐）；Go regexp 的内联 flags（如 (?i)）会原样出现在
//     源串内，不存在独立 JS flags 字段。
//   - 未知变量（如 ${foo}、${}、${label.x}）原样保留；不学上游把未知变量替换
//     成 "undefined"。FormRule.Message 可展开 ${label} 及该规则实际设置的
//     ${min}/${max}/${pattern}（未设置的视为未知、原样保留）。
//
// 单条失败文案的优先级：
//  1. 非空 FormRule.Message（原样非空即优先；也展开上述已知变量；不含 ${...}
//     的旧 Message 逐字节不变。含字面 ${已知变量名} 的旧 Message 会按上游行为
//     展开，这是本选项/变量契约带来的变化）。
//  2. 对应 FormValidateMessages 模板：strings.TrimSpace(tpl)=="" 视为未设置并
//     回退 Locale；非空模板保留传入的首尾空白，只替换变量。
//  3. 既有 Locale 文案（FormRequired / FormMinLenFormat / FormMaxLenFormat /
//     FormPattern / FormCheck，原样格式化，不解析 ${...}）。
//
// FormItemRequired() 没有 rule.Message：空值失败走 required 模板 → Locale.
// FormRequired；cfg.required 仍先于 FormRule 评估（保持旧语义）。FormItemDepends
// 的 DependValidate 返回值原样显示/返回，不套模板；静态 FormItemErrorText 仍是
// 显示层最高优先，不套模板、不改评估结果、错误快照或 Submit 判定。
//
// 全路径（onChange 实时、onBlur、控制器 ValidateField/ValidateFields/Submit、
// GetFieldError(s)、失败回调 errors、即时错误显示与 RoleAlert 文本、Dynamic/
// 主题重建）共用同一评估结果，不存在第二条模板路径；先命中的规则决定模板键。
// 校验规则顺序仍为 Required → 空值跳过 → MinLen → MaxLen → Pattern → Check。
//
// 选项语义：Form 级，只作用于本次 formConfig，不写全局、不影响其它 Form。
// 应用 Option 时拷贝 map（调用方之后修改原 map 不影响本 Form）；多次调用按
// 顺序最后者生效；nil 或空 map（len==0）清除此前设置，视为未设置；全空值/纯
// 空白模板等同于未设置并回退旧 Locale。未传/nil/空 map 时错误文案、节点、像素、
// Tab、Access、Invalid/RoleAlert/Description 与旧版逐字节一致；新选项本身不
// 生成任何节点或布局。Dynamic/主题重建沿用所在 Form 的模板快照，整个 Form
// 重建随新 Option。错误文案只影响显示与控制器字符串快照，不改值/提交/Reset
// 时机，也不支持数组/组合规则、异步校验、嵌套对象模板、消息函数或 JS LogicError。
func FormValidateMessages(messages map[string]string) FormOption {
	return func(c *formConfig) {
		if len(messages) == 0 {
			c.validateMessages = nil
			return
		}
		cp := make(map[string]string, len(messages))
		for k, v := range messages {
			cp[k] = v
		}
		c.validateMessages = cp
	}
}

// FormValidateTriggerOnBlur 把本次 Form 构建的所有 FormItem 的默认校验触发切换
// 为失焦校验（antd validateTrigger="onBlur" 的 Form 级开关）：未传（默认）时
// 完全保持旧 onChange 实时校验与像素；传一次即成为该 Form 所有 FormItem 的
// 默认值，不影响其它 Form / 控件。单个 FormItem 可用
// FormItemValidateTriggerOnBlur() / FormItemValidateTriggerOnChange() 覆盖本
// Form 级默认（省略时继承；同一项多次调用后调用者胜出）；不做数组/组合 trigger。
//
// onBlur 模式下：
//   - 值变化（键入/选择/SetFieldValue(s)/信号写入）只更新应用值：不置 touched、
//     不清 ResetFields 的 muted、不重算/不清除错误；字段当前错误显示保持上一次
//     验证结果。
//   - 焦点真正离开该 FormItem 的控件根（runEl，含其内部浮层）时才对 label 的
//     当前活动注册校验一次并按当前值重算首条 Required / FormItemRules /
//     FormItemDepends 错误（即使值未改也重算），并写回规则错误快照；无论结果
//     通过与否都让该字段进入已校验并解除 ResetFields 静音。内部浮层（Select /
//     TreeSelect 下拉与关联 Popover/菜单等）按 MyGo ui.Element.OnFocusLeave
//     语义算在内部：打开、在浮层内操作不触发；关闭回到字段后再移走才触发。
//     点击帮助文字/空白/其它字段、Tab 移走、窗口失焦同样触发；不可聚焦
//     （Disabled）或从未获得焦点的字段不会误触发。FormItemHelp 文本在 runEl
//     之外，从输入点击它会使焦点离开字段并触发 OnFocusLeave（接受的本地行为）。
//   - 显式 FormInstance.ValidateField / ValidateFields / Submit 仍立即求值并
//     更新错误快照/回调（无视 touched 与 muted，与旧一致）。显示以「最后一次
//     验证结果」为准：按操作序号，较晚开始的显式校验/失焦验证覆盖较早结果，
//     旧失焦结果不会盖住随后成功的显式校验；显式校验失败后在聚焦期间改值也
//     不会自动清掉或改写错误（要等下一次失焦或显式校验）。若显式校验与失焦
//     在 getter 内重入，仍按既有「较晚开始的操作胜出」序号规则，失焦验证被更晚
//     操作取代时不覆盖其快照。
//   - ResetFields 清空快照并把显示回到未触碰/静音（touched 历史保留但不显示）；
//     之后聚焦改值不显示错误，等下一次失焦或显式校验才重新显示；ResetFields
//     不改应用值也不清 getter/setter。
//   - SetFieldValue / SetFieldsValue 只写值，不触发失焦/校验；即使 setter 写
//     响应式信号使值变化，onBlur 模式的 Watch 也不置 touched/不清 muted/不重算
//     错误，快照保持到下一次失焦或显式校验。GetFieldValue(s) 读取不受影响。
//   - FormItemDepends 只在失焦或显式校验/提交时读取依赖当前值；其它字段（包括
//     依赖字段）的值变化不会自动重算本字段（与默认 onChange 旧路径一致），
//     需要在下次失焦/显式校验时再读。
//   - 静态 FormItemErrorText 仍最高优先；GetFieldError(s) 返回最近一次失焦或
//     显式校验提交的规则错误快照（静态错误不计入）。
//   - 多个 FormItem 共用同一 label 时共享槽位/错误信号：失焦验证与显式
//     ValidateField 一样按 label 校验当前活动（最后注册）的规则/求值器；较早
//     被遮蔽的注册失焦不会用自己的规则覆盖共享快照，也不显示控制器/快照错误；
//     共享快照只由最后活动注册显示；Dynamic / 主题重建保留共享快照错误，整个
//     Form 重建后状态归零。混合逐项 trigger 时各 FormItem 的局部模式只决定自己
//     的触发/显示路径，共享槽位与「按 label 校验最后活动注册」规则不变（详见
//     FormItemValidateTriggerOnBlur）。
//   - 未绑定 FormController 的 Form 也支持 onBlur：失焦结果保存在该 Form 构建
//     期的 Form 级 blurErrs[label] 错误信号中（无 GetFieldError 等控制器接口），
//     并以无控制器活动注册栈门控：按构建顺序每个 label 最后构建的存活注册为
//     活动注册；失焦只由活动注册求值并写共享 blurErr，共享错误只由活动注册
//     显示；活动注册被隐藏/清理时回退到前一个仍存活的注册并清掉旧共享错误（避免
//     上一注册的规则结果串台），新构建先于旧清理登记故 Dynamic/主题重建保留最近
//     验证结果、整个 Form 重建后状态归零；若最后活动注册是 onChange 局部模式项，
//     失焦经共享 touched 触发它自己的实时求值/显示（较早 onBlur 项不显示）；回退
//     期间又有新注册成为活动项时先清掉回退项写入的共享错误。纯 onChange 的默认
//     Form 不创建这份注册表，旧路径零额外开销。详见 FormItemValidateTriggerOnBlur。
//   - 失焦验证/显式校验的 getter、规则 Check、Depends 取值函数与依赖 fn 仍在
//     不持有控制器内部锁时调用，可同步重入（既有 FormInstance 契约不变）。
//
// 未传本选项时 Form 的像素、touched/onChange 实时校验、错误快照与回调与旧版
// 完全一致。本选项是 Form 构建期选项，只作为本次 Form 构建的 FormItem 在未显式
// 覆盖 trigger 时的默认值；不写入任何全局状态，不改变其它 Form/控件。逐
// FormItem 覆盖见 FormItemValidateTriggerOnBlur / FormItemValidateTriggerOnChange；
// 不做数组/组合 validateTrigger、异步校验、initialValues、normalize、validateFirst
// （首条失败即停已是本地默认语义）或非字符串值。
func FormValidateTriggerOnBlur() FormOption {
	return func(c *formConfig) { c.validateTriggerOnBlur = true }
}

// FormOnFinish 提交成功回调：仅由 FormInstance.Submit 在本次提交的全部字段
// 规则通过时调用一次。没有可校验规则（空 Form、字段无 FormItemValue，或
// Value 但没有 Required/Rules/Depends）的旧表单 Submit 直接成功并调用本
// 回调；静态 FormItemErrorText 不拦截提交。FormInstance.ValidateFields /
// ValidateField 不调用本回调。需要同时用 FormController(非 nil) 绑定控制器
// ——桌面 Form 没有内置提交按钮，本回调自身不会触发提交。
func FormOnFinish(fn func()) FormOption { return func(c *formConfig) { c.onFinish = fn } }

// FormOnFinishFailed 提交失败回调：FormInstance.Submit 校验到至少一个字段
// 失败时调用一次（同一次提交只调用一次），此时不调用 FormOnFinish。
// ValidateFields / ValidateField 的显式校验不调用本回调。回调在不持有控制器
// 内部锁时调用，可重入任意 FormInstance 方法（见 FormInstance）。
func FormOnFinishFailed(fn func()) FormOption {
	return func(c *formConfig) { c.onFinishFailed = fn }
}

// FormOnValidateFailed 可选的校验失败明细回调：与 FormOnFinishFailed 在同一
// 次失败提交中各调用一次，先调用本回调、再调用 FormOnFinishFailed。参数按
// 字段注册顺序列出本次提交每个失败字段的首条错误文案（通过字段不出现），
// 是本次评估的独立副本，修改它不影响控制器快照。无字段失败（无规则表单、
// 空 Form）或显式 ValidateFields / ValidateField 时不调用。
func FormOnValidateFailed(fn func(errors []string)) FormOption {
	return func(c *formConfig) { c.onValidateFailed = fn }
}

// FormInstance 是桌面 Form 的可编程校验、提交与值读写控制器，对齐 antd
// FormInstance（form/hooks/useForm.d.ts）在本地同步字符串规则范围内可表达的
// 子集：ValidateFields / Submit / GetFieldError / GetFieldsError / ResetFields /
// GetFieldValue / GetFieldsValue，本地扩展的 ValidateField（按字段名寻址的
// 单字段校验），以及与 FormItemValueBinding 配对的值写回 SetFieldValue /
// SetFieldsValue。不提供 initialValues / normalize / validateFirst / 异步校验 /
// 非字符串类型；校验触发默认是 onChange 实时，可用 FormValidateTriggerOnBlur()
// 把本次 Form 切换为 onBlur，单个 FormItem 可用 FormItemValidateTriggerOnBlur() /
// FormItemValidateTriggerOnChange() 覆盖/反向覆盖（见各选项）。值仍由应用侧持有，
// 读取走每个 FormItem 提供的 getter。
//
// 字段键：桌面 FormItem 没有 name 属性，沿用既有 touched 的约定，以
// FormItem 的 label 作为字段键；同一 Form 内应保持 label 唯一。重复 label 时
// 两个 FormItem 共享同一个字段槽位（同一 touched、同一 Reset 静音、在失败
// 列表、GetFieldsError 与 GetFieldsValue 中只出现一次、顺序按该 label 第一次
// 注册的位置）：
// 控制器校验与控制器规则错误的显示都归属后构建（最后注册）的那次 FormItem
// （其 Required / Rules / Depends / Value 生效）；较早那次 FormItem 不显示控制器
// 错误/共享快照（其自己的局部 trigger 显示按该次构建的 Options 运行），其清理
// 也不会移除较新注册。
// 未绑定 FormController 时重复 label 的 onBlur 也按构建顺序维护活动注册栈
// （最后构建的存活注册为活动）：失焦只由活动注册求值并写共享 blurErr，只有
// 活动注册显示该错误；活动注册隐藏/清理时回退并清掉旧共享错误，详见
// FormValidateTriggerOnBlur 与 FormItemValidateTriggerOnBlur。
//
// 值：仍由应用侧持有；每次校验都重新调用 FormItemValue / FormItemValueBinding
// 的 getter 闭包读取当前值（可读多个信号，不缓存），值变化不会自动触发控制器
// 校验——控制器只在显式 ValidateFields / ValidateField / Submit 时写规则错误
// 快照。FormItem 默认的 onChange 实时校验（touched 后按值变化刷新界面）保持
// 不变；所在 Form 使用 FormValidateTriggerOnBlur()（或本项用
// FormItemValidateTriggerOnBlur() 覆盖）时改为失焦 / 显式校验才求值并显示错误
// 快照，FormItemValidateTriggerOnChange() 可反向覆盖回实时路径（见各选项）。
//
// 值读取：GetFieldValue / GetFieldsValue 调用当前活动注册的 FormItemValue /
// FormItemValueBinding getter 读取应用侧当前值（不缓存）；字段寻址与
// SetFieldValue 相同（label 键，重复 label 取最后注册者；隐藏、未注册、卸载或
// 被后构建的 Form 替换后均不可读；无 getter 的字段不可读且不出现）。这两个
// 方法只调用 getter：不校验、不调用 FormRule.Check / Depends、不写规则错误
// 快照、不改 touched / muted / 任何信号、不触发提交回调；无规则但有 getter 的
// 字段可读，且不会因此变成可校验字段。getter 在锁外逐字段调用，可同步重入任意
// FormInstance 方法；若 getter 内使绑定失效/被替换（或 getter 返回时绑定已不
// 可用），停止调用剩余 getter 并只返回已读取的字段：GetFieldValue 返回 ""，
// GetFieldsValue 返回已收集的 map（未绑定/空仍为非 nil 空 map）。
// 若 getter 自身隐藏/移除本字段或同 label 重建替换了本次注册，GetFieldValue
// 返回 ""；GetFieldsValue 跳过该字段并在绑定仍可用时继续后续字段（已收集的
// 前序字段保留，下一次调用才读取新注册的 getter）。
//
// 值写回：SetFieldValue / SetFieldsValue 按当前活动注册找到 FormItemValueBinding
// 提供的 setter，在不持有任何控制器内部锁时调用一次；setter 可以同步重入任意
// FormInstance 方法。成功返回 true / 出现在 SetFieldsValue 返回值里的含义只是
// setter 已被调用一次：不承诺 getter 已同步，也不承诺校验通过。这两个方法不
// 直接校验、不写规则错误快照、不调用 FormOnFinish / FormOnFinishFailed /
// FormOnValidateFailed（Form 也没有 OnChange 回调）。若 setter 写回 getter 读取的
// 响应式信号，现有 ui.Watch(cfg.value) 会置 touched 并触发现行 onChange 实时
// 校验（也会解除 ResetFields 的静音）；若 getter 不是响应式读取，界面与错误
// 只在后续 ValidateField / ValidateFields / Submit 时刷新。ResetFields 不清除
// setter，Reset 后仍可写。详细返回值语义见 SetFieldValue / SetFieldsValue。
//
// 绑定与生命周期：
//   - 通过 FormController(inst) 在 Form 构建时绑定；同一 Form 多个控制器选项
//     以最后一个为准（最后一项为 nil 即不绑定）；同一实例绑定多个 Form 时
//     后构建者生效，控制器方法只操作最近构建的那个 Form。
//   - 零值 FormInstance 与 NewFormInstance() 均可用；内含互斥锁，开始使用后
//     不要复制。nil *FormInstance 的所有方法都是安全空操作：ValidateFields
//     返回 nil、ValidateField / GetFieldError / GetFieldValue 返回 ""、
//     GetFieldsError 返回 nil、GetFieldsValue / SetFieldsValue 返回非 nil 空
//     map / 空切片、SetFieldValue 返回 false、Submit / ResetFields 不做任何事；
//     FormController(nil) 不产生绑定。
//   - Form 所在作用域清理（ui.Show 隐藏、ui.Dynamic 重建替换、窗口销毁等）时
//     构建时注册的 ui.OnCleanup 按绑定身份自动解绑：仅当实例当前仍是该次
//     构建时清空绑定，较旧 Form 的清理不会清掉后构建的绑定；当前绑定卸载后
//     控制器变为未绑定，不回退到较早仍存活的 Form。重新显示/重建并重新绑定
//     后恢复可用。解绑后的绑定立即失效：控制器方法不再写旧快照/旧信号、不再
//     调用其 Value / FormRule.Check / Depends / getter / setter / 提交回调；
//     ValidateFields 返回 nil、ValidateField / GetFieldError / GetFieldValue
//     返回 ""、GetFieldsError 返回 nil、GetFieldsValue / SetFieldsValue 返回
//     非 nil 空 map / 空切片、SetFieldValue 返回 false、Submit / ResetFields
//     无操作。
//   - FormItem 构建时把 FormItemValueBinding 的 setter 随本次注册身份登记到
//     该字段当前活动注册（重复 label 只有最后注册者活动；Dynamic/主题重建
//     替换注册，隐藏/卸载清除活动注册）。旧注册失效后旧 setter 永不再调用；
//     未传 setter（FormItemValue、nil set 或普通 FormItem）的字段只读。
//   - 未绑定、已卸载或未传 FormController 时，所有方法都是安全空操作。未传
//     FormController 或传 nil 时 Form 的像素、touched/onChange 实时校验与旧版
//     完全一致（不创建控制器信号、不注册字段）。
//
// 校验范围与顺序：只校验当前处于活动注册状态的字段（被 ui.Show 隐藏、
// Dynamic/主题重建后尚未重新注册的字段不算），按 label 首次注册顺序逐个
// 评估全部字段，不短路；每个字段取第一条失败文案，顺序沿用 FormItem 既有
// 即时校验：FormItemRequired（去首尾空白后为空，文案为 Locale.FormRequired）
// → FormItemRules 声明顺序（FormRule.validate：Required 同样 trim，然后
// MinLen/MaxLen/Pattern/Check，Message 覆盖默认文案）→ FormItemDepends。
// 多个依赖读取失败时仍按既有即时校验行为处理。没有 getter（FormItemValue /
// FormItemValueBinding）的字段沿用旧语义：Required 只显示星号，Rules / Depends
// 不执行、Value 不存在，控制器不判它失败；带 getter 但没有 Required/Rules/
// Depends 的字段同样不调用 getter、永不失败（但 GetFieldValue(s) 可读）。
// 因此空 Form 与没有任何可校验规则的旧表单 Submit 直接
// 成功并调用 FormOnFinish。静态 FormItemErrorText 的显示优先级最高（见
// FormItemErrorText），但只影响显示与 Invalid/Description，不计入控制器规则
// 错误、不拦截 Submit，也不被 ResetFields 清除。
//
// 并发与重入：Value（getter）、FormRule.Check、Depends 取值函数与 dependFn、
// setter、GetFieldValue / GetFieldsValue 的 getter 读取，以及 FormOnFinish /
// FormOnFinishFailed / FormOnValidateFailed 全部在不持有控制器内部锁时调用，
// 可同步重入任意 FormInstance 方法（ValidateFields / ValidateField / Submit /
// ResetFields / GetFieldError / GetFieldsError / GetFieldValue /
// GetFieldsValue / SetFieldValue / SetFieldsValue），
// 不会自死锁；回调内再次 Submit 是普通嵌套调用，无内部防抖，无限递归由应用
// 回调自行终止，有限层嵌套每次都完整评估并各按本调用结果触发回调。每次
// 校验、提交的校验阶段与 ResetFields 在开始时分配单调递增的操作序号；评估
// 在锁外完成后按字段比较序号，只有比该字段已接受写入更新的序号才写入该
// 字段快照：较晚开始的操作（例如 Value/Check/Depends 内重入的 ResetFields、
// ValidateFields、ValidateField、Submit）不会被较早开始却较晚结束的评估
// 覆盖；ResetFields 以新序号清空尚未被更新序号覆盖的字段；ValidateField
// 只写目标字段，与其它字段互不覆盖。ValidateFields 的返回值、ValidateField
// 的返回值与 Submit 的成败/回调都来自本次调用自己的评估结果（即使随后被
// 更新序号的操作覆盖也不改写）。规则错误信号不持锁串行发布（同一绑定同一
// 时刻只有一个发布者，发布期间快照被并发/重入更新时继续发布到最新快照），
// 在信号发布中被触发的 reactive 订阅者（如 ui.Dynamic）重入控制器也不会
// 自死锁。
//
// 线程：与点击提交的同步路径一致，Value / 规则 / 信号发布 / 回调在调用线程
// 同步执行。规则错误与 Reset 静音信号属于窗口线程，从其它协程调用并需要
// 即时刷新界面时，请按 MyGo 约定经该窗口的 Context.Post 投递到窗口线程。
type FormInstance struct {
	mu      sync.Mutex
	binding *formInstanceBinding
}

// NewFormInstance 返回一个尚未绑定的 FormInstance；零值同样可用。
func NewFormInstance() *FormInstance { return &FormInstance{} }

// FormController 把 inst 绑定为 Form 的校验与提交控制器（语义见
// FormInstance）：绑定在 Form 构建时安装，同一 Form 多次传本选项时以最后
// 一项为准，FormController(nil) 解除先前选项且不 panic。未传本选项或传 nil
// 时 Form 保持旧行为（不创建控制器信号、不注册字段）。
func FormController(inst *FormInstance) FormOption {
	return func(c *formConfig) { c.instance = inst }
}

// formFieldReg 是某次 FormItem 构建的注册身份（每次构建新分配）：active
// 指向它时控制器的并发/重入提交才允许写该字段，旧构建的清理按身份移除，
// 不会误删后构建的注册。value 是本次构建的 getter 值读取器（无 getter 时为
// nil）；set 是本次构建通过 FormItemValueBinding 提供的 setter（nil 表示只读）。
// 值读取器与校验评估器 eval 解耦：value 只读 getter、不跑规则；eval 只在
// validatable（有 getter 且有 Required/Rules/Depends）时非 nil。注册/重建/隐藏/
// 卸载替换的是整个注册身份，旧注册的 getter/setter 随 active=false 一起失效，
// 永不再被 GetFieldValue(s) / SetFieldValue(s) 调用。
type formFieldReg struct {
	eval        func(still func() bool) (string, bool)
	validatable bool
	// value 读取 getter 当前值（无 getter 时为 nil）；只被 GetFieldValue(s) 在
	// 锁外调用，不参与 Required/Rules/Depends 与错误快照（见 formItemValue）。
	value func(still func() bool) (string, bool)
	// set 只在本次注册身份活动期间有效；调用 setter 永远不持有任何控制器
	// 内部锁（见 SetFieldValue / SetFieldsValue）。
	set func(string)
	// active 报告本次注册当前是否仍是该 label 的活动注册（重复 label 时仅最后
	// 注册的 FormItem 显示控制器规则错误；重建/移除时旧注册立即失效）。
	active atomic.Bool
}

// formBlurReg 是无控制器 onBlur 路径下一次 FormItem 构建的注册身份（R15-03）。
// eval 仅在本项可校验（有 getter 且有 Required/Rules/Depends）时非 nil；active
// 报告它当前是否该 label 的活动注册（供 errOf 决定是否显示共享 blurErr）。
type formBlurReg struct {
	eval   func() (string, bool)
	active atomic.Bool
}

// formBlurSlot 是同一 label 的无控制器注册栈（按构建顺序追加，新构建在旧构建
// 清理前登记，因此 Dynamic/Show 重建先压入新身份，旧清理按身份移除不会误删新
// 注册）。active 是栈顶存活注册；activeFallback 标记它因活动注册被移除而回退
// 成为活动（下一次新注册会先清掉回退期间写入的共享错误，避免旧规则串台）。
type formBlurSlot struct {
	stack          []*formBlurReg
	active         *formBlurReg
	activeFallback bool
}

// formBlurState 是无控制器 onBlur 的活动注册表。所有建/清理与失焦查询都在短暂
// 持有 mu 的内存操作内完成，不调用用户 getter/规则或写信号；active 标志另由
// atomic 供 errOf 无锁读取。
type formBlurState struct {
	mu    sync.Mutex
	slots map[string]*formBlurSlot
}

func newFormBlurState() *formBlurState {
	return &formBlurState{slots: map[string]*formBlurSlot{}}
}

// register 压入一次新构建注册并置为活动；旧活动失效。若旧活动是移除后的回退
// 注册（activeFallback），返回 true 让调用方清掉回退期间写入的共享错误——新
// 注册不应显示另一个较早注册的规则结果；动态重建直接替换的活动注册则保留最近
// 验证结果（activeFallback=false，返回 false）。
func (s *formBlurState) register(label string, reg *formBlurReg) (clearStale bool) {
	s.mu.Lock()
	slot := s.slots[label]
	if slot == nil {
		slot = &formBlurSlot{}
		s.slots[label] = slot
	}
	clearStale = slot.active != nil && slot.activeFallback
	if old := slot.active; old != nil {
		old.active.Store(false)
	}
	slot.stack = append(slot.stack, reg)
	reg.active.Store(true)
	slot.active = reg
	slot.activeFallback = false
	s.mu.Unlock()
	return clearStale
}

// unregister 按身份移除一次构建注册：被后构建覆盖的非活动注册直接移除不影响
// 活动；活动注册被隐藏/清理时回退到栈中前一个仍存活的注册（没有则活动为 nil
// 并删槽），返回 true 让调用方清掉共享 blurErr，避免上一活动注册的规则错误
// 显示到回退项上。新注册先于旧清理时旧注册已非活动，不会清掉新注册的快照。
func (s *formBlurState) unregister(label string, reg *formBlurReg) (activeChanged bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	slot := s.slots[label]
	if slot == nil {
		reg.active.Store(false)
		return false
	}
	idx := -1
	for i, r := range slot.stack {
		if r == reg {
			idx = i
			break
		}
	}
	if idx < 0 {
		reg.active.Store(false)
		return false
	}
	slot.stack = append(slot.stack[:idx], slot.stack[idx+1:]...)
	reg.active.Store(false)
	if slot.active != reg {
		return false
	}
	if n := len(slot.stack); n > 0 {
		slot.active = slot.stack[n-1]
		slot.active.active.Store(true)
		slot.activeFallback = true
	} else {
		slot.active = nil
		slot.activeFallback = false
		delete(s.slots, label)
	}
	return true
}

// active 返回该 label 当前的活动注册（最后构建的存活注册）；未注册/全部隐藏
// 返回 nil。
func (s *formBlurState) active(label string) *formBlurReg {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slot := s.slots[label]; slot != nil {
		return slot.active
	}
	return nil
}

// has 报告该 label 当前是否有存活的无控制器 onBlur 注册（用于让后构建的
// onChange 重复项也参与“最后活动注册”排序，与有控制器路径的注册语义一致）。
func (s *formBlurState) has(label string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	slot := s.slots[label]
	return slot != nil && len(slot.stack) > 0
}

// formField 是同一 Form 内一个 label 的持久字段槽位（首次注册时创建，Form
// 存活期间保留，FormItem 重建复用）：errSig 承载控制器规则错误（供 FormItem
// 的 errMemo 订阅），muted 在 ResetFields 后暂时静音 onChange 实时校验显示。
// snapshot / lastSeq / mutePending 由 formInstanceBinding.mu 保护。
type formField struct {
	label       string
	errSig      *ui.Signal[string]
	muted       *ui.Signal[bool]
	active      *formFieldReg
	snapshot    string
	lastSeq     uint64
	mutePending bool
}

// formFieldEntry 是一次控制器操作开始时捕获的活动字段（label、注册身份、
// 可校验性与求值函数）；评估在锁外进行，写回时要求槽位仍注册同一身份。
type formFieldEntry struct {
	label       string
	reg         *formFieldReg
	validatable bool
	eval        func(still func() bool) (string, bool)
}

// formFieldPublish 是发布循环的一次信号快照（见 drainPublish）。
type formFieldPublish struct {
	err   *ui.Signal[string]
	val   string
	muted *ui.Signal[bool]
}

// formInstanceBinding 是一次 Form 构建安装到 FormInstance 的校验状态：字段
// 槽位表（按 label 首次注册顺序）、提交回调与错误快照。closed 在解绑前
// 置位，让在途评估/提交立即发现失效。mu 只在内存快照/发布协调时短暂持有，
// 绝不在调用用户 Value / 规则 / 回调或设置信号时持有。
type formInstanceBinding struct {
	closed           atomic.Bool
	onFinish         func()
	onFinishFailed   func()
	onValidateFailed func(errors []string)

	mu         sync.RWMutex
	fields     []*formField
	byLabel    map[string]*formField
	nextSeq    uint64
	revision   uint64
	publishing bool
}

// bind 安装最新一次构建的绑定；后绑定覆盖先绑定（见 FormInstance）。
func (inst *FormInstance) bind(b *formInstanceBinding) {
	if inst == nil || b == nil {
		return
	}
	inst.mu.Lock()
	inst.binding = b
	inst.mu.Unlock()
}

// unbind 在 Form 作用域清理时按绑定身份解绑：先关闭本次构建的绑定（让在途
// 评估/提交立即发现失效），再仅在实例当前绑定仍是它时置 nil——较旧 Form 的
// 清理不会误清后构建的新绑定。
func (inst *FormInstance) unbind(b *formInstanceBinding) {
	if inst == nil || b == nil {
		return
	}
	b.closed.Store(true)
	inst.mu.Lock()
	if inst.binding == b {
		inst.binding = nil
	}
	inst.mu.Unlock()
}

// currentBinding 返回当前绑定的校验状态；未绑定或 nil 实例返回 nil。
func (inst *FormInstance) currentBinding() *formInstanceBinding {
	if inst == nil {
		return nil
	}
	inst.mu.Lock()
	defer inst.mu.Unlock()
	return inst.binding
}

// usable 报告该绑定是否仍可用于一次控制器操作：未清理且仍是实例当前目标。
// 绑定被重绑到别的 Form 后，旧绑定不再可用。
func (b *formInstanceBinding) usable(owner *FormInstance) bool {
	if b == nil || b.closed.Load() {
		return false
	}
	return owner.currentBinding() == b
}

// allocSeq 分配本次操作序号（调用开始时）。序号只增不减，是重入/并发提交时
// 「较晚开始者胜出」的依据。
func (b *formInstanceBinding) allocSeq() uint64 {
	b.mu.Lock()
	b.nextSeq++
	seq := b.nextSeq
	b.mu.Unlock()
	return seq
}

// register 在 FormItem 构建时注册（或刷新）一个 label 的活动字段：首次出现的
// label 追加新槽位（创建 errSig / muted 信号），再次注册（Dynamic/主题重建、
// 重复 label）复用槽位并替换 active 身份。value 是本次构建的 getter 值读取器
// （无 getter 时 nil）；eval 是校验评估器（仅 FormItemRequired/Rules/Depends
// 可校验时非 nil，validatable 由 eval != nil 推出）；set 是 FormItemValueBinding
// setter（nil 表示只读）。三者随注册身份一起发布/失效：旧注册不会被新注册
// 继承，旧构建的清理也不会移除新注册。返回槽位与本次注册身份；绑定已失效时
// 返回 nil。
func (b *formInstanceBinding) register(label string, value func(still func() bool) (string, bool), eval func(still func() bool) (string, bool), set func(string)) (*formField, *formFieldReg) {
	if b == nil || b.closed.Load() {
		return nil, nil
	}
	validatable := eval != nil
	reg := &formFieldReg{eval: eval, validatable: validatable, value: value, set: set}
	b.mu.Lock()
	f := b.byLabel[label]
	if f == nil {
		f = &formField{
			label:  label,
			errSig: ui.NewSignal(""),
			muted:  ui.NewSignal(false),
		}
		b.byLabel[label] = f
		b.fields = append(b.fields, f)
		if b.closed.Load() {
			b.mu.Unlock()
			return nil, nil
		}
	}
	if old := f.active; old != nil {
		old.active.Store(false)
	}
	reg.active.Store(true)
	f.active = reg
	b.mu.Unlock()
	return f, reg
}

// unregister 按注册身份移除 FormItem 清理对应的活动字段：仅当槽位的 active
// 仍是本次构建的注册身份时才移除（被后构建的 FormItem 覆盖时不误删）。
func (b *formInstanceBinding) unregister(label string, reg *formFieldReg) {
	if b == nil || reg == nil {
		return
	}
	b.mu.Lock()
	if f := b.byLabel[label]; f != nil && f.active == reg {
		f.active = nil
		reg.active.Store(false)
	}
	b.mu.Unlock()
}

// markChangedLocked 在已持有 b.mu 写锁、错误快照被接受后递增 revision，并
// 返回调用方是否应成为唯一信号发布者。已有发布者时由它循环发布到最新快照，
// 新提交者直接返回（不在锁内/发布中等待，避免重入自锁）。
func (b *formInstanceBinding) markChangedLocked() bool {
	b.revision++
	if b.publishing {
		return false
	}
	b.publishing = true
	return true
}

// stopPublishing 在发布因绑定失效中止时释放发布者标记。
func (b *formInstanceBinding) stopPublishing() {
	b.mu.Lock()
	b.publishing = false
	b.mu.Unlock()
}

// drainPublish 串行发布每个字段的规则错误与 Reset 静音到最新快照：不持有
// b.mu 调用 Signal.Set（订阅者的 reactive 回调可能同步执行并可重入控制器），
// 发布前取 revision，发布后若快照又被更新则继续循环，直到信号与快照一致。
// 绑定已清理时立即停止，不再写旧信号。
func (b *formInstanceBinding) drainPublish() {
	for {
		if b.closed.Load() {
			b.stopPublishing()
			return
		}
		b.mu.Lock()
		rev := b.revision
		pubs := make([]formFieldPublish, 0, len(b.fields))
		for _, f := range b.fields {
			p := formFieldPublish{err: f.errSig, val: f.snapshot}
			// ResetFields 设置的静音只发布一次：watcher 之后把 muted 清回
			// false 时，后续无关提交的发布循环不能把它重新置 true。
			if f.mutePending {
				p.muted = f.muted
				f.mutePending = false
			}
			pubs = append(pubs, p)
		}
		b.mu.Unlock()
		for _, p := range pubs {
			if b.closed.Load() {
				b.stopPublishing()
				return
			}
			// 先静音、再写错误：Reset 后从规则错误回到空时不会先闪一帧
			// onChange 实时错误；普通校验两者次序无影响。
			if p.muted != nil {
				p.muted.Set(true)
			}
			if p.err != nil {
				p.err.Set(p.val)
			}
		}
		b.mu.Lock()
		if b.revision == rev {
			b.publishing = false
			b.mu.Unlock()
			return
		}
		b.mu.Unlock()
	}
}

// mutate 在绑定锁内提交一次状态写入并（若快照/静音有变化）串行发布信号。
// 锁序固定为 inst.mu -> b.mu，不跨用户回调；write 只能做内存快照写入，不得
// 调用用户代码或设置信号。绑定已失效（卸载/重绑）时返回 live=false 且不写。
func (b *formInstanceBinding) mutate(owner *FormInstance, write func() []*formField) ([]*formField, bool) {
	owner.mu.Lock()
	if owner.binding != b || b.closed.Load() {
		owner.mu.Unlock()
		return nil, false
	}
	b.mu.Lock()
	updated := write()
	drain := false
	if len(updated) > 0 {
		drain = b.markChangedLocked()
	}
	b.mu.Unlock()
	owner.mu.Unlock()
	if drain {
		b.drainPublish()
	}
	return updated, true
}

// entries 捕获当前活动字段（按首次注册顺序）供一次操作评估；同时做一次
// still 检查，绑定已失效时 ok=false。
func (b *formInstanceBinding) entries(still func() bool) ([]formFieldEntry, bool) {
	if still != nil && !still() {
		return nil, false
	}
	b.mu.RLock()
	out := make([]formFieldEntry, 0, len(b.fields))
	for _, f := range b.fields {
		if f.active == nil {
			continue
		}
		out = append(out, formFieldEntry{
			label:       f.label,
			reg:         f.active,
			validatable: f.active.validatable,
			eval:        f.active.eval,
		})
	}
	b.mu.RUnlock()
	return out, true
}

// activeSetter 返回 label 当前活动注册身份及其 setter：未注册、当前隐藏
// （active == nil）或只读（set == nil）时返回 nil。只持有 b.mu 读锁读取内存；
// 调用方不得在持有任何控制器内部锁时调用返回的 setter（见 SetFieldValue）。
func (b *formInstanceBinding) activeSetter(label string) (*formFieldReg, func(string)) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	f := b.byLabel[label]
	if f == nil || f.active == nil || !f.active.active.Load() {
		return nil, nil
	}
	return f.active, f.active.set
}

// activeValue 返回 label 当前活动注册身份及其 getter 值读取器：未注册、当前
// 隐藏（active == nil）、无 getter（value == nil）或注册身份失效时返回 nil。
// 只持有 b.mu 读锁读取内存；调用方不得在持有任何控制器内部锁时调用返回的
// getter（见 GetFieldValue / GetFieldsValue）。
func (b *formInstanceBinding) activeValue(label string) (*formFieldReg, func(still func() bool) (string, bool)) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	f := b.byLabel[label]
	if f == nil || f.active == nil || !f.active.active.Load() {
		return nil, nil
	}
	return f.active, f.active.value
}

// slotLabels 按字段槽位（首次注册）顺序返回全部 label 副本（含当前隐藏的
// 槽位），供 SetFieldsValue 在锁外逐个应用；绑定锁只用于复制 label，随后每个
// 字段在真正调用 setter 前重新解析当前活动注册（隐藏/未注册跳过）。
func (b *formInstanceBinding) slotLabels() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]string, 0, len(b.fields))
	for _, f := range b.fields {
		out = append(out, f.label)
	}
	return out
}

// purgeInactiveLocked 清除已不再活动（隐藏/被移除）字段的陈旧错误快照并排队
// 清信号；在每次校验/提交写回时调用。较旧的评估不会写回已移除的字段。
func (b *formInstanceBinding) purgeInactiveLocked(seq uint64, updated *[]*formField) {
	for _, f := range b.fields {
		if f.active != nil || f.snapshot == "" {
			continue
		}
		f.snapshot = ""
		if seq > f.lastSeq {
			f.lastSeq = seq
		}
		*updated = append(*updated, f)
	}
}

// evaluateAll 在锁外按字段顺序计算所有活动字段的错误（不短路）：不可校验的
// 字段不调用 Value，结果 ""。failed 只含失败字段的首条文案（按顺序）。
// still 非 nil 时在每次调用用户 Value / 规则 / Depends 前后检查绑定是否仍
// 有效；失效立即返回 ok=false，不再调用剩余用户回调。
func (b *formInstanceBinding) evaluateAll(still func() bool, entries []formFieldEntry) (msgs, failed []string, ok bool) {
	msgs = make([]string, len(entries))
	for i, e := range entries {
		if !e.validatable || e.eval == nil {
			continue
		}
		if still != nil && !still() {
			return nil, nil, false
		}
		msg, evalOK := e.eval(still)
		if !evalOK || (still != nil && !still()) {
			return nil, nil, false
		}
		msgs[i] = msg
		if msg != "" {
			failed = append(failed, msg)
		}
	}
	return msgs, failed, true
}

// commitAll 按操作序号提交全部捕获字段（msgs 长度 = entries 数）。只有槽位
// 仍注册同一身份且序号比该字段 lastSeq 更新的才被接受；同时清理非活动字段
// 的陈旧快照。返回被接受的（快照有变化的）槽位与绑定是否仍有效。
func (b *formInstanceBinding) commitAll(owner *FormInstance, seq uint64, entries []formFieldEntry, msgs []string) ([]*formField, bool) {
	return b.mutate(owner, func() []*formField {
		var updated []*formField
		for i, e := range entries {
			f := b.byLabel[e.label]
			if f == nil || f.active != e.reg || seq <= f.lastSeq {
				continue
			}
			if f.snapshot != msgs[i] {
				updated = append(updated, f)
			}
			f.snapshot = msgs[i]
			f.lastSeq = seq
		}
		b.purgeInactiveLocked(seq, &updated)
		return updated
	})
}

// commitOne 只按操作序号提交一项（ValidateField / 失焦验证）：不影响其它项，
// 也不受其它字段更新序号影响；同时清理非活动字段的陈旧快照。accepted 报告
// 本次写入是否被接受（槽位仍注册同一身份且序号较新），live 报告绑定是否仍
// 有效。失焦验证用 accepted 决定是否解除 ResetFields 静音/置 touched。
func (b *formInstanceBinding) commitOne(owner *FormInstance, seq uint64, label string, reg *formFieldReg, msg string) ([]*formField, bool, bool) {
	accepted := false
	updated, live := b.mutate(owner, func() []*formField {
		var updated []*formField
		if f := b.byLabel[label]; f != nil && f.active == reg && seq > f.lastSeq {
			accepted = true
			if f.snapshot != msg {
				updated = append(updated, f)
			}
			f.snapshot = msg
			f.lastSeq = seq
		}
		b.purgeInactiveLocked(seq, &updated)
		return updated
	})
	return updated, accepted, live
}

// validateForBlur 在 onBlur 模式下执行一次失焦验证：按 label 当前活动注册校验
// （与 ValidateField 相同的字段解析：重复 label 最后注册者；隐藏/未注册/绑定
// 失效不校验，返回 accepted=false），只把结果写回规则错误快照，不调用提交
// 回调、不写 touched/muted（由 FormItem 的失焦处理器在 accepted 后更新）。
// 与显式校验共用操作序号：较晚开始的显式校验/ResetFields/失焦验证优先，旧
// 失焦结果不会覆盖更新的结果；若期间活动注册被重建替换（同名同 label）则
// accepted=false，不写入旧注册的求值结果。getter/规则/Depends 均在锁外调用。
func (b *formInstanceBinding) validateForBlur(owner *FormInstance, label string) (accepted, live bool) {
	if b == nil || owner == nil || !b.usable(owner) {
		return false, false
	}
	b.mu.RLock()
	f := b.byLabel[label]
	if f == nil || f.active == nil || !f.active.active.Load() {
		b.mu.RUnlock()
		return false, true
	}
	reg := f.active
	validatable := reg.validatable
	eval := reg.eval
	b.mu.RUnlock()
	seq := b.allocSeq()
	still := func() bool { return b.usable(owner) }
	if !still() {
		return false, false
	}
	msg := ""
	if validatable && eval != nil {
		var ok bool
		msg, ok = eval(still)
		if !ok || !still() {
			return false, false
		}
	}
	_, accepted, live = b.commitOne(owner, seq, label, reg, msg)
	return accepted, live
}

// ValidateFields 对当前所有活动注册字段无视 touched 评估 Required / Rules /
// Depends 并写回规则错误：写回控制器规则错误信号，界面据此刷新错误文案、
// Invalid / 错误描边与 Description / RoleAlert 读屏；无 FormItemValue 或没有
// Required/Rules/Depends 的字段不调用 Value、不会失败。返回按字段首次注册
// 顺序排列的失败字段首条错误文案；全部通过、空 Form、未绑定或 nil 实例返回
// nil。本方法不调用 FormOnFinish / FormOnFinishFailed / FormOnValidateFailed；
// 需要统一提交与失败回调请用 Submit。未触碰字段的失败同样显示。
func (inst *FormInstance) ValidateFields() []string {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return nil
	}
	seq := b.allocSeq()
	still := func() bool { return b.usable(inst) }
	if !still() {
		return nil
	}
	entries, ok := b.entries(still)
	if !ok {
		return nil
	}
	msgs, failed, ok := b.evaluateAll(still, entries)
	if !ok {
		return nil
	}
	if _, live := b.commitAll(inst, seq, entries, msgs); !live {
		return nil
	}
	if len(failed) == 0 {
		return nil
	}
	return failed
}

// Submit 是完整提交路径：同步校验全部当前活动字段（不短路、无视 touched、每
// 字段首条错误）。全部通过（包括空 Form 或无任何可校验规则）时清空规则错误
// 并调用 FormOnFinish 一次；至少一个字段失败时写回全部错误，先调用
// FormOnValidateFailed（若设，参数为本字段序的失败文案副本）再调用
// FormOnFinishFailed（若设）各一次，不调用 FormOnFinish。静态
// FormItemErrorText 不拦截提交。回调在不持有控制器锁时调用，可重入任意
// FormInstance 方法；若回调使绑定失效（卸载/重绑），旧绑定后续回调不再
// 调用。未绑定、已卸载或 nil 实例为安全空操作。
func (inst *FormInstance) Submit() {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return
	}
	seq := b.allocSeq()
	still := func() bool { return b.usable(inst) }
	if !still() {
		return
	}
	entries, ok := b.entries(still)
	if !ok {
		return
	}
	msgs, failed, ok := b.evaluateAll(still, entries)
	if !ok {
		return
	}
	if _, live := b.commitAll(inst, seq, entries, msgs); !live {
		return
	}
	if len(failed) > 0 {
		if still() && b.onValidateFailed != nil {
			b.onValidateFailed(append([]string(nil), failed...))
		}
		if still() && b.onFinishFailed != nil {
			b.onFinishFailed()
		}
		return
	}
	if still() && b.onFinish != nil {
		b.onFinish()
	}
}

// GetFieldError 返回 label 对应活动字段当前保存的控制器规则错误文案：未提交
// / 未校验 / 已被 ResetFields 或通过校验清空后为 ""；外部静态
// FormItemErrorText 不计入（即使界面正优先显示静态错误）；label 不存在、字段
// 当前被隐藏/移除或实例未绑定均为 ""。只改应用侧值而未再次校验时保留上次
// 规则错误快照（界面 onChange 实时校验可能已先变化，见 FormItemValue）。
func (inst *FormInstance) GetFieldError(label string) string {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return ""
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	f := b.byLabel[label]
	if f == nil || f.active == nil {
		return ""
	}
	return f.snapshot
}

// GetFieldsError 返回当前所有活动注册字段的规则错误快照副本
// （map[label]error）；无错字段的值为 ""，被隐藏/移除的字段不在其中，重复
// label 只出现一次。修改返回的 map 不影响控制器状态。未绑定、已卸载或 nil
// 实例返回 nil；已绑定但没有活动字段时返回非 nil 的空 map。
func (inst *FormInstance) GetFieldsError() map[string]string {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return nil
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make(map[string]string, len(b.fields))
	for _, f := range b.fields {
		if f.active == nil {
			continue
		}
		out[f.label] = f.snapshot
	}
	return out
}

// GetFieldValue 读取 label 当前活动注册的 FormItemValue / FormItemValueBinding
// getter 的当前值（只读、不缓存、不校验）。字段寻址与 SetFieldValue /
// GetFieldError 一致：label 为字段键，重复 label 取最后注册的活动字段；被
// ui.Show 隐藏、ui.Dynamic 重建后尚未重新注册、已清理、或实例未绑定/当前绑定
// 被后构建的 Form 替换时不可读，返回 ""。label 不存在、字段没有 getter（普通
// FormItem、nil getter 或 FormItemValueBinding(nil, set)）也返回 ""；仅 setter
// 为空（FormItemValue、FormItemValueBinding 的 getter 配 nil set 等只读绑定）
// 不影响读取。
//
// 本方法只调用 getter：不校验、不调用 FormRule.Check / FormItemDepends、不写
// 规则错误快照、不改 touched / muted、不写任何信号、不触发 FormOnFinish /
// FormOnFinishFailed / FormOnValidateFailed。无规则但有 FormItemValue /
// FormItemValueBinding 的字段同样可读，且不会被借此变成可校验字段。getter 在
// 不持有控制器内部锁时调用，因此可同步重入 SetFieldValue / SetFieldsValue /
// ValidateField / ValidateFields / Submit / ResetFields / GetFieldValue(s) /
// GetFieldError(s) 等任意 FormInstance 方法而不自死锁。若 getter 使绑定失效或
// 被替换（或 getter 返回时绑定已不可用），本次读取作废并返回 ""。若 getter
// 自身导致本字段隐藏、被移除或同 label 的重建替换了本次注册（getter 返回时
// reg 已不活动），本次读取同样作废并返回 ""（不返回旧注册读到的字符串）；
// 其后再次调用按当时新的活动注册/绑定状态读取。
//
// 可在其它协程调用；内部锁只保护指针/注册表，getter 读取的共享数据由应用
// 自行同步。
func (inst *FormInstance) GetFieldValue(label string) string {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return ""
	}
	still := func() bool { return b.usable(inst) }
	if !still() {
		return ""
	}
	reg, value := b.activeValue(label)
	if reg == nil || value == nil {
		return ""
	}
	if !still() || !reg.active.Load() {
		return ""
	}
	v, ok := value(still)
	if !ok || !still() || !reg.active.Load() {
		return ""
	}
	return v
}

// GetFieldsValue 返回当前所有可读字段的当前值副本（map[label]value），按字段
// 槽位首次注册顺序逐个调用 getter（结果 map 本身无序）。只包含当前活动且有
// getter 的字段：被 ui.Show 隐藏、ui.Dynamic 重建后尚未重新注册、已清理或
// 未注册的字段不出现；普通 FormItem 与 nil getter 不出现；只读绑定（set 为空）
// 只要有 getter 就出现；重复 label 只出现一次（最后注册的活动 getter）。候选
// 为调用开始时已注册的全部字段槽（含当前隐藏的槽位），每个字段在调用前重新
// 检查当前活动注册，因此被前面 getter 重新显示或重建的字段使用当时最新的活动
// getter；调用中才首次注册的新 label 不在本次结果内。未绑定、已卸载、nil 实例
// 或无活动可读字段时返回非 nil 空 map；修改返回的 map 不影响控制器状态。
//
// 本方法只调用 getter：不校验、不调用 FormRule.Check / Depends、不写规则错误
// 快照、不改 touched / muted、不写任何信号、不触发提交/失败回调；无规则但有
// getter 的字段可读且不会被借此变成可校验字段。getter 在锁外逐字段调用，可
// 同步重入任意 FormInstance 方法；若 getter 使绑定失效/被替换（或 getter 返回
// 时绑定已不可用），立即停止调用剩余 getter 并返回已读取的字段（当前字段不计
// 入）。若 getter 自身导致本字段隐藏、被移除或同 label 的重建替换了本次注册
// （getter 返回时 reg 已不活动），跳过该字段（不把旧注册读到的值放进 map）；
// 绑定仍可用时继续读取后续字段，已收集的前序字段保留——本次不重读同 label 的
// 新 getter（下一次调用才读新值）。getter 重入隐藏/重建后续字段时按逐个调用
// 前的当前活动注册处理。
//
// 可在其它协程调用；内部锁只保护指针/注册表，getter 读取的共享数据由应用
// 自行同步。
func (inst *FormInstance) GetFieldsValue() map[string]string {
	out := make(map[string]string)
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return out
	}
	still := func() bool { return b.usable(inst) }
	if !still() {
		return out
	}
	for _, label := range b.slotLabels() {
		if !still() {
			break
		}
		reg, value := b.activeValue(label)
		if reg == nil || value == nil {
			continue
		}
		if !still() {
			break
		}
		if !reg.active.Load() {
			continue
		}
		v, ok := value(still)
		if !ok || !still() {
			break
		}
		if !reg.active.Load() {
			continue
		}
		out[label] = v
	}
	return out
}

// SetFieldValue 通过字段当前的 FormItemValueBinding setter 写入一个字符串值
// （桌面 FormInstance 对 antd setFieldValue 的本地子集）。字段寻址与
// GetFieldError / ValidateField 一致：以 FormItem 的 label 为键，取当前活动
// 注册（重复 label 为最后注册者）；被 ui.Show 隐藏、ui.Dynamic 重建后尚未
// 重新注册或已清理的字段不可写。以下情况返回 false 且不调用任何 setter：
// 实例未绑定（含 nil 实例、零值未绑定）、绑定已卸载/被后构建的 Form 替换、
// label 未知、字段当前隐藏/未注册、字段只读（FormItemValue、只读绑定、
// nil set 或普通 FormItem）、或该注册身份已失效（重建/清理后的旧 setter
// 绝不调用）。
//
// 调用 setter 时不持有控制器的任何内部锁（inst.mu / formInstanceBinding.mu），
// 因此 setter 可以同步重入 ValidateFields / ValidateField / Submit /
// ResetFields / GetFieldError / GetFieldsError / SetFieldValue / SetFieldsValue，
// 不会自死锁。调用前检查绑定仍可用且本次注册仍是活动身份；setter 至多调用
// 一次。返回 true 只表示本次确实调用了一次当前活动的 setter，不承诺 getter 已
// 同步到新值，也不承诺校验通过：本方法不直接校验、不改规则错误快照、不调用
// FormOnFinish / FormOnFinishFailed / OnValidateFailed（Form 没有 OnChange
// 回调）。调用后还会复核绑定/注册是否仍活动，但即使 setter 内使绑定失效或
// 重建了该字段，本次仍返回 true（setter 已被调用）；其后再次调用按最新绑定
// 状态返回 false。
//
// 值如何生效由应用侧的 setter/getter 决定：若 setter 写回 getter 读取的响应式
// 信号，现有 ui.Watch(cfg.value) 会置该字段 touched=true（首次真实变化后）并
// 触发现行 onChange 实时校验——错误文案与 Invalid 状态会随新值刷新，ResetFields
// 之后的静音也按既有语义在真实值变化时解除；若 getter 是非响应式读取（如普通
// 变量），setter 只改应用数据，错误文案/Invalid 与规则错误快照都不会自动刷新，
// 需随后调用 ValidateField / ValidateFields / Submit 才会重新读取 getter。
// ResetFields 不清除 setter，ResetFields 之后 setter 仍可写（其余 Reset 语义不变）。
// 本方法不绕过 ResetFields 的静音：它不直接触碰 touched/muted/错误快照，
// 只调用 setter；信号变化后的显示仍完全由既有 ui.Watch / FormItem 路径决定。
//
// 并发：可在其它协程调用；内部锁只保护指针/注册表，setter 与 getter 由应用
// 自行保证对共享数据的同步。
func (inst *FormInstance) SetFieldValue(label, value string) bool {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return false
	}
	if !b.usable(inst) {
		return false
	}
	reg, set := b.activeSetter(label)
	if reg == nil || set == nil {
		return false
	}
	// 真正调用前再复核：activeSetter 与这里之间可能发生了卸载/重绑或注册替换；
	// 锁不跨越 setter 调用。
	if !b.usable(inst) || !reg.active.Load() {
		return false
	}
	set(value)
	// 调用后复核绑定/注册身份是否仍活动；结果不改变返回值（true 仅表示
	// setter 已被调用一次）。SetFieldsValue 用同类复核决定是否继续后续字段。
	_ = b.usable(inst) && reg.active.Load()
	return true
}

// SetFieldsValue 按字段首次注册顺序批量应用 values 中存在的 label（与
// GetFieldsError 的字段槽顺序一致；重复 label 共享一个槽位、取最后注册的
// 活动字段，且本次调用至多处理一次）。候选 label 为调用开始时已注册的全部
// 字段槽（含当前隐藏的槽位）；未注册 label 忽略；调用前逐个重新检查当前是否
// 仍活动（隐藏/未注册跳过），因此被前面 setter 重新显示的字段也会按当时最新
// 活动注册应用。只读字段（无 setter：FormItemValue、nil set 或普通 FormItem）
// 跳过。每个字段最多调用一次当前活动 setter；返回实际调用了 setter 的 label
// 顺序副本（总是非 nil：空 map、nil map、全未命中或未绑定均返回 []string{}）。
//
// values 在方法开始时复制为快照；即使某个 setter 重入修改传入的 map，也不
// 影响本次后续字段读取的值。setter 可同步重入任意 FormInstance 方法（不持
// 控制器内部锁调用）：每个字段在调用前重新检查绑定仍可用且该 label 的当前
// 活动注册仍有 setter；若前面的 setter 隐藏了后续字段则跳过该字段，若前面的
// setter 重建了 FormItem（Dynamic/主题重建仍属同一绑定）则使用重建后的活动
// setter，若前面的 setter 使绑定失效（卸载 Form、或被后构建的 Form/重绑替换）
// 则立即停止，不再调用剩余字段的 setter，返回已应用的 labels。setter 重入
// SetFieldsValue 是独立的嵌套调用，各自按本次快照顺序应用（各自每个字段至多
// 一次）；外层仍继续自己的顺序。
//
// 与 SetFieldValue 相同：本方法不直接校验、不写规则错误快照、不调用提交/失败
// 回调，也不直接触发 OnChange；返回的 labels 只表示 setter 被调用。setter
// 写响应式 getter 信号时由现有 ui.Watch 触发 touched/onChange 校验，写非响应式
// getter 时错误刷新只在下一次显式 ValidateField / ValidateFields / Submit 发生。
// 未绑定、已卸载、nil 实例或空 values 返回非 nil 空切片。
func (inst *FormInstance) SetFieldsValue(values map[string]string) []string {
	applied := make([]string, 0)
	b := inst.currentBinding()
	if b == nil || b.closed.Load() || len(values) == 0 {
		return applied
	}
	if !b.usable(inst) {
		return applied
	}
	// 复制 values 快照：setter 可能重入改写传入 map（Go map 不是并发安全的，
	// 本次调用也不依赖其后续稳定）。
	vals := make(map[string]string, len(values))
	for k, v := range values {
		vals[k] = v
	}
	labels := b.slotLabels()
	seen := make(map[string]struct{}, len(labels))
	for _, label := range labels {
		if _, dup := seen[label]; dup {
			continue
		}
		seen[label] = struct{}{}
		if !b.usable(inst) {
			break
		}
		v, ok := vals[label]
		if !ok {
			continue
		}
		reg, set := b.activeSetter(label)
		if reg == nil || set == nil {
			continue
		}
		if !b.usable(inst) {
			break
		}
		if !reg.active.Load() {
			continue
		}
		set(v)
		applied = append(applied, label)
		if !b.usable(inst) {
			break
		}
	}
	return applied
}

// ResetFields 清空控制器规则错误（所有字段的快照与界面规则错误显示；包括当前
// 隐藏字段的陈旧快照），并让字段显示回到「未触碰」状态：已 touched 的字段
// 在 Reset 后不再显示 onChange 实时规则错误，直到下一次值变化或显式校验 /
// 提交重新计算。不重置应用侧信号值、不修改 FormItemErrorText 静态错误（它
// 仍按最高优先级显示）、不调用 FormOnFinish / FormOnFinishFailed /
// FormOnValidateFailed。下一次 ValidateFields / ValidateField / Submit 重新
// 调用 Value 计算。不清除 FormItemValueBinding 的 setter：Reset 后 setter 仍可
// 写（但不会清掉本次 Reset 的静音，除非 setter 写回响应式 getter 信号使既有
// ui.Watch 路径解除它）。未绑定、已卸载或 nil 实例为安全空操作。
func (inst *FormInstance) ResetFields() {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return
	}
	seq := b.allocSeq()
	_, _ = b.mutate(inst, func() []*formField {
		var updated []*formField
		for _, f := range b.fields {
			if seq <= f.lastSeq {
				continue
			}
			f.lastSeq = seq
			changed := false
			if f.snapshot != "" {
				f.snapshot = ""
				changed = true
			}
			if !f.mutePending && f.muted != nil {
				f.mutePending = true
				changed = true
			}
			if changed {
				updated = append(updated, f)
			}
		}
		return updated
	})
}

// ValidateField 是本地扩展的单字段显式校验：只校验 label 对应的当前活动字段
// 并写回该字段规则错误，不影响其它字段的错误（并发/重入时其它字段的写入
// 也不影响它）；返回该字段首条失败文案，通过、无 FormItemValue / 无可校验
// 规则、label 不存在或当前隐藏、未绑定、已卸载或 nil 实例均返回 ""。不调用
// FormOnFinish / FormOnFinishFailed / FormOnValidateFailed。
func (inst *FormInstance) ValidateField(label string) string {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return ""
	}
	b.mu.RLock()
	f := b.byLabel[label]
	if f == nil || f.active == nil || !f.active.validatable || f.active.eval == nil {
		b.mu.RUnlock()
		return ""
	}
	reg := f.active
	eval := reg.eval
	b.mu.RUnlock()
	seq := b.allocSeq()
	still := func() bool { return b.usable(inst) }
	if !still() {
		return ""
	}
	msg, ok := eval(still)
	if !ok || !still() {
		return ""
	}
	if _, _, live := b.commitOne(inst, seq, label, reg, msg); !live {
		return ""
	}
	return msg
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

// formTextEstimateDIP 估算 label 行文本在主题字号下的自然宽度（DIP），只用于
// 水平富标签的列宽预留。它是按字形类别分档的字体相关上界估算，不是精确字体
// 度量（换字体会变）：空格/制表 0.3em；ASCII 非空格 1.08em（覆盖 MyGo 默认字体
// 实测 W≈1.018em、@≈1.03em、M≈0.977em）；CJK 汉字/全角标点/韩文/假名/全角
// 字母等 1em；其余非 ASCII（Latin 扩展 Ǆ≈1.238em、符号 ☺≈1.373em、⌫≈1.281em、
// emoji 😀/🚀/👍≈1.373em，以及 ZWJ/变体选择符等）统一按 1.45em 高上界。多码点
// emoji 序列（如家庭/彩虹旗）按码点累加会明显高估，这是“宁可略宽”的代价。
// 若 65% 行宽上限、极窄窗或额外字体/未覆盖字形仍不足，由 labelRow 的收缩优先级
// （可选文案先省略、再裁剪 label，固定子项不溢出）处理；不承诺任何字体下绝不
// 截断。真实最终宽度由 MyGo 文本布局决定，测试以 tt.Find 对照独立 Row 自然宽。
func formTextEstimateDIP(text string, t *ui.Theme) float32 {
	var w float32
	for _, r := range text {
		switch {
		case r == ' ' || r == '\t':
			w += t.FontSize * 0.3
		case r < 0x80:
			w += t.FontSize * 1.08
		case formTextIsCJKWide(r):
			w += t.FontSize
		default:
			// 非 ASCII、非 CJK/全角：Latin 扩展、符号区、emoji、变体选择符、
			// ZWJ 等。MyGo 默认字体实测最宽约 1.373em，1.45em 留余量；多码点
			// 序列会被高估，可接受。
			w += t.FontSize * 1.45
		}
	}
	return w
}

// formTextIsCJKWide 标出按约 1em 估算的 CJK/全角/韩文/假名/全角标点区段；
// 其余非 ASCII（Latin 扩展、符号、emoji 等）走 1.45em 高上界。区段是宽度估算
// 分类，不是 Unicode 字符属性表；保守宁可把半角假名等也按 1em 估宽，不低估。
func formTextIsCJKWide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x11FF: // Hangul Jamo
		return true
	case r >= 0x2E80 && r <= 0x303F: // CJK radicals / symbols / punctuation
		return true
	case r >= 0x3040 && r <= 0x33FF: // Hiragana, Katakana, Bopomofo, CJK compat/enclosed
		return true
	case r >= 0x3400 && r <= 0x4DBF: // CJK Ext A
		return true
	case r >= 0x4E00 && r <= 0x9FFF: // CJK Unified
		return true
	case r >= 0xA960 && r <= 0xA97F: // Hangul Jamo Ext A
		return true
	case r >= 0xAC00 && r <= 0xD7FF: // Hangul Syllables + Jamo Ext B
		return true
	case r >= 0xF900 && r <= 0xFAFF: // CJK Compatibility Ideographs
		return true
	case r >= 0xFE10 && r <= 0xFE1F: // Vertical Forms
		return true
	case r >= 0xFE30 && r <= 0xFE6F: // CJK Compatibility Forms + Small Form Variants
		return true
	case r >= 0xFF00 && r <= 0xFFEF: // Fullwidth Forms (含半角片假名，保守按 1em)
		return true
	}
	return false
}

// noteLabelColumnNeed 记录本 Form 水平 label 列所需宽度并决定是否启用自适应。
// 只有富标签（tooltip / Optional 可选文案）把 adaptive 置真；默认 Asterisk 且
// 无 tooltip 的旧表单只记录不启用，旧宽度/像素保持不变。用信号使同一 Form
// 中早先构建的 labelRow 也统一扩宽，控件列起点仍对齐。
func (fc *formConfig) noteLabelColumnNeed(need float32, adaptive bool) {
	if fc == nil {
		return
	}
	// 构建期对这两个私有信号的读写必须 Untrack：整 Form 位于 ui.Dynamic 内时，
	// 否则外层动态 effect 会订阅它们，构建中 Set 又会唤醒该 effect 重建整个
	// Form，形成「effects keep waking each other」。动态宽度属性本身仍在自己的
	// style 绑定 effect 中正常跟踪信号，早先行会随本表最大需要扩宽。
	ui.Untrack(func() struct{} {
		if adaptive && fc.labelColAdaptive != nil && !fc.labelColAdaptive.Get() {
			fc.labelColAdaptive.Set(true)
		}
		if fc.labelColNeed != nil && need > fc.labelColNeed.Get() {
			fc.labelColNeed.Set(need)
		}
		return struct{}{}
	})
}

// formOptionalText 取当前 Locale 的 FormOptional；空串按字段回退
// DefaultLocale().FormOptional，不影响其它 Locale 字段/控件。
func formOptionalText() string {
	if s := loc().FormOptional; s != "" {
		return s
	}
	return DefaultLocale().FormOptional
}

// FormItemOption 定制 FormItem。
type FormItemOption func(*formItemConfig)

type formItemConfig struct {
	required bool
	help     string
	err      string
	// extra 是 FormItemExtra 提供的常驻字段说明（antd FormItem.extra）：独立于
	// help/错误，在错误/帮助之后始终显示；仅空白视为未设置（不建节点、不进读屏
	// Description）。与 help/err 不同，不参与错误替代/优先级。重复传本选项最后
	// 调用者生效。
	extra string
	value func() string
	// set 是 FormItemValueBinding 提供的写回函数（nil 表示只读）；FormItem 构建时
	// 随本次注册身份登记到控制器绑定，见 formFieldReg.set 与
	// FormInstance.SetFieldValue / SetFieldsValue。FormItemValue 会把 set 清回
	// nil，二者以选项调用顺序最后者为准。
	set   func(string)
	rules []FormRule
	// depends 跨字段依赖（antd dependencies + validator 的轻量等价物）：
	// deps 为字段名 → 取值函数，dependFn 在当前值与依赖值下返回错误文案。
	depends  map[string]func() string
	dependFn func(cur string, deps map[string]string) string
	// validateTriggerSet / validateTriggerBlur 是 FormItemValidateTriggerOnBlur() /
	// FormItemValidateTriggerOnChange() 的本项覆盖：validateTriggerSet=false
	// （默认）表示继承所在 Form 的 validateTriggerOnBlur；true 时按
	// validateTriggerBlur 使用失焦（true）/实时 onChange（false）。两者在同一项
	// 上多次调用以后调用者为准；不引入数组/组合 trigger。
	validateTriggerSet  bool
	validateTriggerBlur bool
	// tooltip 是 FormItemTooltip 提供的 label 侧提示文案：仅空白视为未设置
	// （不渲染图标/Tab 停靠/节点、不改读屏/像素）；非空白同时作为图标按钮的
	// Description 与深色提示气泡文本。重复传本选项最后调用者生效（空串清除）。
	tooltip string
	// validateLabel / validateMessages 是 FormItem 构建时从参数与所在 formConfig
	// 取的校验文案快照（仅同一文件内求值使用）：label 空/纯空白归一为空串；
	// validateMessages 是 Form 级模板 map 的只读引用（Form Option 应用时已拷贝，
	// 整个 Form 重建会换新 config）。未设置时 validateMessages 为 nil，旧路径
	// 的默认 Locale 文案/旧 Message 不变。
	validateLabel    string
	validateMessages map[string]string
	// extraContent 是 FormItemExtraContent 提供的内容构建闭包；非 nil 时优先于
	// extra 字符串（与调用顺序无关），nil 清除并回退字符串。闭包每次 FormItem
	// 构建/主题或 Dynamic 重建调用一次，节点由闭包新建；不参与校验/descOf/读屏
	// 自动注入。字符串 extra 配置始终保留，供清除内容后回退。
	extraContent func()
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

// formRuleFailure 标识 FormRule.validateStopWith 本次命中的失败种类，用于选择
// FormValidateMessages 模板键与回退 Locale 文案（规则顺序仍由 validateStopWith
// 固定为 Required→MinLen→MaxLen→Pattern→Check）。
type formRuleFailure uint8

const (
	formRuleFailureNone formRuleFailure = iota
	formRuleFailureRequired
	formRuleFailureMin
	formRuleFailureMax
	formRuleFailurePattern
	formRuleFailureCheck
)

func (k formRuleFailure) templateKey() string {
	switch k {
	case formRuleFailureRequired:
		return "required"
	case formRuleFailureMin:
		return "string.min"
	case formRuleFailureMax:
		return "string.max"
	case formRuleFailurePattern:
		return "pattern"
	case formRuleFailureCheck:
		return "default"
	}
	return ""
}

// formValidateContext 是单次 FormItem 求值的文案上下文：label 为空/纯空白时
// 归一为空串；messages 是 Form 级模板只读快照（nil/空 map 表示未设置）。
type formValidateContext struct {
	label    string
	messages map[string]string
}

// formValidateVarPattern 对齐上游 replaceMessage 的 /\$\{\w+\}/g：只识别
// ${标识符}；其他 ${...}（含 ${}、${a.b}）或未知标识符原样保留。
var formValidateVarPattern = regexp.MustCompile(`\$\{(\w+)\}`)

// formExpandValidateTemplate 只做 ${name} 文本替换（已知变量替换为值，未知变量
// 保留原 token）；不 fmt、不递归展开替换结果。没有 ${ 的旧 Message 快速原样。
func formExpandValidateTemplate(tpl string, vars map[string]string) string {
	if !strings.Contains(tpl, "${") {
		return tpl
	}
	return formValidateVarPattern.ReplaceAllStringFunc(tpl, func(tok string) string {
		name := tok[2 : len(tok)-1]
		if v, ok := vars[name]; ok {
			return v
		}
		return tok
	})
}

// formRuleLocaleMessage 是未命中 Message/模板时的旧 Locale 文案（不解析 ${}）：
// 与重构前 validateStop 逐字一致。
func (r FormRule) formRuleLocaleMessage(kind formRuleFailure) string {
	switch kind {
	case formRuleFailureRequired:
		return loc().FormRequired
	case formRuleFailureMin:
		return sprintf(loc().FormMinLenFormat, r.MinLen)
	case formRuleFailureMax:
		return sprintf(loc().FormMaxLenFormat, r.MaxLen)
	case formRuleFailurePattern:
		return loc().FormPattern
	case formRuleFailureCheck:
		return loc().FormCheck
	}
	return ""
}

// formRuleTemplateMessage 取对应模板键（仅 TrimSpace 为空视为未设置并回退；
// 非空模板保留首尾空白）并替换该键允许的变量：required/default → label；
// string.min → label/min；string.max → label/max；pattern → label/pattern。
func (r FormRule) formRuleTemplateMessage(kind formRuleFailure, vc *formValidateContext) (string, bool) {
	if vc == nil {
		return "", false
	}
	key := kind.templateKey()
	if key == "" {
		return "", false
	}
	tpl, ok := vc.messages[key]
	if !ok || strings.TrimSpace(tpl) == "" {
		return "", false
	}
	vars := map[string]string{"label": vc.label}
	switch kind {
	case formRuleFailureMin:
		vars["min"] = strconv.Itoa(r.MinLen)
	case formRuleFailureMax:
		vars["max"] = strconv.Itoa(r.MaxLen)
	case formRuleFailurePattern:
		if r.Pattern != nil {
			vars["pattern"] = "/" + r.Pattern.String() + "/"
		}
	}
	return formExpandValidateTemplate(tpl, vars), true
}

// formRuleFailureMessage 返回单条规则失败的最终文案：非空 Message（展开该规则
// 实际提供的已知变量）→ 对应模板 → 旧 Locale。vc == nil 用于旧 validate /
// validateStop 兼容包装：Message 原样、不插值，且只回退 Locale（与重构前一致）。
func (r FormRule) formRuleFailureMessage(kind formRuleFailure, vc *formValidateContext) string {
	if vc == nil {
		if r.Message != "" {
			return r.Message
		}
		return r.formRuleLocaleMessage(kind)
	}
	if r.Message != "" {
		vars := map[string]string{"label": vc.label}
		// Message 可展开该规则实际提供的 MinLen/MaxLen/Pattern（未设置的不定义，
		// 按未知变量原样保留）；模板键仍只暴露各自表格列出的变量。
		if r.MinLen > 0 {
			vars["min"] = strconv.Itoa(r.MinLen)
		}
		if r.MaxLen > 0 {
			vars["max"] = strconv.Itoa(r.MaxLen)
		}
		if r.Pattern != nil {
			vars["pattern"] = "/" + r.Pattern.String() + "/"
		}
		return formExpandValidateTemplate(r.Message, vars)
	}
	if msg, ok := r.formRuleTemplateMessage(kind, vc); ok {
		return msg
	}
	return r.formRuleLocaleMessage(kind)
}

// validate 返回错误文案；通过时为空串。兼容旧内部调用包装：不带 label/模板
// 上下文，Message 原样、回退 Locale，与重构前后一致；FormItem 求值统一走
// validateStopWith 携带模板快照。
func (r FormRule) validate(v string) string {
	msg, _ := r.validateStopWith(v, nil, nil)
	return msg
}

// validateStop 是 validate 的可中止兼容包装（无 label/模板）：still 非 nil 时
// 在调用用户 Check 前后检查绑定是否仍有效，失效返回 ok=false（不再调用该
// Check，结果作废）。FormItem 统一使用带 formValidateContext 的 validateStopWith。
func (r FormRule) validateStop(v string, still func() bool) (msg string, ok bool) {
	return r.validateStopWith(v, still, nil)
}

// validateStopWith 是 validateStop 的完整求值：规则顺序仍为 Required → 空值跳过
// → MinLen → MaxLen → Pattern → Check，首个失败按 formRuleFailureMessage 生成
// 最终文案（Message → 模板 → Locale）。vc 为 nil 时退化为旧行为逐字一致。
func (r FormRule) validateStopWith(v string, still func() bool, vc *formValidateContext) (msg string, ok bool) {
	s := strings.TrimSpace(v)
	if r.Required && s == "" {
		return r.formRuleFailureMessage(formRuleFailureRequired, vc), true
	}
	if s == "" {
		return "", true
	}
	n := utf8.RuneCountInString(s)
	if r.MinLen > 0 && n < r.MinLen {
		return r.formRuleFailureMessage(formRuleFailureMin, vc), true
	}
	if r.MaxLen > 0 && n > r.MaxLen {
		return r.formRuleFailureMessage(formRuleFailureMax, vc), true
	}
	if r.Pattern != nil && !r.Pattern.MatchString(s) {
		return r.formRuleFailureMessage(formRuleFailurePattern, vc), true
	}
	if r.Check != nil {
		if still != nil && !still() {
			return "", false
		}
		pass := r.Check(s)
		if still != nil && !still() {
			return "", false
		}
		if !pass {
			return r.formRuleFailureMessage(formRuleFailureCheck, vc), true
		}
	}
	return "", true
}

// FormItemRequired 显示必填标记「*」（antd required，红色）。同时提供
// FormItemValue 或 FormItemValueBinding 的 getter 时还执行必填校验：值为空显示
// 「必填」错误文案（antd 中
// required 属于 rules）。校验时机同 antd 默认 validateTrigger="onChange"：
// 字段首次值变化（touched）之后才显示必填 / Rules / Depends 错误；未触碰的
// 空字段只显示星号、不报错。没有 getter（FormItemValue / FormItemValueBinding）
// 时只显示星号。
// FormController 绑定的 FormInstance 在 ValidateFields / ValidateField /
// Submit 时无视 touched 重新评估本必填（仍需 getter）。
// 所在 Form 使用 FormValidateTriggerOnBlur()（或本项用
// FormItemValidateTriggerOnBlur() 覆盖）时，在失焦（runEl 的 OnFocusLeave）或
// 显式控制器校验/提交时才按当前值重新评估本必填；FormItemValidateTriggerOnChange()
// 可反向覆盖。
func FormItemRequired() FormItemOption {
	return func(c *formItemConfig) { c.required = true }
}

// FormItemHelp 控件下方的帮助文字（antd help）：错误显示时本项被错误替代/
// 隐藏（校验说明的旧行为不变）；无错误时显示在控件下方。需要错误时仍然常驻
// 的字段说明请用 FormItemExtra（显示在错误/帮助 explain 之后）。本选项保持
// 旧处理：空串不建节点，仅空白字符串仍按非空 help 原样处理；FormItemExtra 的
// 仅空白则视为未设置。
func FormItemHelp(s string) FormItemOption {
	return func(c *formItemConfig) { c.help = s }
}

// FormItemExtra 控件下方的常驻字段说明（antd FormItem.extra 的字符串形态）：
// 独立于 FormItemHelp 与校验错误，无论通过、帮助显示还是错误显示都在错误/
// 帮助 explain 之后常驻，不替代帮助，也不被错误隐藏。
//
// 显示顺序与优先级：
//   - 控件根 runEl → 当前错误或 FormItemHelp 的 explain → 本项 extra。
//   - 有错误（静态 FormItemErrorText 或当前必填/FormItemRules/FormItemDepends
//     文案）时仍是旧规则：错误替代/隐藏 FormItemHelp，但 extra 仍显示在错误之后；
//   - 无错误时先显示 FormItemHelp（非空时），再显示 extra；没有 help 时只显示
//     extra；FormItemHelp / 静态错误 / Required / Rules / Depends 的文案、优先级、
//     Invalid、RoleAlert 与控制器快照语义都不因 extra 改变。
//
// 样式：与 FormItemHelp 相同的说明文字弱色（internal.TextTertiary）和说明字号
// （internal.FontText(t, 0.86)），作为说明区独立静态文本节点排在 explain 之后，
// 与 explain/控件之间沿用字段父容器的主题间距（t.Space(1)）；不写裸色/裸间距，
// 不是错误文案、不带 RoleAlert，不触发校验/Invalid，不成为控件可访问名。
//
// 读屏：extra 并入控件已有的 Description 绑定（与错误/帮助同一描述来源，不新增
// 读屏节点/重复播报），多行用 MyGo Description 的 "\n" 分隔：顺序为「当前错误
// （静态或实时规则）→ 仅无错误时的 help → extra」，空段不产生多余分隔符。无
// extra 时旧 Description 字符串逐字不变；只有 extra 时 Description 就是 extra。
//
// 空值与调用顺序：仅空白（空串或 strings.TrimSpace 为空）视为未设置——不创建
// 可见节点、不增加行距、不进入 Description；非空白文案按传入原文显示/朗读（不
// 额外裁剪）。重复传 FormItemExtra 按选项调用顺序最后者生效（含用空串清除此前
// extra）；nil 选项按统一约定忽略；省略/空串时旧行为与像素逐字节不变。
//
// extra 是本次 FormItem 构建期静态字符串（不提供图标、自定义 Element/富文本；
// label 侧提示由 FormItemTooltip 单独提供，不属于 extra、不进入 Description）：
// Dynamic/主题重建按重建时 Options 重新读取，整个 Form 重建随新 FormItem；
// ResetFields、SetFieldValue(s)、GetFieldValue(s)、显式校验/touched/muted 只影响
// 错误与帮助，extra 始终显示。纵向/水平/行内布局都排在控件与 explain 之后、随
// 所在列宽换行；窄窗下长 extra 换行，不溢出/不重叠。extra 不参与校验/提交、不
// 计入 GetFieldError(s)/GetFieldsError、不改变 Submit 判定与回调，也不改变 Form
// 级与逐项 validateTrigger 的失焦/实时行为。
func FormItemExtra(s string) FormItemOption {
	return func(c *formItemConfig) { c.extra = s }
}

// FormItemExtraContent 为 FormItem 控件下方的常驻说明区提供函数式自定义内容
// （antd FormItem.extra 的 ReactNode 形态；命名沿用 AlertIconContent /
// CollapsePanel.ExtraContent 的闭包惯例）。fn 在本次 FormItem 构建时调用一次，
// 可在其中直接创建任意 ui.Element（Text/Button/Link/Tag/Row 等）；节点由闭包
// 每次新建，主题/Dynamic/整 Form 重建会再次调用 fn（每次重建一次），响应式内容
// 由调用方自己在闭包内使用 ui.Dynamic/信号实现，FormItemExtraContent 本身不做
// 响应式重算。
//
// 优先级与清除规则：
//   - 非 nil 的 extraContent 始终优先于 FormItemExtra(string)，无论两者谁先调用；
//     两者可同时设置，字符串配置保留用于回退。
//   - 同一 FormItem 多次调用后一个非 nil 内容覆盖前一个；FormItemExtraContent(nil)
//     只清除内容并回退到最后一次设置的 FormItemExtra 字符串（若该字符串为空/
//     仅空白则回到旧无 extra 路径）；nil 不覆盖字符串。nil 选项本身按统一约定忽略。
//   - 空闭包（fn != nil 但未创建任何节点）仍走内容路径：内容优先，抑制字符串
//     回退；外层存在空内容容器并沿用同一间距/负 margin 补偿（无可见子节点、零
//     高度）。需要回退字符串或旧无 extra 路径请显式传 nil / 不传本选项。
//
// 位置、过渡与共存：内容区在控件根之后、与 FormItemExtra(string) 相同的位置：
// 有错误/帮助时排在 explain（错误替代 FormItemHelp；无错误时帮助）之后常驻，
// 不替代错误/帮助、不被错误隐藏；有动态错误时 explain 仍是原有 100ms Enter/
// Exit（Collapse+Opacity+Pose）Show 直接孩子，本内容作为其后常驻兄弟，沿用同一
// 负 margin 补偿，不包一层无动画 Column 切断过渡。静态错误/Required/Rules/
// Depends/FormItemErrorText 的显示优先级、Invalid、RoleAlert 与错误快照不变；
// 与 FormItemTooltip/FormRequiredMark/onBlur/逐项 validateTrigger/Disabled 共存。
// FormItemExtra(string) 的旧渲染路径（无内容时）逐字节不变；本选项只替换内容区
// 的构建方式，不新增 Locale/构造/角色。
//
// 样式与宽度：不向内容节点注入颜色/字号/弱色/SingleLine 或任何其它样式——内容
// 保持自身固有宽度/样式，读屏/焦点/角色仅由节点自身语义决定（如 Button）；外层
// 只提供宽度约束与横向裁剪容器（自动拉伸填满字段列、min-width 0、裁剪溢出），
// 不改变内容节点的固有宽度。MyGo 键盘焦点环画在节点 Bounds 外
// FocusRingOffset..Offset+Width（默认 1..4 DIP），因此外层用 padding 与等量负
// margin 造出 FocusRingWidth+FocusRingOffset（负值夹 0）的透明环槽：负 margin
// 让外占宽高/间距不变，内容可用宽度仍等于字段列宽（长文本/多子项按字段列换行），
// Clip 边界只向外扩出环槽厚度，使内容内可聚焦 Button/Link 四边焦点环完整可见、
// 与独立同主题同尺寸按钮的环像素一致（LTR/RTL、标准/紧凑均同）。裁剪仍把非环
// 溢出限制在字段列加环槽内，不让长内容/多子项侵入控件列或相邻列；只有环本身
// 画进字段列外透明环槽，极端不可拆超宽节点最多占环槽至 Clip 边界。长文本默认
// 换行、Row 等需换行的布局由调用方负责（可在内容里用 Wrap/自己的 Row/Column）；
// 320 窄窗长文本、多子项 Wrap 按字段列排版不越出字段列（环槽只用于环）。内容区
// 不位于 runEl 内，不参与 LabelledBy/控件
// 可访问名，不并入 descOf/控件 Description（内容与字符串 extra 均不进入；
// 有内容时字符串 extra 也被抑制，不出现在可见区或 Description），不自动加
// Role/Description 或 Tab 停靠；仅内容里调用方自带语义的节点（如 Button）可
// 聚焦/点击。点击内容里的 Button/Link 只触发其自身回调，不聚焦字段输入、不
// 主动触发行/表单校验、提交或改值；默认 onChange 模式下点击不会产生校验。
// onBlur 模式下若字段输入仍持有焦点，点击可聚焦内容节点（如 Button）会按内容
// 节点自身语义真实把焦点移出 runEl，从而沿用既有 OnFocusLeave 失焦校验（与
// FormItemHelp/tooltip 点击的已登记边界一致），不是内容节点额外触发校验。
// Disabled 字段的内容仍正常显示（不自动禁用内容节点）。
// 内容不参与 Required/Rules/Depends/Submit/Reset/错误快照/GetFieldError(s)，
// 不改变值读写或 touched/muted。桌面 FormItemExtra 统一用弱色文本，本选项不
// 提供自定义 help/额外控件样式；富 tooltip/help、自定义 label、requiredMark
// renderer、Form 级 colon 仍 defer。
func FormItemExtraContent(fn func()) FormItemOption {
	return func(c *formItemConfig) { c.extraContent = fn }
}

// FormItemTooltip 为 FormItem 标签旁添加独立可聚焦的帮助图标按钮与深色文字
// 提示（antd Form.Item tooltip 的字符串形态）。text 同时作为提示气泡内容与
// 图标按钮的读屏 Description；空串/仅空白视为未设置（不渲染按钮，不新增 Tab
// 停靠/节点/读屏名，旧行为与像素逐字节不变）；重复传本选项按调用顺序最后者
// 生效（空串清除）；非空白按传入原文显示/朗读，不额外裁剪。
//
// 视觉顺序：必填星号（按所在 Form 的 FormRequiredMark；默认仍只认
// FormItemRequired）→ label 文本 → Optional 可选文案（仅
// FormRequiredMarkOptional 且非必填、label 非空时；位于图标之前）→ tooltip
// 图标按钮 → 水平布局既有冒号（FormLayoutHorizontal 显示「:」；本地纵向/行内
// 不显示冒号）。label 为空（""）时仍渲染图标：按钮朗读名回退 Locale.FormTooltip，
// 不把图标或提示文案当作 label 文本/控件可访问名。图标用内置 QuestionCircle，
// 尺寸 t.FontSize，弱色 internal.TextTertiary(t)、help 光标；按钮盒
// max(t.Space(4), t.FontSize)（标准 16、紧凑 13，保证不小于图标，标准旧视觉
// 不变），随 labelRow 的 t.Space(1) 间距排在 label/可选文案后（不写裸色/裸间距），
// 不改变 Required 星号、help/extra/error 的顺序与描述。气泡最大宽固定 250 DIP，
// 与 ant.Tooltip 默认 maxWidth/antd tooltipMaxWidth 一致，不随密度缩放。当前
// 桌面 FormItem 没有自定义 label 内容选项，icon 固定在 label 文本之后、冒号之前。
//
// 水平布局（FormLayoutHorizontal）的标签列：带 tooltip 的字段与同 Form 的
// Optional 可选文案字段共用按本表最宽需要计算的富标签列宽（保守上界估算：
// 空格/制表 0.3em、ASCII 1.08em、CJK/全角/韩文/假名/全角标点 1em、其余非
// ASCII（Latin 扩展、符号、emoji 等）1.45em；上限为表单行宽 65%），控件列起点
// 仍逐字段对齐；6 字「常用收货地址」、W/M/@ 等宽字形、emoji/符号混排、带必填
// 星号、紧凑档、带可选文案等在默认字体下完整显示 label，不与图标/冒号/控件
// 重叠（长英文/多码点 emoji 序列可能比真实宽略宽；这是字体相关估算，不承诺
// 任意字体/字形绝不截断）。默认 Asterisk 且无 tooltip 的旧表单不进入自适应，保持旧固定
// FormLabelWidth 与像素。若 65% 上限/极窄窗/超长自定义 Locale 文案仍不足：
// 可选文案先单行收缩/省略；label 以很小的 shrink 权重保持完整并至少约半个
// 字号宽（非空 label 不会被压到 0），仍不足才单行裁剪；固定星号/图标/冒号
// 不收缩、不越过 label 行右缘、不与输入控件重叠；不换行、不溢出。纵向/行内
// 同样由父宽裁剪；空 label 不显示可选文案但仍可显示图标。
//
// 交互路线（本地桌面）：MyGo ui.TooltipBase 直接挂在可聚焦图标按钮上，深色
// 反色气泡/圆角箭头/100ms 缩放淡入与 ant.Tooltip 相同；不使用 ant.Tooltip 的
// 外层 Row 锚点——探针证实 MyGo 的键盘聚焦提示只查聚焦节点自身、不沿祖先链，
// 包一层非聚焦 Row 会让 Tab 聚焦按钮时不显示提示（ant.Tooltip 在本地仅悬停能
// 显示），故直接锚定按钮修复键盘可达。具体语义：
//   - 指针悬停图标经过主题 TooltipDelay（本库与 antd 对齐 100ms）显示；键盘
//     Tab 聚焦图标立即显示；Esc 隐藏直到焦点/指针离开；指针离开、焦点移走/
//     窗口失焦隐藏；按图标只中止当前提示直到离开，不执行按钮业务回调/提交。
//   - 焦点始终留在图标 RoleButton（不抢焦点/无需归还，Tooltip 图层不进入 Tab
//     序）；Enter/Space/点击不触发表单提交、校验、值变化或 OnClick（本图标
//     不挂业务回调）。图标独立可 Tab 到达：带 tooltip 字段的 Tab 顺序为输入
//     控件 → label 之后图标 → 下一字段（Shift+Tab 逆向）；不传/空 tooltip 时
//     不新增任何停靠，默认无 tooltip 表单的 Tab/像素顺序完全不变。
//   - 点击图标不冒泡为 label 点击、不聚焦字段控件；点击 label 文本仍按旧
//     LabelledBy(labelText) 聚焦控件。若输入控件原本持有焦点，Tab/点击图标会
//     实际把焦点移出 runEl——此时 Form onBlur 仍按既有 OnFocusLeave 语义在该次
//     失焦时校验；输入未聚焦时点图标不触发行校验/提交/值变化。Disabled 字段的
//     图标仍显示并可聚焦/看提示（按钮在 runEl 外，不受控件 Disabled 影响）。
//
// 读屏：图标按钮 RoleButton 的名字走 Locale：label 非空时 FormTooltipFormat
// （fmt %s = label；默认「%s 字段说明」），label 为空时 FormTooltip（默认
// 「字段说明」）；Locale 空串回退 DefaultLocale 对应字段，不影响其它文案。提示
// 文案作为按钮自己的 Description（MyGo Tooltip 的提示/描述语义，不新增
// RoleAlert、不重复播报），不进入 label 文本、不并入控件 LabelledBy/可访问名，
// 不进入控件 Description/descOf（后者仍只含当前错误/仅无错误时 help/extra）。
// 提示气泡只在显示时进入可见文本/浮层，不常驻布局。
//
// 可访问树顺序（本地接受边界）：为让 Tab 顺序为输入→图标，带 tooltip 的字段
// 先构建控件列、再把 labelRow 用 s.Order(-1) 保持视觉在控件之前；MyGo 的
// AccessAll/读屏线性阅读顺序跟随树顺序而非 CSS Order，因此带 tooltip 字段为
// 「输入控件 → label 文本 → 图标按钮」，与视觉上 label 在输入之上不一致
// （无 tooltip 字段仍是旧的 label → 输入）。键盘 Tab/焦点可见顺序正确，但
// WCAG 1.3.2/2.4.3 的意义顺序存在该取舍；本轮不重排标签树，避免破坏旧
// 无 tooltip 字段的 AccessAll/Tab/像素，已在 FormItemTooltip 回归测试中锁定
// 两路顺序（见 uiux_form_item_tooltip_test.go）。
//
// 仅在本次 FormItem 构建期读取：Dynamic/主题重建按重建 Options 重新生成图标/
// 提示（text 更新/移除无残留），整个 Form 重建随新 FormItem；不参与 Required/
// Rules/Depends/Submit/Reset/SetFieldValue(s)/GetFieldValue(s)、错误快照、
// touched/muted 或 Form 级/逐项 validateTrigger。不改 FormItemHelp/FormItemExtra
// 的文案、顺序与 Description 合并；不提供 Form 级默认 tooltip、自定义 Element
// 内容或富文本；tooltip 文案不参与校验且不能作为提交/重置文案。
func FormItemTooltip(text string) FormItemOption {
	return func(c *formItemConfig) { c.tooltip = text }
}

// formItemTooltipName 返回 label 后 tooltip 图标按钮的朗读名：label 非空时套
// Locale.FormTooltipFormat（%s = label），label 为空时用 Locale.FormTooltip；
// 自定义 Locale 对应字段为空串时回退 DefaultLocale，不影响其它文案。
func formItemTooltipName(label string) string {
	l, d := loc(), DefaultLocale()
	if label != "" {
		f := l.FormTooltipFormat
		if f == "" {
			f = d.FormTooltipFormat
		}
		return sprintf(f, label)
	}
	s := l.FormTooltip
	if s == "" {
		s = d.FormTooltip
	}
	return s
}

// formItemTooltipButton 渲染 label 后的独立可聚焦帮助图标按钮，并把深色 Tooltip
// 直接挂在按钮上（而非 ant.Tooltip 的非聚焦 Row 外层锚点）：MyGo TooltipBase
// 的键盘聚焦提示只查聚焦节点自身，直接锚定按钮才能让 Tab 聚焦立即显示、Esc
// 隐藏且焦点留在按钮、悬停延迟显示、失焦/离开隐藏。外观/圆角箭头/缩放淡入与
// ant.Tooltip 一致（同一 InverseFill/InverseText、drawPanelArrow、250 最大宽）。
// 按钮的 RoleButton 名称由调用方按 Locale 传入；TooltipBase 把 text 记为按钮
// 的 Description（不覆盖 Name），不并入 label/控件名/descOf，不新增 RoleAlert。
// 不挂 OnClick 业务回调：点击/Enter/Space 只由 TooltipBase 中止提示，不提交/
// 校验/改值；按钮在 runEl 外，点击不聚焦字段、不冒泡 label 点击。
// formItemTooltipMaxWidthDIP 是气泡最大宽，固定 250 DIP，与 ant.Tooltip 的
// 默认 maxWidth（ant/overlay.go:44）及 antd tooltipMaxWidth 一致，不随密度缩放；
// 像 overlay.go 的 cfg.maxWidth 一样经变量传给 s.MaxWidth（样式铁律检查只对
// 字面量实参报裸间距，固定 DIP 基准不是主题间距）。
const formItemTooltipMaxWidthDIP = 250

func formItemTooltipButton(text, name string, t *ui.Theme) ui.Element {
	// 按钮盒至少容下随字号缩放的图标：标准 max(16,14)=16（旧视觉不变），
	// 紧凑 max(12,13)=13，不会裁切 13 DIP 的图标。
	box := max(t.Space(4), t.FontSize)
	btn := ui.Box().Style(
		s.Shrink(0),
		s.AlignSelf(s.Center),
		s.Width(box),
		s.Height(box),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(internal.TextTertiary(t)),
		s.Cursor(s.CursorHelp),
	).Focusable().Role(ui.RoleButton).Label(name)
	btn.Children(func() {
		Icon(QuestionCircle, IconSizeDIP(t.FontSize))
	})
	bg := internal.InverseFill(t)
	fg := internal.InverseText(t)
	ui.TooltipBase(btn, text, func(tip ui.Element) {
		tip.Style(
			s.Padding(t.Space(1.5), t.Space(2)),
			s.Radius(t.Radius),
			s.Background(bg),
			s.MinWidth(t.Space(7)),
			s.MinHeight(t.Space(8)),
			ui.Animate(&ui.Transition{Animation: internal.MotionZoomFastIn(), ExitEase: internal.EaseInOutCirc, Pose: true, Opacity: true}),
			s.Enter(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
			s.Exit(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
			s.MaxWidth(formItemTooltipMaxWidthDIP),
		)
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			drawPanelArrow(p, tip, btn, r, bg)
		})
		tip.Children(func() {
			ui.Text(text).Style(s.TextColor(fg), s.FontSize(t.FontSize), s.LineHeight(1.5715))
		})
	})
	return btn
}

// FormItemErrorText 控件下方的错误文字（antd validateStatus="error"）。
// 优先级最高：设置了它时 FormItemRules 的失败文案与「必填」默认文案都不
// 再显示（值为空且 Required 时同样被本选项覆盖）。
// 控制器视角：静态错误只影响显示优先级与控件 Invalid / Description /
// RoleAlert，不计入 FormInstance.GetFieldError / GetFieldsError 的规则错误
// 快照、不参与 Submit 失败判定（不会拦截提交），ResetFields 也不清除它。
func FormItemErrorText(s string) FormItemOption {
	return func(c *formItemConfig) { c.err = s }
}

// FormItemValue 提供该字段当前值，用于按 FormItemRules 校验。v2 传入
// 读取信号的函数即可让校验实时跟随（如 sig.Get）；FormItem 用 ui.NewMemo
// 跟随它读到的信号，错误文案经 ui.Show 实时刷新。校验时机对齐 antd 默认
// validateTrigger="onChange"：首次值变化（键入 / 选择 / 清空 / 写入）之前
// 不跑必填 / Rules / Depends、不显示错误；首次值变化置 touched 后每变化一次
// 即时重算。静态 FormItemErrorText（validateStatus="error"）仍立即显示。
// 绑定 FormController 后，FormInstance.ValidateFields / ValidateField /
// Submit 还会在每次校验时无视 touched（即使被 ResetFields 静音）重新调用本
// 函数读取当前值，不缓存；可组合多个信号（如两个信号拼接）。
//
//	ant.FormItem("邮箱", func() { ant.TextInput(email) },
//	    ant.FormItemRequired(),
//	    ant.FormItemValue(email.Get),
//	    ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "邮箱格式不正确"}))
//
// 本选项只提供 getter，不登记 setter：FormInstance.SetFieldValue /
// SetFieldsValue 对该字段返回 false / 跳过；FormInstance.GetFieldValue /
// GetFieldsValue 仍可读取本 getter 的当前值（无需配置规则，不触发校验；若
// getter 自身隐藏本字段或触发同 label 重建，本次读取作废/跳过，见
// GetFieldValue / GetFieldsValue）。需要程序写回请用 FormItemValueBinding
// （getter/setter 成对）。两者同时出现时按
// 选项调用顺序以后调用者为准：FormItemValue 会清掉此前绑定的 setter，
// FormItemValueBinding 会重设 getter 与 setter。get 为 nil 时按旧语义不校验；
// 本选项传 nil get 同样清除此前 setter（字段变为无值只读，不可读）。
// 以上为默认 onChange 时机；所在 Form 使用 FormValidateTriggerOnBlur()（或本项
// 用 FormItemValidateTriggerOnBlur() 覆盖）时改为失焦（runEl 的 OnFocusLeave）或
// 显式控制器校验/提交时才按当前值求值并写错误快照，值变化不再即时重算/清错；
// FormItemValidateTriggerOnChange() 可反向覆盖回实时路径（详见各选项）。
func FormItemValue(get func() string) FormItemOption {
	return func(c *formItemConfig) {
		c.value = get
		c.set = nil
	}
}

// FormItemValueBinding 同时提供字段当前值的 getter 与程序写回的 setter
// （antd Form.Item 的 getValueFromEvent + setFieldValue 的本地轻量等价物）：
// get 完全等价于 FormItemValue(get)——实时读取、驱动必填 / FormItemRules /
// FormItemDepends / touched 与 onChange 实时校验，并在 FormController 的
// ValidateFields / ValidateField / Submit 中每次重新调用；set 在 FormItem
// 构建时随本次注册身份登记到当前 Form 的绑定，FormInstance.SetFieldValue /
// SetFieldsValue 会调用当前活动注册的 setter。
// 所在 Form 使用 FormValidateTriggerOnBlur()（或本项用
// FormItemValidateTriggerOnBlur() 覆盖）时，get 的求值时机改为失焦或显式控制器
// 校验/提交，值变化不再即时校验/清错；FormItemValidateTriggerOnChange() 可反向
// 覆盖回实时路径（见各选项）。
//
// set 只在本次 FormItem 注册活动期间有效：ui.Dynamic / 主题重建会以新构建的
// setter 替换旧注册，ui.Show 隐藏、清理或整个 Form 卸载会清除活动注册，旧
// setter 绝不调用。同一字段（label）后注册的 FormItem 覆盖先注册者的 setter；
// set 为 nil 等同只读（SetFieldValue 返回 false），不影响 getter 读取与校验。
// 无论是否只读、是否配置规则，FormInstance.GetFieldValue / GetFieldsValue 都
// 读取本 getter 的当前值（不触发校验；若 getter 自身隐藏本字段或触发同 label
// 重建，本次读取作废/跳过，见 GetFieldValue / GetFieldsValue）。get 为 nil 时按旧 FormItemValue nil
// 语义：无值、不参与必填/Rules/Depends 校验、不创建 touched 与错误 memo，但
// setter 仍登记可写（GetFieldValue(s) 不可读）。
//
// 与 FormItemValue 同时出现时按选项调用顺序以后调用者为准：先
// FormItemValueBinding 后 FormItemValue 会清空 setter；先 FormItemValue 后
// FormItemValueBinding 会重设 getter 与 setter。
//
// 写回只调用 setter，不直接触发校验/提交回调：在默认/本项 onChange 模式下，
// setter 若写回 get 读取的响应式信号，现有 ui.Watch(cfg.value) 会置 touched 并
// 触发 onChange 实时校验；若 get 非响应式，错误只在后续 ValidateField /
// ValidateFields / Submit 刷新。onBlur 模式下（Form 或本项失焦）值变化不即时
// 校验/清错，快照保持到下一次失焦或显式校验。详见 FormInstance.SetFieldValue /
// SetFieldsValue。
//
//	ant.FormItem("邮箱", func() { ant.TextInput(email) },
//	    ant.FormItemRequired(),
//	    ant.FormItemValueBinding(email.Get, func(v string) { email.Set(v) }),
//	    ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "邮箱格式不正确"}))
func FormItemValueBinding(get func() string, set func(string)) FormItemOption {
	return func(c *formItemConfig) {
		c.value = get
		c.set = set
	}
}

// FormItemValidateTriggerOnBlur 让本 FormItem 改用失焦校验（antd Form.Item 的
// validateTrigger="onBlur" 单项覆盖）：覆盖所在 Form 的 FormValidateTriggerOnBlur()
// 设置——Form 默认 onChange 时本项改为失焦；Form 已是 onBlur 时与继承行为一致。
// 省略本项与 FormItemValidateTriggerOnChange 时继承 Form 级设置（默认
// onChange）。无参开关；与本项同类的 FormItemValidateTriggerOnChange 在同一
// FormItem 上多次调用时以最后调用者为准；不做数组/组合 trigger。
//
// 失焦模式语义与 FormValidateTriggerOnBlur 的单项版本完全一致：值变化不置
// touched、不清 muted、不即时校验/清错；焦点真正离开本 FormItem 的控件根
// runEl（含其内部浮层：Select/TreeSelect 下拉与关联 Popover/菜单等）或显式
// ValidateField / ValidateFields / Submit 时才按当前值求首条错误并写共享
// 规则错误快照（validateFirst 语义已天然满足：Required → Rules 声明顺序 →
// Depends，首条失败即停）。错误显示以最近一次验证结果为准：旧失焦错误不盖住
// 显式成功；显式失败/失焦错误不被聚焦中的值变化清除；ResetFields 后回未触碰/
// 静音，下一次失焦或显式校验再显示；SetFieldValue(s) 只写值不触发失焦/校验；
// Depends 只在失焦或显式校验时读依赖当前值（依赖变化不自动重算）；静态
// FormItemErrorText 仍最高；GetFieldError(s) 读共享快照、GetFieldValue(s) 只读。
//
// 有 FormController 时失焦结果写入 label 共享规则错误快照；无 FormController
// 时写入该 Form 构建期的 Form 级 blurErrs[label] 信号（Dynamic 重建复用，整个
// Form 重建重置），并由无控制器活动注册栈门控：按构建顺序每个 label 最后构建
// 的存活注册为活动注册；失焦只由活动注册求值/写共享 blurErr，只有活动注册
// 显示该错误；活动注册被隐藏/清理时回退到前一个仍存活的注册并清掉旧共享错误
// （避免上一注册的规则结果串台）；新构建先于旧清理登记，故 Dynamic/主题重建
// 保留最近验证结果；回退期间又有新注册成为活动项（如隐藏项重新显示）时先清掉
// 回退项写入的共享错误。重复 label 混合 trigger：字段键仍是 label；有控制器时
// 失焦验证与显式 ValidateField 一样按 label 当前活动（最后注册）的规则/求值器
// 校验并写共享快照；无控制器时失焦校验当前活动的注册（若活动项是 onChange 局部
// 模式，共享 touched 让它的实时路径显示同一求值结果）；较早被遮蔽注册的失焦
// 不会用自己的规则覆盖共享快照，也不显示共享快照错误；共享快照/错误只由最后
// 活动注册显示；各 FormItem 自己的 onChange/onBlur 局部模式仍按各自构建期
// Options 运行（被遮蔽的 onChange 项保留自己的实时校验显示）。
//
// 仅在所在 Form 构建期内生效；本项只在本次 FormItem 构建/重建时读取，不影响
// 其它 FormItem/Form/控件，不写全局状态。未传时完整继承 Form 级开关。
func FormItemValidateTriggerOnBlur() FormItemOption {
	return func(c *formItemConfig) {
		c.validateTriggerSet = true
		c.validateTriggerBlur = true
	}
}

// FormItemValidateTriggerOnChange 让本 FormItem 保持/改用实时 onChange 校验
// （antd Form.Item 的 validateTrigger="onChange" 单项覆盖）：即使所在 Form 传了
// FormValidateTriggerOnBlur()，本项也反向覆盖回默认实时路径——值变化经
// ui.Watch(cfg.value) 置 touched、解除 ResetFields 静音并即时重算/清错，不挂
// OnFocusLeave 失焦校验；Form 默认 onChange 时与继承行为一致。无参开关；与
// FormItemValidateTriggerOnBlur 在同一 FormItem 上多次调用时以最后调用者为准；
// 省略二者=继承 Form；不做数组/组合 trigger；validateFirst 已是本地默认语义
// （首条失败即停），不另加选项。
//
// 覆盖范围：本项只决定本 FormItem 构建期的局部 trigger（Watch、errOf 分支、
// OnFocusLeave 挂载与 blurErr 分配一致使用局部值），其余既有语义不变——显式
// ValidateField / ValidateFields / Submit 仍立即求值并写共享快照/回调；静态
// FormItemErrorText 最高；即时路径下 Depends 随被读信号/依赖值变化由既有
// errMemo 重算（旧行为），onBlur 项只在失焦/显式时读依赖当前值；SetFieldValue(s)
// 不改写错误快照（之后由既有 touched/muted 实时路径按值变化响应）；ResetFields
// 后等下一次值变化或显式校验恢复实时显示；GetFieldError(s) 读共享快照；
// GetFieldValue(s) 只读。
//
// 重复 label 混合 trigger：字段键仍是 label；有 FormController 时控制器显式
// 校验/失焦验证按 label 当前活动（最后注册）的规则/求值器，共享快照只由最后
// 活动注册显示；较早被遮蔽的 onBlur 注册失焦不会覆盖共享快照。无控制器时
// 活动注册栈同样以最后构建的存活注册为活动（见 FormItemValidateTriggerOnBlur）；
// 若活动项是 onChange 局部模式，较早 onBlur 项的失焦经共享 touched 让本项按
// 实时路径显示同一求值结果；活动注册被隐藏/清理时回退并清掉旧共享错误。每个
// FormItem 自己的局部模式按各自构建期 Options 运行；被遮蔽的 onChange 项保留
// 自己的实时校验显示。仅在所在 Form 构建期内生效；本项只在本次 FormItem
// 构建/重建时读取，Dynamic/主题重建按重建时 Options 重新计算，不影响其它
// FormItem/Form/控件。未传时完整继承 Form 级开关。
func FormItemValidateTriggerOnChange() FormItemOption {
	return func(c *formItemConfig) {
		c.validateTriggerSet = true
		c.validateTriggerBlur = false
	}
}

// FormItemRules 值变化校验规则（按顺序取第一条失败文案，替代 help 显示；
// 随 FormItemValue / FormItemValueBinding 的 getter 读取的信号刷新；首次值变化
// 前不显示，见 FormItemValue）。需同时提供 FormItemValue 或
// FormItemValueBinding 提供当前值（getter），否则规则不执行（仅 Required 星号
// 的必填校验不受此限制）。绑定 FormController 后，FormInstance 的显式校验 /
// 提交也会按声明顺序逐条评估（Required → MinLen/MaxLen → Pattern → Check，
// 取第一条失败；含 FormRule.Message 覆盖默认文案）并写回规则错误快照。
// 所在 Form 使用 FormValidateTriggerOnBlur()（或本项用
// FormItemValidateTriggerOnBlur() 覆盖）时改为失焦 / 显式校验时求值；
// FormItemValidateTriggerOnChange() 可反向覆盖（见各选项）。
func FormItemRules(rules ...FormRule) FormItemOption {
	return func(c *formItemConfig) { c.rules = append(c.rules, rules...) }
}

// FormItemDepends 跨字段校验（antd dependencies + validator）：deps 为
// 「字段名 → 取值函数」，fn 在当前值与依赖值下返回错误文案（空串通过）。
// 在必填与 Rules 之后执行，适合「结束日期 ≥ 开始日期」「两次密码一致」
// 这类联动判定。需同时提供 FormItemValue 或 FormItemValueBinding 提供当前值
// （getter），否则不执行。绑定
// FormController 后，FormInstance 的显式校验 / 提交同样在必填与 Rules 全
// 通过后读取 deps 并调用 fn（每次重新读取，不缓存）：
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
//
// 所在 Form 使用 FormValidateTriggerOnBlur()（或本项用
// FormItemValidateTriggerOnBlur() 覆盖）时，只在失焦或显式校验/提交时读取依赖
// 当前值；依赖字段的值变化不会自动重算本字段（见各选项）。
func FormItemDepends(deps map[string]func() string, fn func(cur string, deps map[string]string) string) FormItemOption {
	return func(c *formItemConfig) { c.depends, c.dependFn = deps, fn }
}

// formItemValidatable 报告该字段存在控制器可评估的校验：必须有 getter
// （FormItemValue / FormItemValueBinding 的 value），且配置了 FormItemRequired /
// FormItemRules / FormItemDepends（有 dependFn）。没有 getter 时沿用旧即时校验
// 语义（Required 只显示星号，Rules/Depends 不执行）；setter 的有无不影响校验资格。
func formItemValidatable(cfg *formItemConfig) bool {
	if cfg.value == nil {
		return false
	}
	return cfg.required || len(cfg.rules) > 0 || (len(cfg.depends) > 0 && cfg.dependFn != nil)
}

// formItemValue 是字段 getter 的只读值读取器：只调用 cfg.value，不跑 Required /
// Rules / Depends、不写任何状态。still 非 nil 时在调用 getter 前后检查绑定是否
// 仍有效，失效返回 ok=false；cfg.value 为 nil 返回 "", true（无 getter 的字段
// 不由 register 登记值读取器）。供 GetFieldValue / GetFieldsValue 使用；它与
// formItemEval（校验评估器）分离，读取值不会让无规则字段进入校验路径。
func formItemValue(cfg *formItemConfig, still func() bool) (string, bool) {
	if cfg.value == nil {
		return "", true
	}
	if still != nil && !still() {
		return "", false
	}
	v := cfg.value()
	if still != nil && !still() {
		return "", false
	}
	return v, true
}

// formItemEval 按 FormItem 既有即时校验顺序计算一次字段错误：Required（trim
// 后为空）→ Rules 声明顺序（FormRule.validateStop，取第一条失败）→ Depends。
// 没有 getter 或没有可校验规则时返回 ""；通过返回 "", true。still 非
// nil（控制器显式校验/提交）时在每次调用用户 Value / Check / Depends 函数前后
// 检查绑定是否仍有效，失效返回 ok=false，调用方丢弃本次结果。
func formItemEval(cfg *formItemConfig, still func() bool) (string, bool) {
	if cfg.value == nil {
		return "", true
	}
	v, ok := formItemValue(cfg, still)
	if !ok {
		return "", false
	}
	vc := &formValidateContext{label: cfg.validateLabel, messages: cfg.validateMessages}
	if cfg.required && strings.TrimSpace(v) == "" {
		// FormItemRequired 没有 rule.Message：required 模板 → Locale.FormRequired。
		// 仍先于 FormRule 求值，保持旧语义。
		return (FormRule{}).formRuleFailureMessage(formRuleFailureRequired, vc), true
	}
	for _, r := range cfg.rules {
		// 非空且不含 ${ 的旧 Message 永远优先于模板，直接走兼容包装（r.validate /
		// r.validateStop），既保持旧路径逐字不变也保留包装供内部回退；其余情况
		// （空 Message 走模板/Locale，或 Message 需变量插值）统一走带上下文的
		// 求值入口，onChange/onBlur/控制器共用同一结果。
		var msg string
		var ok bool
		if r.Message != "" && !strings.Contains(r.Message, "${") {
			if still == nil {
				msg = r.validate(v)
				ok = true
			} else {
				msg, ok = r.validateStop(v, still)
			}
		} else {
			msg, ok = r.validateStopWith(v, still, vc)
		}
		if !ok {
			return "", false
		}
		if msg != "" {
			return msg, true
		}
	}
	if len(cfg.depends) > 0 && cfg.dependFn != nil {
		deps := make(map[string]string, len(cfg.depends))
		for k, get := range cfg.depends {
			if still != nil && !still() {
				return "", false
			}
			deps[k] = get()
			if still != nil && !still() {
				return "", false
			}
		}
		if still != nil && !still() {
			return "", false
		}
		msg := cfg.dependFn(v, deps)
		if still != nil && !still() {
			return "", false
		}
		return msg, true
	}
	return "", true
}

// FormItem 表单项（antd Form.Item，纵向布局）：标签（+ 红色必填星号）+
// 控件（+ 帮助/错误文字 + 可选常驻 FormItemExtra 说明），项间距 24px。标签是
// 内部控件的可访问名并支持点击聚焦（控件显式传 AriaLabel 时读屏名以 AriaLabel
// 为准，标签点击仍聚焦）；帮助 / 当前错误经 Description 动态关联到控件，错误
// 文案为 role=alert 的 live region；FormItemExtra 作为常驻说明排在错误/帮助
// 之后并追加到同一 Description（不新增 live region/读屏节点）；控件在校验失败
// 时带 Invalid 状态与错误描边。水平布局的标签后默认显示「:」（antd Form.colon
// 默认 true，仅 horizontal 生效）：
//
// Form 用 FormController 绑定了 FormInstance 时，FormItem 构建时还会把
// label、必填 / Rules / Depends 求值与该字段的规则错误信号注册到本次 Form
// 构建的校验绑定；ValidateFields / ValidateField / Submit 写回的规则错误会
// 无视 touched 强制显示并更新 Invalid / Description / RoleAlert；ResetFields
// 清掉规则错误并让显示回到未触碰态；ui.Dynamic / 主题重建会按注册身份刷新
// 注册。带 FormItemValue / FormItemValueBinding 的 getter 时同时把本次构建的
// 值读取器登记为该 label 当前活动注册（即使没有 Required/Rules/Depends，
// GetFieldValue(s) 也可读；值读取不参与校验）；带 FormItemValueBinding 时还把
// setter 登记为写回函数（重建替换、隐藏/卸载清除，见 FormInstance.GetFieldValue /
// GetFieldsValue / SetFieldValue / SetFieldsValue）。未绑定控制器时不注册、不
// 创建控制器信号。所在 Form 传入 FormValidateTriggerOnBlur() 或本项传
// FormItemValidateTriggerOnBlur() 时，本字段的校验改由控件根 runEl 的
// OnFocusLeave（内部浮层算在内部）或显式控制器校验/提交触发；所在 Form 为
// onBlur 时本项传 FormItemValidateTriggerOnChange() 可反向覆盖回实时路径（不挂
// OnFocusLeave，见 FormItemValidateTriggerOnBlur / OnChange）。重复 label 的
// 局部 trigger 与共享错误归属同样见这两个选项的 godoc。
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
	// 校验文案变量 ${label} 取 FormItem 的 label 参数；空/仅空白归一为空串，
	// 不回退字段名/AriaLabel/视觉可选文案。快照在本次构建固定。
	cfg.validateLabel = label
	if strings.TrimSpace(cfg.validateLabel) == "" {
		cfg.validateLabel = ""
	}
	t := ui.Untrack(c.Theme)

	// 当前表单配置在 touched / 校验之前取好：touched 存在 Form 级配置里，
	// 以便 FormItem 子树整体重建后仍然记得「已触碰」。
	fc := (*formConfig)(nil)
	if sc := buildScopeOf(t); sc != nil && sc.form != nil {
		fc = sc.form
	}
	if fc == nil {
		fc = currentForm()
	}
	// 校验文案模板快照来自本次 Form 构建的 formConfig（FormValidateMessages
	// Option 应用时已拷贝 map；Dynamic/主题重建复用同一 fc；整 Form 重建新 map）。
	if fc != nil {
		cfg.validateMessages = fc.validateMessages
	}

	// 本 FormItem 的局部校验触发模式：默认继承所在 Form 的 Form 级开关；
	// FormItemValidateTriggerOnBlur / FormItemValidateTriggerOnChange 设置了
	// validateTriggerSet 时覆盖（同一项多次调用后调用者胜出）。Watch、blurErr
	// 分配、errOf 分支与 OnFocusLeave 挂载都只读这一个局部值：Form onBlur 里的
	// onChange 项完全走旧 touched/muted 实时路径且不挂 OnFocusLeave；Form 默认
	// 里的 onBlur 项走失焦/显式快照路径（无控制器时分配 blurErr）。
	blurMode := fc.validateTriggerOnBlur
	if cfg.validateTriggerSet {
		blurMode = cfg.validateTriggerBlur
	}

	// 控制器绑定（fc.val != nil，仅当 Form 用 FormController 绑定了非 nil 实例）
	// 时把本字段注册到本次构建的绑定：label 作字段键，注册给出求值闭包，并把
	// FormItemValueBinding 的 setter（cfg.set，可能为 nil）随本次注册身份登记；
	// 同一 label 再次构建（Dynamic/主题重建、重复 label）复用同一槽位并替换活动
	// 身份（eval 与 setter 一起替换，旧注册的 setter 随 active=false 失效），
	// 旧构建的 ui.OnCleanup 按注册身份移除，不会误删较新的注册。没有控制器时
	// 完全不注册、不创建控制器信号，旧表单路径保持不变。
	var slot *formField
	var fieldReg *formFieldReg
	if fc.val != nil {
		var valueReader func(still func() bool) (string, bool)
		if cfg.value != nil {
			valueReader = func(still func() bool) (string, bool) {
				return formItemValue(cfg, still)
			}
		}
		if formItemValidatable(cfg) {
			slot, fieldReg = fc.val.register(label, valueReader, func(still func() bool) (string, bool) {
				return formItemEval(cfg, still)
			}, cfg.set)
		} else {
			slot, fieldReg = fc.val.register(label, valueReader, nil, cfg.set)
		}
		if fieldReg != nil {
			b := fc.val
			ui.OnCleanup(func() { b.unregister(label, fieldReg) })
		}
	}

	// 校验时机对齐 antd 6.7.2 的默认 validateTrigger="onChange"：固定显示文案
	// FormItemErrorText（validateStatus="error"）立即显示；由 FormItemValue 驱动
	// 的必填 / Rules / Depends 只在字段「首次值变化」（键入、选择、清空、程序
	// 写入）之后才跑，未触碰的空字段不再一挂载就整表单报红、描边变红。
	// touched 由 ui.Watch 置真：创建时会立刻 apply 一次（prev 为零值），那一次只
	// 是初始快照、不能算用户交互，所以跳过首次；之后值真的改变才置真。
	var touched *ui.Signal[bool]
	if cfg.value != nil {
		if fc.touched == nil {
			fc.touched = map[string]*ui.Signal[bool]{}
		}
		touched = fc.touched[label]
		if touched == nil {
			touched = ui.NewSignal(false)
			fc.touched[label] = touched
		}
		first := true
		ui.Watch(cfg.value, func(_, _ string) {
			if first {
				first = false
				return
			}
			if blurMode {
				// onBlur 模式：值变化只更新应用值，不置 touched、不清 ResetFields
				// 的 muted、不重算/清除错误；错误显示保持最近一次验证的快照。
				// 只有 runEl 的 OnFocusLeave 或显式控制器校验/提交才更新快照。
				return
			}
			touched.Set(true)
			// ResetFields 的静音在下一次真实值变化时解除（恢复 onChange 实时
			// 校验）；muted 是响应式信号，已触碰字段即使 touched 仍是 true 也会
			// 因它变化而重新计算错误。
			if slot != nil {
				slot.muted.Set(false)
			}
		})
	}

	// onBlur 模式且字段没有控制器槽位（未绑定 FormController 或注册失效）时：
	// 失焦结果保存在该 Form 构建期的 Form 级 label 错误信号中。Dynamic/主题
	// 重建复用同一信号；整个 Form 重建时随新 formConfig 重置。有控制器时结果
	// 写入 formInstanceBinding 的共享规则错误快照，不使用本表。
	var blurErr *ui.Signal[string]
	if blurMode && cfg.value != nil && (slot == nil || fieldReg == nil) {
		if fc.blurErrs == nil {
			fc.blurErrs = map[string]*ui.Signal[string]{}
		}
		blurErr = fc.blurErrs[label]
		if blurErr == nil {
			blurErr = ui.NewSignal("").OwnedWrite()
			fc.blurErrs[label] = blurErr
		}
	}

	// 无控制器路径的活动注册栈（R15-03）：Form onBlur 的所有项、本项 onBlur
	// 或该 label 已有 onBlur 注册时登记本次构建身份；纯 onChange 的默认 Form
	// 不创建注册表。与控制器一致：同一 label 以最后构建的存活注册为活动；
	// 失焦时只由活动注册求值并写共享 blurErr；只有活动注册显示该共享错误。
	// 活动注册被隐藏/清理时回退到前一个仍存活的注册并清掉共享错误（避免上一
	// 注册的规则结果串台）；Dynamic/Show 重建先登记新身份，旧清理不会误删。
	var blurSelf *formBlurReg
	if slot == nil || fieldReg == nil {
		hasExisting := fc.noCtrlBlur != nil && fc.noCtrlBlur.has(label)
		if blurMode || fc.validateTriggerOnBlur || hasExisting {
			if fc.noCtrlBlur == nil {
				fc.noCtrlBlur = newFormBlurState()
			}
			blurSelf = &formBlurReg{}
			if formItemValidatable(cfg) {
				blurSelf.eval = func() (string, bool) { return formItemEval(cfg, nil) }
			}
			reg := blurSelf
			if fc.noCtrlBlur.register(label, reg) {
				if err := fc.blurErrs[label]; err != nil && err.Peek() != "" {
					// 新注册取代旧活动注册：清掉可能残留的共享错误。只清这一次
					// （之后本字段的新的校验错误必须能正常显示）；通过同步执行的
					// Watch apply 写入，避免在 FormItem 构建体中写信号。
					erased := false
					ui.Watch(err.Get, func(msg, _ string) {
						if erased {
							return
						}
						erased = true
						if msg != "" {
							err.Set("")
						}
					})
				}
			}
			ui.OnCleanup(func() {
				if fc.noCtrlBlur.unregister(label, reg) {
					if err := fc.blurErrs[label]; err != nil {
						err.Set("")
					}
				}
			})
		}
	}

	// onBlur 模式的失焦验证，只在该 FormItem 的控件根 runEl（含内部浮层）焦点
	// 真正离开时调用。有控制器时校验 label 当前活动注册（与 ValidateField 相同
	// 的字段解析，写共享规则错误快照，按操作序号与显式校验/Reset 排序）；无控制器
	// 时校验无控制器活动注册栈的活动注册（与有控制器同为最后构建的存活注册），
	// 把结果写到 Form 级 shared blurErr 信号（只有活动注册显示）。getter/规则/
	// Depends 在锁外调用；本次写入被更晚开始的操作/重建取代（accepted=false）时
	// 不置 touched/静音。
	validateOnBlur := func() {
		if cfg.value == nil {
			return
		}
		if fc.val != nil && slot != nil && fieldReg != nil && fc.instance != nil {
			if !fc.val.usable(fc.instance) {
				return
			}
			accepted, live := fc.val.validateForBlur(fc.instance, label)
			if !accepted || !live {
				return
			}
			if touched != nil {
				touched.Set(true)
			}
			if slot.muted != nil {
				slot.muted.Set(false)
			}
			return
		}
		if blurErr == nil {
			return
		}
		state := fc.noCtrlBlur
		if state == nil {
			return
		}
		active := state.active(label)
		if active == nil {
			// 该 label 当前没有存活的 onBlur 注册：非活动项失焦不写共享错误。
			return
		}
		msg := ""
		if active.eval != nil {
			var ok bool
			msg, ok = active.eval()
			if !ok {
				return
			}
		}
		if touched != nil {
			touched.Set(true)
		}
		blurErr.Set(msg)
	}

	// 校验：有取值函数时按当前值计算错误文案——调用方传读取信号的函数
	// （如 sig.Get）即可让错误实时跟随（v2 用 ui.NewMemo 跟随它读到的信号，
	// 不再每帧轮询）；错误优先于帮助文字。FormItemRequired 的星号同时也是
	// 「必填」校验（对齐 antd：required 是 rules 的一项，只显示星号不校验会
	// 让「标了必填却放行空值」），但同样要等 touched。
	//
	// 控制器（FormInstance.ValidateFields / ValidateField / Submit）写回的
	// 规则错误保存在槽位的 errSig 信号里：未触碰（或 ResetFields 静音后）的
	// 字段显示该规则错误（无视 touched，强制显示）；正常实时校验生效时
	// （touched 且未静音）优先显示本次实时求值结果，值改好后旧规则错误不再
	// 挡住显示；随后再次校验/提交会清掉快照。静态 FormItemErrorText 始终最高。
	errOf := func() string {
		if cfg.err != "" {
			return cfg.err
		}
		if blurMode {
			// onBlur 模式：显示最近一次验证结果（失焦验证或显式校验/提交写回的
			// 共享快照），不随值变化重算；ResetFields 清空快照即清除显示。
			if slot != nil {
				if fieldReg == nil || fieldReg.active.Load() {
					return slot.errSig.Get()
				}
				return ""
			}
			if blurErr != nil {
				// 无控制器：共享 blurErr 只由活动注册显示（与有控制器快照只由
				// 最后活动注册显示一致）；较早被遮蔽/已隐藏的回退前项不显示
				// 其它注册的规则结果。先读取共享信号再按 active 门控：非活动
				// 期间也保持 memo 对该信号的依赖，隐藏后回退成为活动项时才能
				// 响应下一次失焦写入（否则依赖已断，回退项不再显示自己的错误）。
				msg := blurErr.Get()
				if blurSelf == nil || blurSelf.active.Load() {
					return msg
				}
				return ""
			}
			return ""
		}
		ruleErr, muted := "", false
		if slot != nil {
			muted = slot.muted.Get()
			if fieldReg == nil || fieldReg.active.Load() {
				ruleErr = slot.errSig.Get()
			}
		}
		if cfg.value == nil || touched == nil || !touched.Get() || muted {
			return ruleErr
		}
		errText, _ := formItemEval(cfg, nil)
		return errText
	}
	// errMemo 只在提供了 FormItemValue 时创建：memo 跟随取值 / 依赖函数读到的
	// 信号，错误文案经 ui.Show + ui.Text(memo.Get) 响应式刷新。
	var errMemo *ui.Memo[string]
	if cfg.value != nil {
		errMemo = ui.NewMemo(errOf)
	}

	// 标签行：水平表单右对齐并定宽；纵向表单靠左、占满一行。
	// labelText 记录标签文字元素，控件列经 LabelledBy(labelText) 把它设为
	// 内部控件的可访问名，并让点击标签聚焦控件（对齐 antd Form.Item label
	// 与 htmlFor 的关联）。
	var labelText ui.Element
	hasTooltip := strings.TrimSpace(cfg.tooltip) != ""
	// 星号只按当前 requiredMark 做视觉判定；校验仍只读 cfg.required /
	// cfg.rules，下面的展示判定不写回任何校验状态。Optional 的「必填」同时
	// 认 FormItemRequired 与任一 FormRule.Required（本地与上游差异见 godoc）。
	itemRequiredForMark := cfg.required
	for _, r := range cfg.rules {
		if r.Required {
			itemRequiredForMark = true
			break
		}
	}
	showRequiredStar := cfg.required
	switch fc.requiredMark {
	case FormRequiredMarkOptional:
		showRequiredStar = itemRequiredForMark
	case FormRequiredMarkHidden:
		showRequiredStar = false
	}
	// 空/仅空白的 label 不追加可选文案（保留旧空标签占位）；必填星号仍按
	// 上面的规则决定。可选文案只是视觉节点：AccessHidden(true)，不赋给
	// labelText、不进入 LabelledBy/descOf。
	showOptionalText := fc.requiredMark == FormRequiredMarkOptional && !itemRequiredForMark && strings.TrimSpace(label) != ""
	optionalText := ""
	if showOptionalText {
		optionalText = formOptionalText()
	}
	// orderFirst 仅用于带 tooltip 的字段：此时先构建控件列（让 Tab 顺序为输入
	// 控件 → 图标），再用 Order(-1) 让 label 行仍排在最前（视觉不变）。无
	// tooltip 的旧路径仍先构建 labelRow、不设 Order，默认像素/Tab/树序不变。
	labelRow := func(orderFirst bool) ui.Element {
		rowAttrs := []s.Attr{s.Align(s.Center), s.Gap(t.Space(1))}
		if orderFirst {
			rowAttrs = append(rowAttrs, s.Order(-1))
		}
		reserve := hasTooltip || showOptionalText || fc.requiredMark == FormRequiredMarkOptional
		if fc.layout == FormLayoutHorizontal {
			// 水平：标签右对齐且与控件同高。默认无 tooltip/Asterisk 表单仍
			// 只读旧 labelWidth 定宽；富标签（tooltip 或 Optional 文案）时启用
			// 自适应：按本表各 label 行实际需要的最大 DIP 宽度统一列宽（控件
			// 列起点仍对齐），上限为表单行宽 65%，避免窄窗挤出控件/图标。
			// 需要宽度用分档字体上界估算：空格0.3em、ASCII 1.08em、CJK/全角/
			// 韩文/假名/全角标点 1em、其余非 ASCII（Latin 扩展/符号/emoji 等）
			// 1.45em，覆盖星号/可选文案/图标/冒号与间距；多码点 emoji/长英文会
			// 高估；字体相关，不保证任意字体绝不截断。
			// 65% 上限/极窄窗不足时由下方子项收缩优先级处理：可选文案先省略，
			// label 尽量完整但至少保留约半个字号，固定图标/星号/冒号不收缩。
			var need float32
			kids := 0
			if showRequiredStar {
				kids++
				need += formTextEstimateDIP("*", t)
			}
			kids++
			need += formTextEstimateDIP(label, t)
			if showOptionalText {
				kids++
				need += formTextEstimateDIP(optionalText, t)
			}
			if hasTooltip {
				kids++
				need += max(t.Space(4), t.FontSize)
			}
			kids++ // 水平冒号
			need += formTextEstimateDIP(":", t)
			if kids > 1 {
				need += float32(kids-1) * t.Space(1)
			}
			fc.noteLabelColumnNeed(need, reserve)
			base := t.Space(fc.labelWidth)
			rowAttrs = append(rowAttrs,
				s.Height(internal.ControlHeight(t, Middle)),
				s.Justify(s.End),
				s.Dynamic(func() s.Attr {
					if fc.labelColAdaptive != nil && fc.labelColAdaptive.Get() {
						w := base
						if fc.labelColNeed != nil {
							if n := fc.labelColNeed.Get(); n > w {
								w = n
							}
						}
						return s.Of(s.Width(w), s.MaxWidth(s.Percent(65)))
					}
					return s.Width(base)
				}),
			)
		}
		row := ui.Row().Style(rowAttrs...)
		row.Children(func() {
			// antd 必填星号在标签文字之前（label 的 ::before），星号后留
			// 4px 间距；顺序反了会渲染成「用户名 *」。
			if showRequiredStar {
				starAttrs := []s.Attr{s.TextColor(s.Palette.Danger), s.FontSize(t.FontSize), s.SingleLine(true)}
				if reserve {
					starAttrs = append(starAttrs, s.Shrink(0))
				}
				ui.Text("*").Style(starAttrs...)
			}
			labelAttrs := []s.Attr{s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true)}
			if fc.layout == FormLayoutHorizontal && reserve && strings.TrimSpace(label) != "" {
				// 富标签行宽度不足时：可选文案先收缩/省略；label 以很小的
				// shrink 权重尽量保持完整，但至少保留半个字号宽度，避免被
				// 固定子项压到 0。空 label 不设 MinWidth，避免留下可见占位。
				labelAttrs = append(labelAttrs, s.Shrink(0.001), s.MinWidth(t.Space(2)))
			}
			labelText = ui.Text(label).Style(labelAttrs...)
			if showOptionalText {
				// Lead 裁决的本地顺序：label → 可选文案 → tooltip 图标 → 冒号；
				// 与 label 同字号/行高、弱色、左侧由 Row Gap(t.Space(1)) 提供。
				// AccessHidden 视觉-only，不污染控件可访问名/Description。
				optAttrs := []s.Attr{s.TextColor(internal.TextTertiary(t)), s.FontSize(t.FontSize), s.SingleLine(true)}
				if fc.layout == FormLayoutHorizontal {
					// 可选文案在极窄/超长模板下允许单行收缩/省略（Shrink(1)+
					// MinWidth(0)），优先让 label 保持完整；固定图标/星号/冒号
					// 仍 Shrink(0)，不会溢出 label 行压到右侧控件列。
					optAttrs = append(optAttrs, s.Shrink(1), s.MinWidth(0))
				}
				ui.Text(optionalText).Style(optAttrs...).AccessHidden(true)
			}
			if hasTooltip {
				// 独立可聚焦帮助图标：在 label 文本之后、既有冒号之前；空 label
				// 仍显示（按钮名回退 Locale.FormTooltip）。TooltipBase 直接锚定
				// 按钮，键盘聚焦可立即提示且焦点留在按钮；不参与控件名/descOf。
				formItemTooltipButton(cfg.tooltip, formItemTooltipName(label), t)
			}
			// antd Form.colon 默认 true，只在 layout=horizontal 生效：标签后显示「:」。
			if fc.layout == FormLayoutHorizontal {
				colonAttrs := []s.Attr{s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true)}
				if reserve {
					colonAttrs = append(colonAttrs, s.Shrink(0))
				}
				ui.Text(":").Style(colonAttrs...)
			}
		})
		return row
	}

	// 控件在校验失败的 FormItem 内时自动显示错误描边（antd validateStatus 传递）。
	// 有 FormItemValue 时把实时校验结果以 live 形式挂到构建上下文，子控件将其
	// 绑定到 Invalid 状态 / 动态样式，错误描边随输入即时更新；静态
	// FormItemErrorText（无取值函数）虽然文案恒定，也给出恒为真的 live 绑定，
	// 这样控件既显示错误描边，也把 AccessInfo.Invalid 报给读屏（此前只走静态
	// 样式、bindFormInvalidInput 跳过 live==nil，导致 Invalid=false）。
	invalidState := formItemInvalidState{static: cfg.err != ""}
	if errMemo != nil {
		// 创建时快照：Untrack 只读一次，不建立绑定（也不计为未跟踪读取）。
		invalidState = formItemInvalidState{
			static: ui.Untrack(errOf) != "",
			live:   func() bool { return errMemo.Get() != "" },
		}
	} else if cfg.err != "" {
		invalidState.live = func() bool { return true }
	}
	// 校验态的构建上下文同样随局部主题作用域传递：FormItem 的内容经 ui.Show /
	// ui.Dynamic 延迟重建时，子控件仍能读到这里的 live 校验结果。
	// ariaLabel：子控件在构建时若显式传了 AriaLabel，会把该值记下来（见
	// control.go 的 AriaLabel）。此时 AriaLabel 优先：link 给标签文字元素也
	// 设同样的可访问名再 LabelledBy，读屏名仍是 AriaLabel，且点击标签聚焦
	// 控件仍可用（帮助 / 错误的 Description 关联不受影响）。
	ariaLabel := ""
	// selfNamed：内容里的 Checkbox / Radio / SwitchWithLabel 等自带可见文案时
	// 置真；此时 FormItem 标签不应经 LabelledBy 覆盖控件本名（WCAG 2.5.3
	// label-in-name），改为外层 group 名称，保留读屏可分辨的字段分组。
	selfNamed := false
	invScope := childScopeTheme(t, func(sc *buildScope) {
		st := invalidState
		sc.invalid = &st
		sc.ariaLabel = &ariaLabel
		sc.selfNamed = &selfNamed
	})
	run := func() ui.Element {
		prev := formItemInvalidPush(invalidState)
		// defer 恢复：用户内容闭包 panic 时错误标志不得残留到后续构建。
		defer formItemInvalidPush(prev)
		el := scopeThemed(invScope).Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Background(s.Transparent))
		if blurMode && cfg.value != nil {
			// 失焦验证挂在控件根：内部浮层（Select/TreeSelect 下拉等）按 MyGo
			// OnFocusLeave 语义算在内部，不会在打开/操作浮层时提前触发。
			el.OnFocusLeave(validateOnBlur)
		}
		el.Children(fn)
		return el
	}

	// 帮助 / 错误文案：可见文案仍走原来的 Show 分支（错误替代帮助；无文案时
	// 不产生节点，避免给每个 FormItem 多出一个空行 / 额外间距）。FormItemExtra
	// 的常驻说明独立于该 Show：无 extra 时原路径代码逐字保持不变；有 extra 时
	// 始终排在错误/帮助 explain 之后（错误不替代 extra），并用同一弱色/字号。
	// 可访问性：
	//   - 错误文案节点带 RoleAlert（live region），错误出现 / 改变时被读屏立即
	//     播报；静态 FormItemErrorText 同样；
	//   - link 里用 MyGo 的 Description(func() string) 把「当前错误，否则帮助」
	//     再追加常驻 extra 作为控件的可访问描述（容器 holding a control 时落到
	//     首个控件上）：错误显示时读错误，正常时读帮助，extra 始终在其后；不额外
	//     新建常驻空节点、不创建新的 RoleAlert/读屏节点。
	// antd form/style/explain.js：校验说明容器与条目的 appear/enter/leave
	// 用 motionDurationFast(100ms) + motionEaseInOut，条目同时过渡 height
	// (overflow hidden)、opacity 与 translateY(-5px)。这里用 Enter/Exit 的
	// Collapse+Opacity+Pose 做同曲线动画；静态文案不会变化，不挂动画。
	explainMotion := ui.Animation{Duration: 100 * time.Millisecond, Ease: internal.EaseAntdInOut}
	explainHidden := func() []s.Attr {
		return []s.Attr{s.Opacity(0), s.Collapse(true), s.Pose(s.Transform{Y: -t.Space(1.25)})}
	}
	messages := func() {
		fontSize := internal.FontText(t, 0.86)
		extraContent := cfg.extraContent
		hasExtraContent := extraContent != nil
		hasStringExtra := strings.TrimSpace(cfg.extra) != ""
		if !hasExtraContent && !hasStringExtra {
			// 未传内容且未传字符串 extra（含空串/仅空白）：旧路径逐字保持，
			// 像素/行为不变。
			if errMemo == nil {
				if cfg.err != "" {
					ui.Text(cfg.err).Style(s.TextColor(s.Palette.Danger), s.FontSize(fontSize)).Role(ui.RoleAlert)
				} else if cfg.help != "" {
					ui.Text(cfg.help).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(fontSize))
				}
				return
			}
			ui.Show(
				func() bool { return errMemo.Get() != "" },
				func() {
					ui.Text(errMemo.Get).Style(
						s.TextColor(s.Palette.Danger), s.FontSize(fontSize),
						ui.Animate(&ui.Transition{Animation: explainMotion, Opacity: true, Pose: true}),
						s.Enter(explainHidden()...), s.Exit(explainHidden()...),
					).Role(ui.RoleAlert)
				},
				func() {
					if cfg.help != "" {
						ui.Text(cfg.help).Style(
							s.TextColor(internal.TextTertiary(t)), s.FontSize(fontSize),
							ui.Animate(&ui.Transition{Animation: explainMotion, Opacity: true, Pose: true}),
							s.Enter(explainHidden()...), s.Exit(explainHidden()...),
						)
					}
				},
			)
			return
		}

		extraText := func() {
			if hasExtraContent {
				// 内容优先于字符串（不论调用顺序）；字符串配置保留用于清除
				// 内容后的回退。内容区是 explain Show 之后的常驻父列兄弟，
				// 不打断 Show 分支的 Enter/Exit motion。外层只约束宽度/裁剪
				// 横向溢出，不向内容节点注入颜色/字号/SingleLine 等样式；
				// 空闭包仍创建此容器（零高度）并沿用同样间距/负 margin。
				// MyGo 的键盘焦点环画在节点 Bounds 外 FocusRingOffset..Offset+Width
				// （默认 1..4 DIP）。裁剪容器必须给环留出透明 gutter：padding 与
				// 负 margin 抵消，外占宽高/内容可用宽度与旧 Clip 容器一致，但
				// 裁剪边界向外扩出环的厚度，Button/Link 四边焦点环完整可见；
				// 内容可用宽度仍等于字段列宽，长文本/多子项仍按字段列换行，
				// 非环溢出被 Clip 限制在字段列加透明环槽内，不压入相邻列。
				ringGutter := t.FocusRingWidth + t.FocusRingOffset
				if ringGutter < 0 {
					ringGutter = 0
				}
				attrs := []s.Attr{
					s.MinWidth(0), s.Gap(0),
					s.Padding(ringGutter), s.Margin(-ringGutter),
					s.Overflow(s.Clip),
				}
				if errMemo != nil && cfg.help == "" && cfg.err == "" {
					// 与字符串 extra 完全相同的负 margin 补偿：动态规则项无
					// help/静态错误时，Show 初始为空仍占父列 gap；错误不可见
					// 时以 -t.Space(1) 抵消，错误可见时归零，使内容始终保持
					// 与旧字符串 extra 一致的控件/说明间距。
					attrs = append(attrs, s.Dynamic(func() s.Attr {
						if errMemo.Get() != "" {
							return s.MarginTop(0)
						}
						return s.MarginTop(-t.Space(1))
					}))
				}
				wrap := ui.Column().Style(attrs...)
				wrap.Children(func() { extraContent() })
				return
			}
			attrs := []s.Attr{s.TextColor(internal.TextTertiary(t)), s.FontSize(fontSize)}
			if errMemo != nil && cfg.help == "" && cfg.err == "" {
				// 动态规则项无 help/静态错误时，Show 初始为空但仍是父列的一个
				// gap 占位；用负上边距抵消这 4px，使 extra 仅紧贴控件下方
				// t.Space(1)（与未修复前有 extra 的最终画面一致）。错误/帮助
				// 可见时 margin 归零，extra 位于 explain 之后同一间距。
				attrs = append(attrs, s.Dynamic(func() s.Attr {
					if errMemo.Get() != "" {
						return s.MarginTop(0)
					}
					return s.MarginTop(-t.Space(1))
				}))
			}
			ui.Text(cfg.extra).Style(attrs...)
		}
		if errMemo == nil {
			if cfg.err != "" {
				ui.Text(cfg.err).Style(s.TextColor(s.Palette.Danger), s.FontSize(fontSize)).Role(ui.RoleAlert)
			} else if cfg.help != "" {
				ui.Text(cfg.help).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(fontSize))
			}
			extraText()
			return
		}
		ui.Show(
			func() bool { return errMemo.Get() != "" },
			func() {
				// 错误 Text 必须是 Show 的直接孩子：MyGo Show 切分支只让直接孩子
				// 走 Exit；包在无 Enter/Exit 的 Column 里会随 Column 立即移除，
				// 导致 explainMotion（100ms 收起/淡出）丢失。extra 是 Show 之后
				// 父列的常驻兄弟，不随错误/帮助分支切换重建。
				ui.Text(errMemo.Get).Style(
					s.TextColor(s.Palette.Danger), s.FontSize(fontSize),
					ui.Animate(&ui.Transition{Animation: explainMotion, Opacity: true, Pose: true}),
					s.Enter(explainHidden()...), s.Exit(explainHidden()...),
				).Role(ui.RoleAlert)
			},
			func() {
				if cfg.help != "" {
					ui.Text(cfg.help).Style(
						s.TextColor(internal.TextTertiary(t)), s.FontSize(fontSize),
						ui.Animate(&ui.Transition{Animation: explainMotion, Opacity: true, Pose: true}),
						s.Enter(explainHidden()...), s.Exit(explainHidden()...),
					)
				}
			},
		)
		extraText()
	}

	// 与值实时联动的可访问描述：错误优先，其次帮助，最后常驻 extra（newline 沿用
	// MyGo Description 的多行分隔）；无 extra 时与旧返回值逐字一致。用函数绑定，
	// 随 errMemo 变化。
	descOf := func() string {
		head := ""
		if errMemo != nil {
			if e := errMemo.Get(); e != "" {
				head = e
			}
		} else if cfg.err != "" {
			head = cfg.err
		}
		if head == "" {
			head = cfg.help
		}
		// 自定义内容不进入 descOf/控件 Description/可访问名；内容存在时字符串
		// extra 也被内容优先抑制（不出现在可见区，也不并入描述）。回退字符串时
		// 才沿用旧 Description 合并逻辑。
		if cfg.extraContent != nil {
			return head
		}
		if strings.TrimSpace(cfg.extra) == "" {
			return head
		}
		if head == "" {
			return cfg.extra
		}
		return head + "\n" + cfg.extra
	}

	// link 把一个已建好控件的容器与标签 / 描述关联起来。MyGo 的 LabelledBy /
	// Description 作用于「holding a control」的容器时会落到其第一个控件上。
	link := func(ctrl ui.Element) {
		if selfNamed {
			// 自带文案的控件（如 Checkbox「我已阅读并同意」）不能被 FormItem
			// 标签覆盖：否则读屏听到的名字与屏幕上勾选项的文字不一致。外层
			// 改作命名 group，控件仍保留自己的名字（同 MyGo ui.Field）。
			ctrl.Role(ui.RoleGroup).Label(label)
		} else {
			// 显式 AriaLabel 优先于 FormItem label：antd 中 aria-label 同样覆盖
			// 由 <label for> 关联带来的名字。先 LabelledBy(labelText) 保留标签的
			// 点击聚焦（以及无 AriaLabel 时的标签文字名称）；有显式 AriaLabel 时
			// 再 LabelledBy 一个只负责命名、对读屏隐藏的零尺寸零占位标签：它只
			// 覆盖可访问名，不改可见标签自身名称，也不参与布局（Attach 绝对定位）。
			ctrl.LabelledBy(labelText)
			if ariaLabel != "" {
				nameOnly := ui.Box().
					Label(ariaLabel).
					AccessHidden(true).
					Style(s.Width(0), s.Height(0), s.Attach(s.AnchorTopLeft, s.AnchorTopLeft))
				ctrl.LabelledBy(nameOnly)
			}
		}
		ctrl.Description(descOf)
	}

	if fc.layout == FormLayoutInline {
		// 行内：每个字段是一个自适应宽度的小行，外层 Form 用 Wrap 排列。
		field := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)))
		field.Children(func() {
			if !hasTooltip {
				labelRow(false)
				ctrl := ui.Column().Style(s.Width(t.Space(40)), s.Gap(t.Space(1)))
				ctrl.Children(func() {
					runEl := run()
					messages()
					link(runEl)
				})
				return
			}
			var runEl ui.Element
			ctrl := ui.Column().Style(s.Width(t.Space(40)), s.Gap(t.Space(1)))
			ctrl.Children(func() {
				runEl = run()
				messages()
			})
			labelRow(true)
			// link 必须在 labelRow 建好 labelText 之后；视觉上 Order(-1) 让 label
			// 行仍在控件前，Tab 树序为输入控件 → label 后图标。
			link(runEl)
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
				if !hasTooltip {
					labelRow(false)
					right := ui.Column().Style(s.Grow(1), s.Gap(t.Space(1)))
					right.Children(func() {
						runEl := run()
						messages()
						link(runEl)
					})
					return
				}
				var runEl ui.Element
				right := ui.Column().Style(s.Grow(1), s.Gap(t.Space(1)))
				right.Children(func() {
					runEl = run()
					messages()
				})
				labelRow(true)
				link(runEl)
			})
		})
		return item
	}

	item.Children(func() {
		if !hasTooltip {
			labelRow(false)
			runEl := run()
			messages()
			link(runEl)
			return
		}
		runEl := run()
		messages()
		labelRow(true)
		link(runEl)
	})
	return item
}

// Fieldset 字段分组（antd Form 内的分组 / Fieldset）。
func Fieldset(legend string, fn func()) ui.Element {
	return ui.Fieldset(legend, fn)
}
