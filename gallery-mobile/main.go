// Gallery 移动端入口（docs/design/16 §8.2）：ant-mobile 控件示例在手机
// 视口（390×844 逻辑分辨率）中渲染，以真实手机应用形态呈现——顶部 NavBar
// + 底部 TabBar 导航 + 内容滚动区；桌面上以同尺寸窗口预览，Web/WASM 与
// iOS / Android 构建用 mygo -platform 构建到真机 / 模拟器。
//
// 与旧版「左列分组导航 + 手机外框」的区别：
//
//  1. 整个窗口即手机视口，不再套桌面侧栏与外框边框；
//
//  2. 导航用 antmobile.TabBar（5 个页签：总览 / 状态 / 布局 / 输入 / 反馈），
//     顶栏用 antmobile.NavBar 显示当前分组标题 + 亮暗切换按钮；
//
//  3. 新增「状态」页（MobileStates）：把每个控件的所有交互状态（默认 / 按压 /
//     禁用 / 加载 / 选中 / 半选 / 错误 / 边界 / 加载态开关等）并排展示，
//     一屏看清每个控件的每个状态。
//
//     go run ./gallery-mobile
package main

import (
	"log"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	mobiledemo "github.com/lishuangquan1987/mygo-antdesign/v2/samples/mobile"
)

// version 由发布流水线注入。
var version = "dev"

// phoneW / phoneH 手机视口尺寸（iPhone 14/15 逻辑分辨率）；桌面预览窗口
// 按此尺寸开窗，Android / iOS 构建下由系统决定实际分辨率，布局用 Fill 适配。
const (
	phoneW = 390
	phoneH = 844
)

// pageBg 页面底色：antd-mobile 的 Box 灰底（亮 #f5f5f5 / 暗 #0a0a0a，
// token.go 真源），随窗口亮暗主题自动解析。卡片用 s.Palette.Background
// 白底形成层次；ui.Palette 无 Box 语义，故从 antmobile Light/Dark 工厂取值。
var pageBg = s.LightDark(antmobile.Light().Box, antmobile.Dark().Box)

func main() {
	log.Printf("mygo-antdesign Gallery Mobile %s", version)
	mygo.App.SetLocale("zh-Hans")

	// 注册移动端示例分组（主题在 View 构建期内 Apply——MyGo 的 Apply 需要
	// 窗口上下文）。
	for _, d := range mobiledemo.MobileDemos() {
		samples.Register(d)
	}

	g := NewMobileGallery()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Gallery Mobile " + version,
			Width:   phoneW,
			Height:  phoneH,
			Content: ui.View(g.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// tabItem 底部页签项定义。
type tabItem struct {
	title string
	icon  func() string // antmobile 图标 SVG 常量
}

// mobileTabs 底部页签（顺序即 contentTabs 下标）。
var mobileTabs = []tabItem{
	{"总览", func() string { return antmobile.IconAppOutline }},
	{"状态", func() string { return antmobile.IconCheckOutline }},
	{"布局", func() string { return antmobile.IconAppstoreOutline }},
	{"输入", func() string { return antmobile.IconFileOutline }},
	{"反馈", func() string { return antmobile.IconSoundOutline }},
}

// contentTab 每个页签对应的示例分组（与 mobileDemos 注册顺序对应）。
// 总览 = 全部分组列表；状态 = 状态矩阵页；其余映射到注册表分组下标。
func contentTab(idx int) (title string, demoIdx int) {
	switch idx {
	case 0:
		return "总览", -2 // 全部分组入口列表
	case 1:
		return "状态矩阵", -1 // 状态矩阵页
	default:
		demos := samples.All()
		// 页签 2..4 依次映射注册表分组 0..（分组不足时夹取）。
		demoIdx := idx - 2
		if demoIdx >= len(demos) {
			demoIdx = len(demos) - 1
		}
		if demoIdx < 0 {
			demoIdx = 0
		}
		return demos[demoIdx].Name, demoIdx
	}
}

// MobileGallery 移动端示例应用：手机形态导航（NavBar + TabBar）。
type MobileGallery struct {
	// dark 是否暗色主题；切换后重建根视图（同桌面 Gallery 的 themeRev）。
	dark     *ui.Signal[bool]
	themeRev *ui.Signal[int]
	// tab 当前底部页签下标。
	tab *ui.Signal[int]
	// page 当前展示的分组下标（-2 = 总览列表，-1 = 状态矩阵，>=0 = 注册表分组）。
	page *ui.Signal[int]
}

// NewMobileGallery 构造移动端示例应用。
func NewMobileGallery() *MobileGallery {
	return &MobileGallery{
		dark:     ui.NewSignal(false),
		themeRev: ui.NewSignal(0),
		tab:      ui.NewSignal(0),
		page:     ui.NewSignal(-2),
	}
}

// View 渲染根视图：dark 信号变化 → 重新 Apply 并重建根（与桌面 Gallery
// 的 ui.Watch + DynamicOn 同一机制；MyGo 的 Apply 需要窗口上下文）。
func (g *MobileGallery) View() {
	ui.Watch(g.dark.Get, func(dark, _ bool) {
		if dark {
			antmobile.Apply(antmobile.Dark())
		} else {
			antmobile.Apply(antmobile.Light())
		}
		g.themeRev.Update(func(n int) int { return n + 1 })
	})
	ui.DynamicOn(g.themeRev.Get, func(int) {
		g.root()
	})
}

// root 构建手机形态根布局：NavBar（标题 + 亮暗切换）+ 内容滚动区 + TabBar。
func (g *MobileGallery) root() {
	// 页面底色用 Box 灰底（pageBg），卡片用 Background 白底形成层次。
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pageBg))
	root.Children(func() {
		// 顶部导航栏：当前页标题 + 亮暗切换。
		// page 信号变化时 ui.Dynamic 整体重建导航栏（标题与返回按钮跟随当前页）。
		ui.Dynamic(func() {
			antmobile.NavBar(g.pageTitle(),
				antmobile.NavBarBack(g.page.Get() != -2),
				antmobile.NavBarBackText("总览"),
				antmobile.NavBarOnBack(func() { g.page.Set(-2) }),
				antmobile.NavBarRight(func() {
					tbtn := ui.ButtonBase().Style(s.Padding(4, 8), s.Radius(6))
					tbtn.Children(func() {
						ui.Text(func() string {
							if g.dark.Get() {
								return "亮"
							}
							return "暗"
						}).Style(s.FontSize(13))
					})
					tbtn.OnClick(func() { g.dark.Set(!g.dark.Peek()) })
				}),
			)
		})

		// 中间内容区：示例内容在滚动区内展示。
		content := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
		content.Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1)).Children(func() {
				ui.Dynamic(func() {
					g.content()
				})
			})
		})

		// 底部页签。
		antmobile.TabBar(g.tab, tabItems(), antmobile.TabBarOnChange(func(i int) {
			g.tab.Set(i)
			// 切页签恢复该页签的默认页：状态页签 → 状态矩阵，其余 → 对应分组。
			switch i {
			case 1:
				g.page.Set(-1)
			default:
				_, demoIdx := contentTab(i)
				g.page.Set(demoIdx)
			}
		}))

	})
}

// tabItems 把 tabItem 定义转为 TabBar 的 items。
func tabItems() []antmobile.TabBarItem {
	items := make([]antmobile.TabBarItem, len(mobileTabs))
	for i, it := range mobileTabs {
		icon := it.icon
		items[i] = antmobile.TabBarItem{
			Title: it.title,
			Icon:  func() { antmobile.Icon(icon(), antmobile.IconSizeDIP(22)) },
		}
	}
	return items
}

// content 页签内容分发：总览列表 / 状态矩阵 / 分组示例页。
// pageTitle 当前页标题（总览 / 状态矩阵 / 分组名）。
func (g *MobileGallery) pageTitle() string {
	idx := g.page.Get()
	if idx == -1 {
		return "状态矩阵"
	}
	if idx >= 0 {
		demos := samples.All()
		if idx < len(demos) {
			return demos[idx].Name
		}
	}
	return "总览"
}

func (g *MobileGallery) content() {
	idx := g.page.Get()
	if idx == -2 {
		g.overviewPage()
		return
	}
	if idx == -1 {
		renderStatesPage()
		return
	}
	demos := samples.All()
	if idx >= len(demos) {
		idx = 0
	}
	renderDemoPage(&demos[idx])
}

// overviewPage 总览：全部分组入口 + 每个示例卡片标题，点按进入对应分组页。
func (g *MobileGallery) overviewPage() {
	demos := samples.All()
	page := ui.Column().Style(s.Padding(16), s.Gap(12), s.AlignSelf(s.Stretch), s.Width(s.Fill))
	page.Children(func() {
		ui.Text("ant-mobile 控件示例").Style(s.FontWeight(700), s.FontSize(20), s.TextColor(s.Palette.Text))
		ui.Text("Ant Design Mobile v5.43 规范 · MyGo 原生渲染").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		// 状态矩阵入口。
		card := ui.ButtonBase().Style(
			s.Background(s.Palette.Background), s.Radius(12), s.Padding(14, 12),
			s.Gap(4), s.AlignSelf(s.Stretch), s.Width(s.Fill),
		)
		card.Children(func() {
			ui.Text("状态矩阵").Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
			ui.Text("每个控件的所有交互状态并排展示").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		card.OnClick(func() { g.page.Set(-1) })

		for i := range demos {
			d := &demos[i]
			idx := i
			card := ui.ButtonBase().Style(
				s.Background(s.Palette.Background), s.Radius(12), s.Padding(14, 12),
				s.Gap(4), s.AlignSelf(s.Stretch), s.Width(s.Fill),
			)
			card.Children(func() {
				ui.Text(d.Name).Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
				ui.Text(d.Summary).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			card.OnClick(func() { g.page.Set(idx) })
		}
	})
}

// renderDemoPage 分组示例页：逐卡片渲染示例（标题 + 说明 + 实时预览）。
func renderDemoPage(d *samples.WidgetDemo) {
	page := ui.Column().Style(s.Padding(16), s.Gap(16), s.AlignSelf(s.Stretch), s.Width(s.Fill))
	page.Children(func() {
		ui.Text(d.Summary).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		for i := range d.Samples {
			smp := &d.Samples[i]
			card := ui.Column().Style(
				s.Background(s.Palette.Background),
				s.Radius(12),
				s.Padding(12),
				s.Gap(8),
				s.AlignSelf(s.Stretch),
				s.Width(s.Fill),
			)
			card.Children(func() {
				ui.Text(smp.Title).Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
				if smp.Description != "" {
					ui.Text(smp.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
				body := ui.Box().Style(s.AlignSelf(s.Stretch), s.Width(s.Fill))
				body.Children(smp.View)
			})
		}
	})
}
