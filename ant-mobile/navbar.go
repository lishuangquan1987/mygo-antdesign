package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavBar（antd-mobile v5.43.0 NavBar 封装+换肤，docs/design/16 §6.3）。
//
// 视觉规格（nav-bar.less）：高 45px、左右 12px；左区 / 右区各 flex:1、
// 标题居中第 10 档字号（18px）；返回箭头 24px + 返回文案第 7 档（15px）。
// 左右内容由调用方闭包给出（backArrow + backText 的点击语义走 OnBack）。

// NavBarOption 定制导航栏。
type NavBarOption func(*navBarConfig)

type navBarConfig struct {
	back     bool
	backText string
	left     func()
	right    func()
	onBack   func()
	addTopIn bool // 顶部加 SafeArea 占位
}

// NavBarBack 显示返回箭头（可选文案），点击触发 OnBack。
func NavBarBack(b bool) NavBarOption { return func(c *navBarConfig) { c.back = b } }

// NavBarBackText 返回文案（如「返回」或上一页标题）。
func NavBarBackText(text string) NavBarOption { return func(c *navBarConfig) { c.backText = text } }

// NavBarLeft 左区内容闭包（有返回箭头时排在箭头之后）。
func NavBarLeft(fn func()) NavBarOption { return func(c *navBarConfig) { c.left = fn } }

// NavBarRight 右区内容闭包。
func NavBarRight(fn func()) NavBarOption { return func(c *navBarConfig) { c.right = fn } }

// NavBarOnBack 返回回调（NavBarBack(true) 时生效）。
func NavBarOnBack(fn func()) NavBarOption { return func(c *navBarConfig) { c.onBack = fn } }

// NavBarSafeAreaTop 顶部垫出系统状态栏 inset（移动端全屏布局用）。
func NavBarSafeAreaTop(b bool) NavBarOption { return func(c *navBarConfig) { c.addTopIn = b } }

// NavBar 渲染导航栏：
//
//	antmobile.NavBar("订单详情",
//	    antmobile.NavBarBack(true),
//	    antmobile.NavBarOnBack(func() { /* pop */ }))
func NavBar(title string, opts ...NavBarOption) ui.Element {
	cfg := navBarConfig{}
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
	const height = float32(45) // nav-bar.css --height: 45px

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
	root.Role(ui.RoleNavigation)
	root.Children(func() {
		if cfg.addTopIn {
			SafeArea(SafeAreaTop)
		}
		ui.Row().Style(
			s.Height(height),
			s.Padding(0, dip12),
			s.Align(s.Center),
			s.AlignSelf(s.Stretch),
			s.Background(tok.Background),
		).Children(func() {
			left := ui.Row().Style(
				s.Grow(1), s.Shrink(1), s.Basis(0),
				s.Align(s.Center), s.Justify(s.Start),
			)
			left.Children(func() {
				if cfg.back {
					back := ui.ButtonBase().Style(
						s.Align(s.Center),
						s.Justify(s.Start),
						s.Padding(dip6, 0),
						s.MarginEnd(dip16),
						s.Shrink(0),
					)
					backLabel := cfg.backText
					if backLabel == "" {
						backLabel = loc().NavBarBack
						if backLabel == "" {
							backLabel = DefaultLocale().NavBarBack
						}
					}
					if backLabel != "" {
						back.Label(backLabel)
					}
					back.Children(func() {
						arrow := ui.Box().Style(s.Width(dip24), s.Height(dip24), s.MarginEnd(dip4), s.Align(s.Center), s.Justify(s.Center))
						arrow.Children(func() {
							Icon(IconLeftOutline, IconColor(tok.Text), IconSizeDIP(24))
						})
						if cfg.backText != "" {
							ui.Text(cfg.backText).Style(
								s.TextColor(tok.Text),
								s.FontSize(tok.FontSize7),
								s.SingleLine(true),
							)
						}
					})
					if cfg.onBack != nil {
						back.OnClick(cfg.onBack)
					}
				}
				if cfg.left != nil {
					cfg.left()
				}
			})
			titleBox := ui.Row().Style(
				// nav-bar.css: 左右 flex:1（basis 0）、标题 flex:auto（basis 按
				// 内容宽）——标题先拿到自身宽度，左右再均分剩余空间；若标题
				// 也以 basis 0 参与等分，FloatingPanel 这类较长英文名在 390px
				// 屏上会被过早省略成「FloatingPa...」。
				s.Grow(1), s.Shrink(1), s.Basis(s.Auto),
				s.MinWidth(0),
				s.Padding(0, dip12),
				s.Align(s.Center), s.Justify(s.Center),
				s.Overflow(s.Clip),
			)
			titleBox.Children(func() {
				ui.Text(title).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSize10),
					s.SingleLine(true),
				).Role(ui.RoleHeading)
			})
			right := ui.Row().Style(
				s.Grow(1), s.Shrink(1), s.Basis(0),
				s.Align(s.Center), s.Justify(s.End),
			)
			if cfg.right != nil {
				right.Children(cfg.right)
			}
		})
	})
	return root
}
