package ant

import (
	"reflect"
	"sync"
	"weak"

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
	variant       ButtonVariantKind
	color         ButtonColorKind
	danger        bool
	block         bool
	ghost         bool
	shape         ButtonShapeKind
	icon          string // antd 图标常量（如 Search）；空为无图标
	iconPos       ButtonIconPlacementKind
	insertSp      bool // 两个汉字之间插入空格（antd autoInsertSpace，默认开）
	onClick       func()
	loadingSignal *ui.Signal[bool] // 运行时 loading 绑定（ButtonLoadingSignal）；非 nil 时覆盖 loading

	// —— 选择类专用 ——
	invalid  bool
	maxCount int
	// disabledOptions 逐项禁用的选项 Label（SelectDisabledOptions）。仅 Select /
	// SelectGrouped / SelectOf / SelectMulti / SelectSearch 读取；其它控件忽略。
	disabledOptions []string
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
	// numControlsOff 关闭 NumberInput 的步进列（antd controls=false）。
	numControlsOff bool
	// numHandleVisible 让 NumberInput 动作列常显（antd InputNumber 组件 token
	// handleVisible=true）；false 保持默认 auto（静止隐藏、hover/focus 展开）。
	numHandleVisible bool
	// numUpIcon / numDownIcon 替换 NumberInput 上下步进按钮的 SVG 字形
	// （antd controls={{upIcon,downIcon}}）；空串保持默认 Up/Down。
	numUpIcon, numDownIcon string
	// ratingMax 评分的满分（星标个数）；0 表示默认 5。
	ratingMax int
	// 金额输入（DecimalInput）的区间与步长，以字符串给出（不经过浮点）。
	decSet       bool
	decLo, decHi string
	decStep      string

	// —— 输入类专用 ——
	readonly bool
	maxLen   int
	rows     int
	prefix   func()
	suffix   func()
	onSub    func() // 单行输入框内按 Enter
	onClear  func() // 点击清除按钮、值清空后的附加回调（SearchInput 注入 onSubmit）
	// searchEnterButton：SearchInput 使用主色实底 Enter 按钮（antd enterButton）；
	// 默认 false 为白底描边的 icon-only 搜索按钮。
	searchEnterButton bool
	status            Status // StatusError / StatusWarning（antd status）
	addonB            string // 前置标签（antd addonBefore）
	addonA            string // 后置标签（antd addonAfter）
	showCount         bool   // TextArea 字数统计（antd showCount）
	// placeholderColor 自定义占位文字色；nil 时沿用主题 colorTextPlaceholder。
	placeholderColor *style.Color
	// captureInner 由包内包装控件（Mentions / Autocomplete 等）传入：textInput
	// 构建时把真正持有焦点的内层 ui.TextInput 写进去，供 Expanded /
	// ActiveDescendant 等 ARIA 状态挂在焦点元素上（外层 inputFrame 不可聚焦）。
	captureInner *ui.Element

	// syncFn 由 SelectOf 等泛型包装器注入：值变化后、用户 onChange 前
	// 执行，把选中文案同步回泛型值（保证回调里读到的是新值）。
	syncFn func()

	// —— 穿梭框（Transfer）专属 ——
	transferTitles     [2]string // 左右两列标题；空串用 Locale 默认
	transferSearchable bool      // 两列显示搜索框（antd showSearch）

	// —— TimeInput 专属（仅 TimeInput 读取，其它控件忽略）——
	// timeShowSecond 开启 HH/MM/SS 秒列（TimeInputShowSecond，默认关）。
	// timeShowNow 显示「此刻」页脚按钮（TimeInputShowNow，默认关）。
	// timeHourStep / timeMinuteStep / timeSecondStep 由 TimeInputSteps 写入；
	// 零值即未设置，TimeInput 按 1 处理，<=0 或超过列上限（23 / 59）也回落 1。
	// timeSecondStep 仅在 timeShowSecond 开启时参与秒列。
	timeShowSecond bool
	timeShowNow    bool
	timeHourStep   int
	timeMinuteStep int
	timeSecondStep int
	// timeNeedConfirm 启用草稿确认模式（TimeInputNeedConfirm，默认关）：面板
	// 点选 / ↑↓ 只改草稿，点「确定」才写回 tm 并调用 OnChange；「取消」/Esc /
	// 外部点击 / 再次点击时钟按钮丢弃草稿。不传时保持旧「点分钟（或秒）即提交
	// 关闭」行为。
	timeNeedConfirm bool
	// timeDisabledHours / timeDisabledMinutes / timeDisabledSeconds 为 TimeInput
	// 三列候选提供禁用值（TimeInputDisabledHours / Minutes / Seconds）；nil
	// 等价未传（不过滤）。小时回调无参，分钟回调收当前草稿 / 对齐后的小时，
	// 秒回调收当前草稿 / 对齐后的小时与分钟；秒回调仅在 timeShowSecond 开启时
	// 参与秒列。返回的负数、超范围值、重复值忽略。
	timeDisabledHours   func() []int
	timeDisabledMinutes func(hour int) []int
	timeDisabledSeconds func(hour, minute int) []int
	// timeHideDisabledOptions 隐藏禁用时段（TimeInputHideDisabledOptions，默认
	// 关）：仅在至少一个可见列有禁用回调时生效；在 Steps 候选之后过滤小时 /
	// 分钟 / 秒列（AM/PM 列按上游仍保留并置灰），被隐藏项不渲染、不参与键盘 /
	// Home/End 导航、滚动定位与 ActiveDescendant。未传 / 无禁用回调时保持旧
	// 的全量可见（Steps 造成的空缺仍保留）。
	timeHideDisabled bool
	// timeUse12Hours 启用 12 小时制（TimeInputUse12Hours，默认关）：面板列变为
	// 小时(1–12) + 分钟 + [秒] + AM/PM（最后），小时候选仍按 0–23 与 Steps 生成
	// 后按当前草稿半天过滤；字段改为自绘 12 小时分段输入（MyGo 原生 ui.TimeInput
	// 的 12 小时制只跟随窗口 Region，不能按控件覆盖）。tm 始终保存 24 小时值。
	timeUse12Hours bool

	// —— TreeSelect 专属（其它控件忽略）——
	// treeCheckStrictly 父子勾选完全解耦（TreeSelectCheckStrictly，默认 false）：
	// true 时无半选，checked Set 成员即实际勾选，触发器按 TreeSelectShowCheckedStrategy
	// 过滤 Set 的树内成员后显示；false 时走 Tree 的三态传导，两者摘要默认均为
	// SHOW_CHILD（只显示全选叶子/被父代表后的结果）。
	treeCheckStrictly bool
	// treeSelectStrategy 触发器摘要的勾选策略（TreeSelectShowCheckedStrategy，
	// 默认/零值/非法值回落 TreeSelectShowChild）。仅 TreeSelectChecked 读取；
	// 只影响摘要/占位/读屏名/Clear 显隐，不改写 Set 与 OnChange 全集语义。
	treeSelectStrategy TreeSelectStrategyKind
	// 以下五项是 TreeSelect 内部 Tree 的外观透传（旧单值 TreeSelect 与
	// TreeSelectChecked 都读取；默认全关，不传时像素/行为不变）：
	treeSelectShowLine         bool                           // TreeSelectTreeLine
	treeSelectBlockNode        bool                           // TreeSelectTreeBlockNode
	treeSelectDefaultExpandAll bool                           // TreeSelectTreeDefaultExpandAll
	treeSelectSwitcherIcon     func(expanded bool) ui.Element // TreeSelectTreeSwitcherIcon
	treeSelectTitleRender      func(n TreeNode) ui.Element    // TreeSelectTreeTitleRender；nil 忽略
	// 以下三项为旧单值 TreeSelect 的 ShowSearch 专属（TreeSelectChecked 忽略；
	// 未开 TreeSelectShowSearch 时全部忽略）：
	treeSelectShowSearch     bool                                   // TreeSelectShowSearch
	treeSelectFilterProp     string                                 // "label"（默认/非法回落）或 "key"
	treeSelectFilterTreeNode func(input string, node TreeNode) bool // 自定义过滤，优先于 prop；nil 忽略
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

// NumberInputControls 控制 NumberInput 是否显示右侧上下步进按钮（antd
// InputNumber 的 controls，默认 true）。传 false 时不渲染步进列，输入区使用
// 完整可用宽度；数值范围/步长与键盘 ↑/↓ 步进、输入编辑和 OnChange 仍生效。
// antd controls 的自定义 { upIcon, downIcon } 对象在 Go 中拆为
// NumberInputUpIcon / NumberInputDownIcon 两个可选图标；空串保持默认。
func NumberInputControls(b bool) ControlOption {
	return func(c *controlConfig) { c.numControlsOff = !b }
}

// NumberInputHandleVisible 让 NumberInput 的上下步进列常显（对应 antd
// InputNumber 组件 token handleVisible=true）。不传时沿用 antd 默认 auto：
// 静止时动作列宽0/透明，悬停或聚焦后200ms展开。常显时输入区从一开始就让位
// （标准档51px），悬停/聚焦、按压、禁用与颜色动效不变；NumberInputControls(false)
// 或 Disabled/只读仍不渲染步进列。
func NumberInputHandleVisible() ControlOption {
	return func(c *controlConfig) { c.numHandleVisible = true }
}

// NumberInputUpIcon 自定义 NumberInput 右侧「增加」步进按钮的 SVG 图标（antd
// controls.upIcon），如 ant.Plus；空串保持默认 ant.Up。只替换字形，不改按钮的
// NumberIncrease 朗读名、尺寸、颜色跟随或步进行为；controls=false 时不显示。
func NumberInputUpIcon(svg string) ControlOption {
	return func(c *controlConfig) { c.numUpIcon = svg }
}

// NumberInputDownIcon 自定义 NumberInput 右侧「减少」步进按钮的 SVG 图标（antd
// controls.downIcon），如 ant.Minus；空串保持默认 ant.Down。只替换字形，不改
// NumberDecrease 朗读名、尺寸、颜色跟随或步进行为；controls=false 时不显示。
func NumberInputDownIcon(svg string) ControlOption {
	return func(c *controlConfig) { c.numDownIcon = svg }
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
	// 延迟重建的子树仍带着 FormItem 的局部主题，优先从作用域取实时状态；
	// 同步构建期间两条路都能取到同一个值，作用域缺省时退回全局栈。
	if sc := currentBuildScope(); sc != nil && sc.invalid != nil {
		return *sc.invalid
	}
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

// buildScope 是随一段局部主题继承的构建上下文：所在表单的布局、所在复选组
// 的登记表、所在侧栏的选中状态与嵌套深度、所在手风琴的分区上下文，以及所在
// FormItem 的校验状态。
//
// 局部主题（ui.Themed，含 ant.Sub）的作用域沿元素祖先链生效（MyGo 的
// scopedTheme 会沿 parent 上溯，也包括从子树里打开的弹层）。ui.Show /
// ui.Dynamic / ui.For 之后在保留模式里重新构建的子树仍是这段局部主题的后代，
// 所以还能通过 ui.Current().Theme() 拿回同一份上下文——用来替代只在
// Form/CheckboxGroup/Sidebar/Accordion 调用期间有效的进程级栈（后者在延迟
// 重建时早已弹空）。
type buildScope struct {
	form      *formConfig
	invalid   *formItemInvalidState
	group     *checkboxGroupState
	side      *sidebarScope
	accordion *accordionScope
	// ariaLabel 指向所在 FormItem 内「显式 AriaLabel」的最近值（无 FormItem
	// 时为 nil）。显式 AriaLabel 优先于 FormItem 标签：FormItem 的 LabelledBy
	// 会覆盖控件的本名，因此有 AriaLabel 时要让标签元素的 Label 也取该值再
	// LabelledBy——读屏名仍是 AriaLabel，同时保留点击标签聚焦（P2-5）。为空时
	// 保持原样：LabelledBy 用标签文字作为控件名。各层局部主题共享同一指针，
	// 子作用域里设置也能传回 FormItem。
	ariaLabel *string
	// selfNamed 指向所在 FormItem 的「子控件自带可见名称」标志（如 Checkbox /
	// Radio / SwitchWithLabel 的 label）。MyGo 的 Field 语义是：这类控件保留
	// 自己的名字，外层容器以 group 命名；FormItem 不能再用 LabelledBy 覆盖它。
	// 与 explicitLabel 一样由各层共享同一指针，子作用域里设置能传回 FormItem。
	selfNamed *bool

	// ctx 是创建作用域时的窗口上下文；主题函数重算时只经 ctx 读窗口信号，
	// 不调用 ui.Current()（重算时它可能不在构建栈里）。
	ctx *ui.Context
	// base 返回这层作用域应该跟随的「未淡化」主题：顶层随窗口主题（ctx.Theme()
	// 读窗口主题信号，SetTheme 后重算），ant.Sub 之下固定为那层 Sub 的主题
	// （MyGo 里 Themed 主题本就不跟随窗口 SetTheme）。它必须返回真实主题，
	// 不能返回本作用域自己的 marker，否则主题函数会递归读到自己。
	base func() *ui.Theme
	// markers 是本作用域交给 ui.Themed 的 marker 主题（基准主题的逐字段拷贝，
	// 保留 InactiveAccent，让 MyGo 在绘制期自行淡化 Accent；构建期读到的仍是
	// 未淡化的 t.Accent）。按基准主题指针缓存；作用域销毁 / 换主题时把 marker
	// 还进 markerPool，后续同名主题重建可复用同一指针，engine.dims 的淡化缓存
	// 就不会随动态重建一直增长。
	markers map[*ui.Theme]*ui.Theme
}

// buildScopes 按标记主题的指针查上下文。标记主题是所属作用域的基准主题逐字段
// 拷贝，只多了身份；元素移走时由 OnCleanup 删除对应项。
var buildScopes sync.Map // map[*ui.Theme]*buildScope

// markerBucket 是一组可见主题内容相同的空闲 marker。MyGo 的 engine.dims 在
// 非活动窗口按 *ui.Theme 指针缓存淡化副本，直到窗口重新激活才清空；所以只有
// 同一可见主题内容才能复用同一指针，不同主题必须分配新指针（否则缓存会画出
// 旧主题的派生色）。比较跳过 WithFollowSystem 每次新建的隐藏 followed 指针：
// 它只用于再次 WithPreferences，不参与 Resolve/绘制，可见字段相同即可安全复用。
type markerBucket struct {
	theme ui.Theme
	free  []*ui.Theme
}

// markerPool 是同一窗口内空闲 marker 的按内容分桶复用池。销毁作用域的 marker
// 还回池，下一轮同内容重建拿回同一指针，engine.dims 自然命中原槽位。
// peak 记录同时在用 marker 的峰值。窗口激活（dims 已清空）时空闲总数上限为
// 2×peak，除当前主题外还保留两组最近用过的旧主题桶，避免有限 LRU 之外的旧
// marker 持续累积；非活动窗口则保留全部可见主题桶（MyGo dims 按指针缓存，
// 淘汰后主题轮转会产生新缓存；保留全部桶时同一组主题重复轮转不再增长）。
// 淘汰只在不同主题之间按最久未用 bucket 进行；大表单同主题重建保留全部槽位。
type markerPool struct {
	mu        sync.Mutex
	buckets   []*markerBucket
	live      int
	peak      int
	freeCount int
}

func markerThemesEqual(a, b *ui.Theme) bool {
	if a == nil || b == nil {
		return a == b
	}
	if *a == *b {
		return true
	}
	va, vb := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
	typ := va.Type()
	for i := 0; i < typ.NumField(); i++ {
		if typ.Field(i).PkgPath != "" {
			continue
		}
		x, y := va.Field(i), vb.Field(i)
		if !x.CanInterface() || !y.CanInterface() || x.Interface() != y.Interface() {
			return false
		}
	}
	return true
}

// markerPools 用弱引用窗口 Context 作 key：池中 marker 主题不反向强引用窗口，
// 多窗口开/关后 Context/engine 可以被回收。
var markerPools sync.Map // map[weak.Pointer[ui.Context]]*markerPool

func markerPoolOf(c *ui.Context) *markerPool {
	key := weak.Make(c)
	if v, ok := markerPools.Load(key); ok {
		return v.(*markerPool)
	}
	p := &markerPool{}
	if v, loaded := markerPools.LoadOrStore(key, p); loaded {
		return v.(*markerPool)
	}
	// 顺带清掉已关闭窗口的死弱键项。
	markerPools.Range(func(k, val any) bool {
		if k.(weak.Pointer[ui.Context]).Value() == nil {
			markerPools.Delete(k)
		}
		return true
	})
	return p
}

func (p *markerPool) bucketIndexLocked(theme *ui.Theme) int {
	for i, b := range p.buckets {
		if markerThemesEqual(&b.theme, theme) {
			return i
		}
	}
	return -1
}

func (p *markerPool) removeBucketLocked(i int) {
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = nil
	p.buckets = p.buckets[:len(p.buckets)-1]
}

func (p *markerPool) moveBucketToEndLocked(i int) {
	if i < 0 || i == len(p.buckets)-1 {
		return
	}
	b := p.buckets[i]
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = b
}

func (p *markerPool) take(base *ui.Theme) *ui.Theme {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.live++
	if p.live > p.peak {
		p.peak = p.live
	}
	i := p.bucketIndexLocked(base)
	if i < 0 {
		return nil
	}
	b := p.buckets[i]
	if len(b.free) == 0 {
		p.moveBucketToEndLocked(i)
		return nil
	}
	m := b.free[len(b.free)-1]
	b.free[len(b.free)-1] = nil
	b.free = b.free[:len(b.free)-1]
	p.freeCount--
	if len(b.free) == 0 {
		p.removeBucketLocked(i)
	} else {
		p.moveBucketToEndLocked(i)
	}
	return m
}

func (p *markerPool) put(m *ui.Theme, active bool) {
	if m == nil {
		return
	}
	p.mu.Lock()
	i := p.bucketIndexLocked(m)
	if i < 0 {
		p.buckets = append(p.buckets, &markerBucket{theme: *m})
		i = len(p.buckets) - 1
	} else {
		p.moveBucketToEndLocked(i)
		i = len(p.buckets) - 1
	}
	p.buckets[i].free = append(p.buckets[i].free, m)
	p.freeCount++
	if p.live > 0 {
		p.live--
	}
	// 窗口激活时 engine.dims 已清空，可把空闲 bucket 淘汰到 2×peak；非活动
	// 窗口里每个可见主题的 marker 指针都进了 engine.dims，淘汰后主题再轮转
	// 回来又会分配新指针并再增一条缓存，因此非活动期间保留全部主题桶（按
	// 可见主题数增长，与 MyGo 缓存同阶；同一组主题重复轮转不再增长）。
	if active {
		for p.freeCount > 2*p.peak && len(p.buckets) > 0 {
			b := p.buckets[0]
			m := b.free[len(b.free)-1]
			b.free[len(b.free)-1] = nil
			b.free = b.free[:len(b.free)-1]
			p.freeCount--
			if len(b.free) == 0 {
				p.removeBucketLocked(0)
			}
			_ = m
		}
	}
	p.mu.Unlock()
}

func buildScopeOf(t *ui.Theme) *buildScope {
	if t == nil {
		return nil
	}
	if v, ok := buildScopes.Load(t); ok {
		return v.(*buildScope)
	}
	return nil
}

// currentBuildScope 取当前构建位置的上下文。不在窗口构建过程中调用（例如
// 包内单测直接调 formItemInvalidGet）时返回 nil。
func currentBuildScope() (sc *buildScope) {
	defer func() { _ = recover() }()
	c := ui.Current()
	return buildScopeOf(ui.Untrack(c.Theme))
}

// childScopeTheme 基于当前位置派生一份带新上下文的构建作用域：先复制父作用域
// 的字段，再让 mut 写新字段。调用方用 scopeThemed(scope) 把它变成子树主题。
// 作用域在对应子树移除时清理。
func childScopeTheme(t *ui.Theme, mut func(sc *buildScope)) *buildScope {
	c := ui.Current()
	next := &buildScope{ctx: c, markers: map[*ui.Theme]*ui.Theme{}}
	if p := buildScopeOf(t); p != nil {
		next.form, next.invalid, next.group, next.side, next.accordion = p.form, p.invalid, p.group, p.side, p.accordion
		next.ariaLabel = p.ariaLabel
		next.selfNamed = p.selfNamed
		next.ctx, next.base = p.ctx, p.base
	}
	if next.base == nil {
		// 顶层：跟随窗口主题（SetTheme 换指针后经 ctx.Theme() 重算）。
		// 构建期在裸 ui.Themed 内首次读取虽拿到外层局部主题，但裸 ui.Themed
		// 不提供可追踪的局部主题来源，SetTheme 后会回到窗口主题：裸包装不受
		// 支持（文档已注明），局部主题请使用 ant.Sub（固定 base）。
		baseCtx := next.ctx
		next.base = func() *ui.Theme { return baseCtx.Theme() }
	}
	mut(next)
	watchScope(next)
	return next
}

// watchScope 在作用域对应子树移除时注销它的 marker，并把主题指针还给复用池。
func watchScope(sc *buildScope) {
	ui.OnCleanup(func() {
		p := markerPoolOf(sc.ctx)
		active := sc.ctx == nil || sc.ctx.WindowActive().Get()
		for b, m := range sc.markers {
			buildScopes.CompareAndDelete(m, sc)
			p.put(m, active)
			delete(sc.markers, b)
		}
		sc.markers = nil
	})
}

// inheritScopeTheme 让 ant.Sub 新建的主题继承周围 ant 控件的作用域并登记一份
// 新的 marker（ant.Sub 换了 Theme 指针，不额外登记的话外层上下文会在它那里
// 断链）。Sub 的主题是固定的局部主题：它不跟随窗口 SetTheme（MyGo 的 Themed
// 语义），所以 base 固定为这层 Sub 主题本身。
func inheritScopeTheme(t *ui.Theme) *buildScope {
	c := ui.Current()
	sc := &buildScope{ctx: c, markers: map[*ui.Theme]*ui.Theme{}}
	if p := buildScopeOf(ui.Untrack(c.Theme)); p != nil {
		sc.form, sc.invalid, sc.group, sc.side, sc.accordion = p.form, p.invalid, p.group, p.side, p.accordion
		sc.ariaLabel = p.ariaLabel
		sc.selfNamed = p.selfNamed
	}
	base := t
	sc.base = func() *ui.Theme { return base }
	watchScope(sc)
	return sc
}

// scopeThemed 用本作用域的主题函数包住子树。传函数（而不是当时的 *ui.Theme
// 快照）是因为：窗口 SetTheme 时根级作用域的主题函数读 ctx.Theme() 会重算，
// 换到新基准主题的 marker。marker 保留 InactiveAccent，非活动窗口的淡化由
// MyGo 绘制期 drawnScoped 完成（构建期读 t.Accent 仍是激活色，不会烘焙灰）。
func scopeThemed(sc *buildScope) ui.Element {
	return ui.Themed(sc.themeNow)
}

// themeNow 返回本作用域此刻应使用的 marker 主题（向 ui.Themed 注册的主题函数）。
func (sc *buildScope) themeNow() *ui.Theme {
	base := sc.base()
	if base == nil {
		return nil
	}
	if m := sc.markers[base]; m != nil {
		return m
	}
	p := markerPoolOf(sc.ctx)
	active := sc.ctx == nil || sc.ctx.WindowActive().Get()
	// 先占新主题的 marker，再归还旧版：切换过渡期旧 marker 仍计入 live，
	// peak 包含「替换期同时在用的 marker」，LRU 淘汰不会立刻清掉刚腾出的
	// 旧主题桶（交替明暗主题时两个指针都能长期复用，dims 不随切换次数增长）。
	m := p.take(base)
	if m == nil {
		nt := *base
		m = &nt
	} else {
		*m = *base
	}
	// 基准主题已经换过（SetTheme 新增了一个 *ui.Theme）：上一版的 marker
	// 不再有人用，注销并还回复用池。
	for b, old := range sc.markers {
		buildScopes.CompareAndDelete(old, sc)
		p.put(old, active)
		delete(sc.markers, b)
	}
	sc.markers[base] = m
	buildScopes.Store(m, sc)
	return m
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
// 输入类与选择类均为「有值即显示」，不依赖悬停（触屏同样可达；v1 的悬停
// 门控已在 v2 移除，对齐 antd genAllowClearStyle 无悬停门控的行为）。
// NumberInput 的清除目标是区间内的「零」（不含 0 时取最近边界）；当前值已在
// 该目标上时没有可清除的变化，按钮不显示。
func AllowClear() ControlOption { return func(c *controlConfig) { c.allowClear = true } }

// AriaLabel 无障碍标签（antd aria-label）：输入框与无文字控件（Switch 等）的朗读名。
// 在 FormItem 内使用时优先于 FormItem 的 label（antd 的 aria-label 同样覆盖
// <label for> 带来的名字）；最近一次显式值记在所在 FormItem 的构建作用域上，
// FormItem 据此保留标签点击聚焦，同时读屏名仍是 AriaLabel。
func AriaLabel(s string) ControlOption {
	return func(c *controlConfig) {
		c.label = s
		if sc := currentBuildScope(); sc != nil && sc.ariaLabel != nil && s != "" {
			*sc.ariaLabel = s
		}
	}
}

// markSelfNamedControl 标记当前 FormItem 内容里有自带可见文案的控件（Checkbox /
// Radio / SwitchWithLabel 等）。FormItem 随后跳过 LabelledBy（避免覆盖控件本名），
// 改为给外层容器 group 命名，与 MyGo ui.Field 的语义一致。
func markSelfNamedControl() {
	if sc := currentBuildScope(); sc != nil && sc.selfNamed != nil {
		*sc.selfNamed = true
	}
}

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
