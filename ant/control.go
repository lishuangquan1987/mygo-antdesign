package ant

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ControlOption 选择类控件（Checkbox/Radio/Switch/Slider/Rating/Segmented）
// 的通用选项。
type ControlOption func(*controlConfig)

type controlConfig struct {
	disabled   bool
	loading    bool
	onChg      func()
	ph         string
	label      string
	size       internal.SizeKind
	invalid    bool
	maxCount   int
	allowClear bool
	// marks 滑块的刻度标注（antd Slider marks），键为取值、值为文案。
	marks map[float64]string
	// checkedText / uncheckedText 开关轨道内的文字（antd checkedChildren /
	// unCheckedChildren），12px 反色。
	checkedText, uncheckedText string
	// 数值类控件（Stepper / StepSlider / RangeSlider）的区间与步长；
	// 未显式设置时 numberBounds() 回退到 0–100、步长 1。
	numRange bool
	lo, hi   float64
	step     float64
	// syncFn 由 SelectOf 等泛型包装器注入：值变化后、用户 onChange 前
	// 执行，把选中文案同步回泛型值（保证回调里读到的是新值）。
	syncFn func()
	// 金额输入（DecimalInput）的区间与步长，以字符串给出（不经过浮点）。
	decSet       bool
	decLo, decHi string
	decStep      string
}

// NumberRange 数值类控件的取值区间（antd InputNumber / Slider 的 min / max）。
// 不传时默认 0–100。
func NumberRange(lo, hi float64) ControlOption {
	return func(c *controlConfig) { c.lo, c.hi, c.numRange = lo, hi, true }
}

// NumberStep 数值类控件的步长（antd step）。不传时默认 1。
func NumberStep(step float64) ControlOption {
	return func(c *controlConfig) { c.step = step }
}

// DecimalBounds 金额输入（DecimalInput）的取值区间与步长。用字符串传参是
// 为了不经过浮点舍入；空串表示该侧不限制（与 MyGo 原语一致）。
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
// 不吸附步长。
func (cfg *controlConfig) decimalBounds() (lo, hi, step string) {
	if cfg.decSet {
		return cfg.decLo, cfg.decHi, cfg.decStep
	}
	return "", "", ""
}

// controlSize 尺寸档：SizeKind 的零值即 SizeMiddle（默认档），未指定与
// 显式中档语义一致，无需额外标记。
func (cfg *controlConfig) controlSize() internal.SizeKind {
	return cfg.size
}

// ControlLoading 加载中（antd Switch loading）：轨道内显示旋转指示，
// 期间不可切换；样式与禁用不同（仍保持主题色）。
func ControlLoading(b bool) ControlOption { return func(c *controlConfig) { c.loading = b } }

// SliderMarks 滑块刻度标注（antd Slider marks）：在对应位置下方标出
// 取值与文案，便于表达分档语义。
func SliderMarks(m map[float64]string) ControlOption {
	return func(c *controlConfig) { c.marks = m }
}

// ControlAllowClear 有值时显示清除按钮（antd allowClear）：清空选择。
func ControlAllowClear() ControlOption { return func(c *controlConfig) { c.allowClear = true } }

// ControlMaxCount 多选上限（antd maxCount）：达到上限后不再接受新增。
func ControlMaxCount(n int) ControlOption { return func(c *controlConfig) { c.maxCount = n } }

// ControlInvalid 校验失败态（antd status="error"）：触发器描边转错误色。
func ControlInvalid(b bool) ControlOption { return func(c *controlConfig) { c.invalid = b } }

// controlBorder 触发器描边色：错误态用语义红，否则常规描边。
func controlBorder(t *ui.Theme, cfg *controlConfig) ui.Color {
	if cfg.invalid || formItemInvalidGet() {
		return t.Danger
	}
	return t.Border
}

// formItemState 携带「正在构建的控件位于校验失败的 FormItem 内」这一状态
// （antd validateStatus="error" 会把错误描边传递给内部控件）。带锁统一
// 构建期状态的并发契约。
var formItemState struct {
	mu      sync.Mutex
	invalid bool
}

func formItemInvalidGet() bool {
	formItemState.mu.Lock()
	defer formItemState.mu.Unlock()
	return formItemState.invalid
}

func formItemInvalidSet(v bool) {
	formItemState.mu.Lock()
	formItemState.invalid = v
	formItemState.mu.Unlock()
}

// controlStatus 把 invalid 或所在 FormItem 的校验失败映射为语义状态
// （供 inputStatusColor 取 hover 色）。
func controlStatus(cfg *controlConfig) Status {
	if cfg.invalid || formItemInvalidGet() {
		return StatusError
	}
	return ""
}

// ControlSize 尺寸档（antd size）：小 / 中 / 大，作用于选择类控件的
// 触发器高度、内边距与字号。默认中档。
func ControlSize(s SizeKind) ControlOption {
	return func(c *controlConfig) { c.size = s }
}

// ControlDisabled 禁用（antd disabled）。
func ControlDisabled(b bool) ControlOption { return func(c *controlConfig) { c.disabled = b } }

// OnChange 值变化回调（antd onChange；Changed 为本帧变化语义）。
func OnChange(fn func()) ControlOption { return func(c *controlConfig) { c.onChg = fn } }

// ControlPlaceholder 空值时的占位文字（antd placeholder）：选择类控件的
// 触发器与输入框共用；留空时按控件默认（「请选择」）。
func ControlPlaceholder(s string) ControlOption { return func(c *controlConfig) { c.ph = s } }

// ControlLabel 无障碍标签（Switch 等无文字控件的朗读名）。
func ControlLabel(s string) ControlOption { return func(c *controlConfig) { c.label = s } }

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
	return internal.Loc().SelectPlaceholder
}

// applyControl 应用通用选项并在值变化时触发回调。
func applyControl(el ui.Element, cfg *controlConfig) {
	if cfg.disabled {
		el.Disabled(true)
	}
	if cfg.onChg != nil && el.Changed() {
		cfg.onChg()
	}
}
