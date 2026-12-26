package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// tabsLineColorMotion 对齐 antd 6.7.2 tabs/style/index.js:544-546：
// 线型 `.ant-tabs-tab-btn` 的 transition: all 300ms（未写 timing-function
// → CSS 默认 ease）。该基础规则同样作用于 vertical 的 `.ant-tabs-tab-btn`
// （左侧/右侧只覆盖 padding 等布局）；本地 tabsLineTab 与 tabsVertical 的
// 颜色/底色/边框 Colors 过渡用它。卡片页签另有 line799 显式 motionEaseInOut
// （tabsCardTab 的 MotionSlow），不混用。
var tabsLineColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// TabsOption 定制 Tabs。
type TabsOption func(*tabsConfig)

type tabsConfig struct {
	onChange func(index int)
	card     bool
	centered bool
	vertical bool
	wrap     bool
	size     internal.SizeKind
}

// TabsOnChange 页签切换回调（antd Tabs onChange）。
func TabsOnChange(fn func(index int)) TabsOption {
	return func(c *tabsConfig) { c.onChange = fn }
}

// TabsCard 卡片式页签（antd Tabs type="card"）：页签带描边与浅底，
// 选中项白底并盖住下边线。与 TabsVertical 同传时卡片样式优先（竖向被忽略）。
func TabsCard() TabsOption { return func(c *tabsConfig) { c.card = true } }

// TabsCentered 页签居中排列（antd centered）。竖向页签（TabsVertical）下被忽略。
func TabsCentered() TabsOption { return func(c *tabsConfig) { c.centered = true } }

// TabsVertical 左侧竖向页签（antd tabPosition="left"）：导航在左、页签纵向排列。
// 与 TabsCard 同传时 TabsCard 优先（竖向被忽略）。
func TabsVertical() TabsOption { return func(c *tabsConfig) { c.vertical = true } }

// TabsWrap 页签一行放不下时自动换行（窄屏或页签较多时避免被右缘裁切）。
// 竖向页签（TabsVertical）下被忽略。
func TabsWrap() TabsOption { return func(c *tabsConfig) { c.wrap = true } }

// TabsSize 页签尺寸档（antd size）：小档矮一点、大档高一点且字号 16。
func TabsSize(s SizeKind) TabsOption { return func(c *tabsConfig) { c.size = s } }

// TabItem 页签项（antd items）：Label 必填，Icon 为包内图标常量（文字前），
// Disabled 为禁用项。
type TabItem struct {
	Label    string
	Icon     string
	Disabled bool
}

// Tab 纯文字页签的便捷构造（等价 TabItem{Label: label}）。
func Tab(label string) TabItem { return TabItem{Label: label} }

// Tabs 页签（antd Tabs）。selected 为选中下标的信号（*ui.Signal[int]，
// 由调用方 ui.NewSignal 创建并持有），TabsOnChange 报告切换。与原生
// ui.Tabs（v1 为 &sel 指针 + 变参标签，v2 收选中信号）的映射：变参标签收敛
// 为 []TabItem（ant.Tab("…")），选中状态改为信号。只渲染导航条，不渲染内容
// 面板——请按 selected 自行切换内容（例如在 ui.Dynamic / ui.Show 中读 selected.Get()）：
//
//	tab := ui.NewSignal(0)
//	ant.Tabs(tab, []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), {Label: "日历", Icon: ant.IconCalendar}})
//	ui.Dynamic(func() {
//	    switch tab.Get() {
//	    case 0: ...
//	    }
//	})
//
// 样式对齐 antd 6.7.2：页签内边距 12px 0（小 8 / 大 16）、间距 32px、选中项主色 +
// 2px 下划线、悬停 colorPrimaryHover、按下 colorPrimaryActive，导航底线为
// colorBorderSecondary。
func Tabs(selected *ui.Signal[int], items []TabItem, opts ...TabsOption) ui.Element {
	cfg := &tabsConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return tabsBuild(selected, items, cfg)
}

// tabsBuild 实现 Tabs（antd 6.7.2 components/tabs/style）：横向线型 / 卡片型与左侧
// 竖向三种导航；内容面板由调用方按 selected 的信号值自行渲染。
func tabsBuild(selected *ui.Signal[int], items []TabItem, cfg *tabsConfig) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 选中项越界时收敛到 [0, len(items)-1]（对齐 Pagination 的处理）。
	ui.Watch(selected.Get, func(cur, _ int) {
		if len(items) == 0 {
			return
		}
		want := cur
		if want < 0 {
			want = 0
		}
		if want >= len(items) {
			want = len(items) - 1
		}
		if want != cur {
			selected.Set(want)
		}
	})
	size := cfg.size
	font := internal.ControlFont(t, size)
	if cfg.vertical && !cfg.card {
		return tabsVertical(selected, items, cfg, font)
	}

	// 导航：底部 1px colorBorderSecondary；线型页签间距 32，卡片型间距 2（cardGutter）。
	navAttrs := []s.Attr{
		s.Width(s.Fill),
		s.Align(s.End),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(internal.BorderSecondary(t)),
	}
	if cfg.card {
		if cfg.wrap {
			navAttrs = append(navAttrs, s.Wrap(true), s.GapX(t.Space(0.5)), s.GapY(t.Space(0.5)))
		} else {
			navAttrs = append(navAttrs, s.Gap(t.Space(0.5)))
		}
	} else {
		if cfg.wrap {
			navAttrs = append(navAttrs, s.Wrap(true), s.GapX(t.Space(8)), s.GapY(t.Space(2)))
		} else {
			navAttrs = append(navAttrs, s.Gap(t.Space(8)))
		}
	}
	if cfg.centered {
		navAttrs = append(navAttrs, s.Justify(s.Center))
	}
	// 线型非换行页签（含居中）使用全局墨条（antd 6：left / width 300ms ease 过渡）；
	// 换行 / 卡片 / 竖向保持逐页签指示（布局跨行时无法以线性 x 表达）。
	// 居中模式的偏移不读尚未刷新的 nav 宽度，而是用本帧 tab / nav 的 Bounds 左缘
	// 求差（见 Effect），这样既保留滑动动画又不会在首帧把墨条画到导航最左。
	slideInk := !cfg.card && !cfg.wrap
	if slideInk {
		navAttrs = append(navAttrs, s.Position(s.Relative))
	}
	// FocusGroup：整组页签只占一个 Tab 停靠点（进入组时落在 Checked 的当前页签），
	// 方向键 / Home / End 由各页签的 OnKey（tabsKeyNav）选中并移动焦点；Tab 继续
	// 前进时由引擎跳过组内其它页签——对应 antd Tabs 的 roving tabindex。
	// 只给水平方向：其它方向键（如横向页签的 Up/Down）由 tabsKeyNav 拒绝后不应
	// 被 FocusGroup 拿去只移焦点不改选中（否则出现「焦点高亮 ≠ 选中」）。
	nav := ui.Row().Style(navAttrs...).Role(ui.RoleTabList).FocusGroup(ui.Horizontal)
	nav.Children(func() {
		tabs := make([]ui.Element, len(items))
		for i, it := range items {
			var tab ui.Element
			if cfg.card {
				tab = tabsCardTab(it, i, selected, size, font)
			} else {
				tab = tabsLineTab(it, i, selected, size, font, !slideInk)
			}
			tabs[i] = tab
			// 点击 / 方向键切换：禁用项不响应；信号变化后由 s.When / ui.Show 更新外观。
			tab.OnClick(func() { tabsSelect(selected, items, cfg, i) })
			tab.OnKey(tabsKeyNav(selected, items, cfg, i, tabs))
		}
		if slideInk {
			anim := ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}
			inkX := ui.NewAnimated(0, anim)
			inkW := ui.NewAnimated(0, anim)
			gap := t.Space(8)
			ink := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			).PassThrough(true)
			ink.Draw(func(p *ui.Painter, r ui.Rect) {
				w := inkW.Peek()
				if w <= 0 {
					return
				}
				h := t.Space(0.5)
				p.Fill(ui.Rect{X: r.X + inkX.Peek(), Y: r.Y + r.H - h + 1, W: w, H: h}, s.Palette.Accent, 0)
			})
			inited := false
			ui.Effect(func() {
				if len(tabs) == 0 {
					return
				}
				widths := make([]float32, len(tabs))
				total := float32(0)
				for i := range tabs {
					widths[i] = tabs[i].Size().Get().Width
					total += widths[i]
				}
				if total <= 0 {
					return
				}
				idx := selected.Get()
				if idx < 0 {
					idx = 0
				}
				if idx >= len(tabs) {
					idx = len(tabs) - 1
				}
				var x, w float32
				if cfg.centered {
					// 读一次 nav 宽度订阅 resize（窗口变宽/变窄时重新对齐居中墨条）；
					// 位置用本帧实际布局：tab 左缘 - nav 左缘（两者都是窗口坐标）。
					_ = nav.Size().Get().Width
					nb, tb := nav.Bounds(), tabs[idx].Bounds()
					if nb.W <= 0 || tb.W <= 0 {
						// 第一帧布局尚未完成（Size 已订阅，布局后 Effect 会再跑）。
						return
					}
					x, w = tb.X-nb.X, tb.W
				} else {
					for i := 0; i < idx; i++ {
						x += widths[i] + gap
					}
					w = widths[idx]
				}
				if !inited {
					inited = true
					inkX.Jump(x)
					inkW.Jump(w)
				} else {
					inkX.Set(x)
					inkW.Set(w)
				}
			})
			ui.Effect(func() {
				inkX.Get()
				inkW.Get()
				ink.Repaint()
			})
		}
	})
	return nav
}

// tabsSelect 是鼠标点击与键盘导航共用的切换入口：禁用项与当前项都不重复变更。
func tabsSelect(selected *ui.Signal[int], items []TabItem, cfg *tabsConfig, i int) {
	if i < 0 || i >= len(items) || items[i].Disabled || selected.Peek() == i {
		return
	}
	selected.Set(i)
	if cfg.onChange != nil {
		cfg.onChange(i)
	}
}

// tabsKeyNav 返回页签的方向键处理：antd Tabs 用 Left/Right（竖向用
// Up/Down）+ Home/End 在可用页签间移动焦点并切换，禁用项跳过，循环绕回。
// tabs 是本次构建的页签元素（回调在按键时才运行，此时切片已填满）。
func tabsKeyNav(selected *ui.Signal[int], items []TabItem, cfg *tabsConfig, i int, tabs []ui.Element) func(ui.KeyEvent) bool {
	return func(k ui.KeyEvent) bool {
		if k.Mods != 0 || len(items) == 0 {
			return false
		}
		n := len(items)
		dir := 0
		target := i
		horizontal := !cfg.vertical || cfg.card
		switch k.Key {
		case ui.KeyRight:
			if !horizontal {
				return false
			}
			dir = 1
		case ui.KeyLeft:
			if !horizontal {
				return false
			}
			dir = -1
		case ui.KeyDown:
			if horizontal {
				return false
			}
			dir = 1
		case ui.KeyUp:
			if horizontal {
				return false
			}
			dir = -1
		case ui.KeyHome, ui.KeyEnd:
		default:
			return false
		}
		switch k.Key {
		case ui.KeyHome:
			for j := 0; j < n; j++ {
				if !items[j].Disabled {
					target = j
					break
				}
			}
		case ui.KeyEnd:
			for j := n - 1; j >= 0; j-- {
				if !items[j].Disabled {
					target = j
					break
				}
			}
		default:
			for step := 1; step <= n; step++ {
				j := ((i+dir*step)%n + n) % n
				if !items[j].Disabled {
					target = j
					break
				}
			}
		}
		if target < 0 || target >= n || items[target].Disabled {
			return false
		}
		if target < len(tabs) {
			tabs[target].Focus()
		}
		tabsSelect(selected, items, cfg, target)
		return true
	}
}

// tabsLineTab 线型页签：内边距 12px 0（小 8 / 大 16），选中项主色 + 2px 下划线，
// 悬停 colorPrimaryHover、按下 colorPrimaryActive、禁用 colorTextDisabled。
// 文字色设在页签元素上（文本色由后代继承），图标与文字共用同一套状态与选中色。
func tabsLineTab(it TabItem, index int, selected *ui.Signal[int], size internal.SizeKind, font float32, inlineInk bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	padY := t.Space(3)
	switch size {
	case internal.SizeSmall:
		padY = t.Space(2)
	case internal.SizeLarge:
		padY = t.Space(4)
	}
	active := func() bool { return selected.Get() == index }
	attrs := []s.Attr{
		s.Padding(padY, 0, 0, 0),
		s.TextColor(t.Text),
		// antd 线型 Tabs 的 .ant-tabs-tab-btn：颜色/底色/边框 300ms 默认 CSS ease。
		ui.Animate(&ui.Transition{Animation: tabsLineColorMotion, Colors: true}),
	}
	if it.Disabled {
		// 禁用项：colorTextDisabled，不响应悬停 / 按下，也不显示选中主色
		// （对齐 v1 tabColor：disabled 优先于 active）。
		attrs = append(attrs, s.TextColor(internal.TextDisabled(t)))
	} else {
		attrs = append(attrs,
			s.Hover(s.TextColor(HoverColor(t, t.Accent))),
			s.Pressed(s.TextColor(ActiveColor(t, t.Accent))),
			// 选中项：主色文字；悬停 / 按下仍保持主色（与 v1 的 active 优先一致）。
			s.When(active, s.Of(
				s.TextColor(s.Palette.Accent),
				s.Hover(s.TextColor(s.Palette.Accent)),
				s.Pressed(s.TextColor(s.Palette.Accent)),
			)),
		)
	}
	tab := ui.ButtonBase().Style(attrs...).Disabled(it.Disabled).DimDisabled(false).
		Role(ui.RoleTab).Checked(active).AccessSelected(active).
		// antd 的 line Tabs focus 规则（tabs/style/index.js:595）落在
		// `.ant-tabs-tab-btn` 内容 div；rc-tabs TabNode 里它只包 icon/label，
		// 不含外层 tab 的 padding（horizontalItemPadding 上下各12）。本地
		// ButtonBase 把顶部 padding 算进盒子，默认整盒环会多包12px高并压到
		// 墨条；关闭自动环，DrawOver 改围 padY 以下的内容区（同 offset1/3px）。
		FocusRing(false)
	tab.Children(func() {
		col := ui.Column()
		col.Children(func() {
			tabsLabel(it, font)
			// 换行模式下的逐页签墨条（全局墨条模式由 tabsBuild 统一绘制）。
			if inlineInk {
				ui.Box().Style(
					s.Height(t.Space(0.5)),
					s.Position(s.Absolute),
					s.Bottom(s.Offset(-1)),
					s.Left(0),
					s.Right(0),
					// antd Tabs ink-bar 的 width/left/right 及 tab-btn 的
					// transition all 300ms 都是 CSS 默认 ease；换行时逐页签
					// 墨条不能线性滑动（跨行），用同色 300ms 交叉淡出保持
					// 切换连续性，避免旧下划线消失、新下划线硬切。
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
					s.Background(s.Transparent),
					s.When(active, s.Background(s.Palette.Accent)),
				).PassThrough(true)
			}
		})
	})
	tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if tab.FocusVisible() {
			p.FocusRing(ui.Rect{X: r.X, Y: r.Y + padY, W: r.W, H: r.H - padY}, 0)
		}
	})
	return tab
}

// tabsCardTab 卡片型页签：高 40（小 32 / 大 48）、圆角 8、描边 colorBorderSecondary、
// 底色 colorFillAlter；选中项容器底色 + 主色文字，并以高度补 1px 压住导航底线。
func tabsCardTab(it TabItem, index int, selected *ui.Signal[int], size internal.SizeKind, font float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	h := internal.ControlHeight(t, internal.SizeLarge) // controlHeightLG 40
	padX := t.Space(4)
	switch size {
	case internal.SizeSmall:
		h = internal.ControlHeight(t, internal.SizeMiddle)
		padX = t.Space(2)
	case internal.SizeLarge:
		h = t.Space(12)
	}
	active := func() bool { return selected.Get() == index }
	r := internal.ControlRadius(t, internal.SizeLarge)
	attrs := []s.Attr{
		s.Height(h),
		s.Padding(0, padX),
		ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Colors: true}),
		s.BorderWidth(1, 1, 0, 1),
		s.BorderColor(internal.BorderSecondary(t)),
		s.Radius(r, r, 0, 0),
		s.Background(internal.FillAlter(t)),
		s.TextColor(t.Text),
	}
	if it.Disabled {
		attrs = append(attrs, s.TextColor(internal.TextDisabled(t)))
	} else {
		attrs = append(attrs,
			s.Hover(s.TextColor(HoverColor(t, t.Accent))),
			s.Pressed(s.TextColor(ActiveColor(t, t.Accent))),
			s.When(active, s.Of(
				s.Background(s.Palette.Surface),
				s.TextColor(s.Palette.Accent),
				s.Hover(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Accent)),
				s.Pressed(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Accent)),
			)),
		)
	}
	tab := ui.ButtonBase().Style(attrs...).Disabled(it.Disabled).DimDisabled(false).
		Role(ui.RoleTab).Checked(active).AccessSelected(active).
		// antd tabs/style/index.js:29（genCardStyle）：卡片页签的键盘焦点用
		// genFocusOutline(token, -3)，3px colorPrimaryBorder 环沿边框内缩
		// （不是普通线型页签 :595 的默认外扩）。MyGo 的负 offset 同 CSS
		// outline-offset：FocusRingOffset(-3) 保持页签圆角并把环画在内沿。
		FocusRingOffset(-3)
	tab.Children(func() {
		tabsLabel(it, font)
		// antd 选中卡片页签 border-bottom-color: colorBgContainer，且
		// border-color 走 motionDurationSlow easeInOut。这里用逐时存在的
		// 1px 容器色遮线 + 300ms opacity 过渡：旧项的线渐隐、新项渐显，
		// 等价于底部边框从 colorBorderSecondary 过渡到容器色（不再硬切
		// 并移出 DOM）。不能加高选中项，否则顶边会锯齿。
		ui.Box().Style(
			s.Height(t.Space(0.25)),
			s.Background(s.Palette.Surface),
			s.Position(s.Absolute),
			s.Bottom(s.Offset(-1)),
			s.Left(0),
			s.Right(0),
			ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Opacity: true}),
			s.Opacity(func() float32 {
				if active() {
					return 1
				}
				return 0
			}),
		).PassThrough(true)
	})
	return tab
}

// tabsVertical 左侧竖向页签（antd tabPosition="left"）：项内边距 8px 16px、居中文字、
// 项间距 16、右侧 2px 指示条；导航右侧 1px colorBorderSecondary。
func tabsVertical(selected *ui.Signal[int], items []TabItem, cfg *tabsConfig, font float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 导航宽度随最宽页签（最小 40 = controlHeight × 1.25）且不参与收缩（antd flex: none）；
	// 右侧 1px colorBorder（antd left 的 content-holder border-left，全高，需在
	// 调用方 Row 中纵向拉伸；AlignSelf(Stretch) 让 border 贯穿内容高度而不是只到
	// 最后一个页签底部）。项内边距 8px 24px（antd verticalItemPadding）。
	col := ui.Column().Style(
		s.NoShrink(true),
		s.AlignSelf(s.Stretch),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(t.Border),
		s.MinWidth(t.Space(10)),
	).Role(ui.RoleTabList).FocusGroup(ui.Vertical)
	col.Children(func() {
		tabs := make([]ui.Element, len(items))
		for i, it := range items {
			active := func() bool { return selected.Get() == i }
			attrs := []s.Attr{
				s.Width(s.Fill),
				s.Padding(t.Space(2), t.Space(6)),
				s.TextColor(t.Text),
				// antd tabs/style/index.js:544-546 的 tab-btn `transition: all
				// 300ms`（CSS 默认 ease）也作用在竖向页签，补 hover/pressed/
				// selected 的文字和悬停浅底颜色。
				ui.Animate(&ui.Transition{Animation: tabsLineColorMotion, Colors: true}),
			}
			if i > 0 {
				attrs = append(attrs, s.MarginTop(t.Space(4)))
			}
			if it.Disabled {
				attrs = append(attrs, s.TextColor(internal.TextDisabled(t)))
			} else {
				// 非选中项悬停出浅底（v1: Hovered() && !Disabled && !active → FillTertiary）；
				// 选中项保持透明底、主色文字，悬停 / 按下不改变。
				attrs = append(attrs,
					s.Hover(s.Background(internal.FillTertiary(t)), s.TextColor(HoverColor(t, t.Accent))),
					s.Pressed(s.TextColor(ActiveColor(t, t.Accent))),
					s.When(active, s.Of(
						s.TextColor(s.Palette.Accent),
						s.Hover(s.Background(s.Transparent), s.TextColor(s.Palette.Accent)),
						s.Pressed(s.Background(s.Transparent), s.TextColor(s.Palette.Accent)),
					)),
				)
			}
			tab := ui.ButtonBase().Style(attrs...).Disabled(it.Disabled).DimDisabled(false).
				Role(ui.RoleTab).Checked(active).AccessSelected(active).
				// antd vertical Tabs 的 focus（tabs/style/index.js:595）同样落在
				// `.ant-tabs-tab-btn` 的 icon/label 内容，不含外层 8×24 padding；
				// 本地 ButtonBase 是整列全宽，默认环会横跨整列，改由 DrawOver 围
				// tabsLabel 的实际尺寸（居中）画同一个 offset1/3px 主题环。
				FocusRing(false)
			tabs[i] = tab
			var label ui.Element
			tab.Children(func() {
				label = tabsLabel(it, font)
				// 右侧 2px 指示条（antd 竖向 ink-bar）。antd 的
				// height/top 过渡为 300ms；逐项常驻并用 300ms EaseCSS
				// 交叉淡出，避免换项时旧条消失、新条硬切（不跨行移动）。
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Right(0),
					s.Top(0),
					s.Bottom(0),
					s.Width(t.Space(0.5)),
					s.Background(s.Transparent),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
					s.When(active, s.Background(s.Palette.Accent)),
				).PassThrough(true)
			})
			tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if !tab.FocusVisible() {
					return
				}
				lr := label.Bounds()
				if lr.W <= 0 || lr.H <= 0 {
					return
				}
				p.FocusRing(lr, 0)
			})
			tab.OnClick(func() { tabsSelect(selected, items, cfg, i) })
			tab.OnKey(tabsKeyNav(selected, items, cfg, i, tabs))
		}
	})
	return col
}

// tabsLabel 渲染「图标 + 文字」：图标与文字间距 8px（antd tab-icon marginInlineEnd）。
// 文字色由外层页签元素设置并被后代继承（含 hover / pressed / 选中 / 禁用状态）。
// 返回 Row 供竖向 Tabs 用其实际 Size 画 antd .tab-btn 内容区焦点环。
func tabsLabel(it TabItem, font float32) ui.Element {
	c := ui.Current()
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Align(s.Center))
	row.Children(func() {
		if it.Icon != "" {
			Icon(it.Icon, IconSizeDIP(internal.FontText(ui.Untrack(c.Theme), 1.0)))
		}
		ui.Text(it.Label).Style(s.FontSize(font), s.SingleLine(true))
	})
	return row
}
