package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabBar（antd-mobile v5.43.0 TabBar 封装+换肤，docs/design/16 §6.3）。
//
// 视觉规格（tab-bar.less）：min-height 48px；item 纵向排布、上下 4px 左右
// 8px、默认 TextSecondary 色；图标 24px 见方；标题第 2 档字号（10px）行高
// 15px、与图标间距 2px；选中项变主色。徽标由调用方包在 icon/title 闭包里
// （BadgeOn 的 fixed 定位在 item 内生效）。

// TabBarItem 描述一个页签。
type TabBarItem struct {
	// Title 页签文字。
	Title string
	// Icon 图标闭包（无图标只有文字也可）。
	Icon func()
	// Badge 徽标内容（空串不显示；纯数字或「圆点」语义由 Badge 支持的
	// 字符串表达）。显示在图标右上（有图标）或标题右上（无图标）。
	Badge string
}

// TabBarOption 定制 TabBar。
type TabBarOption func(*tabBarConfig)

type tabBarConfig struct {
	onChange func(index int)
	safeTop  bool
	safeBot  bool
}

// TabBarOnChange 选中页变化回调（参数为索引）。
func TabBarOnChange(fn func(index int)) TabBarOption {
	return func(c *tabBarConfig) { c.onChange = fn }
}

// TabBarSafeAreaTop / TabBarSafeAreaBottom 垫出系统 inset。
func TabBarSafeAreaTop(b bool) TabBarOption    { return func(c *tabBarConfig) { c.safeTop = b } }
func TabBarSafeAreaBottom(b bool) TabBarOption { return func(c *tabBarConfig) { c.safeBot = b } }

// TabBar 受控底部页签栏（选中索引由信号绑定）：
//
//	cur := ui.NewSignal(0)
//	antmobile.TabBar(cur, []antmobile.TabBarItem{
//	    {Title: "首页", Icon: func() { antmobile.Icon(antmobile.IconAppOutline, antmobile.IconSizeDIP(24)) }},
//	    {Title: "我的", Icon: func() { antmobile.Icon(antmobile.IconUserOutline, antmobile.IconSizeDIP(24)) }},
//	}, antmobile.TabBarOnChange(func(i int) { /* 切页 */ }))
func TabBar(selected *ui.Signal[int], items []TabBarItem, opts ...TabBarOption) ui.Element {
	if selected == nil {
		panic("antmobile.TabBar: selected signal must not be nil")
	}
	cfg := tabBarConfig{}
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
	const minHeight = float32(48) // tab-bar.less min-height: 48px（组件基准）

	root := ui.Column()
	root.Role(ui.RoleNavigation)
	root.Children(func() {
		if cfg.safeTop {
			SafeArea(SafeAreaTop)
		}
		wrap := ui.Row().Style(
			s.MinHeight(minHeight),
			s.AlignSelf(s.Stretch),
			s.Background(tok.Background),
		)
		wrap.Children(func() {
			for i := range items {
				item := &items[i]
				el := ui.ButtonBase().Style(
					s.Grow(1),
					s.Shrink(1),
					s.Basis(0),
					s.Padding(dip4, dip8),
					s.Direction(s.Vertical),
					s.Align(s.Center),
					s.Justify(s.Center),
				)
				el.Style(s.Dynamic(func() s.Attr {
					if selected.Get() == i {
						return s.TextColor(tok.Primary)
					}
					return s.TextColor(tok.TextSecondary)
				}))
				// 导航项朗读名取标题（避免带徽标 / 图标的嵌套结构丢名），并暴露
				// 当前选中态；ButtonBase 自带 Enter / Space 激活。
				el.Label(item.Title).AccessSelected(func() bool {
					return selected.Get() == i
				})
				el.Children(func() {
					// 文字色随选中信号刷新（Text 不继承容器文字色，动态色
					// 必须放在 Text 自身的 Style 上）。
					titleColor := func() s.Attr {
						if selected.Get() == i {
							return s.TextColor(tok.Primary)
						}
						return s.TextColor(tok.TextSecondary)
					}
					if item.Icon != nil {
						if item.Badge != "" {
							// BadgeOn 的 wrapper 默认 AlignSelf(Start)（独立 Badge
							// 语义），直接放进 TabBar 的 Column 会让带徽标的图标
							// 相对下方居中的标题左偏；此处覆盖回居中。
							BadgeOn(item.Badge, item.Icon).Style(s.AlignSelf(s.Center))
						} else {
							item.Icon()
						}
						ui.Text(item.Title).Style(
							s.Dynamic(titleColor),
							s.FontSize(tok.FontSize(2)),
							s.LineHeight(1.5),
							s.MarginTop(dip2),
							s.SingleLine(true),
						)
						return
					}
					if item.Badge != "" {
						BadgeOn(item.Badge, func() {
							ui.Text(item.Title).Style(
								s.Dynamic(titleColor),
								s.FontSize(tok.FontSize(2)),
								s.SingleLine(true),
							)
						}).Style(s.AlignSelf(s.Center))
						return
					}
					ui.Text(item.Title).Style(
						s.Dynamic(titleColor),
						s.FontSize(tok.FontSize(2)),
						s.LineHeight(1.5),
						s.SingleLine(true),
					)
				})
				el.OnClick(func() {
					if selected.Peek() == i {
						return
					}
					selected.Set(i)
					if cfg.onChange != nil {
						cfg.onChange(i)
					}
				})
			}
		})
		if cfg.safeBot {
			SafeArea(SafeAreaBottom)
		}
	})
	return root
}
