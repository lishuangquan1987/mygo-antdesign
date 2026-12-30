package ant

import (
	"fmt"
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
		s.TextColor(t.Accent),
		s.Disabled(s.TextColor(internal.TextDisabled(t))),
		// antd typography/style/mixins.js:40-66 的 getLinkStyles 把
		// operationUnit(token) 应用到 Typography.Link；operationUnit 在
		// style/index.js:145-165 声明 transition: all motionDurationSlow
		// （300ms，缺省 CSS 默认 ease）。复用 typography.go 的
		// typographyActionMotion；hover→colorLinkHover / active→colorLinkActive
		// 与移出回程均按该 300ms 补间。
		ui.Animate(&ui.Transition{Animation: typographyActionMotion, Colors: true}),
	}
	el := ui.Text(label).Role(ui.RoleLink)
	if cfg.disabled {
		// antd 禁用链接：文字禁用色 + not-allowed，不进入 Tab 序；也不会
		// 出现悬停 / 按下提亮（否则看起来仍可点）。
		attrs = append(attrs, s.Cursor(s.CursorNotAllowed))
		el = el.Disabled(true).DimDisabled(false)
	} else {
		attrs = append(attrs,
			s.Cursor(s.CursorPointer),
			s.Hover(s.TextColor(HoverLightColor(t, t.Accent))),
			s.Pressed(s.TextColor(ActiveColor(t, t.Accent))),
		)
		el = el.Focusable()
	}
	el = el.Style(attrs...)
	if cfg.label != "" {
		el.Label(cfg.label)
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
	// 原生控件（DecimalInput / Calendar / TokenField）在用户改动后触发
	// OnChange（userChanged）；接上 cfg.onChg，回调内做禁用守卫。EditableText
	// 自绘了可发现的编辑入口，在其提交路径里直接调用 cfg.onChg（见下）。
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
// 对齐待办（已非上游不可改的限制）：−/+ 步进按钮仍由 ui.DecimalInput 原生
// 结构绘制，当前仍为原生方按钮而非 antd InputNumber 连体步进列。beta.16 起
// 已可经 Input / Decrease / Increase 访问器改写子部件样式与 Label，但本封装
// 尚未使用；禁用态仍关闭原生自动淡出并给整行统一透明度，避免只有输入框变灰、
// 按钮仍白底深字。这是后续的 API / 视觉对齐项，不是声称上游无法改写。
//
//	amount := ui.NewSignal("12.30")
//	ant.DecimalInput(amount, ant.DecimalBounds("0", "1000000", "0.01"))
func DecimalInput(value *ui.Signal[string], opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	lo, hi, step := cfg.decimalBounds()
	// MyGo beta.16 起 DecimalInput 返回带 Input / Decrease / Increase 子元素访问器的
	// *ui.NumberInputElement；它覆盖了 Style 等链式方法，不再直接满足 ui.Element。
	// ant.DecimalInput 对外仍保持 ui.Element，内部显式取嵌入的根元素套用外观。
	el := ui.DecimalInput(value, lo, hi, step).Element
	if cfg.disabled {
		// 原生按钮只按取值边界禁用、不读外层 disabled，故加整行淡出作为
		// 禁用观感 workaround（见上）。beta.16 起可经 Input/Decrease/Increase 子部件
		// 改写样式，但本封装当前仍沿用整行淡出，未替换原生按钮布局或设置 Label。
		el = el.Disabled(true).DimDisabled(false).Style(s.Opacity(0.55))
	}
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
// 文字右侧常驻一枚铅笔图标；**单击文字或铅笔按钮**进入编辑（点一下即可，
// 不必先双击或按 Enter），聚焦后按 Enter / Space 同样进入编辑。编辑框内
// Enter 退出并提交（未改动也退出，同 antd Editable），Esc 取消，失焦保存；
// 只有内容变化时才会写回 value 并触发 OnChange 一次（与原生 ui.EditableText
// 在编辑结束时写回一致）。AriaLabel 同时命名展示按钮与编辑态输入框，读屏
// 聚焦任一时都先读应用名称。
//
// 实现说明：截至 MyGo v1.0.0-beta.19，ui.EditableText 仍只提供双击 / Enter 进入
// 编辑，没有可编程的 StartEditing；ant 层无法让外部按钮触达它的内部开始
// 编辑闭包。因此这里用 ant 的 Input（Button + 输入框）重做一层，换来可靠的
// 单击入口、可见编辑图标与 hover 反馈；输入框外观复用 TextInput 的 frame /
// 焦点环。MyGo 后续若暴露 StartEditing，可再改回薄包装。
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效；其余不生效（antd 没有
// 行内编辑的尺寸档与占位文案）。
func EditableText(value *ui.Signal[string], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	editing := ui.NewSignal(false)
	draft := ui.NewSignal(value.Peek())
	// start 进入编辑：草稿总是从当前值开始，编辑期间不写 value。
	start := func() {
		if cfg.disabled || editing.Peek() {
			return
		}
		draft.Set(value.Peek())
		editing.Set(true)
	}
	// finish 退出编辑；keep 且有变化时才写回并触发 OnChange（同原生行为：
	// 用户改完才触发，一次编辑只触发一次）。
	finish := func(keep bool) {
		if !editing.Peek() {
			return
		}
		editing.Set(false)
		if keep && draft.Peek() != value.Peek() {
			value.Set(draft.Peek())
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
		draft.Set(value.Peek())
	}
	// submit 处理 Enter：与 antd Editable 一致，按 Enter 总是退出；未改动
	// 时 finish 不写回、不触发 OnChange。
	submit := func() {
		finish(true)
	}

	root := ui.Row().Style(s.Width(s.Fill))
	root.Children(func() {
		ui.Show(editing, func() {
			editCfg := &controlConfig{size: internal.SizeMiddle}
			frame := inputFrame(t, editCfg)
			frame.Children(func() {
				wrap := ui.Box().Style(s.Grow(1))
				wrap.Children(func() {
					ti := ui.TextInput(draft)
					// 编辑态的 TextField 也要有可读名称：优先应用给的
					// AriaLabel，否则用进入编辑时的当前值（避免匿名输入框）。
					name := cfg.label
					if name == "" {
						name = value.Peek()
					}
					if name != "" {
						ti.Label(name)
					}
					ti.Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.MinWidth(0),
						s.MinHeight(0),
						s.FontSize(internal.ControlFont(t, editCfg.size)),
						s.BorderWidth(0),
						s.BorderColor(s.Transparent),
						s.Padding(0),
						s.Radius(0),
						s.Background(s.Palette.Surface),
					)
					ti.OnSubmit(submit)
					// TextKey 在输入框处理按键之前收到 Esc：取消且不写回。
					ti.OnTextKey(func(k ui.TextKey) bool {
						if k.Key == ui.KeyEscape && k.Mods == 0 {
							finish(false)
							return true
						}
						return false
					})
					// 失焦即保存；编辑态被主动关闭时 guard 使这里不再重复写回。
					ti.OnFocus(func(in bool) {
						if !in {
							finish(true)
						}
					})
					ti.AutoFocus()
				})
			})
			inputFocusRing(frame, t, editCfg)
			// 兜底：若内层没有吞下 Esc，仍由外框取消编辑。
			frame.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					finish(false)
					return true
				}
				return false
			})
		}, func() {
			// 展示态是一枚可聚焦按钮：文字 + 常驻铅笔图标，整行可点；
			// Enter / Space 由 ButtonBase 自动转成 OnClick，同鼠标单击。
			btn := ui.ButtonBase().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Gap(t.Space(1)),
				s.Padding(t.Space(0.5), t.Space(1)),
				s.Radius(t.Radius),
			)
			if !cfg.disabled {
				btn = btn.Style(
					s.Hover(s.Background(internal.FillTertiary(t))),
					// antd typography/style/index.js:55-62 的 edit action 走
					// operationUnit(token)：transition: all motionDurationSlow
					// （300ms，缺省 CSS 默认 ease）。整行可点是本地编辑操作的
					// 可发现性适配，沿用同一 motion 给 hover 底色补间。
					ui.Animate(&ui.Transition{Animation: typographyActionMotion, Colors: true}),
				)
			}
			btn.Children(func() {
				ui.Text(func() string { return value.Get() }).Style(
					s.TextColor(t.Text),
					s.FontSize(t.FontSize),
					s.SingleLine(true),
				)
				Icon(Edit, IconSizeDIP(t.Space(3.5)), IconColor(internal.TextTertiary(t)))
			})
			btn.OnClick(start)
			// 名称挂在真正可聚焦的按钮上；只挂根 Row 会让读屏名仍是可见文字。
			if cfg.label != "" {
				btn = btn.Label(cfg.label)
			}
			if cfg.disabled {
				btn.Disabled(true)
			}
		})
	})
	return root
}

// MeterOption 定制 Meter。
type MeterOption func(*meterConfig)

type meterConfig struct {
	lo, hi float64
	levels *ui.MeterLevels
	label  string
}

// MeterRange 量程（antd Progress 的 0–100 之外的取值范围）。
func MeterRange(lo, hi float64) MeterOption { return func(c *meterConfig) { c.lo, c.hi = lo, hi } }

// MeterLevels 阈值分级（警告/危险分界）。
func MeterLevels(levels *ui.MeterLevels) MeterOption {
	return func(c *meterConfig) { c.levels = levels }
}

// MeterLabel 电平条的朗读名（辅助技术用它命名 RoleMeter）。不传时默认用
// 「当前值 / 上限」作名称；需要说明用途时传入更具体的文案（如「CPU 使用率」）。
func MeterLabel(s string) MeterOption {
	return func(c *meterConfig) { c.label = s }
}

// Meter 电平/阈值条（antd Progress 的仪表近似）：按阈值显示成功/警告/危险色：
//
//	ant.Meter(72, ant.MeterLabel("CPU 使用率"), ant.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
//
// 颜色不是唯一信息：调用方应在旁边的文字里写出数值 / 等级（正常、警告、危险）；
// 读屏名默认是数值 / 上限，或用 MeterLabel 指定。其它 MeterOption 同 MeterRange /
// MeterLevels。
func Meter(value float64, opts ...MeterOption) ui.Element {
	cfg := &meterConfig{lo: 0, hi: 100}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	out := ui.Meter(value, cfg.lo, cfg.hi, cfg.levels)
	label := cfg.label
	if label == "" {
		label = fmt.Sprintf("%g / %g", value, cfg.hi)
	}
	return out.Label(label)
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
// colorFillAlter 底色、12px 16px 内边距、左侧箭头在展开时从「>」转到「∨」，
// 展开 / 收起同时过渡高度与透明度（MotionMid 200ms）。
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
		// antd Collapse header：all 300ms 过渡（collapse/style/index.js:72）。
		ui.Animate(&ui.Transition{Animation: internal.MotionCollapse(), Colors: true}),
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
			Icon(Right, IconSizeDIP(t.Space(3)), IconColor(t.Text)).Style(
				s.Rotate(angle),
				// antd Collapse 箭头 transform 300ms（collapse/style/index.js:84-92）。
				ui.Animate(&ui.Transition{Animation: internal.MotionCollapse(), Pose: true}),
			)
			ui.Text(title).Style(s.TextColor(t.Text), s.FontSize(t.FontSize))
		})
	})
}

// collapsiblePanel 展开后的内容区（antd contentPadding 16px）。
func collapsiblePanel(t *ui.Theme, item *ui.CollapsibleParts, fn func()) {
	item.Panel(func(panel ui.Element) {
		// antd .ant-collapse-content：与头部之间 1px colorBorder 顶边线（border-top）。
		// 展开 / 收起同时过渡高度与透明度（antd motion-collapse 200ms）；与
		// ant.Collapse 共用同一套 Show + Enter/Exit 机制，避免整块硬切。
		p := panel.Style(
			ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Opacity: true, Size: true}),
			s.Enter(s.Collapse(true), s.Opacity(0)),
			s.Exit(s.Collapse(true), s.Opacity(0)),
			s.Width(s.Fill),
			s.Padding(t.Space(4)),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(t.Border),
		)
		p.Children(fn)
	})
}

// accordionScope 是随局部主题作用域继承的手风琴上下文：Accordion 把当前
// AccordionBase 部件挂在 buildScope 上，延迟重建（ui.Show / ui.Dynamic / ui.For）
// 的 AccordionItem 仍能找到所属手风琴，而不是退化为独立的 Collapsible。
// 分区之间的分隔线画在每项头部顶边（根容器不单独画顶边），不依赖构建序号，
// 因此延迟重建 / 重复重建后仍保持相同外观与键盘导航。
type accordionScope struct {
	acc *ui.AccordionParts
}

// accordionStack 是同步构建期间的后备栈（裸 ui.Themed 会切断 marker 主题的
// 作用域，此时只能靠调用期间有效的栈找到手风琴）。延迟重建走 buildScope。
var accordionStack struct {
	mu   sync.Mutex
	accs []*ui.AccordionParts
}

func accordionPush(acc *ui.AccordionParts) {
	accordionStack.mu.Lock()
	accordionStack.accs = append(accordionStack.accs, acc)
	accordionStack.mu.Unlock()
}

func accordionPop() {
	accordionStack.mu.Lock()
	accordionStack.accs = accordionStack.accs[:len(accordionStack.accs)-1]
	accordionStack.mu.Unlock()
}

// accordionFor 先按作用域找所在手风琴，找不到再退回同步构建栈（裸 ui.Themed
// 内的同步子项）。两者都没有时不在手风琴内。
func accordionFor(t *ui.Theme) *ui.AccordionParts {
	if sc := buildScopeOf(t); sc != nil && sc.accordion != nil && sc.accordion.acc != nil {
		return sc.accordion.acc
	}
	accordionStack.mu.Lock()
	defer accordionStack.mu.Unlock()
	if n := len(accordionStack.accs); n > 0 {
		return accordionStack.accs[n-1]
	}
	return nil
}

// Accordion 手风琴（antd Collapse 的独立展开形态）：外框描边圆角、项之间分隔线，
// 头部样式与 Collapsible / Collapse 一致（左侧箭头随展开旋转），面板展开 / 收起
// 带 200ms 高度 + 透明度过渡；每项独立开合，上下方向键在头部间移动：
//
//	ant.Accordion(func() {
//	    ant.AccordionItem("常规", func() { ... })
//	})
//
// 手风琴上下文随局部主题作用域继承：闭包里经 ui.Show / ui.Dynamic 延迟构建的
// AccordionItem 仍是同一个手风琴的分区（外观与方向键导航一致）。直接用裸
// ui.Themed 换主题会切断这份作用域，此时只有同步构建的子项由内部栈兜底。
func Accordion(fn func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 作用域挂在包裹根容器的 Themed 上：延迟重建的分区仍是这段主题的后代，
	// 能从 marker 主题找回手风琴上下文；同步子项另有栈兜底。
	scope := childScopeTheme(t, func(sc *buildScope) { sc.accordion = &accordionScope{} })
	wrap := scopeThemed(scope).Style(s.Width(s.Fill), s.Background(s.Transparent))
	wrap.Children(func() {
		acc := ui.AccordionBase()
		scope.accordion.acc = acc
		radius := internal.ControlRadius(t, Large)
		root := acc.Root.Style(
			s.Width(s.Fill),
			s.Radius(radius),
			s.Position(s.Relative),
			// 顶边由各分区头部顶边的 1px 线承担（首项即外框顶边），分隔线
			// 因此不依赖构建次序，延迟重建后仍在正确位置。
			s.BorderWidth(0, 1, 1, 1),
			s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.Surface),
			s.Overflow(s.Clip),
		) // antd 手风琴外框圆角 8
		accordionPush(acc)
		// defer 弹栈：子项构建闭包 panic 时手风琴栈不残留（与 Form 的 formLayouts 同一契约）。
		defer accordionPop()
		root.Children(func() {
			fn()
			// 根容器不再单独画顶边后，圆角外框的四个弧线仍须描边：最后叠一层
			// 不拦截输入的 1px 圆角描边（直边与分区顶边 / 根左右底边重合，只
			// 补回被裁掉的圆角弧线）。它不参与构建序号，延迟项重建后仍生效。
			// 绝对定位以根 padding box 为基准（左右底有 1px 边框、顶部没有）：
			// 左 / 右 / 底各外移 1px 才与根外框 border box 重合。
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(-internal.LineWidth), s.Top(0),
				s.Right(-internal.LineWidth), s.Bottom(-internal.LineWidth),
				s.Radius(radius),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).PassThrough(true)
		})
	})
	return wrap
}

// AccordionItem 手风琴的一项（须在 Accordion 的闭包内调用，包括其内部的
// ui.Show / ui.Dynamic 延迟构建子树）。展开状态的约定与选项同 Collapsible
// （CollapsibleOpen / CollapsibleDefaultOpen），默认由控件自己保存：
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
	acc := accordionFor(t)
	if acc == nil {
		// 不在 Accordion 内：退化为单个折叠块。
		return Collapsible(title, fn, opts...)
	}
	open := cfg.open
	if open == nil {
		// 非受控：每项各有独立信号（各开各的）。
		open = ui.NewSignal(cfg.defaultOpen)
	}
	item := acc.Item(open)
	collapsibleHead(t, item, open, title)
	// 每项头部的 1px 顶边：首项即外框顶边，其余为项间分隔线；不依赖构建序号，
	// 延迟重建不会重复 / 错位。颜色与高度沿用外框描边（原分隔线的 1px 位置与
	// 高度不变，sum= 原有几何保持一致）。
	item.Trigger.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	collapsiblePanel(t, item, fn)
	return item.Trigger
}
