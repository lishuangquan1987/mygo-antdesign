package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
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
	activeKeys  *[]string           // 受控展开集（antd activeKey）；nil 表示库内状态
	onChange    func(open []string) // 展开集变化回调（antd onChange）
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

// CollapseActiveKeys 绑定展开项的 Key 列表（antd activeKey）：由调用方持有，
// 程序修改切片即可展开 / 收起（如「全部展开」按钮）；不传时展开状态为库内
// 状态并按 Key 记忆于元素局部。
func CollapseActiveKeys(keys *[]string) CollapseOption {
	return func(c *collapseConfig) { c.activeKeys = keys }
}

// CollapseOnChange 展开集变化回调（antd onChange），参数为当前展开项的 Key
// 列表（按 items 顺序）；展开集相对上一帧有变化时触发（用户点击头部或程序
// 修改 CollapseActiveKeys 绑定的值），首帧不触发。
func CollapseOnChange(fn func(open []string)) CollapseOption {
	return func(c *collapseConfig) { c.onChange = fn }
}

// Collapse 折叠面板（antd Collapse）：带边框的容器，头部点击展开/收起，
// 展开状态按 Key 记忆（库内状态），或经 CollapseActiveKeys 由调用方持有：
//
//	ant.Collapse(c, []ant.CollapseItem{
//	    {Header: "基础设置", Content: func() { ... }},
//	    {Header: "高级设置", Content: func() { ... }},
//	}, ant.CollapseAccordion())
func Collapse(c *ui.Context, items []CollapseItem, opts ...CollapseOption) ui.Element {
	cfg := &collapseConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// 圆角用 antd radiusLG（8px）并裁掉子项的方形底色：面板首/末项的
	// 头部与内容区各自画 Surface 底色，不裁剪会把外框圆角吃掉、四角变直角。
	radius := internal.ControlRadius(t, Large) // antd collapsePanelBorderRadius = borderRadiusLG（8）
	host := ui.Column(c).FillWidth().
		Border(1, t.Border).Radius(radius).Background(t.Surface).
		ClipInset(0, 0, 0, 0, radius)
	if cfg.ghost {
		host.Border(1, ui.Transparent).Background(ui.Transparent)
	}
	// 非受控：展开集存元素局部状态；受控：读写调用方的 Key 列表。
	local := ui.Local(host, "ant.collapse.open", func() map[string]bool {
		m := make(map[string]bool, len(items))
		for _, it := range items {
			m[it.key()] = cfg.defaultOpen[it.key()]
		}
		return m
	})
	for _, it := range items {
		if _, ok := (*local)[it.key()]; !ok {
			(*local)[it.key()] = cfg.defaultOpen[it.key()]
		}
	}
	isOpen := func(key string) bool {
		if cfg.activeKeys == nil {
			return (*local)[key]
		}
		for _, k := range *cfg.activeKeys {
			if k == key {
				return true
			}
		}
		return false
	}
	setOpen := func(key string, v bool) {
		if cfg.activeKeys == nil {
			(*local)[key] = v
			return
		}
		out := make([]string, 0, len(*cfg.activeKeys)+1)
		for _, k := range *cfg.activeKeys {
			if k != key {
				out = append(out, k)
			}
		}
		if v {
			out = append(out, key)
		}
		*cfg.activeKeys = out
	}
	openKeys := func() []string {
		out := make([]string, 0, len(items))
		for _, it := range items {
			if isOpen(it.key()) {
				out = append(out, it.key())
			}
		}
		return out
	}

	host.Children(func() {
		for i, it := range items {
			if i > 0 && !cfg.ghost {
				// 项之间的分隔线（1px，从主题单位派生）；ghost 模式不画。
				line := ui.Box(c).FillWidth().Height(t.Space(1) / 4).Background(t.Border)
				line.Children(func() {})
			}
			opened := isOpen(it.key())
			// 头部：内边距 12px 16px（antd headerPadding）、colorFillAlter 底色、
			// 文字常规字重、左侧 12px 展开箭头（antd expandIconPosition="start"）。
			head := ui.ButtonBase(c).FillWidth().
				Padding(t.Space(3), t.Space(4)).
				Background(internal.FillAlter(t)).
				Cursor(ui.CursorPointer)
			if cfg.ghost {
				head.Background(ui.Transparent)
			}
			if head.Hovered() {
				head.Background(internal.FillSecondary(t))
			}
			head.Children(func() {
				row := ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(t.Space(2))
				row.Children(func() {
					arrow := Right
					if opened {
						arrow = Down
					}
					Icon(c, arrow, IconSizeDIP(t.Space(3)), IconColor(t.Text))
					ui.Text(c, it.Header).TextColor(t.Text).FontSize(t.FontSize)
				})
			})
			if head.Clicked() {
				setOpen(it.key(), !opened)
				if !opened && cfg.accordion {
					for _, other := range items {
						if other.key() != it.key() {
							setOpen(other.key(), false)
						}
					}
				}
			}
			if opened && it.Content != nil {
				body := ui.Column(c).FillWidth().Padding(t.Space(4)).Border(1, t.Border).BorderWidth(1, 0, 0, 0). // antd .ant-collapse-panel：内容区顶部 1px colorBorder 与头部分隔
																	Background(t.Surface)
				body.Children(it.Content)
				if cfg.ghost {
					body.BorderWidth(0, 0, 0, 0) // ghost 无边框
				}
			}
		}
	})
	// 展开集变化回调：与上一帧比较，首帧只记录基线。
	now := openKeys()
	last := ui.Local(host, "ant.collapse.last", func() []string { return nil })
	inited := ui.Local(host, "ant.collapse.inited", func() bool { return false })
	if *inited && cfg.onChange != nil && !sameKeys(*last, now) {
		cfg.onChange(now)
	}
	*last, *inited = now, true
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
