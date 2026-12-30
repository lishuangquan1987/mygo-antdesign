package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tabs（antd-mobile v5.43.0 Tabs 自建，docs/design/16 §6.3）。
//
// 视觉规格（tabs.less）：header 下 1px 描边；页签文字 17px、上下 8/10px、
// 左右 12px；选中主色 + 底部 2px 主色指示条（圆角同高）；禁用 50% 透明度；
// 内容区 padding 12px。可横滑页签（ScrollView）。
//
// 与 ui.Tabs / ant.Tabs 语义不同：antd-mobile 的指示条是底部细线；
// Tabs 默认只渲染页签行（内容由应用配 PageView），传 TabsContent 时渲染
// 内容面板（默认 12px 内边距，可经 TabsContentPadding(false) 关闭）。
// 面板与上游 antd-mobile 的 ShouldRender 一致：首次访问时构建一次，切走后
// 默认保留（页内局部状态/滚动/焦点所在控件不重建），非当前页不占布局、
// 不绘制、不可聚焦也不进入读屏树；TabsForceRender 可预先构建指定页，
// TabsDestroyOnClose 可让指定页切走后销毁、再访问时重建。
// TabsTitleContent 可为每个页签提供任意标题节点（图标 + 文字 + Badge 等），
// items 中的字符串仍作为 RoleTab 的可访问名、排序与 nil/空返回时的回退文本。

// TabsActiveLineModeKind 是 Tabs 底部墨条的宽度与对齐模式（antd-mobile
// activeLineMode: auto / full / fixed）。零值即 Auto。
type TabsActiveLineModeKind string

const (
	TabsActiveLineAuto  TabsActiveLineModeKind = "auto"
	TabsActiveLineFull  TabsActiveLineModeKind = "full"
	TabsActiveLineFixed TabsActiveLineModeKind = "fixed"
)

// TabsDirectionKind 是 Tabs 页签行的阅读方向（antd-mobile TabsProps.direction:
// 'ltr' | 'rtl'）。零值与未知值按 LTR 处理。
type TabsDirectionKind string

const (
	TabsDirectionLTR TabsDirectionKind = "ltr"
	TabsDirectionRTL TabsDirectionKind = "rtl"
)

// TabsOption 定制页签。
type TabsOption func(*tabsConfig)

type tabsConfig struct {
	disabled       []bool
	onChange       func(index int)
	contentPadding bool
	content        func(index int)
	titleContent   func(index int) ui.Element
	activeLineMode TabsActiveLineModeKind
	stretch        bool
	autoScroll     bool
	direction      TabsDirectionKind
	forceRender    []bool
	destroyOnClose []bool
}

// TabsDisabled 逐项禁用（长度不足时按 false）。
func TabsDisabled(disabled []bool) TabsOption { return func(c *tabsConfig) { c.disabled = disabled } }

// TabsOnChange 选中变化回调（参数为索引）。
func TabsOnChange(fn func(index int)) TabsOption { return func(c *tabsConfig) { c.onChange = fn } }

// TabsContentPadding 内容区带 12px 内边距（默认带；与 PageView 组合时可关）。
func TabsContentPadding(b bool) TabsOption { return func(c *tabsConfig) { c.contentPadding = b } }

// TabsContent 页签内容面板的构建函数（索引即 selected 的当前值）。
// 提供后 Tabs 在页签行下方为各页建一个 RoleTabPanel，首次访问某页时调用
// 一次该页的构建函数；之后默认保活（保活页切走时隐藏，不占布局、不参与
// 绘制/焦点/读屏，切回时直接显示原面板）——与 antd-mobile Tabs 的
// ShouldRender 默认行为一致。TabsForceRender/TabsDestroyOnClose 可按页
// 改为预构建/切走销毁。不提供时保持旧行为（仅页签行 + 可选 12px 占位，
// 内容由应用自配）。
func TabsContent(fn func(index int)) TabsOption {
	return func(c *tabsConfig) { c.content = fn }
}

// TabsTitleContent 自定义每个页签的可见标题节点（对应 antd-mobile
// TabProps.title 的 ReactNode）：回调收到页签索引，返回一个 ui.Element，
// 可放图标、文字、Badge 等任意节点（多节点请自行用 Row 组合）。items 中的
// 字符串仍是 RoleTab 的 Label（读屏名 / 测试按名查找），也是未传本选项、
// 传入 nil 或回调返回零值 Element 时的回退文本。
//
// 标题节点包在标题槽中：未显式设置颜色/字号时继承当前页签的选中色/文字色
// 与字号、行高（Tabs 17px / 行高 25px），因此选中态与旧文本一致；禁用仍由
// 页签整体 0.5 透明、Disabled 语义与方向键跳过处理，stretch 等分与墨条
// 仍按自定义标题的实际测量尺寸计算。节点自身的显式样式优先。
func TabsTitleContent(fn func(index int) ui.Element) TabsOption {
	return func(c *tabsConfig) { c.titleContent = fn }
}

// TabsForceRender 逐项预先构建内容面板（对齐 antd-mobile TabProps.forceRender，
// 默认全部 false；长度不足的项按 false）。指定页即使在未访问状态也会在首帧
// 调用构建函数并保活，但非当前页仍隐藏（不占布局、不可聚焦、不进入读屏树）。
// 与 TabsDestroyOnClose 同时为 true 时以 ForceRender 为准（与上游一致）。
func TabsForceRender(forceRender []bool) TabsOption {
	return func(c *tabsConfig) { c.forceRender = forceRender }
}

// TabsDestroyOnClose 逐项设置「切走后销毁内容面板」（对齐 antd-mobile
// TabProps.destroyOnClose，默认全部 false；长度不足的项按 false）。为 true
// 的页在离开时销毁面板，再切回时重新调用 TabsContent 构建（页内局部状态
// 重置为初始值）；为 false 的页默认保活。与 TabsForceRender 同时为 true
// 时该页始终保留（上游 ShouldRender 先判断 forceRender）。
func TabsDestroyOnClose(destroyOnClose []bool) TabsOption {
	return func(c *tabsConfig) { c.destroyOnClose = destroyOnClose }
}

// TabsStretch 是否让页签等分撑满可用宽度（antd-mobile stretch，默认 true）；
// false 时保留按文字+左右12px的紧凑宽度，超出容器仍可横向滚动。
func TabsStretch(b bool) TabsOption {
	return func(c *tabsConfig) { c.stretch = b }
}

// TabsActiveLineMode 设置底部墨条的宽度/对齐模式（antd-mobile
// activeLineMode，默认 TabsActiveLineAuto）：Auto 跟随选中文字宽度；
// Full 覆盖选中页签整块宽度（含左右各12px内边距）；Fixed 固定为30px并在
// 选中页签内居中。未知值回落 Auto；不影响点击/键盘/选中变化与滚动动画。
func TabsActiveLineMode(mode TabsActiveLineModeKind) TabsOption {
	return func(c *tabsConfig) { c.activeLineMode = mode }
}

// TabsAutoScroll 控制页签行在 header 内容/宽度变化时是否自动横向滚动（对应
// antd-mobile TabsProps.autoScroll，默认 true；上游标注 experimental，仅用于
// 关闭「Tabs header 内容变化」触发的自动滚动）。true 或未传时保持既有行为：
// 首次布局与选中变化（点击、方向键、外部改信号）后把当前页签滚到居中/可见
// 位置，页签宽度或富标题文字变化后重新定位，墨条、遮罩与滚动弹簧不变。
//
// false 时仅抑制 header 宽度/标题内容变化触发的自动滚动（相当于上游
// MutationObserver 的 fromMutation=true 路径）：此时只更新布局与墨条，不再
// 发起新的 ScrollTo，保持当前滚动目标（正在进行的滚动照常结束）。初始 active
// 页的首次定位（即使靠后）、选中/
// 键盘左右切页（含焦点项在视口外）与容器 resize 的自动滚动仍保留（对应上游
// fromMutation=false 的 animate 调用）；选中内容、OnChange 与焦点照常更新，
// 用户手动拖动/滚轮横向滚动与点击当前可见页签始终正常。
func TabsAutoScroll(b bool) TabsOption {
	return func(c *tabsConfig) { c.autoScroll = b }
}

// TabsDirection 设置页签行方向（antd-mobile TabsProps.direction，静态选项）：
// TabsDirectionLTR（"ltr"）为默认；TabsDirectionRTL（"rtl"）镜像横向页签行。
// 未传、零值与未知值都按 LTR 处理（不会读取窗口方向，和上游默认 direction:
// 'ltr' 一样显式固定根节点方向；LTR 路径与原实现一致）。仅 Tabs 支持本选项，
// CapsuleTabs 上游没有 direction，不受影响。
//
// RTL 下与上游 tabs.js 的 isRTL 分支对齐：
//   - 页签头部从右到左排列（items[0] 在最右），滚动起点在最右，滚动坐标由
//     ui.ScrollState 按 MyGo 原生 RTL 语义从右计数；页签点击/选中索引/内容
//     面板/OnChange/禁用/保活与 items 顺序都不变。
//   - 墨条仍居中贴住选中页签：auto/full/fixed（含 stretch、内容不足/超出、
//     初始选中/切换/富标题动态测量/resize）；物理位置按 RTL 坐标从右计算。
//   - 两侧滚动遮罩条件交换：视觉左侧在还有隐藏内容（X < MaxX）时显示，视觉
//     右侧在已离开起点（X > 0）时显示；遮罩的位置与渐变方向保持物理左右。
//   - autoScroll=true 时初始/切换/测量变化把选中页签滚到视口中心（同一边界
//     钳制）；autoScroll=false 仍保留既有规则：手动滚轮/拖动保持，仅初始、
//     选中或视口变化才重新定位，header 变化只更新墨条与遮罩。
//   - 滚轮/ScrollTo 遵循 MyGo 原生 RTL 滚动：向左滚（dx<0）使 X 增大、露出
//     更靠左（索引更大）的页签；ScrollTo 目标仍是距右起点的距离。
//   - 键盘：RTL 下 ArrowLeft 到下一项（索引 +1）、ArrowRight 到上一项（-1），
//     与上游 isNext/isPrev 反转一致；从当前焦点页签出发、跳过禁用项与边界
//     循环规则与 LTR 相同。Home/End 仍和既有 LTR 一样未实现。
//   - 可访问性：仅布局方向镜像，不重排子节点；Tab 键遍历仍按 items/树顺序
//     （与上游 DOM 顺序一致），RoleTabList/RoleTab/RoleTabPanel 的 role、
//     Label、Selected 与读写屏顺序语义不变；内容面板继承根方向（同上游根
//     节点 style.direction=rtl）。勿与 CapsuleTabs 混用：后者无本选项。
//
// 方向在构建期固定（v2 视图只运行一次，没有运行时切换方向的入口）。既有
// LTR 的 Tab 停靠模型（每个页签都是 Tab 停靠点）与焦点/读屏树顺序保持
// items；RTL 下真实触摸手势、读屏人工验收、弹层/自定义标题节点自身方向
// 未另行改变（后续由使用方按需处理）。
func TabsDirection(direction TabsDirectionKind) TabsOption {
	return func(c *tabsConfig) { c.direction = direction }
}

// tabsContentPanels 在页签行下方按 count 个页构建常驻面板，语义对齐 antd-mobile
// tabs.js + utils/should-render.js：每页首次激活时构建一次；ForceRender 的页
// 首帧即构建；非当前页用 Hidden + AccessHidden 隐藏（不占布局/不绘制/不拦截
// 输入与焦点/不进入读屏树）；默认切走后保活，DestroyOnClose 的页离开时由
// ui.Show 销毁、再访问时重建。padding 为 true 时内容区带 12px 内边距。
// Tabs / CapsuleTabs / JumboTabs 共用；须在构建页签的视图体内调用。
func tabsContentPanels(count int, selected *ui.Signal[int], content func(int),
	forceRender, destroyOnClose []bool, padding bool) {
	n := count
	if content == nil || n == 0 {
		return
	}
	clamped := func() int { return clampInt(selected.Get(), 0, n-1) }
	visited := make([]*ui.Signal[bool], n)
	for i := range visited {
		visited[i] = ui.NewSignal(false)
	}
	// visited 一旦置真就保持（对齐 useInitialized 的 ref）；apply 是 untracked，
	// 可以在读到 selected 变化时写 signal。首次 apply 立即执行，因此初始页会被
	// 记为已访问，离开时按默认策略保活。
	ui.Watch(clamped, func(idx, _ int) {
		if idx >= 0 && idx < n && !visited[idx].Peek() {
			visited[idx].Set(true)
		}
	})
	flagAt := func(flags []bool, i int) bool {
		return i >= 0 && i < len(flags) && flags[i]
	}
	for i := 0; i < n; i++ {
		idx := i
		active := func() bool { return clamped() == idx }
		panel := ui.Box().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Role(ui.RoleTabPanel)
		if padding {
			panel.Style(s.Padding(dip12))
		}
		// Hidden：非当前页不占布局、不绘制、不接收输入/焦点（并把页内焦点移走）；
		// AccessHidden：同时从读屏树移除（role=tabpanel 的非当前页 aria-hidden）。
		panel.Hidden(func() bool { return !active() })
		panel.AccessHidden(func() bool { return !active() })
		panel.Children(func() {
			ui.Show(func() bool {
				return flagAt(forceRender, idx) || active() || (!flagAt(destroyOnClose, idx) && visited[idx].Get())
			}, func() {
				content(idx)
			})
		})
	}
}

// Tabs 受控页签（选中索引由信号绑定；条目切片驱动）：
//
//	cur := ui.NewSignal(0)
//	antmobile.Tabs(cur, []string{"首页", "订单", "我的"},
//	    antmobile.TabsOnChange(func(i int) {}))
func Tabs(selected *ui.Signal[int], items []string, opts ...TabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.Tabs: selected signal must not be nil")
	}
	cfg := tabsConfig{contentPadding: true, stretch: true, autoScroll: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	rtl := cfg.direction == TabsDirectionRTL
	c := ui.Current()
	win := c.Size()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing
	font17 := tok.FontSize9
	const (
		lineH  = float32(2) // active-line-height: 2px
		padX   = float32(12)
		padTop = float32(8)
		padBot = float32(10)
	)

	// antd-mobile Tabs 动效：墨条位置 / 宽度与横向自动滚动使用 react-spring
	// （tension 300, clamp:true）。MyGo 无 Clamp，clampedSpringAnimation
	// 以原弹簧首次到终值的轨迹Duration+Easing，避免x/width/scroll过冲；
	// 两侧 30px 渐变遮罩透明度仍随滚动淡入淡出。
	inkSpring := clampedSpringAnimation(ui.SpringOptions{Mass: 1, Stiffness: 300, Damping: 26})
	maskSpring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 170, Damping: 26}}
	lineX := ui.NewAnimated(0, inkSpring)
	lineW := ui.NewAnimated(0, inkSpring)
	scrollState := ui.NewScrollState()
	// stretchExtra 是由本控件按可用宽度算出的布局模型状态（测量 Effect 中写入），
	// 属于内部状态，应允许在 Effect 中同步。
	stretchExtra := ui.NewSignal[float32](0).OwnedWrite()

	disabledAt := func(i int) bool { return i >= 0 && i < len(cfg.disabled) && cfg.disabled[i] }
	nextEnabled := func(from, dir int) int {
		n := len(items)
		for k := 1; k <= n; k++ {
			i := (from + dir*k + n*2) % n
			if !disabledAt(i) {
				return i
			}
		}
		return from
	}

	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	// 显式固定根方向（同上游根节点 style.direction，默认 'ltr'）：不继承窗口
	// 方向；页签行、墨条、遮罩、滚动与内容面板都在该方向下布局。
	if rtl {
		root.Direction(ui.RightToLeft)
	} else {
		root.Direction(ui.LeftToRight)
	}
	root.Children(func() {
		header := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.Position(s.Relative),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border),
		)
		header.Children(func() {
			// 页签行：横向排布、可横向滚动（overflow-x: scroll）。
			row := ui.ScrollView().Style(
				s.Direction(s.Horizontal),
				s.Overflow(s.ScrollX),
				s.Align(s.Center),
				s.AlignSelf(s.Stretch),
			).TrackScroll(scrollState).Role(ui.RoleTabList)
			tabs := make([]ui.Element, len(items))
			labels := make([]ui.Element, len(items))
			labelWidths := make([]float32, len(items))
			row.Children(func() {
				for i, label := range items {
					idx := i
					disabled := disabledAt(idx)
					tab := ui.ButtonBase().Style(
						s.Position(s.Relative),
						s.Padding(padTop, padX, padBot, padX),
						s.Background(s.Transparent),
						s.Shrink(0),
						s.Align(s.Center),
						s.Justify(s.Center),
					)
					if cfg.stretch {
						// ScrollView 的横向内容无界，不能靠 Grow 分剩余空间；按上游
						// flex:auto 的分配结果显式设宽：内容宽 + 等分剩余空间。
						tab.Style(s.Dynamic(func() s.Attr {
							extra := stretchExtra.Get()
							if extra <= 0 {
								return s.Attr{}
							}
							return s.Width(labelWidths[idx] + 2*padX + extra)
						}))
					}
					tab.Children(func() {
						if cfg.titleContent != nil {
							// 自定义标题的包裹槽只施加可继承的文字样式；节点自己的
							// 显式颜色/字号仍优先，未显式设置时跟随选中/禁用态。
							slot := ui.Box().Style(
								s.Dynamic(func() s.Attr {
									if selected.Get() == idx {
										return s.TextColor(tok.Primary)
									}
									return s.TextColor(tok.Text)
								}),
								s.FontSize(font17),
								s.LineHeight(25.0/17.0),
							)
							slot.Children(func() {
								if built := cfg.titleContent(idx); built.ID() != 0 {
									return
								}
								ui.Text(label).Style(s.SingleLine(true))
							})
							labels[idx] = slot
							return
						}
						labels[idx] = ui.Text(label).Style(
							s.Dynamic(func() s.Attr {
								if selected.Get() == idx {
									return s.TextColor(tok.Primary)
								}
								return s.TextColor(tok.Text)
							}),
							s.FontSize(font17),
							s.LineHeight(25.0/17.0),
							s.SingleLine(true),
						)
					})
					tab.Role(ui.RoleTab).Label(label).AccessSelected(func() bool {
						return selected.Get() == idx
					})
					if disabled {
						tab.Disabled(true).DimDisabled(false)
						tab.Style(s.Opacity(0.5))
					} else {
						tab.OnClick(func() {
							if selected.Get() == idx {
								return
							}
							selected.Set(idx)
							if cfg.onChange != nil {
								cfg.onChange(idx)
							}
						})
						// 键盘左右方向键切换页签（跳过禁用项，与 antd-mobile 一致）。
						// 起点是当前焦点所在的页签 idx（Tab 可把焦点放到非选中项），
						// 而不是 selected：与 JumboTabs 的审计修复保持一致。
						tab.OnKey(func(k ui.KeyEvent) bool {
							if k.Mods != 0 || len(items) == 0 {
								return false
							}
							var dir int
							switch k.Key {
							case ui.KeyLeft:
								dir = -1
							case ui.KeyRight:
								dir = 1
							default:
								return false
							}
							if rtl {
								// 上游 tabs.js 的 isNext/isPrev：RTL 下 ArrowLeft 是下一项
								// （索引 +1，视觉向左），ArrowRight 是上一项（-1）。
								dir = -dir
							}
							cur := idx
							nxt := nextEnabled(cur, dir)
							if nxt != cur {
								if selected.Peek() != nxt {
									selected.Set(nxt)
									if cfg.onChange != nil {
										cfg.onChange(nxt)
									}
								}
								if nxt < len(tabs) {
									tabs[nxt].Focus()
								}
							}
							return true
						})
					}
					tabs[idx] = tab
				}
			})

			// 两侧滚动渐变遮罩（30px，透明度随滚动弹簧淡入淡出）。LTR 下左侧
			// 遮罩在离开起点后显示、右侧遮罩在仍有隐藏内容时显示；RTL 的滚动
			// 起点在右侧，按上游 isRTL 分支交换显隐判断（位置与渐变方向仍为
			// 物理左右）。
			leftMaskVisible := func() bool {
				if rtl {
					return scrollState.X() < scrollState.MaxX()-0.5
				}
				return scrollState.X() > 0.5
			}
			rightMaskVisible := func() bool {
				if rtl {
					return scrollState.X() > 0.5
				}
				return scrollState.X() < scrollState.MaxX()-0.5
			}
			leftMask := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0),
				s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if leftMaskVisible() {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			leftMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{
					From: tok.Background, To: tok.Background.Alpha(0), Angle: 90,
				}, 0)
			})
			rightMask := ui.Box().Style(
				s.Position(s.Absolute), s.Right(0), s.Top(0), s.Bottom(0),
				s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if rightMaskVisible() {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			rightMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{
					From: tok.Background, To: tok.Background.Alpha(0), Angle: 270,
				}, 0)
			})

			// 单个墨条：跨页签滑动（antd-mobile tabs 的 active line 平滑位移）。
			ink := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			).PassThrough(true)
			ink.Draw(func(p *ui.Painter, r ui.Rect) {
				if len(items) == 0 {
					return
				}
				w := lineW.Peek()
				var x float32
				if rtl {
					// lineX 从右起点计；ScrollState.X() 为距右起点的滚动距离，
					// 内容随其右移，换算为墨条的物理左缘。
					x = r.X + r.W - lineX.Peek() - w + scrollState.X()
				} else {
					x = r.X + lineX.Peek() - scrollState.X()
				}
				if w <= 0 || x+w < r.X || x > r.X+r.W {
					return
				}
				y := r.Y + r.H - 1 - lineH // 压在 1px 底边之上
				p.Fill(ui.Rect{X: x, Y: y, W: w, H: lineH}, tok.Primary, 1)
			})

			// 测量同步：尺寸 / 选中变化时更新墨条（首次直接到位）并滚动居中。
			inited := false
			// autoScroll=false 时区分 fromMutation：记录上次滚动决策时的选中、
			// 视口（resize）与是否已完成首次布局定位；仅初始定位、选中/键盘
			// 变化与 resize 允许重新 ScrollTo，selected 未变且视口未变（如
			// header 宽度/富标题变化）只更新墨条并保持 scroll X。
			autoScrollInited := false
			autoScrollSel := -1
			autoScrollViewW, autoScrollWinW := float32(0), float32(0)
			ui.Effect(func() {
				_ = selected.Get()
				if len(items) == 0 || len(tabs) != len(items) {
					return
				}
				widths := make([]float32, len(tabs))
				total := float32(0)
				for i := range tabs {
					w := tabs[i].Size().Get().Width
					if w > 0 {
						widths[i] = w
					}
					labelWidths[i] = labels[i].Size().Get().Width
					total += widths[i]
				}
				if total <= 0 {
					return
				}
				windowWidth := win.Get().Width
				sizeW := row.Size().Get().Width
				viewW := row.Bounds().W
				if sizeW > 0 {
					viewW = sizeW
				}
				if windowWidth > 0 && viewW > windowWidth {
					viewW = windowWidth
				}
				if viewW <= 0 {
					viewW = windowWidth
				}
				if cfg.stretch {
					baseTotal := float32(0)
					for _, lw := range labelWidths {
						baseTotal += lw + 2*padX
					}
					if baseTotal <= 0 || viewW <= 0 {
						return
					}
					extra := float32(0)
					if viewW > baseTotal {
						extra = (viewW - baseTotal) / float32(len(items))
					}
					if stretchExtra.Peek() != extra {
						stretchExtra.Set(extra)
						return
					}
				}
				idx := clampInt(selected.Get(), 0, len(items)-1)
				start := float32(0)
				for i := 0; i < idx; i++ {
					start += widths[i]
				}
				// auto 只跟随文字宽并在页签（含stretch后的等分宽）内居中；
				// 旧紧凑布局的 widths-padX*2 仍等于 labelWidths。
				textW := labelWidths[idx]
				if textW <= 0 {
					textW = widths[idx] - 2*padX
				}
				tx := start + (widths[idx]-textW)/2
				tw := textW
				switch cfg.activeLineMode {
				case TabsActiveLineFull:
					tx = start
					tw = widths[idx]
				case TabsActiveLineFixed:
					tw = dip30
					tx = start + (widths[idx]-tw)/2
				}
				if tw < 0 {
					tw = 0
				}
				if !inited {
					inited = true
					lineX.Jump(tx)
					lineW.Jump(tw)
				} else {
					lineX.Set(tx)
					lineW.Set(tw)
				}
				if viewW > 0 {
					maxScroll := total - viewW
					if maxScroll < 0 {
						maxScroll = 0
					}
					target := start + widths[idx]/2 - viewW/2
					if target < 0 {
						target = 0
					}
					if target > maxScroll {
						target = maxScroll
					}
					// 对齐 antd-mobile tabs.js：autoScroll=false 仅拦截
					// fromMutation=true（header 内容/宽度变化）的滚动；初始
					// 布局、选中/键盘切换、容器 resize 仍重新定位。
					selChanged := idx != autoScrollSel
					viewportChanged := viewW != autoScrollViewW || windowWidth != autoScrollWinW
					if cfg.autoScroll || !autoScrollInited || selChanged || viewportChanged {
						scrollState.ScrollTo(target, 0, inkSpring)
					}
					autoScrollInited = true
					autoScrollSel = idx
					autoScrollViewW = viewW
					autoScrollWinW = windowWidth
				}
			})
			ui.Effect(func() {
				lineX.Get()
				lineW.Get()
				_ = scrollState.X()
				ink.Repaint()
			})
		})
		if cfg.content != nil && len(items) > 0 {
			tabsContentPanels(len(items), selected, cfg.content, cfg.forceRender, cfg.destroyOnClose, cfg.contentPadding)
		} else if cfg.contentPadding {
			ui.Box().Style(s.Height(sp * 3))
		}
	})
	return root
}

// CapsuleTabsOption 定制胶囊页签。
type CapsuleTabsOption func(*capsuleConfig)

type capsuleConfig struct {
	onChange       func(index int)
	disabled       []bool
	content        func(index int)
	titleContent   func(index int) ui.Element
	forceRender    []bool
	destroyOnClose []bool
}

// CapsuleTabsOnChange 选中变化回调。
func CapsuleTabsOnChange(fn func(index int)) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.onChange = fn }
}

// CapsuleTabsDisabled 逐项禁用（长度不足时按 false；禁用项样式降透明、
// 不可点击 / 聚焦，方向键切换会跳过）。
func CapsuleTabsDisabled(disabled []bool) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.disabled = disabled }
}

// CapsuleTabsContent 胶囊页签内容面板的构建函数（索引即 selected 的当前值）。
// 提供后在页签行下方为各页建一个 12px 内边距的 RoleTabPanel；与上游
// antd-mobile CapsuleTabs 相同，首次访问时构建一次、默认切走后保活隐藏，
// 可用 CapsuleTabsForceRender/CapsuleTabsDestroyOnClose 按页调整。
func CapsuleTabsContent(fn func(index int)) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.content = fn }
}

// CapsuleTabsTitleContent 自定义每个胶囊页签的可见标题节点（对应
// antd-mobile CapsuleTabProps.title 的 ReactNode）：回调收到页签索引，返回
// 一个 ui.Element，可放图标、文字、Badge 等（多节点请自行用 Row 组合）。
// items 中的字符串仍是 RoleTab 的 Label，也是未传本选项、传入 nil 或回调
// 返回零值 Element 时的回退文本。
//
// 标题槽继承选中态白字 / 非选中态正文色与 tok.FontSize7 字号，节点自身的
// 显式样式优先；禁用仍为整体 0.5 透明 + Disabled 语义，点击、方向键与横向
// 自动滚动按自定义标题的实际宽度测量。
func CapsuleTabsTitleContent(fn func(index int) ui.Element) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.titleContent = fn }
}

// CapsuleTabsForceRender 逐项预先构建胶囊页签内容面板（对齐 antd-mobile
// CapsuleTabProps.forceRender，默认全部 false；长度不足的项按 false）。
// 非当前页虽已构建仍隐藏：不占布局、不可聚焦、不进入读屏树。
func CapsuleTabsForceRender(forceRender []bool) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.forceRender = forceRender }
}

// CapsuleTabsDestroyOnClose 逐项设置胶囊页签「切走后销毁面板」（对齐
// antd-mobile CapsuleTabProps.destroyOnClose，默认全部 false；长度不足的项
// 按 false）。为 true 的页离开时销毁，再访问时重新调用 CapsuleTabsContent
// 构建（局部状态重置）；与 CapsuleTabsForceRender 同时为 true 时以
// ForceRender 为准。
func CapsuleTabsDestroyOnClose(destroyOnClose []bool) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.destroyOnClose = destroyOnClose }
}

// CapsuleTabs 受控胶囊页签（灰底容器内滚动页签、选中白底圆角块）：
//
//	cur := ui.NewSignal(0)
//	antmobile.CapsuleTabs(cur, []string{"选项一", "选项二"})
func CapsuleTabs(selected *ui.Signal[int], items []string, opts ...CapsuleTabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.CapsuleTabs: selected signal must not be nil")
	}
	cfg := capsuleConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	scrollState := ui.NewScrollState()
	scrollSpring := clampedSpringAnimation(ui.SpringOptions{Mass: 1, Stiffness: 300, Damping: 26})
	maskSpring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 170, Damping: 26}}
	disabledAt := func(i int) bool { return i >= 0 && i < len(cfg.disabled) && cfg.disabled[i] }
	nextEnabled := func(from, dir int) int {
		n := len(items)
		for k := 1; k <= n; k++ {
			i := (from + dir*k + n*2) % n
			if !disabledAt(i) {
				return i
			}
		}
		return from
	}

	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		header := ui.Box().Style(
			s.AlignSelf(s.Stretch),
			s.Position(s.Relative),
			s.Padding(dip12, dip6),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border),
		)
		header.Children(func() {
			list := ui.ScrollView().Style(
				s.Direction(s.Horizontal),
				s.Overflow(s.ScrollX),
				s.Align(s.Center),
				s.AlignSelf(s.Stretch),
			).TrackScroll(scrollState).Role(ui.RoleTabList)
			wraps := make([]ui.Element, len(items))
			btns := make([]ui.Element, len(items))
			list.Children(func() {
				for i, label := range items {
					idx := i
					disabled := disabledAt(idx)
					wrap := ui.Box().Style(
						s.Grow(1), s.Shrink(0),
						s.Padding(0, dip6),
						s.Align(s.Center),
					)
					var btn ui.Element
					wrap.Children(func() {
						btn = ui.ButtonBase().Style(
							s.Padding(dip8, dip20),
							s.Radius(dip20),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Shrink(0),
							s.Dynamic(func() s.Attr {
								if selected.Get() == idx {
									return s.Background(tok.Primary)
								}
								return s.Background(tok.FillContent)
							}),
						)
						btn.Children(func() {
							if cfg.titleContent != nil {
								slot := ui.Box().Style(
									s.FontSize(tok.FontSize7),
									s.Dynamic(func() s.Attr {
										if selected.Get() == idx {
											return s.TextColor(tok.TextLightSolid)
										}
										return s.TextColor(tok.Text)
									}),
								)
								slot.Children(func() {
									if built := cfg.titleContent(idx); built.ID() != 0 {
										return
									}
									ui.Text(label).Style(s.SingleLine(true))
								})
								return
							}
							ui.Text(label).Style(
								s.FontSize(tok.FontSize7),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									if selected.Get() == idx {
										return s.TextColor(tok.TextLightSolid)
									}
									return s.TextColor(tok.Text)
								}),
							)
						})
						btn.Role(ui.RoleTab).Label(label).AccessSelected(func() bool {
							return selected.Get() == idx
						})
						if disabled {
							btn.Disabled(true).DimDisabled(false)
							btn.Style(s.Opacity(0.5))
						} else {
							btn.OnClick(func() {
								if selected.Get() == idx {
									return
								}
								selected.Set(idx)
								if cfg.onChange != nil {
									cfg.onChange(idx)
								}
							})
							btn.OnKey(func(k ui.KeyEvent) bool {
								if k.Mods != 0 || len(items) == 0 {
									return false
								}
								var dir int
								switch k.Key {
								case ui.KeyLeft:
									dir = -1
								case ui.KeyRight:
									dir = 1
								default:
									return false
								}
								// 从当前焦点项 idx 出发（非 selected），避免 Tab 移到
								// 未选中项后按方向键被拉回 selected 附近。
								cur := idx
								nxt := nextEnabled(cur, dir)
								if nxt != cur {
									if selected.Peek() != nxt {
										selected.Set(nxt)
										if cfg.onChange != nil {
											cfg.onChange(nxt)
										}
									}
									if nxt < len(btns) {
										btns[nxt].Focus()
									}
								}
								return true
							})
						}
					})
					wraps[idx] = wrap
					btns[idx] = btn
				}
			})
			// 滚动边缘渐变（antd-mobile CapsuleTabs 使用 ScrollMask）。
			leftMask := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if scrollState.X() > 0.5 {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			leftMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{From: tok.Background, To: tok.Background.Alpha(0), Angle: 90}, 0)
			})
			rightMask := ui.Box().Style(
				s.Position(s.Absolute), s.Right(0), s.Top(0), s.Bottom(0), s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if scrollState.X() < scrollState.MaxX()-0.5 {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			rightMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{From: tok.Background, To: tok.Background.Alpha(0), Angle: 270}, 0)
			})
			// 选中项滚动到中间（antd-mobile useTabListScroll 动画）。
			ui.Effect(func() {
				idx := clampInt(selected.Get(), 0, len(wraps)-1)
				if len(wraps) == 0 {
					return
				}
				total := float32(0)
				start := float32(0)
				for i := range wraps {
					w := wraps[i].Size().Get().Width
					if i < idx {
						start += w
					}
					total += w
				}
				if total <= 0 {
					return
				}
				viewW := list.Size().Get().Width
				if viewW <= 0 {
					return
				}
				activeW := wraps[idx].Size().Get().Width
				maxScroll := total + 12 - viewW
				if maxScroll < 0 {
					maxScroll = 0
				}
				target := start - 6 + activeW/2 - viewW/2
				if target < 0 {
					target = 0
				}
				if target > maxScroll {
					target = maxScroll
				}
				scrollState.ScrollTo(target, 0, scrollSpring)
			})
		})
		if cfg.content != nil && len(items) > 0 {
			tabsContentPanels(len(items), selected, cfg.content, cfg.forceRender, cfg.destroyOnClose, true)
		}
	})
	return root
}
