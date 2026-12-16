package ant

import (
	"net/url"
	"strconv"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Link 文字链接（antd Typography.Link）：主色文字、无下划线；悬停提亮一档
// （colorLinkHover，色板 4）、按下加深（colorLinkActive，色板 7）。url 不带 scheme
// 时视为应用内路径，在 Router 页面内跳转，否则用系统浏览器打开。共享选项
// Disabled(true) / OnClick（跳转之前触发）/ AriaLabel 可用：
//
//	ant.Link(c, "查看文档", "https://ant.design")
//	ant.Link(c, "设置", "/settings")
//	ant.Link(c, "不可用", "/x", ant.Disabled(true))
func Link(label, url string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	el := ui.Text(label).Role(ui.RoleLink).Focusable().Style(s.Cursor(s.CursorPointer), s.LineHeight(bodyLineHeight))
	fg := s.Palette.Accent
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case cfg.disabled:
		fg = internal.TextDisabled(t)
	case el.Pressed():
		fg = ActiveColor(t, s.Palette.Accent)
	case el.Hovered():
		fg = HoverLightColor(t, s.Palette.Accent)
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	el.TextColor(fg)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if el.Clicked() && !cfg.disabled {
		if cfg.onClick != nil {
			cfg.onClick()
		}
		// TODO(mygo 1.0): c.Router is gone: keep the *ui.Router you made, or use the *ui.Route a page's function gets
		if r := c.Router(); r != nil && isLinkPath(url) {
			r.Push(url)
		} else {
			c.OpenURL(url)
		}
	}
	return el
}

// isLinkPath 与 MyGo ui.Link 的判定一致：无 scheme、无 host 的目标视为应用内路径。
func isLinkPath(target string) bool {
	u, err := url.Parse(target)
	return err == nil && u.Scheme == "" && u.Host == "" && u.Opaque == ""
}

func applyControlOpts(el ui.Element, opts []ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	applyControl(el, cfg)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	return el
}

// DecimalInput 精确金额输入（antd InputNumber 的金额场景）：值以字符串
// 受控，绝不经过浮点舍入。区间与步长走 DecimalBounds（lo / hi 空串表示
// 不限制；不传时步长为 1）。与原生 ui.DecimalInput(c, value, lo, hi, step) 的
// 映射：三个区间参数收敛为一个 Option，位置参数不变。
// 共享选项中 Disabled / OnChange / AriaLabel 生效；Size / Placeholder / AllowClear /
// Invalid / Loading / OnClick 暂不支持（原生 ui.DecimalInput 没有对应入口，
// 见 option_matrix_test.go）：
//
//	ant.DecimalInput(c, &app.amount, ant.DecimalBounds("0", "1000000", "0.01"))
func DecimalInput(value *string, opts ...ControlOption) ui.Element {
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
//	ant.Calendar(c, &app.date)
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效；其余不生效（antd Calendar
// 没有尺寸档与校验态）。
func Calendar(date *time.Time, opts ...ControlOption) ui.Element {
	// MyGo 原生月历的标题文本带 Grow(1)，在 Shrink(0) 的月历容器里会把
	// 整行撑到父容器可用宽度，而日期格子是固定宽 —— 标题、翻月箭头与网格
	// 错位。用一个内容宽度的 Row 收拢，使标题居中在网格上方。
	row := ui.Row()
	row.Children(func() {
		applyControlOpts(ui.Calendar(date), opts)
	})
	return row
}

// TokenField 标签输入（antd Select tags 模式）：值以 *[]string 受控，
// 支持候选建议：
//
//	ant.TokenField(c, &app.tags, []string{"Go", "GUI", "Ant Design"})
//
// 共享选项中 Disabled / OnChange / AriaLabel / Placeholder 生效（占位文字显示在
// 标签后的输入位，默认没有占位文字）；Size / Loading /
// AllowClear / Invalid / OnClick 暂不支持（原生 ui.TokenField 没有对应入口，见
// option_matrix_test.go）。
func TokenField(tokens *[]string, suggestions []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	el := ui.TokenField(tokens, suggestions)
	if cfg.ph != "" {
		el.Placeholder(cfg.ph)
	}
	applyControlOpts(el, opts)
	if cfg.disabled {
		// antd Select tags 禁用：浅灰底 + colorTextDisabled（原生只做元素级禁用）；
		// 关闭自动淡出，否则禁用色被再洗一层、标签文字几乎不可辨。
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.DimDisabled(false).Background(internal.FillDisabled(c.Theme())).TextColor(internal.TextDisabled(c.Theme()))
	}
	return el
}

// EditableText 原位重命名文本（antd Typography editable）：
//
//	ant.EditableText(c, &app.name)
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效；其余不生效（antd 没有
// 行内编辑的尺寸档与占位文案）。
func EditableText(value *string, opts ...ControlOption) ui.Element {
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
//	ant.Meter(c, 72, ant.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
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
	open        *bool // 受控展开状态；nil 表示库内状态
	defaultOpen bool  // 库内状态的初始值（CollapsibleDefaultOpen）
}

// CollapsibleOpen 绑定展开状态（受控）：由调用方持有，程序修改即可展开 /
// 收起（如「全部展开」按钮）。不传时展开状态由控件自己保存，调用方无需
// 为它声明状态。
func CollapsibleOpen(open *bool) CollapsibleOption {
	return func(c *collapsibleConfig) { c.open = open }
}

// CollapsibleDefaultOpen 初始为展开状态（不传 CollapsibleOpen 时有效）。
func CollapsibleDefaultOpen() CollapsibleOption {
	return func(c *collapsibleConfig) { c.defaultOpen = true }
}

// Collapsible 单个折叠块（antd Collapse 单项；带展开 / 收起动画）：头部
// colorFillAlter 底色、12px 16px 内边距、左侧箭头随动画从「>」转到「∨」。
// 展开状态默认由控件自己保存，需要程序控制或初始展开时用选项：
//
//	ant.Collapsible(c, "高级设置", func() {
//	    ant.Paragraph(c, "内容")
//	})
//	ant.Collapsible(c, "高级设置", func() { ... }, ant.CollapsibleDefaultOpen())
//	ant.Collapsible(c, "高级设置", func() { ... }, ant.CollapsibleOpen(&app.advanced))
func Collapsible(label string, fn func(), opts ...CollapsibleOption) ui.Element {
	c := ui.Current()
	cfg := &collapsibleConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	col := ui.Column().Style(s.Width(s.Fill), s.Radius(internal.ControlRadius(t, Large)), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip)) // antd collapsePanelBorderRadius = borderRadiusLG（8）
	col.Children(func() {
		open := cfg.open
		if open == nil {
			// 非受控：展开状态存元素局部。
			// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
			open = ui.Local(col, "ant.collapsible.open", func() bool { return cfg.defaultOpen })
		}
		item := ui.CollapsibleBase(open)
		collapsibleHead(t, item, label)
		collapsiblePanel(t, item, fn)
	})
	return col
}

// collapsibleHead antd Collapse 头部：箭头 + 标题，点击开合（Trigger 自带）。
func collapsibleHead(t *ui.Theme, item ui.CollapsibleParts, title string) {
	// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
	head := item.Trigger.FillWidth().Padding(t.Space(3), t.Space(4)).
		Background(internal.FillAlter(t)).AlignItems(s.Center)
	if head.Hovered() {
		head.Background(internal.FillSecondary(t))
	}
	head.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)))
		row.Children(func() {
			// 展开箭头随动画从「>」旋转到「∨」（与 Collapse 一致）。
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			Icon(Right, IconSizeDIP(t.Space(3)), IconColor(t.Text)).Rotate(90 * item.Progress())
			// TODO(mygo 1.0): .TextColor(t.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.TextColor(t.Text), s.FontSize(t.FontSize))
		})
	})
}

// collapsiblePanel 展开后的内容区（antd contentPadding 16px）。
func collapsiblePanel(t *ui.Theme, item ui.CollapsibleParts, fn func()) {
	item.Panel(func() {
		// antd .ant-collapse-content：与头部之间 1px colorBorder 顶边线（border-top）。
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(t.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Padding(t.Space(4)), s.BorderWidth(1), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Border)).Children(fn)
	})
}

// accordionStack 构建期栈：Accordion 构建期间压入当前的 AccordionBase 部件、
// 外框元素与已创建的项数，AccordionItem 据此创建项并在项间画分隔线（同
// checkboxGroup 栈）。外框元素是各项库内展开状态的宿主，项号是各项的键。
type accordionFrame struct {
	acc  ui.AccordionParts
	host ui.Element
	n    int
}

var accordionStack struct {
	mu     sync.Mutex
	frames []accordionFrame
}

// Accordion 手风琴（antd Collapse 的独立展开形态）：外框描边圆角、项之间分隔线，
// 头部样式与 Collapsible / Collapse 一致（左侧箭头随动画旋转），每项独立开合，
// 上下方向键在头部间移动：
//
//	ant.Accordion(c, func() {
//	    ant.AccordionItem(c, "常规", func() { ... })
//	})
func Accordion(fn func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	acc := ui.AccordionBase()
	// TODO(mygo 1.0): .Clip is an attribute now: put s.Overflow(s.Clip) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
	root := acc.Root.FillWidth().Radius(internal.ControlRadius(t, Large)).Border(1, s.Palette.Border).Background(s.Palette.Surface).Clip() // antd 手风琴外框圆角 8
	accordionStack.mu.Lock()
	accordionStack.frames = append(accordionStack.frames, accordionFrame{acc: acc, host: root})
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
//	ant.AccordionItem(c, "常规", func() { ... })
//	ant.AccordionItem(c, "常规", func() { ... }, ant.CollapsibleDefaultOpen())
func AccordionItem(title string, fn func(), opts ...CollapsibleOption) ui.Element {
	c := ui.Current()
	cfg := &collapsibleConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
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
		// TODO(mygo 1.0): .Height(t.Space(1) / 4) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1)/4), s.Background(s.Palette.Border))
		line.Children(func() {})
	}
	open := cfg.open
	if open == nil {
		// 非受控：展开状态存外框元素的局部状态，按项号区分（每项各开各的）。
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		open = ui.Local(frame.host, "ant.accordion.item."+strconv.Itoa(frame.n), func() bool { return cfg.defaultOpen })
	}
	item := frame.acc.Item(open)
	collapsibleHead(t, item, title)
	collapsiblePanel(t, item, fn)
	return item.Trigger
}
