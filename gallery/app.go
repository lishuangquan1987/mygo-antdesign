// Package main 是 mygo-antdesign 的控件示例 Gallery（docs/design/07-samples-gallery.md）：
// 左侧品牌区 + 搜索 + 分类目录，右侧标题区 + 示例卡片流（实时预览 + 真实代码），
// 顶部可切换主题（亮/暗）、密度（标准/紧凑）、品牌色，并支持亮暗 / 密度
// 两种并排对比模式。
//
// 本文件是应用骨架（A8 + F1/F2/F3）；示例注册在 main.go。
// 说明：gallery 是演示应用，允许少量展示用的 ui.Hex（不在静态检查范围）；
// 控件本体一律遵守样式铁律。
package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// 品牌色候选（antd 常用色系演示）。
var brandColors = []struct {
	name string
	hex  string
}{
	{"拂晓蓝", "#1677ff"},
	{"酱紫", "#7c3aed"},
	{"青柠", "#13c2c2"},
	{"洋红", "#eb2f96"},
}

// 对比模式。
const (
	compareNone = iota
	compareTheme
	compareDensity
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// Gallery 持有展示应用的状态；View 是状态的函数，每次交互后下一帧重绘。
type Gallery struct {
	dark      bool
	density   ant.Density
	brand     string  // 品牌色 hex，"" 表示 antd 默认
	compare   int     // compareNone / compareTheme / compareDensity
	fontSize  float32 // 0 表示跟随密度（标准 14 / 紧凑 13）
	size      gallerySize
	selected  string                     // 当前展示的控件名
	revealed  string                     // 已滚入视野的侧栏项（切页帧 ScrollIntoView 用）
	codeTab   int                        // 对比模式下当前展示的示例下标
	query     string                     // 侧栏搜索词
	collapsed map[samples.Category]bool  // 侧栏分类折叠状态（nil 表示全部展开）
	expanded  map[string]bool            // demo 代码展开状态（key = 页名|示例标题）
	scrolls   map[string]*ui.ScrollState // 各控件页预览滚动位置（测试可断言 MaxY）
	// previewScrolls 窄屏下各示例预览（双向滚动容器）的滚动位置，键为
	// 「页名|序号」；宽屏不渲染该容器。
	previewScrolls map[string]*ui.ScrollState
	navOpen        bool // 窄屏导航抽屉开关（宽屏恒不渲染）
	// invalidate 由 View 捕获（ui.Context.Invalidate 可在任意 goroutine 调用）：
	// wasm 深链变化（浏览器返回 / 前进改 hash）时请求重绘。
	invalidate func()
}

// applyHashPage 应用 URL hash 指定的控件页：wasm 在线预览的深链、浏览器
// 返回 / 前进都走这里。未知页名回退总览；页面没有变化时返回 false（避免
// 自己写入 hash 触发的 hashchange 造成多余重绘与死循环）。
func (g *Gallery) applyHashPage(page string) bool {
	if page == "" {
		page = homeName
	}
	if page == g.selected {
		return false
	}
	if page != homeName {
		found := false
		for _, p := range samples.Pages() {
			if p.Name == page {
				found = true
				break
			}
		}
		if !found {
			page = homeName
		}
	}
	g.selected = page
	g.codeTab = 0
	return true
}

// gallerySize Gallery 的全局尺寸档（docs/06 §10：控件尺寸统一注入）。
type gallerySize int

const (
	sizeMedium gallerySize = iota
	sizeSmall
	sizeLarge
)

// NewGallery 创建 Gallery。
func NewGallery() *Gallery {
	// brand 为空表示跟随 antd 预设主色（亮 #1677ff / 暗 #1668dc），
	// 不固定为拂晓蓝，否则暗色下主色无法切换到规范值。
	g := &Gallery{density: ant.Comfortable, selected: homeName}
	// wasm 在线预览：从 URL hash 恢复控件页（深链直达），并监听后续变化——
	// 浏览器返回 / 前进只改 hash、不重载页面，不监听的话手机上返回手势
	// 看起来「没反应」。
	g.applyHashPage(readHashPage())
	watchHashPage(func(page string) {
		if g.applyHashPage(page) && g.invalidate != nil {
			g.invalidate()
		}
	})
	return g
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// scrollFor 返回某页的滚动状态（不存在时创建）。
func (g *Gallery) scrollFor(page string) *ui.ScrollState {
	if g.scrolls == nil {
		g.scrolls = map[string]*ui.ScrollState{}
	}
	if st, ok := g.scrolls[page]; ok {
		return st
	}
	st := &ui.ScrollState{}
	g.scrolls[page] = st
	return st
}

// homeName 总览页在侧栏中的名字（g.selected == homeName 时展示总览）。
const homeName = "组件总览"

// fontScale 把尺寸、字号与品牌色并入主题选项（0 表示跟随密度）。
func (g *Gallery) fontScale(d ant.Density) []ant.ThemeOption {
	opts := []ant.ThemeOption{ant.WithDensity(d)}
	// 全局尺寸：只用一档尺寸同时决定密度（间距/半径）与字号，避免
	// 「大尺寸 + 12 号字」这类自相矛盾的组合。
	switch g.size {
	case sizeSmall:
		opts = append(opts, ant.WithDensity(ant.Compact), ant.WithSpacing(3), ant.WithRadius(4), ant.WithFontSize(12))
	case sizeLarge:
		opts = append(opts, ant.WithSpacing(5), ant.WithRadius(8), ant.WithFontSize(16))
	}
	if g.fontSize > 0 {
		opts = append(opts, ant.WithFontSize(g.fontSize))
	}
	if g.brand != "" {
		opts = append(opts, ant.WithPrimary(style.Hex(g.brand)))
	}
	return opts
}

// options 汇总当前的品牌色、密度与字号选项。
func (g *Gallery) options() []ant.ThemeOption {
	return g.fontScale(g.density)
}

// token 当前全局主题。
func (g *Gallery) token() *ant.AntToken {
	if g.dark {
		return ant.Dark(g.options()...)
	}
	return ant.Light(g.options()...)
}

// tokenOf 指定密度与亮暗的主题（并排对比用）。
func (g *Gallery) tokenOf(dark bool, d ant.Density) *ant.AntToken {
	opts := g.fontScale(d)
	if dark {
		return ant.Dark(opts...)
	}
	return ant.Light(opts...)
}

// filtered 返回符合搜索条件的控件页（保持侧栏顺序）。
func (g *Gallery) filtered() []samples.ControlPage {
	all := samples.Pages()
	out := make([]samples.ControlPage, 0, len(all))
	for _, p := range all {
		if samples.MatchPage(p, g.query) {
			out = append(out, p)
		}
	}
	return out
}

// current 返回当前展示的控件页（搜索后回退到第一项）。
func (g *Gallery) current() (samples.ControlPage, bool) {
	list := g.filtered()
	if len(list) == 0 {
		return samples.ControlPage{}, false
	}
	for _, p := range list {
		if p.Name == g.selected {
			return p, true
		}
	}
	g.selected = list[0].Name
	return list[0], true
}

// pageHasOverlay 页面内是否有窗口固定定位（ui.Overlay）的示例——悬浮按钮钉在窗口
// 右下角，会盖住卡片底部操作条的「复制代码 / 展开代码」，这类页面的操作条右侧
// 预留出按钮宽度。
func pageHasOverlay(page string) bool {
	for _, p := range samples.Pages() {
		if p.Name != page {
			continue
		}
		for _, s := range p.Samples {
			code := s.Code
			if strings.Contains(code, "ant.FloatButton(") || strings.Contains(code, "ant.BackTop(") {
				return true
			}
		}
	}
	return false
}

// narrowBreakpoint 窄屏断点取 antd 的 md（768px）：桌面窗口 MinWidth=960，
// 永远走宽屏布局，故改动只影响 wasm 在线预览的窄浏览器窗口 / 手机。
const narrowBreakpoint = 768

// narrow 当前窗口是否为窄屏。wasm 浏览器后端由 canvas 按 DPR 缩放，
// c.Size() 返回的是 DIP 视口尺寸，可直接与 CSS 断点比较。
func (g *Gallery) narrow() bool {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	return w > 0 && w < narrowBreakpoint
}

// View 是 Gallery 的根视图。
func (g *Gallery) View() {
	c := ui.Current()
	ant.Apply(g.token())
	// 记住重绘入口：wasm 的 hashchange（浏览器返回 / 前进）在帧之外发生，
	// 需要主动请求一帧才能把新页画出来。
	// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
	g.invalidate = c.Invalidate
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if g.narrow() {
		// 窄屏：内容占满宽度，侧栏收进顶栏汉堡按钮唤出的抽屉。
		// 顶部避开刘海 / 状态栏，底部避开手势条（wasm 手机浏览器的
		// SafeArea 由 MyGo 的 web 后端提供）。
		// TODO(mygo 1.0): c.SafeArea() returns a ui.Reader[ui.Insets] in 1.0: read it with Get in a binding to follow it
		top, right, bottom, left := c.SafeArea()
		// TODO(mygo 1.0): .Padding(top) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(top, right, bottom, left)).Children(func() {
			g.mobileTopBar()
			g.pageColumn()
		})
		g.navDrawer()
		return
	}
	// 宽屏：保持原「固定侧栏 + 内容区」布局，像素级不变。
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		g.sidebar()
		g.pageColumn()
	})
}

// pageColumn 右侧内容区：总览页或「页头 + 示例流」，宽屏/窄屏共用。
func (g *Gallery) pageColumn() {
	// 内容区显式用页面底色（antd colorBgLayout：亮 #f5f5f5 / 暗 #000）。
	// MyGo 的 Theme.Background 已是容器色（浮层/面板用它），页面底色
	// 只能从 AntToken 取，否则卡片与页面同色、层级消失。
	// TODO(mygo 1.0): .Background(g.token().BgLayout) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Grow(1), style.Background(g.token().BgLayout)).Children(func() {
		if g.selected == homeName {
			g.homePage()
			return
		}
		g.header()
		g.content()
	})
}

// mobileTopBar 窄屏顶栏：汉堡按钮打开导航抽屉，右侧亮暗一键切换，
// 中间显示当前页名。汉堡按钮 44×44（Apple HIG / Material 触控目标标准）；
// 亮暗切换提到顶栏：手机上最常用的操作一键直达，不再占用工具条一行。
func (g *Gallery) mobileTopBar() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Row().Style(style.Width(style.Fill), style.Height(t.Space(12)), style.Padding(0, t.Space(3)), style.Background(style.Palette.
		Surface), style.Align(style.Center), style.Gap(t.Space(2)), style.BorderWidth(1), style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.
		Border))
	bar.Children(func() {
		// TODO(mygo 1.0): .Size(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		menu := ui.ButtonBase().Style(style.Width(t.Space(11)), style.Height(t.Space(11)), style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Center)).Label("打开导航")
		menu.Children(func() {
			ant.Icon(ant.Menu, ant.IconSizeDIP(t.Space(4.5)), ant.IconColor(style.Palette.Text))
		})
		// TODO(mygo 1.0): this handler changes g.navOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		menu.OnClick(func() {
			g.navOpen = true
		})
		themeIdx := 0
		if g.dark {
			themeIdx = 1
		}
		name := "mygo-antdesign"
		if g.selected != homeName {
			name = samples.PageZh(g.selected)
			if name == "" {
				name = g.selected
			}
		}
		// TODO(mygo 1.0): .FontSize(fontAt(t, 0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(style.FontSize(fontAt(t, 0.95)), style.FontWeight(600), style.TextColor(style.Palette.
			Text), style.SingleLine(true), style.Grow(1))

		// 亮暗切换收进顶栏（手机上最常用的操作一键直达，且不再占用工具条
		// 一行）：默认档 32px 高的触控目标，48px 的顶栏容得下。
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		themeSel := ui.Local(bar, "gallery.seg.toptheme", func() int { return 0 })
		*themeSel = themeIdx
		ant.Segmented(themeSel, []string{"亮", "暗"},
			ant.OnChange(func() { g.dark = *themeSel == 1 }))
	})
}

// navDrawer 窄屏导航抽屉：复用侧栏内容，宽度取视口 85%（上限 320、下限 232
// DIP），点任意导航项后自动关闭。关闭时 Drawer 不构建内容（coreDialogBase
// 在 !open 时直接返回），宽屏/关闭态零额外开销。
func (g *Gallery) navDrawer() {
	c := ui.Current()
	if !g.navOpen {
		return
	}
	t := c.Theme()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	dw := w * 0.85
	if dw > 320 {
		dw = 320
	}
	if dw < 232 {
		dw = 232
	}
	// Drawer 内容区左右各 Padding(Space(6))；换算成 DrawerWidth 的主题单位数。
	inner := dw - t.Space(12)
	ant.Drawer(&g.navOpen, "控件导航", func() {
		g.drawerSidebarBody(inner)
	}, ant.DrawerWidth(dw/t.Space(1)))
}

// fontAt 相对字号（t.Rem），不低于 12px（antd fontSizeSM）：只用公开 API，
// 便于把 Gallery 代码当作参考拷贝。
func fontAt(t *ui.Theme, ratio float32) float32 {
	if px := t.Rem(ratio); px > 12 {
		return px
	}
	return 12
}

// seg 渲染工具条上的分段控制器：Gallery 吃自己的狗粮，直接用 ant.Segmented。
// index 为当前选中下标（每帧由 Gallery 状态推导，受控），用户切换时经 onChange
// 写回状态；sel 挂在工具条元素的局部状态上。opts 追加选项（窄屏传
// ant.Size(ant.Large) 保证触控目标 ≥40px）。
func seg(host ui.Element, key string, index int, labels []string, onChange func(sel int), opts ...ant.ControlOption) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sel := ui.Local(host, "gallery.seg."+key, func() int { return 0 })
	*sel = index
	ant.Segmented(sel, labels, append(opts, ant.OnChange(func() { onChange(*sel) }))...)
}

// toolGroup 控制条上的一组「标签 + 控件」。
func toolGroup(label string, body func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	group := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1)))
	group.Children(func() {
		// TODO(mygo 1.0): .FontSize(fontAt(t, 0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.75)), style.SingleLine(true))
		body()
	})
	return group
}

// header 右侧标题区：面包屑、标题、简介与工具条。
func (g *Gallery) header() {
	c := ui.Current()
	d, ok := g.current()
	if !ok {
		d = samples.ControlPage{Name: "Gallery", Summary: "在 gallery/main.go 中调用 samples.Register 注册示例。"}
	}
	t := c.Theme()

	// 左右内边距与内容区一致（Space(4)）：页头文字与卡片外框左对齐，
	// 不再相对卡片标题内缩 9px、相对卡片外框外凸 8px。
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	head := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(4), t.Space(4)), style.Gap(t.Space(2)), style.Background(style.Palette.
		Surface), style.BorderWidth(1), style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.
		Border))
	head.Children(func() {
		// TODO(mygo 1.0): .FontSize(fontAt(t, 0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%s / %s / %s", homeName, d.Category, d.Name).
			Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.72)))

		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		title := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(2)))
		title.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.71)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(d.Name).Style(style.FontSize(t.Rem(1.71)), style.FontWeight(600), style.TextColor(style.Palette.Text))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(samples.PageZh(d.Name)).Style(style.FontSize(t.Rem(1.14)), style.TextColor(style.Palette.TextMuted))
		})

		// TODO(mygo 1.0): .FontSize(fontAt(t, 0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(d.Summary).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.9)))

		// 工具条独占一行，避免与标题争宽后折行。
		g.tools(true)
	})
}

// truncateCode 把代码按整行截断到 maxLines 行，并追加一行提示注释；
// 配合 editor.State.FitContent 使用，高度永远与内容行数一致，
// 不出现半行截断，也不依赖具体行高像素。
func truncateCode(code string, maxLines int, hint string) string {
	ls := strings.Split(code, "\n")
	if len(ls) <= maxLines {
		return code
	}
	return strings.Join(ls[:maxLines], "\n") + "\n\n// … " + hint
}

// tools 主题/密度/尺寸/字号/品牌色/对比 的全局工具条（首页与控件页共用）。
// 固定两行：第一行主题/尺寸/对比，第二行品牌色——不用单行 Wrap，
// 窄窗口下换行行会被裁剪。
// withCompare 为 false 时省略「对比」：总览页没有示例卡片可对比。
func (g *Gallery) tools(withCompare bool) {
	c := ui.Current()
	t := c.Theme()
	if g.narrow() {
		g.toolsNarrow(t, withCompare)
		return
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	tools := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Margin(t.Space(1), 0, 0, 0))
	tools.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row1 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(3)))
		row1.Children(func() {
			toolGroup("主题", func() {
				themeIdx := 0
				if g.dark {
					themeIdx = 1
				}
				seg(tools, "theme", themeIdx, []string{"亮", "暗"}, func(sel int) { g.dark = sel == 1 })
			})
			ant.VerticalDivider()
			// 尺寸一档同时决定密度与字号（小=紧凑+12 / 中=标准+14 /
			// 大=宽松+16），不再单独暴露密度与字号开关：参数越少越不容易
			// 调出「字号与密度打架」的组合。
			toolGroup("尺寸", func() {
				sizeIdx := map[gallerySize]int{sizeSmall: 0, sizeMedium: 1, sizeLarge: 2}[g.size]
				seg(tools, "size", sizeIdx, []string{"小", "中", "大"}, func(sel int) {
					g.size = []gallerySize{sizeSmall, sizeMedium, sizeLarge}[sel]
				})
			})
			// 并排对比（docs/06 F2）：单栏为常规示例流，亮暗/密度把当前
			// 示例上下分栏渲染，用页签切换示例，避免一屏塞满所有卡片。
			if withCompare {
				ant.VerticalDivider()
				toolGroup("对比", func() {
					// compareNone / compareTheme / compareDensity 的 iota 顺序即下标。
					seg(tools, "compare", g.compare, []string{"单栏", "亮暗", "密度"}, func(sel int) { g.compare = sel })
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row2 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(3)))
		row2.Children(func() {
			toolGroup("品牌色", func() { g.brandSwatches() })
		})
	})
}

// toolsNarrow 窄屏工具条：两行排布（尺寸+对比 / 品牌色），分段控件一律用
// Large 档（40px 高）——触屏上 24–28px 的分段项几乎点不中，且触摸误触率高；
// 颜色色板同样加大到 36px 并拉开间距。亮暗切换已收进顶栏（mobileTopBar），
// 不再占用工具条。
func (g *Gallery) toolsNarrow(t *ui.Theme, withCompare bool) {
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	tools := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Margin(t.Space(1), 0, 0, 0))
	tools.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row1 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(4)), style.Wrap(true))
		row1.Children(func() {
			toolGroup("尺寸", func() {
				sizeIdx := map[gallerySize]int{sizeSmall: 0, sizeMedium: 1, sizeLarge: 2}[g.size]
				seg(tools, "size", sizeIdx, []string{"小", "中", "大"}, func(sel int) {
					g.size = []gallerySize{sizeSmall, sizeMedium, sizeLarge}[sel]
				}, ant.Size(ant.Large))
			})
			if withCompare {
				toolGroup("对比", func() {
					seg(tools, "compare", g.compare, []string{"单栏", "亮暗", "密度"}, func(sel int) { g.compare = sel }, ant.Size(ant.Large))
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row2 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(4)), style.Wrap(true))
		row2.Children(func() {
			toolGroup("品牌色", func() { g.brandSwatches() })
		})
	})
}

// brandSwatches 品牌色色板（宽屏/窄屏工具条共用）。窄屏（触屏）加大到
// 36px 并把间距拉开到 8px：20px 的色块手指几乎点不中，36px+8px 间距达到
// 44px 的触控间距标准。
func (g *Gallery) brandSwatches() {
	c := ui.Current()
	t := c.Theme()
	touch := g.narrow()
	gap := t.Space(1)
	swatch := t.Space(5)
	if touch {
		gap = t.Space(2)
		swatch = t.Space(9)
	}
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	swatches := ui.Row().Style(style.Align(style.Center), style.Gap(gap))
	swatches.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, bc := range brandColors {
			// TODO(mygo 1.0): .Size(swatch) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(swatch / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(style.Hex(bc.hex)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sw := ui.ButtonBase().
				Style(style.Width(swatch), style.Height(swatch), style.Radius(swatch/2), style.Background(style.Hex(bc.hex)), style.Align(style.Center), style.Justify(style.Center)).
				Label("品牌色·" + bc.name)
			// 第一个色板（拂晓蓝）即 antd 默认：选中它等于清空覆盖，
			// 跟随主题预设（暗色自动切 #1668dc）。
			on := (i == 0 && g.brand == "") || g.brand == bc.hex
			if on {
				// 选中态对齐 antd ColorPicker：白色对勾 + 1px 描边环。
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
				sw.Shadow(0, 0, 0, 1, style.Palette.Border)
			}
			sw.Children(func() {
				if on {
					ant.Icon(ant.Check, ant.IconSizeDIP(t.Space(2.5)), ant.IconColor(style.Hex("#fff")))
				}
			})
			// TODO(mygo 1.0): this handler changes g.brand, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			sw.OnClick(func() {
				if i == 0 {
					g.brand = ""
				} else {
					g.brand = bc.hex
				}
			})
		}
	})
}

// content 右侧内容区：对齐 antd 组件文档页的结构——该控件全部示例
// 竖排为一张张 demo 卡片（标题 + 描述 + 居中实时预览 + 底部操作条），
// 代码默认收起，点「展开代码」就地展开（懒加载编辑器，不展开不构建）。
// 整页放进滚动容器，内容自然高、卡片永远完整显示。
func (g *Gallery) content() {
	c := ui.Current()
	d, ok := g.current()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !ok {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ant.Empty(ant.EmptyDescription("未找到匹配的控件，试试其他关键词"))
		})
		return
	}

	t := c.Theme()
	// 注意：不能 Fill()——Fill 取父容器「全高」，而父列上方还有 header，
	// 会让滚动视口向下超出窗口约 header 的高度，导致滚动条到极限时
	// 最后一张卡片仍被窗口底边裁掉。用 FillWidth + Grow 取「剩余高度」。
	root := ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.Shrink(1))
	// 预览页的滚动位置按控件页保存，切页时互不干扰（存在 Gallery 上，
	// 而不是 ui.Local：测试可直接读取 MaxY 断言可滚动范围）。
	scroll := g.scrollFor(d.Name)
	root.Children(func() {
		pane := ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Grow(1)).TrackScroll(scroll)
		pane.Children(func() {
			// Shrink(0)：内容高于视口时不要把整列压扁（否则卡片被挤矮、
			// 内容溢出卡片绘制，滚动到底也看不到卡片底部）。
			// 底部多留 Space(8)：FloatButton 这类固定浮层会压住最后一张卡的
			// 操作条，滚到底时留出安全区。
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			col := ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(t.Space(4), t.Space(4), t.Space(24), t.Space(4)), style.Gap(t.Space(4))) // 底部安全区 96px：固定的悬浮按钮占底部 48 + 40 = 88px，留少了会压住最后一张卡的操作条
			col.Children(func() {
				// 对比模式：一次只展示当前示例（亮暗/密度上下分栏），
				// 示例用页签切换。
				if g.compare != compareNone {
					n := len(d.Samples)
					if g.codeTab >= n {
						g.codeTab = 0
					}
					titles := make([]ant.TabItem, n)
					for i, s := range d.Samples {
						titles[i] = ant.Tab(s.Title)
					}
					ant.Tabs(&g.codeTab, titles)
					g.demoCard(d.Name, g.codeTab, d.Samples[g.codeTab])
					return
				}
				for i := range d.Samples {
					g.demoCard(d.Name, i, d.Samples[i])
				}

			})
		})
	})
}

// demoCard 一张示例卡片（对齐 antd demo-block）：标题 + 描述 + 居中
// 实时预览 + 底部操作条（复制代码 / 展开代码）。代码区懒加载：展开时
// 才构建编辑器，收起时不保留任何状态（性能）。
// 窄屏（手机）收紧水平内边距（标题区 / 预览区各 16px，桌面 32px）并放大
// 操作条按钮（Middle 32px，桌面 Small 24px）——手机宽度金贵，且触屏上
// 24px 的按钮点不中。
func (g *Gallery) demoCard(page string, index int, s samples.Sample) {
	c := ui.Current()
	t := c.Theme()
	narrow := g.narrow()
	key := page + "|" + s.Title
	// TODO(mygo 1.0): .Radius(t.Radius + t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Shadow(style.Palette.Text.Alpha(0.04)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Background(style.Palette.
		Surface), style.Radius(t.Radius+t.Space(0.5)), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: style.Palette.
		Text.Alpha(0.04)}))
	panel.Children(func() {
		// 标题 + 描述（antd demo 卡片头部，左对齐）。
		headPad := t.Space(8)
		if narrow {
			headPad = t.Space(4)
		}
		// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		head := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(5), headPad, 0, headPad), style.Gap(t.Space(1)))
		head.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%02d. %s", index+1, s.Title).
				Style(style.FontSize(t.Rem(1.0)), style.FontWeight(600), style.TextColor(style.Palette.Text))
			if s.Description != "" {
				// TODO(mygo 1.0): .FontSize(fontAt(t, 0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(s.Description).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.82)))
			}
		})

		// 实时预览：内边距 + 内容自身高度（antd demo 预览区同为内容自适应，
		// 不设固定高度，否则高内容会溢出卡片、滚动到底也看不到卡片底部）。
		bodyPad := t.Space(8)
		if narrow {
			bodyPad = t.Space(4)
		}
		// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(6), bodyPad))
		body.Children(func() {
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch g.compare {
			case compareTheme:
				// 两个子面板上下排列（各占一半面板高度）；
				// 各自内容超出时由 comparePane 内部的 Scroll 滚动，不截断。
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(t.Space(2)))
				col.Children(func() {
					g.comparePane("亮色", false, g.density, s.View)
					g.comparePane("暗色", true, g.density, s.View)
				})
			case compareDensity:
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(t.Space(2)))
				col.Children(func() {
					g.comparePane("标准密度", g.dark, ant.Comfortable, s.View)
					g.comparePane("紧凑密度", g.dark, ant.Compact, s.View)
				})
			default:
				if g.narrow() {
					// 窄屏：预览放进双向滚动容器（antd 文档的 demo 预览区同为
					// overflow: auto）。Transfer、宽表格这类内容超出手机屏宽
					// 的示例不再被卡片右缘裁掉：手指左右拖动即可看到其余部分；
					// 预览的高度就是内容的高度（没有竖向滚动范围），竖向拖动
					// 仍由外层页面滚动接管。
					pane := ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Width(style.Fill), style.NoShrink(true))
					pane.TrackScroll(g.previewScrollFor(page, index))
					pane.Children(func() { g.demoHost(s, true) })
					return
				}
				g.demoHost(s, false)
			}
		})

		// 展开的代码区（懒加载）：构建过才保留 ui.Local 状态。
		open := g.expanded[key]
		if open {
			g.codeView(panel, page, s)
		}

		// 底部操作条：右对齐「复制代码 / 展开代码」。窄屏用默认档按钮
		// （32px，触屏可点；桌面 Small 24px 够用且省高）。
		footPadEnd := t.Space(6)
		if pageHasOverlay(page) {
			footPadEnd = t.Space(28) // 让出窗口右下角悬浮按钮（右 6 + 宽 10 + 间距）
		}
		footPadX := t.Space(6)
		if narrow {
			footPadX = t.Space(4)
		}
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		foot := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(2), footPadX, t.Space(2), footPadEnd), style.Justify(style.End), style.Align(style.Center), style.Gap(t.Space(3)), style.BorderWidth(1), style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.
			Border))
		btnSize := ant.Size(ant.Small)
		if narrow {
			btnSize = ant.Size(ant.Middle)
		}
		foot.Children(func() {
			if ant.Button("复制代码", btnSize, ant.ButtonText()).Clicked() {
				c.WriteClipboard(s.Code)
				c.Toast("代码已复制")
			}
			label := "展开代码"
			arrow := ant.Down
			if open {
				label = "收起代码"
				arrow = ant.Up
			}
			if ant.Button(label, btnSize, ant.ButtonText()).Clicked() {
				if g.expanded == nil {
					g.expanded = make(map[string]bool)
				}
				g.expanded[key] = !open
			}
			ant.Icon(arrow, ant.IconSizeDIP(t.Space(3)), ant.IconColor(style.Palette.TextMuted))
		})
	})
}

// demoHost 示例预览的宿主：高度完全由内容决定，对齐 antd demo 预览区
// （内容从左上开始排布，窄示例不居中）。
//
// 不能用 Column.Center() / MinHeight 固定高度——内容更高时 justify 给负
// 偏移，内容溢出卡片而卡片高度不增长，表现为滚动到极限仍有半张卡片看不见。
//
// inPane 为 true 时宿主在双向滚动容器里（窄屏）：滚动容器的横轴没有边界，
// FillWidth 的行在里面按内容宽排布，表格 / 表单这类靠 Grow 分配宽度的示例
// 会被压窄；宿主因此至少取视口宽度（previewMinWidth），内容更宽时才横向
// 滚动。
func (g *Gallery) demoHost(s samples.Sample, inPane bool) {
	c := ui.Current()
	t := c.Theme()
	var host ui.Element
	if s.Fill {
		// Fill 示例需要一块有确定高度的画布：预览区高度由内容决定时，
		// 子级的 .Fill() 只能拿到内容高度，IDE 这类布局示例会被压成一条
		// （代码区被裁掉、状态栏不可见）。
		// TODO(mygo 1.0): .Height(t.Space(100)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		host = ui.Column().Style(style.Width(style.Fill), style.Height(t.Space(100)), style.NoShrink(true))
	} else {
		host = ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Align(style.Start))
	}
	if inPane {
		// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
		host.MinWidth(previewMinWidth(t))
	}
	host.Children(func() {
		s.View()
	})
}

// previewMinWidth 窄屏预览视口的宽度：窗口宽 − 页面左右内边距 − 卡片边框 −
// 预览区左右内边距（与 demoCard 窄屏分支的取值一一对应：页面 Space(4) +
// 预览 Space(4)）。
func previewMinWidth(t *ui.Theme) float32 {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	return w - 2*(t.Space(4)+t.Space(4)) - 2
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// previewScrollFor 返回窄屏下某页第 index 个示例的预览（双向滚动容器）滚动
// 状态。宽屏不渲染该容器，不产生条目。按页名 + 序号区分：同一页可以有
// 同名的示例，ScrollState 的句柄一帧只能绑定一个控件。
func (g *Gallery) previewScrollFor(page string, index int) *ui.ScrollState {
	key := fmt.Sprintf("%s|%d", page, index)
	if g.previewScrolls == nil {
		g.previewScrolls = map[string]*ui.ScrollState{}
	}
	if st, ok := g.previewScrolls[key]; ok {
		return st
	}
	st := &ui.ScrollState{}
	g.previewScrolls[key] = st
	return st
}

// codeView 展开的示例代码区：完整源码（FitContent 自适应行数），
// 编辑器状态按 页名+示例标题 缓存——收起时不构建、不保留（懒加载）。
// 窄屏收紧水平内边距（16px，桌面 24px）。
func (g *Gallery) codeView(host ui.Element, page string, s samples.Sample) {
	c := ui.Current()
	t := c.Theme()
	codePadX := t.Space(6)
	if g.narrow() {
		codePadX = t.Space(4)
	}
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(g.token().BgLayout) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	area := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(4), codePadX), style.Background(g.token().BgLayout))
	area.Children(func() {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		st := ui.Local(host, "gallery.code."+page+"."+s.Title, func() editor.State {
			buf := editor.NewBuffer(s.Code)
			// 示例代码均为 Go：设置语言启用语法高亮。
			buf.SetLanguage(editor.LanguageNamed("go"))
			return editor.State{
				Buffer:       buf,
				ReadOnly:     true,
				NoActiveLine: true,
				FitContent:   true,
				// 长行（如内联 SVG 字符串）在编辑器宽度处换行，而不是被右缘硬裁切。
				SoftWrap: true,
			}
		})
		// 编辑器原语绘制主题 Background（桥接后为容器色）。代码区底色与编辑器
		// 底色保持同一色：亮色把局部主题的容器色提到页面底色（灰底代码块），
		// 暗色把页面底色提到容器色（此前灰带里再嵌一块白 / 深色矩形，双层底色）。
		// 不能拷贝 ui.Theme 结构体——会使编辑器渲染异常，必须走 AntToken →
		// ant.Sub 正规通道。
		etk := g.token()
		if t.Dark {
			etk.BgLayout = etk.BgContainer
		} else {
			etk.BgContainer = etk.BgLayout
		}
		ant.Sub(etk).FillWidth().Children(func() {
			ant.CodeEditor(st).FillWidth()
		})
	})
}
