package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// CollapseItem 折叠面板的一项（antd Collapse.Panel）。
type CollapseItem struct {
	// Key 唯一标识（用于记住展开状态），留空时用 Header。
	Key string
	// Header 头部标题。
	Header string
	// Content 展开后构建的内容。
	Content func()
}

func (it CollapseItem) key() string {
	if it.Key != "" {
		return it.Key
	}
	return it.Header
}

// CollapseOption 定制 Collapse。
type CollapseOption func(*collapseConfig)

type collapseConfig struct {
	accordion   bool
	defaultOpen map[string]bool
	ghost       bool
	// activeKeys 受控展开集（antd activeKey，*ui.Signal[[]string]）；nil 表示
	// 展开状态由组件内为每项创建的 ui.NewSignal 保存。
	activeKeys *ui.Signal[[]string]
	onChange   func(open []string) // 展开集变化回调（antd onChange）
}

// CollapseGhost 透明背景无边框（antd ghost），适合嵌在容器内。
func CollapseGhost() CollapseOption { return func(c *collapseConfig) { c.ghost = true } }

// CollapseAccordion 手风琴模式：同一时间只展开一项（antd accordion）。
func CollapseAccordion() CollapseOption {
	return func(c *collapseConfig) { c.accordion = true }
}

// CollapseDefaultOpen 初始展开的项（按 Key 或 Header 匹配）。
func CollapseDefaultOpen(keys []string) CollapseOption {
	return func(c *collapseConfig) {
		if c.defaultOpen == nil {
			c.defaultOpen = map[string]bool{}
		}
		for _, k := range keys {
			c.defaultOpen[k] = true
		}
	}
}

// CollapseActiveKeys 绑定展开项的 Key 列表（antd activeKey）：由调用方持有
// *ui.Signal[[]string]，程序 Set 即可展开 / 收起（如「全部展开」按钮）。
// []string 不可比较，须用 ui.NewSignalFunc([]string(nil), nil) 创建
// （或传 ui.NewMemo 的切片）；不传时展开状态由组件内为每项创建的
// ui.NewSignal 保存。
func CollapseActiveKeys(keys *ui.Signal[[]string]) CollapseOption {
	return func(c *collapseConfig) { c.activeKeys = keys }
}

// CollapseOnChange 展开集变化回调（antd onChange），参数为当前展开项的 Key
// 列表（按 items 顺序）。用户点击头部或程序修改 CollapseActiveKeys 绑定的
// 信号导致展开集变化时触发；首帧只记录基线，不触发。
func CollapseOnChange(fn func(open []string)) CollapseOption {
	return func(c *collapseConfig) { c.onChange = fn }
}

// Collapse 折叠面板（antd Collapse）：带边框的容器，头部点击展开/收起，
// 展开状态按 Key 记忆（组件内 ui.NewSignal），或经 CollapseActiveKeys 由
// 调用方信号持有：
//
//	ant.Collapse([]ant.CollapseItem{
//	    {Header: "基础设置", Content: func() { ... }},
//	    {Header: "高级设置", Content: func() { ... }},
//	}, ant.CollapseAccordion())
func Collapse(items []CollapseItem, opts ...CollapseOption) ui.Element {
	c := ui.Current()
	cfg := &collapseConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	// 非受控：为每一项建一个展开信号（与 v1 的 ui.Local 局部状态等价）。
	// 受控：读写调用方传入的 *ui.Signal[[]string]。
	local := make(map[string]*ui.Signal[bool], len(items))
	if cfg.activeKeys == nil {
		for _, it := range items {
			local[it.key()] = ui.NewSignal(cfg.defaultOpen[it.key()])
		}
	}
	// openFor 读取展开状态：在绑定（s.When / ui.Show）里调用会跟随信号。
	openFor := func(key string) bool {
		if cfg.activeKeys != nil {
			for _, k := range cfg.activeKeys.Get() {
				if k == key {
					return true
				}
			}
			return false
		}
		return local[key].Get()
	}
	// openPeek 在事件处理器里读取展开状态，不建立绑定。
	openPeek := func(key string) bool {
		if cfg.activeKeys != nil {
			for _, k := range cfg.activeKeys.Peek() {
				if k == key {
					return true
				}
			}
			return false
		}
		return local[key].Peek()
	}
	// setOpen 写入展开状态：保持 items 顺序；手风琴模式下同时收起其余项。
	setOpen := func(key string, v bool) {
		if cfg.activeKeys == nil {
			local[key].Set(v)
			if v && cfg.accordion {
				for _, other := range items {
					if other.key() != key {
						local[other.key()].Set(false)
					}
				}
			}
			return
		}
		next := make([]string, 0, len(items))
		for _, other := range items {
			k := other.key()
			if k == key {
				if v {
					next = append(next, k)
				}
				continue
			}
			if openPeek(k) && (!v || !cfg.accordion) {
				next = append(next, k)
			}
		}
		cfg.activeKeys.Set(next)
	}
	// openKeys 按 items 顺序汇总当前展开集。
	openKeys := func() []string {
		out := make([]string, 0, len(items))
		for _, it := range items {
			if openFor(it.key()) {
				out = append(out, it.key())
			}
		}
		return out
	}
	// 展开集变化回调：首帧只记录基线；之后用户点击或程序修改绑定信号导致
	// 集合变化时触发（与 v1 每帧比较的语义一致，但改由信号驱动）。
	inited := false
	ui.WatchFunc(openKeys, func(now, prev []string) {
		if !inited {
			inited = true
			return
		}
		if cfg.onChange != nil && !sameKeys(prev, now) {
			cfg.onChange(now)
		}
	}, sameKeys)

	// 圆角用 antd radiusLG（8px）并裁掉子项的方形底色：面板首/末项的
	// 头部与内容区各自画 Surface 底色，不裁剪会把外框圆角吃掉、四角变直角。
	radius := internal.ControlRadius(t, Large) // antd collapsePanelBorderRadius = borderRadiusLG（8）
	hostAttrs := []s.Attr{
		s.Width(s.Fill),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(radius),
		s.Background(s.Palette.Surface),
		// ClipInset(top, right, bottom, left, radius) → s.Inset{Radius}。
		s.ClipInset(s.Inset{Radius: radius}),
	}
	if cfg.ghost {
		// ghost 没有外框 / 底色，不需要按圆角裁剪。保留 ClipInset 在亮/暗
		// 默认密度下会把展开内容整块裁没（仅紧凑档碰巧可见），因此 ghost
		// 只保留宽度，和 antd 的无容器外观一致。
		hostAttrs = []s.Attr{s.Width(s.Fill)}
	}
	host := ui.Column().Style(hostAttrs...)

	host.Children(func() {
		for i, it := range items {
			key := it.key()
			isOpen := func() bool { return openFor(key) }
			if i > 0 && !cfg.ghost {
				// 项之间的分隔线（1px 视觉基准，同 steps.go 的 internal.LineWidth
				// 口径——Space(1)/4 在紧凑密度下不足 1px 会被舍入边缘化）；ghost 模式不画。
				ui.Box().Style(s.Width(s.Fill), s.Height(internal.LineWidth), s.Background(s.Palette.Border))
			}
			// 头部：内边距 12px 16px（antd headerPadding）、colorFillAlter 底色、
			// 文字常规字重、左侧 12px 展开箭头（antd expandIconPosition="start"）；
			// 悬停换成 colorBgTextHover（ghost 模式同样有悬停反馈）。
			headAttrs := []s.Attr{
				s.Width(s.Fill),
				s.Padding(t.Space(3), t.Space(4)),
				// antd Collapse header：all 300ms 过渡（collapse/style/index.js:72）。
				ui.Animate(&ui.Transition{Animation: internal.MotionCollapse(), Colors: true}),
				s.Background(internal.FillAlter(t)),
				s.Hover(s.Background(internal.FillSecondary(t))),
			}
			if cfg.ghost {
				headAttrs = append(headAttrs, s.Background(s.Transparent))
			}
			// ButtonBase 是 RoleButton，并自带 Enter/Space 触发；再把展开态交给
			// 无障碍树（aria-expanded），读屏才能报告该项当前是展开还是收起。
			head := ui.ButtonBase().Style(headAttrs...).Expanded(isOpen)
			head.Children(func() {
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)))
				row.Children(func() {
					// 展开箭头：antd 始终 RightOutlined，展开时 rotate 90°，transform
					// 300ms（collapse/Collapse.js:70-71、collapse/style/index.js:84-92）。
					// 始终复用同一元素，旋转过渡才能从当前角度继续。
					angle := func() float32 {
						if isOpen() {
							return 90
						}
						return 0
					}
					Icon(Right, IconSizeDIP(t.Space(3)), IconColor(s.Palette.Text)).Style(
						s.Rotate(angle),
						ui.Animate(&ui.Transition{Animation: internal.MotionCollapse(), Pose: true}),
					)
					ui.Text(it.Header).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize))
				})
			})
			head.OnClick(func() {
				setOpen(key, !openPeek(key))
			})
			// 内容区只在展开时挂载（ui.Show 随展开信号切换，等价 v1 的
			// `if opened` 每次重建内容）。
			if it.Content != nil {
				bodyAttrs := []s.Attr{
					s.Width(s.Fill),
					s.Padding(t.Space(4)),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Surface),
				}
				if cfg.ghost {
					// ghost 透明背景无边框：内容区同样透明（只去描边会留下一块 Surface）。
					bodyAttrs = append(bodyAttrs, s.BorderWidth(0), s.Background(s.Transparent))
				}
				ui.Show(isOpen, func() {
					// antd 6.7.2 Collapse 的 motion-collapse 同时过渡 height 与
					// opacity（motionDurationMid = 200ms，motionEaseInOut）；这里用
					// MyGo 的 Show + Enter/Exit 实现高度展开与收起（进入初始与退出
					// 结束高度为 0），避免原先「点开即整块跳出」的硬切。
					body := ui.Column().Style(bodyAttrs...).Style(
						ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Opacity: true, Size: true}),
						s.Enter(s.Collapse(true), s.Opacity(0)),
						s.Exit(s.Collapse(true), s.Opacity(0)),
					)
					body.Children(it.Content)
				})
			}
		}
	})
	return host
}

// sameKeys 比较两组 Key 是否相同（忽略顺序）。
func sameKeys(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[string]int, len(a))
	for _, k := range a {
		set[k]++
	}
	for _, k := range b {
		set[k]--
		if set[k] < 0 {
			return false
		}
	}
	return true
}
