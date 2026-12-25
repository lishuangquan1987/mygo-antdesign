package ant

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// SidebarOption 定制 Sidebar。
type SidebarOption func(*sidebarConfig)

type sidebarConfig struct {
	width float32 // 主题单位数
}

// SidebarWidth 侧栏宽度（主题单位数，默认 48；随密度缩放）。
func SidebarWidth(units float32) SidebarOption {
	return func(c *sidebarConfig) { c.width = units }
}

// sidebarSel 栈：Sidebar 构建期间记录当前 selected 信号，SidebarItem 据此
// 实现 antd 选中态（选中项由 s.When 跟随信号，无需每帧重建）。MyGo 的
// Sidebar 未选中焦点时用灰色底（AppKit 惯例），与 antd Menu 的 item-selected
// （主色浅底 + 主色文字）不符，这里在包装层覆盖。
var sidebarSel struct {
	mu       sync.Mutex
	selected []*ui.Signal[string]
}

func sidebarSelPush(selected *ui.Signal[string]) {
	sidebarSel.mu.Lock()
	sidebarSel.selected = append(sidebarSel.selected, selected)
	sidebarSel.mu.Unlock()
}

func sidebarSelPop() {
	sidebarSel.mu.Lock()
	sidebarSel.selected = sidebarSel.selected[:len(sidebarSel.selected)-1]
	sidebarSel.mu.Unlock()
}

// Sidebar 侧栏导航（antd Menu inline / Layout.Sider）：分区 + 条目 + 选中态，
// 条目 40px 高、圆角 8、内边距 16，选中项 colorPrimaryBg 浅底 + 主色文字，
// 悬停 colorBgTextHover；分区标题 14px、45% 文字色；右缘 1px colorSplit：
//
//	chosen := ui.NewSignal("inbox")
//	ant.Sidebar(chosen, func() {
//	    ant.SidebarSection("收件箱", func() {
//	        ant.SidebarItem("inbox", "收件箱")
//	        ant.SidebarItem("sent", "已发送")
//	    })
//	})
//
// 选中信号与分区缩进深度会跨 ant.Sub 以及 ui.Show / ui.Dynamic 延迟构建的
// 子树继承。直接用 ui.Themed 换主题（不经 ant.Sub）会切断这份主题作用域：
// 同步子项仍由内部栈兜底，但之后延迟重建的条目会读不到侧栏上下文。需要
// 局部主题时请用 ant.Sub。
func Sidebar(selected *ui.Signal[string], fn func(), opts ...SidebarOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarConfig{width: 48}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	sidebarSelPush(selected)
	defer sidebarSelPop()
	sidebarDepthPushState(sidebarIndent{})
	defer sidebarDepthPop()
	// 侧栏选中信号与嵌套深度随局部主题作用域传下去：ui.Show / ui.Dynamic
	// 延迟构建的 SidebarItem / SidebarSection 仍能找回所在侧栏。
	scope := childScopeTheme(t, func(sc *buildScope) {
		sc.side = &sidebarScope{selected: selected}
	})
	col := scopeThemed(scope).Style(
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Width(t.Space(cfg.width)),
		s.Padding(t.Space(1), 0, t.Space(1), 0),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(internal.SplitColor(t)),
		s.Background(s.Transparent),
	).Role(ui.RoleMenu).FocusGroup(ui.Vertical)
	col.Children(fn)
	return col
}

// sidebarIndent 描述条目缩进：nest 是可折叠 SubMenu 层数（antd inline menu
// 每层缩进 24px，顶层 16px → 40/64/…）；group 为真表示位于不可折叠 ItemGroup
// 内（antd item-group-list 固定 padding-inline: 28px 16px）。
type sidebarIndent struct {
	nest  int
	group bool
}

// sidebarScope 是通过局部主题作用域继承的侧栏上下文：当前侧栏的选中信号与
// 条目所在的分区缩进状态。
type sidebarScope struct {
	selected *ui.Signal[string]
	indent   sidebarIndent
}

// sidebarDepth 栈：SidebarSection 构建期间记录缩进状态，条目据此缩进。它是同步构建期间的
// 后备路径；ui.Show / ui.Dynamic 延迟重建走 buildScope 的 side。
var sidebarDepth struct {
	mu     sync.Mutex
	levels []sidebarIndent
}

func sidebarDepthPushState(st sidebarIndent) {
	sidebarDepth.mu.Lock()
	sidebarDepth.levels = append(sidebarDepth.levels, st)
	sidebarDepth.mu.Unlock()
}

func sidebarDepthPop() {
	sidebarDepth.mu.Lock()
	sidebarDepth.levels = sidebarDepth.levels[:len(sidebarDepth.levels)-1]
	sidebarDepth.mu.Unlock()
}

func sidebarDepthCurrentState() sidebarIndent {
	sidebarDepth.mu.Lock()
	defer sidebarDepth.mu.Unlock()
	if n := len(sidebarDepth.levels); n > 0 {
		return sidebarDepth.levels[n-1]
	}
	return sidebarIndent{}
}

// sidebarDepthCurrent 保留原有 int 形态（nest 层数），供既有测试与调用方使用。
func sidebarDepthCurrent() int {
	return sidebarDepthCurrentState().nest
}

// SidebarItemOption 定制 SidebarItem。
type SidebarItemOption func(*sidebarItemConfig)

type sidebarItemConfig struct{ icon *ui.SVG }

// SidebarIcon 条目左侧图标（14px，与文字间隔 10px）：name 为包内图标常量
// （Home / Setting / IconCalendar …，与 TabItem.Icon / StepItem.Icon 同一约定）。
func SidebarIcon(name string) SidebarItemOption {
	return func(c *sidebarItemConfig) {
		svg, _ := parseSVG(name)
		c.icon = svg
	}
}

// SidebarSVGIcon 用自定义 SVG 作条目图标（接收 *ui.SVG）；内置图标请用
// SidebarIcon。
func SidebarSVGIcon(svg *ui.SVG) SidebarItemOption {
	return func(c *sidebarItemConfig) { c.icon = svg }
}

// SidebarItem 侧栏条目，图标经 SidebarIcon 设置（对齐原生 SidebarItem 的
// 可选图标）。选中态对齐 antd Menu：colorPrimaryBg 浅底 + 主色文字；
// 悬停 colorBgTextHover。id 是写回 Sidebar 的选中值，留空时用 label（与
// AnchorItem.ID / TransferItem.Key / TreeNode.Key 同一约定）：
//
//	ant.SidebarItem("inbox", "收件箱")
//	ant.SidebarItem("", "已发送") // 等价于 id = "已发送"
func SidebarItem(id, label string, opts ...SidebarItemOption) ui.Element {
	if id == "" {
		id = label
	}
	cfg := &sidebarItemConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return sidebarItem(id, label, cfg.icon)
}

// sidebarItem 自绘 antd Menu 条目：40px 高、左右各 4px 外边距、圆角 8、内边距 16；
// 不可折叠 ItemGroup 内为 antd 的 28px/16px；可折叠 SubMenu 内按层级每层 +24px
// （40/64/…，右 16）。点击写回 selected 信号；选中态由 s.When 跟随信号。
func sidebarItem(id, label string, svg *ui.SVG) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	sel := sidebarSelPtr()
	indent := sidebarDepthCurrentState()
	if sc := buildScopeOf(t); sc != nil && sc.side != nil {
		// 优先读随主题继承的侧栏上下文（延迟重建的条目也成立）。
		sel = sc.side.selected
		indent = sc.side.indent
	}
	padStart, padEnd := t.Space(4), t.Space(4)
	switch {
	case indent.group:
		// antd `.ant-menu-item-group-list .ant-menu-item`：
		// padding-inline: 2em 16px（2em = 28px）。
		padStart, padEnd = internal.Rem(t, 2), t.Space(4)
	case indent.nest > 0:
		// antd inline SubMenu：顶层 16px + 每层 inlineIndent 24px。
		padStart = t.Space(4 + float32(indent.nest)*6)
	}
	chosen := func() bool {
		return sel != nil && sel.Get() == id
	}
	// 不用 FillWidth：它按父容器全宽解析、Margin 约束不住，选中 / 悬停底色会
	// 越过右缘 4px 盖住分割线；Sidebar 的条目都在 Column 里，交叉轴默认拉伸，
	// 宽度自然是「列宽 − 左右外边距」（antd 条目 width: calc(100% - 8px)）。
	el := ui.ButtonBase().Style(
		s.Height(internal.ControlHeight(t, Large)),
		s.Margin(0, t.Space(1)),
		s.Padding(0, padEnd, 0, padStart),
		s.Radius(internal.ControlRadius(t, Large)),
		s.Gap(internal.Rem(t, 0.71)),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.TextColor(s.Palette.Text),
		// antd 6.7.2 menu item / submenu-title：border-color、background-color、
		// 文字/图标 color 都是 300ms CSS ease（未写 timing-function）。
		ui.Animate(&ui.Transition{Animation: menuColorMotion, Colors: true}),
		s.Hover(s.Background(internal.FillSecondary(t))),
		// 选中项：主色浅底 + 主色文字；悬停时保持选中底色（v1: chosen 优先）。
		s.When(chosen, s.Of(
			s.Background(SelectionBg(t)),
			s.TextColor(s.Palette.Accent),
			s.Hover(s.Background(SelectionBg(t)), s.TextColor(s.Palette.Accent)),
		)),
	).Label(label).Role(ui.RoleMenuItem).AccessSelected(chosen)
	el.Children(func() {
		if svg != nil {
			ui.Icon(svg).Style(s.Width(t.FontSize), s.Height(t.FontSize))
		}
		ui.Text(label).Style(s.FontSize(t.FontSize), s.SingleLine(true))
	})
	el.OnClick(func() {
		if sel != nil && sel.Peek() != id {
			sel.Set(id)
		}
	})
	return el
}

// sidebarSelPtr 返回当前构建中侧栏的 selected 信号。
func sidebarSelPtr() *ui.Signal[string] {
	sidebarSel.mu.Lock()
	defer sidebarSel.mu.Unlock()
	if n := len(sidebarSel.selected); n > 0 {
		return sidebarSel.selected[n-1]
	}
	return nil
}

// SidebarSectionOption 定制 SidebarSection：默认是不可折叠的分组标题，用
// 选项把它变成可折叠分区（antd SubMenu）。
type SidebarSectionOption func(*sidebarSectionConfig)

type sidebarSectionConfig struct {
	// open 非 nil：可折叠分区，展开状态由调用方的信号持有（受控）。
	open *ui.Signal[bool]
	// collapsible：可折叠分区，展开状态由控件内 ui.NewSignal 保存（初始收起）。
	collapsible bool
}

// SidebarSectionOpen 可折叠分区，展开状态由调用方持有（受控，*ui.Signal[bool]）：
// 程序修改信号即可展开 / 收起。
func SidebarSectionOpen(open *ui.Signal[bool]) SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.open = open }
}

// SidebarSectionCollapsible 可折叠分区，展开状态由控件内 ui.NewSignal 保存
// （初始收起），调用方无需为它声明状态。
func SidebarSectionCollapsible() SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.collapsible = true }
}

// SidebarSection 侧栏分区（antd Menu.ItemGroup）：默认是不可折叠的分组标题，
// 14px、45% 文字色、始终展开。可折叠分区（antd SubMenu 标题）用
// SidebarSectionCollapsible（状态由控件保存）或 SidebarSectionOpen（受控信号）
// 开启：标题取 colorText、点击折叠。内边距 8px 16px：
//
//	ant.SidebarSection("邮件", func() {
//	    ant.SidebarItem("inbox", "收件箱")
//	})
//	ant.SidebarSection("导航", func() { ... }, ant.SidebarSectionCollapsible())
//	ant.SidebarSection("导航", func() { ... }, ant.SidebarSectionOpen(navOpen))
func SidebarSection(title string, fn func(), opts ...SidebarSectionOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarSectionConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	baseIndent, baseSel := sidebarDepthCurrentState(), sidebarSelPtr()
	// 可折叠分区是 antd SubMenu：子项每层 +24px（40/64/…）；不可折叠分区是
	// antd ItemGroup：子项固定 28px 起、右 16。两者不能共用同一 depth。
	childIndent := sidebarIndent{group: true}
	if cfg.open != nil || cfg.collapsible {
		childIndent = sidebarIndent{nest: baseIndent.nest + 1}
	}
	scope := childScopeTheme(t, func(sc *buildScope) {
		if sc.side != nil {
			baseIndent, baseSel = sc.side.indent, sc.side.selected
			if cfg.open != nil || cfg.collapsible {
				childIndent = sidebarIndent{nest: baseIndent.nest + 1}
			}
		}
		sc.side = &sidebarScope{selected: baseSel, indent: childIndent}
	})
	col := scopeThemed(scope).Style(s.Width(s.Fill), s.Background(s.Transparent)).Role(ui.RoleGroup)
	col.Children(func() {
		open := cfg.open
		if open == nil && cfg.collapsible {
			// 非受控的可折叠分区：展开状态存在组件内创建的信号里。
			open = ui.NewSignal(false)
		}
		if open == nil {
			head := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(4)), s.Align(s.Center))
			head.Children(func() {
				ui.Text(title).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.SingleLine(true))
			})
			sidebarDepthPushState(childIndent)
			defer sidebarDepthPop()
			fn()
			return
		}
		isOpen := func() bool { return open.Get() }
		// antd SubMenu arrow 的伪元素 transform 是 300ms motionEaseInOut，
		// 两条笔画从 ∨ 合拢成横线再张成 ∧（视觉等价于 ScaleY 1→-1），不是
		// 平面旋转。保留现有 Up/Down 终态像素；切换时把 ScaleY 跳到当前
		// 朝向的镜像（-当前值）再回到1，展开/收起沿同一条纵向曲线翻转。
		arrowFlip := ui.NewAnimated(1, internal.MotionSlow())
		lastOpen := open.Peek()
		ui.Watch(open.Get, func(on, _ bool) {
			if on == lastOpen {
				return
			}
			arrowFlip.Jump(-arrowFlip.Peek())
			lastOpen = on
			arrowFlip.Set(1)
		})
		head := ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.Height(internal.ControlHeight(t, Large)),
			s.Margin(0, t.Space(1)),
			s.Padding(0, t.Space(4)),
			s.Radius(internal.ControlRadius(t, Large)),
			s.Justify(s.SpaceBetween),
			// antd SubMenu 标题与 Menu item 同用 300ms CSS ease 颜色过渡。
			ui.Animate(&ui.Transition{Animation: menuColorMotion, Colors: true}),
			s.Hover(s.Background(internal.FillSecondary(t))),
		).Label(title).Role(ui.RoleMenuItem).Expanded(isOpen)
		head.Children(func() {
			// 可折叠分区标题（antd SubMenu 标题）取 colorText；仅不可折叠分组才是灰色。
			ui.Text(title).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
			// 箭头随展开信号切换：收起 ▾、展开 ▴；切换过程由 arrowFlip 翻转。
			ui.Box().Style(
				s.Width(t.Space(3)), s.Height(t.Space(3)),
				s.ScaleY(func() float32 { return arrowFlip.Get() }),
			).Children(func() {
				ui.Show(isOpen,
					func() { Icon(Up, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) },
					func() { Icon(Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) },
				)
			})
		})
		head.OnClick(func() {
			open.Set(!open.Peek())
		})
		// 子项在构建期一次性建好（嵌套分区的缩进依赖构建期深度栈），收起后
		// 保留挂载以维持子项状态。antd inline SubMenu 的展开区由
		// motion-collapse 同时过渡 height 与 opacity（200ms motionEaseInOut），
		// 不是直接 hidden：外层 Height 用显式 ui.Animated 驱动（首帧可 Auto，
		// 不会误把初始展开当入场），Opacity 走 MyGo Transition；高度目标来自
		// 不受外层裁切影响的内层自然高度。收起过渡结束或 ReduceMotion 时再
		// 把外层 Hidden，使其退出文本/无障碍树且不接收输入。
		// 延迟重建的子树另由本 Section 派生的局部主题作用域携带深度。
		sidebarDepthPushState(childIndent)
		defer sidebarDepthPop()
		bodyShown := ui.NewSignal(open.Peek())
		// ready 之前的首帧让内容按 Auto 自然排版：受控初始展开的分区应与
		// antd 首屏一样直接全高，而不是从0过渡到测量值。Post 一帧后首次
		// 测得的值直接 Jump（不播过渡），后续用户开合才由 Set 动画。
		ready := ui.NewSignal(false)
		motion := internal.MotionMid()
		var hideTimer func()
		ui.Watch(open.Get, func(on, _ bool) {
			if on {
				if hideTimer != nil {
					hideTimer()
					hideTimer = nil
				}
				bodyShown.Set(true)
				return
			}
			if !bodyShown.Peek() {
				return
			}
			if hideTimer != nil {
				hideTimer()
				hideTimer = nil
			}
			delay := motion.Duration
			if c.Preferences().ReduceMotion {
				delay = 0
			}
			hideTimer = c.After(delay, func() {
				hideTimer = nil
				if !open.Peek() {
					bodyShown.Set(false)
				}
			})
		})
		ui.OnCleanup(func() {
			if hideTimer != nil {
				hideTimer()
				hideTimer = nil
			}
		})
		var inner ui.Element
		height := ui.NewAnimated(0, motion)
		body := ui.Column()
		body.Children(func() {
			inner = ui.Column().Style(s.Width(s.Fill))
			inner.Children(fn)
		})
		primed := false
		wasOpen := open.Peek()
		ui.Watch(func() float32 {
			if !ready.Get() || !open.Get() {
				return 0
			}
			return inner.Size().Get().Height
		}, func(next, _ float32) {
			if !ready.Peek() {
				return
			}
			if !primed {
				height.Jump(next)
				primed = true
				wasOpen = open.Peek()
				return
			}
			if wasOpen && open.Get() && height.Settled() {
				// 父级已经展开且动画停稳时，子内容重排（如嵌套 SubMenu 展开）
				// 改的是 CSS auto 高度，应即时跟随，不再让父级重跑一轮200ms。
				height.Jump(next)
			} else {
				height.Set(next)
			}
			wasOpen = open.Peek()
		})
		body.Style(
			s.Width(s.Fill),
			s.Overflow(s.Clip),
			ui.Animate(&ui.Transition{Animation: motion, Opacity: true}),
			s.Height(func() s.Length {
				if !ready.Get() {
					return s.Auto
				}
				return s.Px(height.Get())
			}),
			s.Opacity(func() float32 {
				if open.Get() {
					return 1
				}
				return 0
			}),
		)
		body.Hidden(func() bool { return !bodyShown.Get() })
		c.Post(func() {
			if !open.Peek() {
				// 初始收起：把0当作已经量好的起点，否则首次展开会被当成
				// “首个测量值”而 Jump。此后 open 信号驱动的每次 Set 都动画。
				primed = true
				height.Jump(0)
			}
			ready.Set(true)
		})
	})
	return col
}
