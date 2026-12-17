package ant

import (
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// ControlOption 按钮、选择类与输入类控件共用的选项类型（Button / Checkbox /
// Radio / Switch / Slider / Rating / Segmented / Select / TextInput / TextArea /
// NumberInput / DateInput / TimeInput / Cascader / TreeSelect / Transfer …）。
// 同一语义的选项在所有这些控件上同名：Size / Disabled / Loading / OnChange /
// OnClick / Placeholder / AllowClear / AriaLabel / Invalid（另有 Warning）。
// 类型共用不等于处处生效：各控件实际支持的组合见其 godoc 与
// option_matrix_test.go 的适用矩阵，暂不支持的组合传入了会被静默忽略。
// nil 选项会被跳过。
type ControlOption func(*controlConfig)

// controlConfig 是共用 ControlOption 的全部控件的配置：只增字段不改语义，每个
// 控件只读自己关心的字段，其余保持零值。
type controlConfig struct {
	// —— 通用 ——
	disabled   bool
	loading    bool
	onChg      func() // 值变化回调（输入类为每帧 Changed() 边沿）
	ph         string
	label      string // 无障碍标签（aria-label）
	size       internal.SizeKind
	allowClear bool

	// —— 按钮专用（antd Button）——
	variant  ButtonVariantKind
	color    ButtonColorKind
	danger   bool
	block    bool
	ghost    bool
	shape    ButtonShapeKind
	icon     string // antd 图标常量（如 Search）；空为无图标
	iconPos  ButtonIconPlacementKind
	insertSp bool // 两个汉字之间插入空格（antd autoInsertSpace，默认开）
	onClick  func()

	// —— 选择类专用 ——
	invalid  bool
	maxCount int
	// marks 滑块的刻度标注（antd Slider marks），键为取值、值为文案。
	marks map[float64]string
	// markActive 刻度是否已激活（Slider / RangeSlider 渲染刻度文字前注入；
	// 已激活的刻度文字与圆点用主色系）。
	markActive func(k float64) bool
	// checkedText / uncheckedText 开关轨道内的文字（antd checkedChildren /
	// unCheckedChildren），12px 反色。
	checkedText, uncheckedText string

	// —— 数值类（NumberInput / RangeSlider / Slider）的区间与步长。Slider 不传
	// NumberRange 时默认 0–100，不传 NumberStep 时连续取值。未显式设置时
	// numberBounds() 回退到 0–100、步长 1。——
	numRange bool
	lo, hi   float64
	step     float64
	// ratingMax 评分的满分（星标个数）；0 表示默认 5。
	ratingMax int
	// 金额输入（DecimalInput）的区间与步长，以字符串给出（不经过浮点）。
	decSet       bool
	decLo, decHi string
	decStep      string

	// —— 输入类专用 ——
	password  bool
	readonly  bool
	maxLen    int
	rows      int
	prefix    func()
	suffix    func()
	onSub     func() // 单行输入框内按 Enter
	status    Status // StatusError / StatusWarning（antd status）
	addonB    string // 前置标签（antd addonBefore）
	addonA    string // 后置标签（antd addonAfter）
	showCount bool   // TextArea 字数统计（antd showCount）

	// syncFn 由 SelectOf 等泛型包装器注入：值变化后、用户 onChange 前
	// 执行，把选中文案同步回泛型值（保证回调里读到的是新值）。
	syncFn func()

	// —— 穿梭框（Transfer）专属 ——
	transferTitles     [2]string // 左右两列标题；空串用 Locale 默认
	transferSearchable bool      // 两列显示搜索框（antd showSearch）
}

// NumberRange 数值类控件的取值区间（antd InputNumber / Slider 的 min / max）。
// Slider 与 RangeSlider 不传时默认 0–100；NumberInput 不传时不限制取值。
func NumberRange(lo, hi float64) ControlOption {
	return func(c *controlConfig) { c.lo, c.hi, c.numRange = lo, hi, true }
}

// NumberStep 数值类控件的步长（antd step）：NumberInput / RangeSlider 不传时
// 默认 1；Slider 不传时连续取值，传了则吸附到步长网格。
func NumberStep(step float64) ControlOption {
	return func(c *controlConfig) { c.step = step }
}

// DecimalBounds 金额输入（DecimalInput）的取值区间与步长。用字符串传参是
// 为了不经过浮点舍入；lo / hi 空串表示该侧不限制（与 MyGo 原语一致）。
// 步长必须是正小数：step 留空或整个选项不传时取 1（原生 ui.DecimalInput
// 的 step 不允许为空）。
func DecimalBounds(lo, hi, step string) ControlOption {
	return func(c *controlConfig) { c.decLo, c.decHi, c.decStep, c.decSet = lo, hi, step, true }
}

// numberBounds 数值类控件实际使用的区间与步长：未显式设置时 0–100、步长 1。
func (cfg *controlConfig) numberBounds() (lo, hi, step float64) {
	lo, hi, step = 0, 100, 1
	if cfg.numRange {
		lo, hi = cfg.lo, cfg.hi
	}
	if cfg.step > 0 {
		step = cfg.step
	}
	return lo, hi, step
}

// decimalBounds 金额输入实际使用的区间与步长：未显式设置时两侧不限制、
// 步长 1；显式设置但步长留空时同样取 1。
func (cfg *controlConfig) decimalBounds() (lo, hi, step string) {
	if cfg.decSet {
		if cfg.decStep != "" {
			return cfg.decLo, cfg.decHi, cfg.decStep
		}
		return cfg.decLo, cfg.decHi, "1"
	}
	return "", "", "1"
}

// controlSize 尺寸档：SizeKind 的零值即 SizeMiddle（默认档），未指定与
// 显式中档语义一致，无需额外标记。
func (cfg *controlConfig) controlSize() internal.SizeKind {
	return cfg.size
}

// SliderMarks 滑块刻度标注（antd Slider marks）：在对应位置下方标出
// 取值与文案，便于表达分档语义。
func SliderMarks(m map[float64]string) ControlOption {
	return func(c *controlConfig) { c.marks = m }
}

// SelectMultiMaxCount 多选上限（antd maxCount）：达到上限后不再接受新增。
// 仅 SelectMulti 读取；传给 Select / SelectOf / SelectGrouped 会被忽略。
func SelectMultiMaxCount(n int) ControlOption {
	return func(c *controlConfig) { c.maxCount = n }
}

// Invalid 校验失败态（antd status="error"）：描边转错误色。与 Disabled /
// Loading 同为由状态变量驱动的开关，保持 bool 形式；警告态用 Warning()。
func Invalid(b bool) ControlOption { return func(c *controlConfig) { c.invalid = b } }

// controlBorderWith 触发器描边色：错误态用语义红、警告态用语义黄，否则常规描边。
func controlBorderWith(t *ui.Theme, cfg *controlConfig, invalid bool) style.Color {
	switch controlStatusWith(cfg, invalid) {
	case StatusError:
		return t.Danger
	case StatusWarning:
		return t.Warning
	}
	return t.Border
}

// formItemInvalidState 携带「正在构建的控件位于 FormItem 内」的校验状态。
// live 非空表示 FormItem 的校验结果随信号实时变化（v2 的 FormItemValue /
// FormItemRules）：控件把它绑定到 Invalid 状态或 Dynamic 样式上，错误描边
// 随输入即时更新；构建期只读 static（初始值），动态求值才调用 live。
type formItemInvalidState struct {
	static bool
	live   func() bool
}

// value 求当前校验状态；live 非空时读取其依赖的信号（供绑定中使用）。
func (s formItemInvalidState) value() bool {
	if s.live != nil {
		return s.live()
	}
	return s.static
}

// staticForStyle 返回可烘焙进基础样式的校验态：实时校验（live）时不把错误色
// 烘焙进基础描边（否则校验通过后无法恢复），改由 Invalid 状态 / Dynamic 切换。
func (s formItemInvalidState) staticForStyle() bool {
	if s.live != nil {
		return false
	}
	return s.static
}

// formItemState 记录当前正在构建的 FormItem 的校验状态（antd
// validateStatus="error" 会把错误描边传递给内部控件）。带锁统一构建期状态
// 的并发契约。
var formItemState struct {
	mu  sync.Mutex
	cur formItemInvalidState
}

func formItemInvalidSnapshot() formItemInvalidState {
	formItemState.mu.Lock()
	defer formItemState.mu.Unlock()
	return formItemState.cur
}

// formItemInvalidGet 返回构建期的初始校验状态（不读取 live 信号，避免在
// 视图创建阶段产生未绑定读取）。
func formItemInvalidGet() bool {
	return formItemInvalidSnapshot().static
}

func formItemInvalidPush(next formItemInvalidState) (prev formItemInvalidState) {
	formItemState.mu.Lock()
	prev = formItemState.cur
	formItemState.cur = next
	formItemState.mu.Unlock()
	return prev
}

// controlStatusWith 把 invalid、Warning 设置的 status 或所在 FormItem 的校验
// 失败映射为语义状态（供 inputStatusColor 取 hover 色）。
func controlStatusWith(cfg *controlConfig, invalid bool) Status {
	if cfg.invalid || invalid {
		return StatusError
	}
	return cfg.status
}

// bindFormInvalidInput 给输入类控件绑定所在 FormItem 的实时校验结果：
// FormItem 校验失败时描边随错误文案即时转错误色；控件自身设置过
// Invalid / Warning 时以自身状态为准（与 v1 的 inputEffectiveStatus 一致）。
func bindFormInvalidInput(el ui.Element, t *ui.Theme, cfg *controlConfig, inv formItemInvalidState) ui.Element {
	if cfg.disabled || inv.live == nil || cfg.inputStatus() != "" {
		return el
	}
	return el.Invalid(inv.live).Style(style.Invalid(style.BorderColor(t.Danger)))
}

// bindFormInvalidControl 给选择类 / 选择触发器绑定所在 FormItem 的实时校验
// 结果：控件自身 Invalid(true) 已是错误态时无需重复绑定；Warning 可被
// FormItem 的校验失败升级为错误色（与 v1 的 controlStatus 一致）。
func bindFormInvalidControl(el ui.Element, t *ui.Theme, cfg *controlConfig, inv formItemInvalidState) ui.Element {
	if cfg.disabled || inv.live == nil || cfg.invalid {
		return el
	}
	return el.Invalid(inv.live).Style(style.Invalid(style.BorderColor(t.Danger)))
}

// applyOptions 依序套用选项，nil 选项跳过（nil 契约见 AGENTS.md 2.3 R8）。
func applyOptions(cfg *controlConfig, opts []ControlOption) {
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
}

// OnChange 值变化回调（antd onChange；Changed 为本帧变化语义）。
func OnChange(fn func()) ControlOption { return func(c *controlConfig) { c.onChg = fn } }

// Placeholder 空值时的占位文字（antd placeholder）：输入框与选择类控件的
// 触发器共用；留空时按控件默认（选择类为「请选择」，文本类为空）。
func Placeholder(s string) ControlOption { return func(c *controlConfig) { c.ph = s } }

// AllowClear 显示清除按钮（antd allowClear），有值 / 有选中项时出现：
//   - 输入类（TextInput / TextArea / NumberInput / 大文本缓冲输入）：有值即
//     显示，不依赖悬停；
//   - 选择类（Select / SelectMulti / SelectSearch / Combobox / Autocomplete /
//     Cascader / TreeSelect）：指针悬停、控件持有键盘焦点，或设备不能悬停
//     （手机 / 触屏）时显示，见 selectClearVisible。
func AllowClear() ControlOption { return func(c *controlConfig) { c.allowClear = true } }

// selectClearVisible 选择类清除按钮的显示条件。MyGo 1.0 没有每帧轮询的
// Hovered()，控件的子元素也不能用样式按悬停切换显隐；v2 统一为「有值即
// 显示清除按钮」，在触屏上同样可达（与 antd 的 @media(hover:none) 行为一致，
// 桌面端比 antd 少一层悬停门控）。
func selectClearVisible(trigger ui.Element) bool {
	return true
}

// AriaLabel 无障碍标签（antd aria-label）：输入框与无文字控件（Switch 等）的朗读名。
func AriaLabel(s string) ControlOption { return func(c *controlConfig) { c.label = s } }

// SwitchCheckedChildren 开关打开时轨道内显示的文字（antd checkedChildren）。
func SwitchCheckedChildren(s string) ControlOption {
	return func(c *controlConfig) { c.checkedText = s }
}

// SwitchUncheckedChildren 开关关闭时轨道内显示的文字（antd unCheckedChildren）。
func SwitchUncheckedChildren(s string) ControlOption {
	return func(c *controlConfig) { c.uncheckedText = s }
}

// placeholder 返回占位文字，缺省「请选择」。
func (c *controlConfig) placeholder() string {
	if c.ph != "" {
		return c.ph
	}
	return loc().SelectPlaceholder
}

// applyControl 应用通用选项的静态部分。值变化回调由具体控件在
// OnChange 处理器里调用 cfg.onChg（MyGo 1.0 不再每帧轮询 Changed()）。
func applyControl(el ui.Element, cfg *controlConfig) {
	if cfg.disabled {
		el.Disabled(true)
	}
}
