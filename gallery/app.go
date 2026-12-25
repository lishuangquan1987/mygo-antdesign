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
	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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

// layoutBg 页面底色（antd colorBgLayout：亮 #f5f5f5 / 暗 #000）：随窗口亮暗
// 主题自动解析，无需信号绑定。
var layoutBg = style.LightDark(ant.Light().BgLayout, ant.Dark().BgLayout)

// Gallery 持有展示应用的状态。MyGo 1.0 的视图只运行一次、由信号驱动更新：
// 可变的跨区域状态都放在 Gallery 创建的信号里，由回调写入，各区域用
// ui.Show / ui.Dynamic / ui.DynamicOn 跟随。
//
// 主题、密度、全局尺寸、品牌色与字号会固化进 ant 控件和 Gallery 自身元素在
// 构建时算好的颜色 / 间距 / 字号 / 圆角里：这些状态变化后由 View 里的
// ui.Watch(themeKey) 重新 Apply 并重建根视图（主题重建），其余状态（切页、
// 搜索、对比、展开、抽屉）只在各自的动态区域里局部重建。
type Gallery struct {
	dark     *ui.Signal[bool]
	density  *ui.Signal[ant.Density]
	brand    *ui.Signal[string]  // 品牌色 hex，"" 表示 antd 默认
	compare  *ui.Signal[int]     // compareNone / compareTheme / compareDensity
	fontSize *ui.Signal[float32] // 0 表示跟随密度（标准 14 / 紧凑 13）
	size     *ui.Signal[gallerySize]
	themeRev *ui.Signal[int] // 主题相关状态变化时递增：重建根视图

	selected  *ui.Signal[string]         // 当前展示的控件名
	revealed  string                     // 已滚入视野的侧栏项（切页时 ScrollIntoView 用）
	codeTab   *ui.Signal[int]            // 对比模式下当前展示的示例下标
	query     *ui.Signal[string]         // 侧栏搜索词
	collapsed *ui.Set[samples.Category]  // 侧栏分类折叠状态（空集 = 全部展开）
	expanded  *ui.Set[string]            // demo 代码展开状态（key = 页名|示例下标，见 sampleKey）
	scrolls   map[string]*ui.ScrollState // 各控件页预览滚动位置（测试可断言 MaxY）
	// previewScrolls 窄屏下各示例预览（双向滚动容器）的滚动位置，键为
	// 「页名|序号」；宽屏不渲染该容器。
	previewScrolls map[string]*ui.ScrollState
	navOpen        *ui.Signal[bool] // 窄屏导航抽屉开关（宽屏恒不渲染）
	// skipFocus 键盘「跳到示例内容」的目标：1 表示把焦点交给首张示例卡的
	// 首个操作（复制代码）；FocusBind 在焦点移走时把它清回 0。
	skipFocus *ui.Signal[int]
	// searchOrigin 搜索自动跳到命中第一页之前所在的页：清空搜索时回到它
	// （用户在侧栏/卡片主动点选结果会清空此值，清空后停在新页不回跳）。
	searchOrigin string
	// navScroll / homeScroll：侧栏目录与总览页的滚动位置。主题切换会重建根
	// 视图，绑定 ScrollState 后重建的容器停在上次的位置。
	navScroll  *ui.ScrollState
	homeScroll *ui.ScrollState
}

// applyHashPage 应用 URL hash 指定的控件页：wasm 在线预览的深链、浏览器
// 返回 / 前进都走这里。未知页名回退总览；页面没有变化时返回 false（避免
// 自己写入 hash 触发的 hashchange 造成多余重建与死循环）。
func (g *Gallery) applyHashPage(page string) bool {
	if page == "" {
		page = homeName
	}
	if page == g.selected.Peek() {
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
	g.selected.Set(page)
	g.codeTab.Set(0)
	return true
}

// gallerySize Gallery 的全局尺寸档（docs/06 §10：控件尺寸统一注入）。
// 取值顺序与工具条「小 / 中 / 大」分段下标一一对应（0=小、1=中、2=大），
// 默认档是中。
type gallerySize int

const (
	sizeSmall gallerySize = iota
	sizeMedium
	sizeLarge
)

// NewGallery 创建 Gallery。
func NewGallery() *Gallery {
	// brand 为空表示跟随 antd 预设主色（亮 #1677ff / 暗 #1668dc），
	// 不固定为拂晓蓝，否则暗色下主色无法切换到规范值。
	g := &Gallery{
		dark:      ui.NewSignal(false),
		density:   ui.NewSignal(ant.Comfortable),
		brand:     ui.NewSignal(""),
		compare:   ui.NewSignal(compareNone),
		fontSize:  ui.NewSignal(float32(0)),
		size:      ui.NewSignal(gallerySize(sizeMedium)),
		themeRev:  ui.NewSignal(0),
		selected:  ui.NewSignal(homeName),
		codeTab:   ui.NewSignal(0),
		query:     ui.NewSignal(""),
		collapsed: ui.NewSet[samples.Category](),
		expanded:  ui.NewSet[string](),
		navOpen:   ui.NewSignal(false),
		skipFocus: ui.NewSignal(0),
		navScroll: ui.NewScrollState(),

		homeScroll: ui.NewScrollState(),
	}
	// wasm 在线预览：从 URL hash 恢复控件页（深链直达），并监听后续变化——
	// 浏览器返回 / 前进只改 hash、不重载页面，不监听的话手机上返回手势
	// 看起来「没反应」。写 selected 信号即触发对应动态区域重建，无需手动
	// 请求一帧。
	g.applyHashPage(readHashPage())
	watchHashPage(func(page string) {
		g.applyHashPage(page)
	})
	return g
}

// scrollFor 返回某页的滚动状态（不存在时创建）。
func (g *Gallery) scrollFor(page string) *ui.ScrollState {
	if g.scrolls == nil {
		g.scrolls = map[string]*ui.ScrollState{}
	}
	if st, ok := g.scrolls[page]; ok {
		return st
	}
	st := ui.NewScrollState()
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
	switch g.size.Peek() {
	case sizeSmall:
		opts = append(opts, ant.WithDensity(ant.Compact), ant.WithSpacing(3), ant.WithRadius(4), ant.WithFontSize(12))
	case sizeLarge:
		opts = append(opts, ant.WithSpacing(5), ant.WithRadius(8), ant.WithFontSize(16))
	}
	if fs := g.fontSize.Peek(); fs > 0 {
		opts = append(opts, ant.WithFontSize(fs))
	}
	if b := g.brand.Peek(); b != "" {
		opts = append(opts, ant.WithPrimary(style.Hex(b)))
	}
	return opts
}

// options 汇总当前的品牌色、密度与字号选项。
func (g *Gallery) options() []ant.ThemeOption {
	return g.fontScale(g.density.Peek())
}

// token 当前全局主题。
func (g *Gallery) token() *ant.AntToken {
	if g.dark.Peek() {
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

// densityCompareToken 是「密度」对比专用局部主题：真正的标准（Comfortable）
// 与紧凑（Compact），只携带品牌色，**不叠加全局「尺寸」**的 spacing / radius /
// font 覆盖。此前的 tokenOf 会走 fontScale：尺寸=小时两栏都被压成 Compact、
// 大时两栏都是 Large，于是「标准密度 / 紧凑密度」两栏像素相同、标签失真。
func (g *Gallery) densityCompareToken(dark bool, d ant.Density) *ant.AntToken {
	opts := []ant.ThemeOption{ant.WithDensity(d)}
	if b := g.brand.Peek(); b != "" {
		opts = append(opts, ant.WithPrimary(style.Hex(b)))
	}
	if dark {
		return ant.Dark(opts...)
	}
	return ant.Light(opts...)
}

// filtered 返回符合搜索条件的控件页（保持侧栏顺序）。q 显式传入，方便
// 动态区域的键函数显式读取 query 信号、其余构建代码用 Peek 读取。
func (g *Gallery) filtered(q string) []samples.ControlPage {
	all := samples.Pages()
	out := make([]samples.ControlPage, 0, len(all))
	for _, p := range all {
		if samples.MatchPage(p, q) {
			out = append(out, p)
		}
	}
	return out
}

// pageByName 按页名查找控件页。
func pageByName(name string) (samples.ControlPage, bool) {
	if name == "" {
		return samples.ControlPage{}, false
	}
	for _, p := range samples.Pages() {
		if p.Name == name {
			return p, true
		}
	}
	return samples.ControlPage{}, false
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

// narrow 本次构建时窗口是否为窄屏（读取一次，不建立绑定）。wasm 浏览器
// 后端由 canvas 按 DPR 缩放，c.Size() 返回的是 DIP 视口尺寸，可直接与 CSS
// 断点比较。跨越断点的重建由根视图的 ui.Show 绑定 c.Size() 驱动。
func (g *Gallery) narrow() bool {
	w := ui.Current().Size().Peek().Width
	return w > 0 && w < narrowBreakpoint
}

// galleryTheme 是主题相关状态的可比较快照：任一字段变化 → ui.Watch 的
// compute 值变化 → apply 重新 ant.Apply 并重建根视图。
type galleryTheme struct {
	dark     bool
	density  ant.Density
	size     gallerySize
	brand    string
	fontSize float32
}

// themeKey 以跟踪方式读取主题相关信号（供 ui.Watch 的 compute 使用）。
func (g *Gallery) themeKey() galleryTheme {
	return galleryTheme{
		dark:     g.dark.Get(),
		density:  g.density.Get(),
		size:     g.size.Get(),
		brand:    g.brand.Get(),
		fontSize: g.fontSize.Get(),
	}
}

// View 是 Gallery 的根视图：只运行一次。主题相关状态（暗 / 密度 / 全局尺寸 /
// 品牌色 / 字号）变化时由 ui.Watch 的 apply 重新 Apply 并递增 themeRev，
// 根内容随之重建；首次构建也经同一路径应用当前主题（apply 首次同步运行）。
//
// 为什么必须重建：MyGo 1.0 的视图只运行一次，c.SetTheme 能让 s.Palette 颜色
// 立即跟随，但 ant 控件与 Gallery 在构建时按 t.Space / t.Rem / t.Radius 算好
// 的度量、以及部分具体颜色不会随 SetTheme 重算，因此主题重建是保留模式下
// 让整套工具条切换生效的最小方案（相当于 v1 每帧重建的最小化）。
func (g *Gallery) View() {
	// 搜索词变化时回到总览顶部：搜索结果是另一份列表，不能沿用上一份
	// 列表的滚动位置。这个监听放在根视图（而非 homePage）里，主题重建
	// 根视图时仍保留用户搜索期间的滚动位置。
	ui.Watch(g.query.Get, func(q, prev string) {
		g.homeScroll.ScrollTo(0, 0)
		// 清空搜索：回到输入搜索词之前所在的控件页（搜索自动跳到命中第一页
		// 会丢失原阅读位置）。主动点选搜索结果时 navItem/overviewCard 已把
		// searchOrigin 清空，不会回跳。
		if strings.TrimSpace(q) == "" && strings.TrimSpace(prev) != "" && g.searchOrigin != "" {
			origin := g.searchOrigin
			g.searchOrigin = ""
			g.selected.Set(origin)
		}
	})
	ui.Watch(g.themeKey, func(_, _ galleryTheme) {
		ant.Apply(g.token())
		g.themeRev.Update(func(n int) int { return n + 1 })
	})
	ui.DynamicOn(g.themeRev.Get, func(int) {
		g.root()
	})
}

// root 构建根布局：宽屏为固定侧栏 + 内容区；窄屏为顶栏 + 内容区 + 导航
// 抽屉。窄 / 宽由窗口尺寸信号经 ui.Show 绑定，窗口跨过断点时重建对应分支。
func (g *Gallery) root() {
	c := ui.Current()
	// 搜索把当前控件页过滤掉时，与 v1 current() 一致：回退到过滤后的第一页
	// （无结果时保持原选中页，清空搜索后回到它）。只在 Watch 的 apply 里写
	// 信号。
	ui.Watch(func() string {
		sel := g.selected.Get()
		q := g.query.Get()
		if sel == homeName || sel == "" {
			return homeName
		}
		list := g.filtered(q)
		for _, p := range list {
			if p.Name == sel {
				return sel
			}
		}
		if len(list) > 0 {
			return list[0].Name
		}
		return ""
	}, func(effective, _ string) {
		if effective != "" && effective != homeName && g.selected.Peek() != effective {
			if g.searchOrigin == "" {
				if cur := g.selected.Peek(); cur != "" && cur != homeName {
					g.searchOrigin = cur
				}
			}
			g.selected.Set(effective)
		}
	})
	// 切页时把对比模式的页签复位到第一个示例（v1 在 content() 里按
	// `codeTab >= n` 复位；v2 改为 here 统一处理）：导航点击已自行复位，
	// 这里覆盖程序化改 selected（wasm 深链 / 测试）的路径。首次构建不重置，
	// 保留调用方预置的初始状态；主题重建时也不重置。
	firstSelected := true
	ui.Watch(g.selected.Get, func(name string, _ string) {
		if firstSelected {
			firstSelected = false
			return
		}
		if g.codeTab.Peek() != 0 {
			g.codeTab.Set(0)
		}
	})
	ui.Show(func() bool {
		w := c.Size().Get().Width
		return w > 0 && w < narrowBreakpoint
	}, func() {
		// 窄屏：内容占满宽度，侧栏收进顶栏汉堡按钮唤出的抽屉。
		// 顶部避开刘海 / 状态栏、底部避开手势条的 SafeArea 由 MyGo 1.0 的
		// 窗口根自动处理（根元素按安全区排布内容），这里不再重复加内边距。
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			g.mobileTopBar()
			g.pageColumn()
		})
		g.navDrawer()
	}, func() {
		// 宽屏：保持原「固定侧栏 + 内容区」布局。
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			g.sidebar()
			g.pageColumn()
		})
	})
}

// pageColumn 右侧内容区：总览页或「页头 + 示例流」，宽屏/窄屏共用。
func (g *Gallery) pageColumn() {
	// 内容区显式用页面底色（antd colorBgLayout：亮 #f5f5f5 / 暗 #000）。
	// MyGo 的 Theme.Background 已是容器色（浮层/面板用它），页面底色
	// 只能用 LightDark 颜色对（antd 的 BgLayout），否则卡片与页面同色、层级消失。
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Grow(1), style.Background(layoutBg)).Children(func() {
		ui.DynamicOn(g.pageKey, func(k pageKey) {
			// 切页前先把 ant 的进程级文案恢复默认：Locale 示例的 OnCleanup 晚于
			// 新子树构建（Dynamic 先建新后清旧），只靠清理会让新页首屏仍读到旧
			// Locale（例如 Popconfirm 沿用 OK / Cancel）。在这里先复位，旧页面的
			// OnCleanup 之后重复复位是幂等的。
			ant.SetLocale(ant.DefaultLocale())
			if k.page == homeName {
				g.homePage(k.query)
				return
			}
			g.header(k)
			g.content(k)
		})
	})
}

// pageKey 决定右侧「页头 + 示例流」何时重建：当前页、对比模式、对比页签，
// 以及总览页的搜索词。搜索词变化但当前控件页仍是同一页时不重建，避免每次
// 按键都重置示例自身的信号状态（搜索框在侧栏，也不受影响）。
type pageKey struct {
	page    string
	query   string
	compare int
	tab     int
}

// pageKey 读取 selected / query / compare / codeTab 信号并推导当前页：selected
// 被搜索过滤掉时回退到第一项，无结果时 page 为空（显示空提示）。
func (g *Gallery) pageKey() pageKey {
	selected := g.selected.Get()
	query := g.query.Get()
	if selected == homeName || selected == "" {
		return pageKey{page: homeName, query: query}
	}
	compare, tab := g.compare.Get(), g.codeTab.Get()
	list := g.filtered(query)
	for _, p := range list {
		if p.Name == selected {
			return pageKey{page: selected, compare: compare, tab: tab}
		}
	}
	if len(list) > 0 {
		return pageKey{page: list[0].Name, compare: compare, tab: tab}
	}
	return pageKey{page: "", compare: compare, tab: tab}
}

// mobileTopBar 窄屏顶栏：汉堡按钮打开导航抽屉，右侧亮暗一键切换，
// 中间显示当前页名。汉堡按钮 44×44（Apple HIG / Material 触控目标标准）；
// 亮暗切换提到顶栏：手机上最常用的操作一键直达，不再占用工具条一行。
func (g *Gallery) mobileTopBar() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bar := ui.Row().Style(style.Width(style.Fill), style.Height(t.Space(12)), style.Padding(0, t.Space(3)), style.Background(style.Palette.Surface), style.Align(style.Center), style.Gap(t.Space(2)), style.BorderWidth(1), style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border))
	bar.Children(func() {
		menu := ui.ButtonBase().Style(style.Width(t.Space(11)), style.Height(t.Space(11)), style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Center)).Label("打开导航")
		menu.Children(func() {
			ant.Icon(ant.Menu, ant.IconSizeDIP(t.Space(4.5)), ant.IconColor(style.Palette.Text))
		})
		menu.OnClick(func() {
			g.navOpen.Set(true)
		})
		// 页名跟随 selected 信号：窄屏切页不重建顶栏。
		ui.Text(func() string {
			k := g.pageKey()
			if k.page == "" {
				// 搜索无结果时与内容区的中性页头一致，不再显示旧页名。
				return "搜索结果"
			}
			if k.page == homeName {
				return "mygo-antdesign"
			}
			if zh := samples.PageZh(k.page); zh != "" {
				return zh
			}
			return k.page
		}).Style(style.FontSize(fontAt(t, 0.95)), style.FontWeight(600), style.TextColor(style.Palette.Text), style.SingleLine(true), style.Grow(1))

		// 亮暗切换收进顶栏（手机上最常用的操作一键直达，且不再占用工具条
		// 一行）：Large 档 40px 高（项高 36px），居中对齐 48px 顶栏。
		themeIdx := 0
		if g.dark.Peek() {
			themeIdx = 1
		}
		themeSeg := seg(themeIdx, []string{"亮", "暗"}, func(sel int) {
			g.dark.Set(sel == 1)
		}, ant.Size(ant.Large))
		// ant.Segmented 自带 AlignSelf(Start)（工具条里左对齐）；顶栏里要覆盖为
		// Center，否则 40px 高的控件贴在 48px 顶栏的上缘。
		themeSeg.Style(style.AlignSelf(style.Center))
	})
}

// navDrawer 窄屏导航抽屉：复用侧栏内容，宽度取视口 85%（上限 320、下限 232
// DIP），点任意导航项后自动关闭。关闭时 Drawer 不构建内容（DialogBase 在
// 信号为 false 时卸载内容），宽屏/关闭态零额外开销。
func (g *Gallery) navDrawer() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	w := c.Size().Peek().Width
	dw := w * 0.85
	if dw > 320 {
		dw = 320
	}
	if dw < 232 {
		dw = 232
	}
	// Drawer 内容区左右各 Padding(Space(6))；换算成 DrawerWidth 的主题单位数。
	inner := dw - t.Space(12)
	ant.Drawer(g.navOpen, "控件导航", func() {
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

// isASCIIPageName 报告页名是否为英文（antd 官网式「英文名 + 中文名」的双语
// 标题只适用于英文页名）。「IDE 风格」这类中文页名再并排中文名会变成
// 「IDE 风格 IDE 布局示例」的近义重复：标题 / 侧栏 / 首页卡片一律只显示
// 一个名称（PageZh 优先，即「IDE 布局示例」）。
func isASCIIPageName(name string) bool {
	for _, r := range name {
		if r > 127 {
			return false
		}
	}
	return true
}

// pageHeading 返回该页的单一显示标题：英文页名返回原名；非 ASCII 页名返回
// 其中文名（未收录时回落原名）。
func pageHeading(name string) string {
	if !isASCIIPageName(name) {
		if zh := samples.PageZh(name); zh != "" {
			return zh
		}
	}
	return name
}

// crumbLink 面包屑的可点祖先项：muted 文字 + hover 浅底 + 正常 focus 环。
func (g *Gallery) crumbLink(label string, onClick func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.ButtonBase().Style(style.Padding(0, t.Space(1)), style.Radius(t.Radius), style.Hover(style.Background(style.Palette.SurfaceHover))).Label(label)
	b.Children(func() {
		ui.Text(label).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.72)), style.SingleLine(true))
	})
	b.OnClick(onClick)
	return b
}

// crumbSep 面包屑的「 / 」分隔符；末项用正文色（antd Breadcrumb lastItemColor）。
func (g *Gallery) crumbSep() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Text(" / ").Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.72)))
}

// noMatchEmpty 是 Gallery 的搜索空态（首页与控件页共用）：与 ant.Empty 同形
// （56px 文件夹线性图标 + 说明），但说明文字用 TextMuted（0.65）而不是
// antd colorTextDescription（0.45，亮色 #878787 on #f5f5f5 = 3.08:1）。
// 图标纯装饰；文字达到 4.5:1 以上。
func (g *Gallery) noMatchEmpty() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(2)))
	col.Children(func() {
		ant.Icon(ant.Folder, ant.IconSizeDIP(t.Space(14)), ant.IconColor(style.Palette.TextMuted.Alpha(0.55)))
		ui.Text("未找到匹配的控件，试试其他关键词").Style(style.TextColor(style.Palette.TextMuted), style.FontSize(t.FontSize))
	})
	return col
}

// seg 渲染工具条上的分段控制器：Gallery 吃自己的狗粮，直接用 ant.Segmented。
// index 为当前选中下标（由 Gallery 状态推导，受控），用户切换时经 onChange
// 写回状态；选中信号是本次构建的局部信号，区域重建时按最新状态重新初始化。
// opts 追加选项（窄屏传 ant.Size(ant.Large) 保证触控目标 ≥40px）。
// 返回分段控件本身，调用方可追加对齐等样式（如窄屏顶栏居中）。
func seg(index int, labels []string, onChange func(sel int), opts ...ant.ControlOption) ui.Element {
	sel := ui.NewSignal(index)
	return ant.Segmented(sel, labels, append(opts, ant.OnChange(func() { onChange(sel.Peek()) }))...)
}

// toolGroup 控制条上的一组「标签 + 控件」。
func toolGroup(label string, body func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// NoShrink：空间不够时整组换行，而不是把标签压成「主…/尺…/对…」。
	group := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1)), style.NoShrink(true))
	group.Children(func() {
		ui.Text(label).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.75)), style.SingleLine(true), style.NoShrink(true))
		body()
	})
	return group
}

// toolGroupAfterDivider 给后续工具组带上自己的竖线：换行时竖线和组一起走，
// 不会留一根悬空的分隔线在上一行末尾（769–900 大尺寸会换行）。
// 未换行时与原「组 + Row gap(3) + VerticalDivider + Row gap(3) + 组」间距一致
// （dividers 自带左右 Space(2) margin）。
func toolGroupAfterDivider(label string, body func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	wrap := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(3)), style.NoShrink(true))
	wrap.Children(func() {
		ant.VerticalDivider()
		toolGroup(label, body)
	})
	return wrap
}

// header 右侧标题区：面包屑、标题、简介与工具条。
func (g *Gallery) header(k pageKey) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 桌面页头与总览使用同一水平留白 (t.Space(6)=24)：旧实现首页 40 / 控件页 16，
	// 从总览点进控件页时文字与卡片整体左移 24px；窄屏两者同为 16。
	padX := t.Space(6)
	if g.narrow() {
		padX = t.Space(4)
	}
	head := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(4), padX), style.Gap(t.Space(2)), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border))
	// 搜索无结果：中性「搜索结果」页头。旧实现会回退到未注册的
	// ControlPage{Gallery} 占位，显示 “Gallery Gallery”“组件总览 / / Gallery”
	// 和内部注册说明，既误导用户，又与移动端顶栏的旧页名矛盾。
	if k.page == "" {
		head.Children(func() {
			crumb := ui.Row().Style(style.Align(style.Center))
			crumb.Children(func() {
				g.crumbLink(homeName, func() {
					g.query.Set("")
					g.selected.Set(homeName)
					g.homeScroll.ScrollTo(0, 0)
					writeHashPage(homeName)
				})
				g.crumbSep()
				ui.Text("搜索").Style(style.TextColor(style.Palette.Text), style.FontSize(fontAt(t, 0.72)))
			})
			ui.Text("搜索结果").Style(style.FontSize(t.Rem(1.71)), style.FontWeight(600), style.TextColor(style.Palette.Text))
			ui.Text("没有与搜索词匹配的控件，试试更短的关键词，或清空搜索。").Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.9)))
			g.tools(true)
		})
		return
	}
	d, ok := pageByName(k.page)
	if !ok {
		// 未知页不画页头（不再用开发者占位）；内容区显示 Empty。
		return
	}

	head.Children(func() {
		// 面包屑：祖先可点（组件总览→回总览；分类→回总览并按该分类过滤），
		// 末项用正文色（antd Breadcrumb lastItemColor=colorText）；旧实现是
		// 一整段 TextMuted 静态文字，既无层级也无返回入口。
		crumb := ui.Row().Style(style.Align(style.Center))
		crumb.Children(func() {
			g.crumbLink(homeName, func() {
				g.query.Set("")
				g.selected.Set(homeName)
				g.homeScroll.ScrollTo(0, 0)
				g.codeTab.Set(0)
				writeHashPage(homeName)
			})
			g.crumbSep()
			cat := string(d.Category)
			g.crumbLink(cat, func() {
				g.query.Set(cat)
				g.selected.Set(homeName)
				g.homeScroll.ScrollTo(0, 0)
				g.codeTab.Set(0)
				writeHashPage(homeName)
			})
			g.crumbSep()
			ui.Text(pageHeading(d.Name)).Style(style.TextColor(style.Palette.Text), style.FontSize(fontAt(t, 0.72)))
		})

		title := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(2)))
		title.Children(func() {
			ui.Text(pageHeading(d.Name)).Style(style.FontSize(t.Rem(1.71)), style.FontWeight(600), style.TextColor(style.Palette.Text))
			if isASCIIPageName(d.Name) {
				zh := samples.PageZh(d.Name)
				if zh == "" || zh == d.Name {
					return
				}
				ui.Text(zh).Style(style.FontSize(t.Rem(1.14)), style.TextColor(style.Palette.TextMuted))
			}
		})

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
	t := ui.Untrack(c.Theme)
	if g.narrow() {
		g.toolsNarrow(t, withCompare)
		return
	}
	tools := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Margin(t.Space(1), 0, 0, 0))
	tools.Children(func() {
		// 769–960 或「大」尺寸下内容区会窄于三组控件：整组换行，标签不再
		// 被省略号截断（标签与控件都 NoShrink，见 toolGroup）。
		row1 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(3)), style.Wrap(true))
		row1.Children(func() {
			toolGroup("主题", func() {
				themeIdx := 0
				if g.dark.Peek() {
					themeIdx = 1
				}
				seg(themeIdx, []string{"亮", "暗"}, func(sel int) {
					g.dark.Set(sel == 1)
				})
			})
			// 尺寸一档同时决定密度与字号（小=紧凑+12 / 中=标准+14 /
			// 大=宽松+16），不再单独暴露密度与字号开关：参数越少越不容易
			// 调出「字号与密度打架」的组合。变化后重建根视图以重算度量。
			toolGroupAfterDivider("尺寸", func() {
				seg(int(g.size.Peek()), []string{"小", "中", "大"}, func(sel int) {
					g.size.Set(gallerySize(sel))
				})
			})
			// 并排对比（docs/06 F2）：单栏为常规示例流，亮暗/密度把当前
			// 示例上下分栏渲染，用页签切换示例，避免一屏塞满所有卡片。
			if withCompare {
				toolGroupAfterDivider("对比", func() {
					// compareNone / compareTheme / compareDensity 的 iota 顺序即下标。
					seg(g.compare.Peek(), []string{"单栏", "亮暗", "密度"}, func(sel int) {
						g.compare.Set(sel)
					})
				})
			}
		})
		row2 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(3)), style.Wrap(true))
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
	tools := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Margin(t.Space(1), 0, 0, 0))
	tools.Children(func() {
		row1 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(4)), style.Wrap(true))
		row1.Children(func() {
			toolGroup("尺寸", func() {
				seg(int(g.size.Peek()), []string{"小", "中", "大"}, func(sel int) {
					g.size.Set(gallerySize(sel))
				}, ant.Size(ant.Large))
			})
			if withCompare {
				toolGroup("对比", func() {
					seg(g.compare.Peek(), []string{"单栏", "亮暗", "密度"}, func(sel int) {
						g.compare.Set(sel)
					}, ant.Size(ant.Large))
				})
			}
		})
		row2 := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(4)), style.Wrap(true))
		row2.Children(func() {
			toolGroup("品牌色", func() {
				g.brandSwatches()
				// 触屏没有 hover：当前选中色的名称 + HEX 常显在色板右侧，
				// 不让有视力用户（尤其色觉障碍）只能靠猜色点。
				name, hex := brandChoice(g.brand.Peek())
				ui.Text(name+" "+hex).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.72)), style.SingleLine(true))
			})
		})
	})
}

// brandChoice 把 brand 信号值映射成展示用的「名称 #HEX」：空值 = 默认拂晓蓝。
func brandChoice(brand string) (name, hex string) {
	if brand == "" {
		return brandColors[0].name, brandColors[0].hex
	}
	for _, bc := range brandColors {
		if bc.hex == brand {
			return bc.name, bc.hex
		}
	}
	return brand, brand
}

// brandSwatches 品牌色色板（宽屏/窄屏工具条共用）。窄屏（触屏）加大到
// 36px 并把间距拉开到 8px：20px 的色块手指几乎点不中，36px+8px 间距达到
// 44px 的触控间距标准。点击后写 brand 信号并刷新主题（重建根视图）。
// swatchInk 返回色块上对勾的颜色：白勾与色块对比度不足 3:1（如青柠
// #13c2c2 仅 2.21:1）时用深色勾，其余保持 antd ColorPicker 的白色对勾。
func swatchInk(bg style.Color) style.Color {
	ink := style.Hex("#fff")
	if contrastRatio(ink, bg) < 3 {
		ink = style.Hex("#000")
	}
	return ink
}

func (g *Gallery) brandSwatches() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	touch := g.narrow()
	gap := t.Space(1)
	swatch := t.Space(5)
	if touch {
		gap = t.Space(2)
		swatch = t.Space(9)
	}
	swatches := ui.Row().Style(style.Align(style.Center), style.Gap(gap)).Role(ui.RoleGroup).Label("品牌色")
	// 当前品牌色在本次构建读取一次：点击会触发主题重建。
	brand := g.brand.Peek()
	swatches.Children(func() {
		for i, bc := range brandColors {
			// 第一个色板（拂晓蓝）即 antd 默认：选中它等于清空覆盖，
			// 跟随主题预设（暗色自动切 #1668dc）。
			on := (i == 0 && brand == "") || brand == bc.hex
			attrs := []style.Attr{
				style.Width(swatch), style.Height(swatch), style.Radius(swatch / 2), style.Background(style.Hex(bc.hex)), style.Align(style.Center), style.Justify(style.Center),
				// hover 反馈对齐 antd ColorPicker 预设：外圈出现一道柔和描边环。
				style.Hover(style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: style.Palette.Text.Alpha(0.28)})),
			}
			if on {
				// 选中态对齐 antd ColorPicker：白色对勾 + 1px 描边环。
				attrs = append(attrs, style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: style.Palette.Border}))
			}
			// 选中态进入可访问树：toggle button + Checked（aria-pressed 等价物）。
			// 可见提示：悬停 600ms 出「拂晓蓝 #1677ff」；仅有色点的界面无法
			// 让有视力用户（尤其色觉障碍）知道名称与 HEX，朗读名也一并保留。
			sw := ui.ButtonBase().Style(attrs...).Label("品牌色·" + bc.name).Role(ui.RoleToggleButton).Checked(on).Tooltip(bc.name + " " + bc.hex)
			sw.Children(func() {
				if on {
					// 白勾在浅色块上不足 3:1（青柠 #13c2c2 仅 2.21:1）时改用深色勾；
					// 亮色块（白勾 ≥3:1）仍保持 antd 的白色对勾。
					ant.Icon(ant.Check, ant.IconSizeDIP(t.Space(2.5)), ant.IconColor(swatchInk(style.Hex(bc.hex))))
				}
			})
			sw.OnClick(func() {
				if i == 0 {
					g.brand.Set("")
				} else {
					g.brand.Set(bc.hex)
				}
			})
		}
	})
}

// content 右侧内容区：对齐 antd 组件文档页的结构——该控件全部示例
// 竖排为一张张 demo 卡片（标题 + 描述 + 居中实时预览 + 底部操作条），
// 代码默认收起，点「展开代码」就地展开（懒加载编辑器，不展开不构建）。
// 整页放进滚动容器，内容自然高、卡片永远完整显示。
func (g *Gallery) content(k pageKey) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	d, ok := pageByName(k.page)
	if !ok {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(t.Space(4))).Children(func() {
			g.noMatchEmpty()
			// 空态给出可执行的下一步：清空搜索回到之前的控件页（搜索词为空时
			// 页面本来就不会走到这里）。
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
				ant.Button("清空搜索条件", ant.OnClick(func() { g.query.Set("") }))
			})
		})
		return
	}

	// 注意：不能同时 Width(Fill) + Height(Fill)——Height(Fill) 取父容器「全高」，
	// 而父列上方还有 header，会让滚动视口向下超出窗口约 header 的高度，导致
	// 滚动条到极限时最后一张卡片仍被窗口底边裁掉。用 Width(Fill) + Grow 取
	// 「剩余高度」。
	root := ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.Shrink(1))
	// 预览页的滚动位置按控件页保存在 Gallery 持有的 ui.ScrollState 上
	// （ui.NewScrollState + TrackScroll，而不是控件局部状态）：切页 / 主题
	// 重建时互不干扰，测试可直接读取 MaxY() 断言可滚动范围。
	scroll := g.scrollFor(d.Name)
	root.Children(func() {
		pane := ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Grow(1)).TrackScroll(scroll)
		pane.Children(func() {
			// NoShrink(true)：内容高于视口时不要把整列压扁（否则卡片被挤矮、
			// 内容溢出卡片绘制，滚动到底也看不到卡片底部）。
			// 底部多留 Space(8)：FloatButton 这类固定浮层会压住最后一张卡的
			// 操作条，滚到底时留出安全区。
			padX := t.Space(6)
			if g.narrow() {
				padX = t.Space(4)
			}
			col := ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(t.Space(4), padX, t.Space(24), padX), style.Gap(t.Space(4))) // 底部安全区 96px：固定的悬浮按钮占底部 48 + 40 = 88px，留少了会压住最后一张卡的操作条
			col.Children(func() {
				// 对比模式：一次只展示当前示例（亮暗/密度上下分栏），
				// 示例用页签切换；页签绑定 Gallery 的 codeTab 信号，点击后
				// pageKey 变化，本区域按新页签重建示例。
				if k.compare != compareNone {
					n := len(d.Samples)
					idx := k.tab
					if idx < 0 || idx >= n {
						idx = 0
					}
					titles := make([]ant.TabItem, n)
					for i, smp := range d.Samples {
						titles[i] = ant.Tab(smp.Title)
					}
					// 页签数量多（如 Button 12 个示例）或窄屏时一行放不下：
					// 换行排布，页签不被右缘裁切、后面的示例仍可点到。
					ant.Tabs(g.codeTab, titles, ant.TabsWrap())
					if n > 0 {
						g.demoCard(d.Name, idx, d.Samples[idx], true)
					}
					return
				}
				for i := range d.Samples {
					g.demoCard(d.Name, i, d.Samples[i], i == 0)
				}
			})
		})
	})
}

// demoCard 一张示例卡片（对齐 antd demo-block）：标题 + 描述 + 居中
// 实时预览 + 底部操作条（复制代码 / 展开代码）。代码区懒加载：展开时
// 才构建编辑器，收起时卸载（不展开不构建）。
// 窄屏（手机）收紧水平内边距（标题区 / 预览区各 16px，桌面 32px）并放大
// 操作条按钮（Middle 32px，桌面 Small 24px）——手机宽度金贵，且触屏上
// 24px 的按钮点不中。
// bindSkip 为 true 时，本卡首个操作（复制代码）是侧栏「跳到示例内容」的
// 焦点目标（FocusBind）：单栏取首卡；对比模式取当前展示的那张卡。
func (g *Gallery) demoCard(page string, index int, smp samples.Sample, bindSkip bool) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	narrow := g.narrow()
	key := sampleKey(page, index)
	panel := ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Background(style.Palette.Surface), style.Radius(t.Radius+t.Space(0.5)), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: style.Palette.Text.Alpha(0.04)}))
	panel.Children(func() {
		// 标题 + 描述（antd demo 卡片头部，左对齐）。
		headPad := t.Space(8)
		if narrow {
			headPad = t.Space(4)
		}
		head := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(5), headPad, 0, headPad), style.Gap(t.Space(1)))
		head.Children(func() {
			ui.Textf("%02d. %s", index+1, smp.Title).
				Style(style.FontSize(t.Rem(1.0)), style.FontWeight(600), style.TextColor(style.Palette.Text))
			if smp.Description != "" {
				ui.Text(smp.Description).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(fontAt(t, 0.82)))
			}
		})

		// 实时预览：内边距 + 内容自身高度（antd demo 预览区同为内容自适应，
		// 不设固定高度，否则高内容会溢出卡片、滚动到底也看不到卡片底部）。
		bodyPad := t.Space(8)
		if narrow {
			bodyPad = t.Space(4)
		}
		body := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(6), bodyPad))
		body.Children(func() {
			// 对比模式由 pageKey 驱动重建，这里读一次当前值即可。
			switch g.compare.Peek() {
			case compareTheme:
				// 两个子面板上下排列（各占一半面板高度）；高度用固定上限
				// t.Space(100)（标准档 400px → 每栏约 196px），各自内容超出时
				// 由 comparePane 内部的 Scroll 滚动。此前 Height(Fill) 在内容自适应
				// 的 body 里等于内容高：Table/Upload 的暗色栏与第二栏落到首屏外，
				// “各占一半、面板内滚动”从未成立。
				col := ui.Column().Style(style.Width(style.Fill), style.Height(t.Space(100)), style.Gap(t.Space(2)))
				col.Children(func() {
					g.comparePane("亮色", g.tokenOf(false, g.density.Peek()), smp.View)
					g.comparePane("暗色", g.tokenOf(true, g.density.Peek()), smp.View)
				})
			case compareDensity:
				col := ui.Column().Style(style.Width(style.Fill), style.Height(t.Space(100)), style.Gap(t.Space(2)))
				col.Children(func() {
					g.comparePane("标准密度", g.densityCompareToken(g.dark.Peek(), ant.Comfortable), smp.View)
					g.comparePane("紧凑密度", g.densityCompareToken(g.dark.Peek(), ant.Compact), smp.View)
				})
			default:
				if narrow {
					// 窄屏：预览放进双向滚动容器（antd 文档的 demo 预览区同为
					// overflow: auto）。Transfer、宽表格这类内容超出手机屏宽
					// 的示例不再被卡片右缘裁掉：手指左右拖动即可看到其余部分；
					// 预览的高度就是内容的高度（没有竖向滚动范围），竖向拖动
					// 仍由外层页面滚动接管。
					pane := ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Width(style.Fill), style.NoShrink(true))
					pane.TrackScroll(g.previewScrollFor(page, index))
					pane.Children(func() { g.demoHost(smp, true) })
					return
				}
				g.demoHost(smp, false)
			}
		})

		// 展开的代码区（懒加载）：展开时才构建编辑器，收起即卸载；显隐与
		// 操作条文案由 expanded 集合经 ui.Show 跟随，不重建示例预览。
		ui.Show(func() bool { return g.expanded.Has(key) }, func() {
			g.codeView(key, smp)
		})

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
		// style.Padding 的顺序是 top, right, bottom, left。此前把 footPadEnd
		// 传到了 left：FloatButton 页右侧避让区（到右缘 112px）从未生效，
		// 固定浮钮会压住「展开代码」。
		foot := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(2), footPadEnd, t.Space(2), footPadX), style.Justify(style.End), style.Align(style.Center), style.Gap(t.Space(3)), style.BorderWidth(1), style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.Border))
		btnSize := ant.Size(ant.Small)
		if narrow {
			btnSize = ant.Size(ant.Middle)
		}
		foot.Children(func() {
			copyBtn := ant.Button("复制代码", btnSize, ant.ButtonText(), ant.OnClick(func() {
				c.WriteClipboard(smp.Code)
				c.Toast("代码已复制")
			}))
			if bindSkip {
				// 键盘「跳到示例内容」的目标；焦点移走时 FocusBind 自行复位。
				copyBtn.FocusBind(g.skipFocus, 1)
			}
			// 展开后「收起代码」移到代码区顶部（见 codeView），不再留在会被
			// 长代码推走的 footer；这里只保留未展开时的「展开代码」。
			ui.Show(func() bool { return !g.expanded.Has(key) }, func() {
				ant.Button("展开代码", btnSize, ant.ButtonText(), ant.OnClick(func() {
					g.expanded.Add(key)
				}))
				ant.Icon(ant.Down, ant.IconSizeDIP(t.Space(3)), ant.IconColor(style.Palette.TextMuted))
			})
		})
	})
}

// sampleKey 返回示例在 Gallery.expanded 集合里的键：控件页名 + 示例下标。
// 同一控件页可能有同名示例（如 ColorPicker 页的输入框 / 缺口控件各有一个
// 「取色块」），不能用标题当唯一键，否则展开一张卡会联动展开同名的另一张。
func sampleKey(page string, index int) string {
	return fmt.Sprintf("%s|%d", page, index)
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
// 滚动。视口宽度用样式绑定跟随窗口尺寸（窄屏旋转 / 改窗口宽度时仍成立）。
func (g *Gallery) demoHost(smp samples.Sample, inPane bool) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	var host ui.Element
	if smp.Fill {
		// Fill 示例需要一块有确定高度的画布：预览区高度由内容决定时，
		// 子级的 .Fill() 只能拿到内容高度，IDE 这类布局示例会被压成一条
		// （代码区被裁掉、状态栏不可见）。
		host = ui.Column().Style(style.Width(style.Fill), style.Height(t.Space(100)), style.NoShrink(true))
	} else {
		host = ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Align(style.Start))
	}
	if inPane {
		host = host.Style(style.MinWidth(func() style.Length {
			minW := previewMinWidth(c.Size().Get().Width, t)
			// 画布型示例（Fill，如 IDE 布局）内部有固定宽度的侧栏 / 大纲，
			// 窄屏把宿主压到视口宽会把编辑区挤成一条、右侧大纲被推出卡片：
			// 保留 560 左右的最小宽度，手机端横向拖动查看完整布局。
			if smp.Fill {
				if fillMin := t.Space(140); fillMin > minW {
					minW = fillMin
				}
			}
			return style.Px(minW)
		}))
	}
	host.Children(func() {
		smp.View()
	})
}

// previewMinWidth 窄屏预览视口的宽度：窗口宽 − 页面左右内边距 − 卡片边框 −
// 预览区左右内边距（与 demoCard 窄屏分支的取值一一对应：页面 Space(4) +
// 预览 Space(4)）。
func previewMinWidth(w float32, t *ui.Theme) float32 {
	return w - 2*(t.Space(4)+t.Space(4)) - 2
}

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
	st := ui.NewScrollState()
	g.previewScrolls[key] = st
	return st
}

// codeView 展开的示例代码区：完整源码（FitContent 自适应行数），编辑器
// 状态仅随展开的代码区存在——收起时 Show 分支卸载、不保留；再次展开重建。
// 窄屏收紧水平内边距（16px，桌面 24px）。
//
// 「收起代码」放在代码区顶部（用户点「展开代码」的位置附近）：此前它在
// footer，被 FitContent 的长代码推到首屏外（IDE 风格 108 行 +2432px）。
// 编辑器内容另设 MaxHeight（t.Space(120)）并在代码区内滚动，限制展开造成
// 的页面增高。key 用于收起（与 footer 的展开按钮共用）。
func (g *Gallery) codeView(key string, smp samples.Sample) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	narrow := g.narrow()
	codePadX := t.Space(6)
	if narrow {
		codePadX = t.Space(4)
	}
	// 先算局部主题再画外框：亮色把容器色提到页面底色（灰底代码块），暗色
	// 把页面底色提到容器色（#141414）。etk.BgLayout 同时供外框与编辑器使用，
	// 暗色不再出现 16px 的纯黑边框（此前外框先用了原 token 的 #000）。
	etk := g.token()
	if t.Dark {
		etk.BgLayout = etk.BgContainer
	} else {
		etk.BgContainer = etk.BgLayout
	}
	area := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(4), codePadX), style.Background(etk.BgLayout))
	area.Children(func() {
		btnSize := ant.Size(ant.Small)
		if narrow {
			btnSize = ant.Size(ant.Middle)
		}
		// Sticky：页面外层滚动时「收起代码」条贴在内容视口顶部（背景与代码区
		// 同色，盖住滚到下面的代码），用户不必滚回来找收起入口。
		bar := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.End), style.Gap(t.Space(2)), style.Padding(0, 0, t.Space(2), 0), style.Position(style.Sticky), style.Top(0), style.ZIndex(2), style.Background(etk.BgLayout))
		bar.Children(func() {
			ant.Button("收起代码", btnSize, ant.ButtonText(), ant.OnClick(func() {
				g.expanded.Delete(key)
			}))
			ant.Icon(ant.Up, ant.IconSizeDIP(t.Space(3)), ant.IconColor(style.Palette.TextMuted))
		})
		buf := editor.NewBuffer(smp.Code)
		// 示例代码均为 Go：设置语言启用语法高亮。
		buf.SetLanguage(editor.LanguageNamed("go"))
		st := &editor.State{
			Buffer:       buf,
			ReadOnly:     true,
			NoActiveLine: true,
			FitContent:   true,
			// 长行（如内联 SVG 字符串）在编辑器宽度处换行，而不是被右缘硬裁切。
			SoftWrap: true,
		}
		// 编辑器内容超过 t.Space(120) 时在代码区内部滚动；不拷贝 ui.Theme
		// 结构体（会使编辑器渲染异常），必须走 AntToken → ant.Sub 正规通道。
		ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(120))).Children(func() {
			ant.Sub(etk).Style(style.Width(style.Fill)).Children(func() {
				// GC-08：亮色 GitHub 默认注释 #6e7781 在 #f5f5f5 上仅 4.17:1；
				// 用局部 editor 主题把注释覆为 #57606a（≥5.8:1），暗色保持
				// 默认 #8b949e（5.99:1）。必须先进入 ant.Sub 再取当前主题，
				// 让背景 / 文字与代码区实际底色一致。
				st.Theme = editorThemeFor(ui.Untrack(ui.Current().Theme))
				ant.CodeEditor(st).Style(style.Width(style.Fill))
			})
		})
	})
}

// codeCommentColor 是代码注释 token 在 Gallery 代码区里的颜色：亮色比
// GitHub 默认 #6e7781 更深（在 #f5f5f5 上 4.17→≥4.5:1）；暗色沿用默认。
func codeCommentColor(dark bool) style.Color {
	if dark {
		return style.Hex("#8b949e")
	}
	return style.Hex("#57606a")
}

// editorThemeFor 生成 Gallery 代码区使用的局部 editor 主题：默认 GitHub 配色，
// 仅覆写注释 token 的对比度（其余 token 保持 MyGo 默认；暗色不回归）。
func editorThemeFor(t *ui.Theme) *editor.Theme {
	th := editor.DefaultTheme(t)
	th.Tokens[editor.TokenComment].Color = codeCommentColor(t.Dark)
	return th
}
