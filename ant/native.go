package ant

import (
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Link 文字链接（antd Typography.Link）：主色文字、无下划线；悬停提亮一档
// （colorLinkHover，色板 4）、按下加深（colorLinkActive，色板 7）。url 为空时
// 只触发 OnClick；否则点击后交给系统浏览器打开。共享选项 Disabled(true) /
// OnClick（跳转之前触发）/ AriaLabel 可用：
//
//	ant.Link("查看文档", "https://ant.design")
//	ant.Link("不可用", "/x", ant.Disabled(true))
//
// 与 v1 的差异：MyGo 1.0 移除了 c.Router()，ant.Link 自身无法把「应用内路径」
// 交给外围 Router。v2 中 ant.Link 一律通过 c.OpenURL 打开（外链行为不变）；
// 需要在应用内路由跳转请在 Router 页面里改用原生 ui.Link——它会推入所在 Router。
func Link(label, url string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	attrs := []s.Attr{
		s.LineHeight(bodyLineHeight),
		s.Cursor(s.CursorPointer),
		s.TextColor(t.Accent),
		s.Hover(s.TextColor(HoverLightColor(t, t.Accent))),
		s.Pressed(s.TextColor(ActiveColor(t, t.Accent))),
		s.Disabled(s.TextColor(internal.TextDisabled(t))),
	}
	el := ui.Text(label).Role(ui.RoleLink).Focusable().Style(attrs...)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.disabled {
		// 禁用配色由样式显式给出，关闭 MyGo 的自动淡出（与 v1 观感一致）。
		el = el.Disabled(true).DimDisabled(false)
	}
	// 回调内守卫：禁用态不触发 OnClick、不打开链接。
	el.OnClick(func() {
		if cfg.disabled {
			return
		}
		if cfg.onClick != nil {
			cfg.onClick()
		}
		if url != "" {
			c.OpenURL(url)
		}
	})
	return el
}

func applyControlOpts(el ui.Element, opts []ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	applyControl(el, cfg)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	// 原生控件（DecimalInput / Calendar / TokenField / EditableText）在用户改动后
	// 触发 OnChange（userChanged）；接上 cfg.onChg，回调内做禁用守卫。
	if cfg.onChg != nil {
		onChg, disabled := cfg.onChg, cfg.disabled
		el.OnChange(func() {
			if disabled {
				return
			}
			onChg()
		})
	}
	return el
}

// DecimalInput 精确金额输入（antd InputNumber 的金额场景）：值以字符串信号
// 受控，绝不经过浮点舍入。区间与步长走 DecimalBounds（lo / hi 空串表示
// 不限制；不传时步长为 1）。与原生 ui.DecimalInput(value, lo, hi, step) 的
// 映射：三个区间参数收敛为一个 Option，位置参数不变。
// 共享选项中 Disabled / OnChange / AriaLabel 生效；Size / Placeholder / AllowClear /
// Invalid / Loading / OnClick 暂不支持（原生 ui.DecimalInput 没有对应入口，
// 见 option_matrix_test.go）：
//
//	amount := ui.NewSignal("12.30")
//	ant.DecimalInput(amount, ant.DecimalBounds("0", "1000000", "0.01"))
func DecimalInput(value *ui.Signal[string], opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	lo, hi, step := cfg.decimalBounds()
	el := ui.DecimalInput(value, lo, hi, step)
	// 禁用态沿用原生 ui.DecimalInput 的外观：试图在外层铺 colorBgContainerDisabled
	// 会落到容器上（输入框内仍是白底、按钮右侧多出通栏灰条），原生结构不可控，
	// 作为已知差异登记（docs/design/14 §5.8）。
	applyControlOpts(el, opts)
	return el
}

// Calendar 月历（antd Calendar）：浏览 + 选择日期：
//
//	due := ui.NewSignal(time.Now())
//	ant.Calendar(due)
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效；其余不生效（antd Calendar
// 没有尺寸档与校验态）。
func Calendar(date *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	// MyGo 原生月历的标题文本带 Grow(1)，在 Shrink(0) 的月历容器里会把
	// 整行撑到父容器可用宽度，而日期格子是固定宽 —— 标题、翻月箭头与网格
	// 错位。用一个内容宽度的 Row 收拢，使标题居中在网格上方。
	row := ui.Row()
	row.Children(func() {
		// *ui.CalendarElement 不是 ui.Element：对内嵌的 Element 应用选项。
		applyControlOpts(ui.Calendar(date).Element, opts)
	})
	return row
}

// TokenField 标签输入（antd Select tags 模式）：值以信号 *ui.Signal[[]string]
// 受控，支持候选建议：
//
//	tags := ui.NewSignal([]string{"Go"})
//	ant.TokenField(tags, []string{"Go", "GUI", "Ant Design"})
//
// 共享选项中 Disabled / OnChange / AriaLabel / Placeholder 生效（占位文字显示在
// 标签后的输入位，默认没有占位文字）；Size / Loading /
// AllowClear / Invalid / OnClick 暂不支持（原生 ui.TokenField 没有对应入口，见
// option_matrix_test.go）。
func TokenField(tokens *ui.Signal[[]string], suggestions []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	el := ui.TokenField(tokens, suggestions)
	if cfg.ph != "" {
		el.Placeholder(cfg.ph)
	}
	// TokenFieldElement 的 Label 把名字给内部输入框；applyControlOpts 另给根元素
	// 挂 OnChange / Disabled。
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	out := applyControlOpts(el.Element, opts)
	if cfg.disabled {
		// antd Select tags 禁用：浅灰底 + colorTextDisabled（原生只做元素级禁用）；
		// 关闭自动淡出，否则禁用色被再洗一层、标签文字几乎不可辨。
		out = out.DimDisabled(false).Style(
			s.Background(internal.FillDisabled(ui.Untrack(c.Theme))),
			s.TextColor(internal.TextDisabled(ui.Untrack(c.Theme))),
		)
	}
	return out
}

// EditableText 原位重命名文本（antd Typography editable）：
//
//	name := ui.NewSignal("旧名字")
//	ant.EditableText(name)
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效；其余不生效（antd 没有
// 行内编辑的尺寸档与占位文案）。
func EditableText(value *ui.Signal[string], opts ...ControlOption) ui.Element {
	return applyControlOpts(ui.EditableText(value), opts)
}

// MeterOption 定制 Meter。
type MeterOption func(*meterConfig)

type meterConfig struct {
	lo, hi float64
	levels *ui.MeterLevels
}

// MeterRange 量程（antd Progress 的 0–100 之外的取值范围）。
func MeterRange(lo, hi float64) MeterOption { return func(c *meterConfig) { c.lo, c.hi = lo, hi } }

// MeterLevels 阈值分级（警告/危险分界）。
func MeterLevels(levels *ui.MeterLevels) MeterOption {
	return func(c *meterConfig) { c.levels = levels }
}

// Meter 电平/阈值条（antd Progress 的仪表近似）：按阈值显示成功/警告/危险色：
//
//	ant.Meter(72, ant.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
func Meter(value float64, opts ...MeterOption) ui.Element {
	cfg := &meterConfig{lo: 0, hi: 100}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return ui.Meter(value, cfg.lo, cfg.hi, cfg.levels)
}

// CollapsibleOption 定制 Collapsible 与 AccordionItem 的展开状态。
type CollapsibleOption func(*collapsibleConfig)

type collapsibleConfig struct {
	open        *ui.Signal[bool] // 受控展开状态；nil 表示库内状态
	defaultOpen bool             // 库内状态的初始值（CollapsibleDefaultOpen）
}

// CollapsibleOpen 绑定展开状态（受控）：由调用方以 *ui.Signal[bool] 持有，程序
// 修改即可展开 / 收起（如「全部展开」按钮）。不传时展开状态由控件自己保存，
// 调用方无需为它声明状态。
func CollapsibleOpen(open *ui.Signal[bool]) CollapsibleOption {
	return func(c *collapsibleConfig) { c.open = open }
}

// CollapsibleDefaultOpen 初始为展开状态（不传 CollapsibleOpen 时有效）。
func CollapsibleDefaultOpen() CollapsibleOption {
	return func(c *collapsibleConfig) { c.defaultOpen = true }
}

// Collapsible 单个折叠块（antd Collapse 单项；头部色块 + 箭头随展开旋转）：头部
// colorFillAlter 底色、12px 16px 内边距、左侧箭头在展开时从「>」转到「∨」。
// 展开状态默认由控件自己保存，需要程序控制或初始展开时用选项：
//
//	ant.Collapsible("高级设置", func() {
//	    ant.Paragraph("内容")
//	})
//	ant.Collapsible("高级设置", func() { ... }, ant.CollapsibleDefaultOpen())
//	ant.Collapsible("高级设置", func() { ... }, ant.CollapsibleOpen(&app.Advanced))
func Collapsible(label string, fn func(), opts ...CollapsibleOption) ui.Element {
	c := ui.Current()
	cfg := &collapsibleConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(internal.ControlRadius(t, Large)),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Overflow(s.Clip),
	) // antd collapsePanelBorderRadius = borderRadiusLG（8）
	col.Children(func() {
		open := cfg.open
		if open == nil {
			// 非受控：展开状态用组件内信号（视图只创建一次，闭包持有）。
			open = ui.NewSignal(cfg.defaultOpen)
		}
		item := ui.CollapsibleBase(open)
		collapsibleHead(t, item, open, label)
		collapsiblePanel(t, item, fn)
	})
	return col
}

// collapsibleHead antd Collapse 头部：箭头 + 标题，点击开合（Trigger 自带）。
func collapsibleHead(t *ui.Theme, item *ui.CollapsibleParts, open *ui.Signal[bool], title string) {
	head := item.Trigger.Style(
		s.Width(s.Fill),
		s.Padding(t.Space(3), t.Space(4)),
		s.Background(internal.FillAlter(t)),
		s.Align(s.Center),
		s.Hover(s.Background(internal.FillSecondary(t))),
	)
	head.Children(func() {
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)))
		row.Children(func() {
			// 展开箭头：收起为「>」，展开旋转 90° 成「∨」。
			angle := func() float32 {
				if open.Get() {
					return 90
				}
				return 0
			}
			Icon(Right, IconSizeDIP(t.Space(3)), IconColor(t.Text)).Style(s.Rotate(angle))
			ui.Text(title).Style(s.TextColor(t.Text), s.FontSize(t.FontSize))
		})
	})
}

// collapsiblePanel 展开后的内容区（antd contentPadding 16px）。
func collapsiblePanel(t *ui.Theme, item *ui.CollapsibleParts, fn func()) {
	item.Panel(func(panel ui.Element) {
		// antd .ant-collapse-content：与头部之间 1px colorBorder 顶边线（border-top）。
		p := panel.Style(
			s.Width(s.Fill),
			s.Padding(t.Space(4)),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(t.Border),
		)
		p.Children(fn)
	})
}

// accordionFrame 构建期栈：Accordion 构建期间压入当前的 AccordionBase 部件与
// 已创建的项数，AccordionItem 据此创建项并在项间画分隔线（同 checkboxGroup
// 栈）。项号用于区分各项（分隔线只在首项之后画）。
type accordionFrame struct {
	acc *ui.AccordionParts
	n   int
}

var accordionStack struct {
	mu     sync.Mutex
	frames []accordionFrame
}

// Accordion 手风琴（antd Collapse 的独立展开形态）：外框描边圆角、项之间分隔线，
// 头部样式与 Collapsible / Collapse 一致（左侧箭头随展开旋转），每项独立开合，
// 上下方向键在头部间移动：
//
//	ant.Accordion(func() {
//	    ant.AccordionItem("常规", func() { ... })
//	})
func Accordion(fn func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	acc := ui.AccordionBase()
	root := acc.Root.Style(
		s.Width(s.Fill),
		s.Radius(internal.ControlRadius(t, Large)),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Overflow(s.Clip),
	) // antd 手风琴外框圆角 8
	accordionStack.mu.Lock()
	accordionStack.frames = append(accordionStack.frames, accordionFrame{acc: acc})
	accordionStack.mu.Unlock()
	// defer 弹栈：子项构建闭包 panic 时手风琴栈不残留（与 Form 的 formLayouts 同一契约）。
	defer func() {
		accordionStack.mu.Lock()
		accordionStack.frames = accordionStack.frames[:len(accordionStack.frames)-1]
		accordionStack.mu.Unlock()
	}()
	root.Children(fn)
	return root
}

// AccordionItem 手风琴的一项（须在 Accordion 的闭包内调用）。展开状态的
// 约定与选项同 Collapsible（CollapsibleOpen / CollapsibleDefaultOpen），默认
// 由控件自己保存：
//
//	ant.AccordionItem("常规", func() { ... })
//	ant.AccordionItem("常规", func() { ... }, ant.CollapsibleDefaultOpen())
func AccordionItem(title string, fn func(), opts ...CollapsibleOption) ui.Element {
	c := ui.Current()
	cfg := &collapsibleConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	accordionStack.mu.Lock()
	n := len(accordionStack.frames)
	var frame accordionFrame
	if n > 0 {
		frame = accordionStack.frames[n-1]
		accordionStack.frames[n-1].n++
	}
	accordionStack.mu.Unlock()
	if n == 0 {
		// 不在 Accordion 内：退化为单个折叠块。
		return Collapsible(title, fn, opts...)
	}
	if frame.n > 0 {
		// 1px 视觉基准（同 collapse.go / steps.go 的 internal.LineWidth 口径）。
		line := ui.Box().Style(s.Width(s.Fill), s.Height(internal.LineWidth), s.Background(s.Palette.Border))
		line.Children(func() {})
	}
	open := cfg.open
	if open == nil {
		// 非受控：每项各有独立信号（各开各的）。
		open = ui.NewSignal(cfg.defaultOpen)
	}
	item := frame.acc.Item(open)
	collapsibleHead(t, item, open, title)
	collapsiblePanel(t, item, fn)
	return item.Trigger
}
