// Gallery 移动端入口（docs/design/16 §8.2）：ant-mobile 控件示例在手机
// 视口（390×844 逻辑分辨率）中渲染，以真实手机应用形态呈现——顶部 NavBar
// + 底部 TabBar 导航 + 内容滚动区；桌面上以同尺寸窗口预览，Web/WASM 与
// iOS / Android 构建用 mygo -platform 构建到真机 / 模拟器。
//
// 导航层级对齐 mobile.ant.design 官网（如 /zh/components/button）：
//
//	总览（按官方分类分组）→ 分类页（控件清单）→ 控件页（该控件的全部
//	示例 / 变体 / 状态逐块展示）。samples/mobile 的每个示例都标注了
//	Page（控件页名，如 "M-Button"）与 Category（官方分类），导航由此
//	生成，不硬编码控件清单。
//
// 另有「状态」页（states.go）：所有控件的所有交互状态平铺，供快速目检。
//
//	go run ./gallery-mobile
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
		sample.Register(d)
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

// mobileTabs 底部页签：总览（分类索引）+ 状态矩阵 + 三个大类的快捷入口
// （展示 / 录入 / 反馈）；通用、布局、导航、其他分类从总览进入。
var mobileTabs = []tabItem{
	{"总览", func() string { return antmobile.IconAppOutline }},
	{"状态", func() string { return antmobile.IconCheckOutline }},
	{"展示", func() string { return antmobile.IconPicturesOutline }},
	{"录入", func() string { return antmobile.IconFileOutline }},
	{"反馈", func() string { return antmobile.IconSoundOutline }},
}

// catOrder 分类展示顺序（对齐 antd-mobile 官网组件总览的分组顺序）。
var catOrder = []sample.Category{
	sample.CatGeneral,
	sample.CatLayout,
	sample.CatNav,
	sample.CatDisplay,
	sample.CatInput,
	sample.CatFeedback,
	sample.CatOther,
}

// MobileGallery 移动端示例应用：手机形态导航（NavBar + TabBar）。
type MobileGallery struct {
	// dark 是否暗色主题；切换后重建根视图（同桌面 Gallery 的 themeRev）。
	dark     *ui.Signal[bool]
	themeRev *ui.Signal[int]
	// tab 当前底部页签下标。
	tab *ui.Signal[int]
	// page 当前页面键："home"（总览）/ "states"（状态矩阵）/
	// "cat:<分类>"（分类的控件清单）/ "comp:<Page>"（控件详情页）。
	page *ui.Signal[string]
	// expanded 示例代码展开状态（key = 控件页|示例标题；切页不重置）。
	expanded *ui.Set[string]
}

// NewMobileGallery 构造移动端示例应用。
func NewMobileGallery() *MobileGallery {
	return &MobileGallery{
		dark:     ui.NewSignal(false),
		themeRev: ui.NewSignal(0),
		tab:      ui.NewSignal(0),
		page:     ui.NewSignal("home"),
		expanded: ui.NewSet[string](),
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
				antmobile.NavBarBack(g.page.Get() != "home"),
				antmobile.NavBarBackText("返回"),
				antmobile.NavBarOnBack(g.back),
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
		antmobile.TabBar(g.tab, tabItems(), antmobile.TabBarOnChange(g.selectTab))
	})
}

// selectTab 页签点击：恢复该页签的默认页。
func (g *MobileGallery) selectTab(i int) {
	g.tab.Set(i)
	switch i {
	case 1:
		g.page.Set("states")
	case 2:
		g.page.Set("cat:" + string(sample.CatDisplay))
	case 3:
		g.page.Set("cat:" + string(sample.CatInput))
	case 4:
		g.page.Set("cat:" + string(sample.CatFeedback))
	default:
		g.page.Set("home")
	}
}

// back 返回上一级：控件页 → 其分类页 → 总览；分类 / 状态页 → 总览。
func (g *MobileGallery) back() {
	p := g.page.Get()
	if comp, ok := strings.CutPrefix(p, "comp:"); ok {
		if cat, found := compCategory(comp); found {
			g.page.Set("cat:" + string(cat))
			return
		}
	}
	g.page.Set("home")
}

// pageTitle 当前页标题。
func (g *MobileGallery) pageTitle() string {
	p := g.page.Get()
	if comp, ok := strings.CutPrefix(p, "comp:"); ok {
		return compDisplayName(comp)
	}
	if cat, ok := strings.CutPrefix(p, "cat:"); ok {
		return cat
	}
	if p == "states" {
		return "状态矩阵"
	}
	return "总览"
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

// compEntry 一个控件页条目：Page 键（如 "M-Button"）+ 分类 + 该控件的
// 全部示例（同一控件页可能跨分组出现，按注册顺序收集）。
type compEntry struct {
	page     string
	category sample.Category
	samples  []*sample.Sample
}

// compDisplayName 控件页显示名：去掉 "M-" 前缀（对齐官网 URL 风格 Button）。
func compDisplayName(page string) string {
	return strings.TrimPrefix(page, "M-")
}

// pageOf 示例的控件页键（Page 留空时沿用分组名）。
func pageOf(smp *sample.Sample, demoName string) string {
	if smp.Page != "" {
		return smp.Page
	}
	return demoName
}

// compCategory 查控件页所属分类（首个出现所在分组的分类）。
func compCategory(page string) (sample.Category, bool) {
	for _, d := range sample.All() {
		for i := range d.Samples {
			if pageOf(&d.Samples[i], d.Name) == page {
				return d.Category, true
			}
		}
	}
	return "", false
}

// catComponents 某分类下的控件页清单（按注册顺序去重；每个控件页收集
// 全部示例）。
func catComponents(cat sample.Category) []*compEntry {
	all := sample.All()
	var out []*compEntry
	seen := map[string]bool{}
	for _, d := range all {
		if d.Category != cat {
			continue
		}
		for i := range d.Samples {
			page := pageOf(&d.Samples[i], d.Name)
			if seen[page] {
				continue
			}
			seen[page] = true
			e := &compEntry{page: page, category: cat}
			for _, d2 := range all {
				for j := range d2.Samples {
					if pageOf(&d2.Samples[j], d2.Name) == page {
						e.samples = append(e.samples, &d2.Samples[j])
					}
				}
			}
			out = append(out, e)
		}
	}
	return out
}

// content 页面分发：总览 / 分类 / 控件页 / 状态矩阵。
func (g *MobileGallery) content() {
	p := g.page.Get()
	if comp, ok := strings.CutPrefix(p, "comp:"); ok {
		g.componentPage(comp)
		return
	}
	if cat, ok := strings.CutPrefix(p, "cat:"); ok {
		g.categoryPage(sample.Category(cat))
		return
	}
	if p == "states" {
		renderStatesPage()
		return
	}
	g.homePage()
}

// rowCountText 示例数文案。
func rowCountText(n int) string {
	if n == 1 {
		return "1 个示例"
	}
	return fmt.Sprintf("%d 个示例", n)
}

// homePage 总览：按 antd-mobile 官方分类分组的控件清单——每分类一张白底
// 卡片，行内是控件名 + 示例数，点按进入控件详情页。
func (g *MobileGallery) homePage() {
	page := ui.Column().Style(s.Padding(16), s.Gap(12), s.AlignSelf(s.Stretch), s.Width(s.Fill))
	page.Children(func() {
		ui.Text("ant-mobile 控件示例").Style(s.FontWeight(700), s.FontSize(20), s.TextColor(s.Palette.Text))
		ui.Text("Ant Design Mobile v5.43 规范 · 按分类浏览").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

		// 状态矩阵入口（全部状态平铺，与分类浏览互补）。
		states := ui.ButtonBase().Style(
			s.Background(s.Palette.Background), s.Radius(12), s.Padding(14, 12),
			s.Gap(4), s.AlignSelf(s.Stretch), s.Width(s.Fill),
		)
		states.Children(func() {
			ui.Text("状态矩阵").Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
			ui.Text("每个控件的所有交互状态并排展示").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		states.OnClick(func() { g.page.Set("states") })

		for _, cat := range catOrder {
			comps := catComponents(cat)
			if len(comps) == 0 {
				continue
			}
			section := ui.Column().Style(
				s.Background(s.Palette.Background), s.Radius(12),
				s.Padding(12), s.AlignSelf(s.Stretch), s.Width(s.Fill),
			)
			section.Children(func() {
				ui.Text(string(cat)).Style(s.FontWeight(700), s.FontSize(15), s.TextColor(s.Palette.Text))
				for i, e := range comps {
					row := ui.ButtonBase().Style(
						s.Padding(10, 4), s.Radius(8),
						s.AlignSelf(s.Stretch), s.Width(s.Fill),
					)
					if i > 0 {
						row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
					}
					row.Children(func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
							ui.Text(compDisplayName(e.page)).Style(s.FontWeight(600), s.FontSize(14), s.TextColor(s.Palette.Text))
							ui.Text(rowCountText(len(e.samples))).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
					})
					row.OnClick(func() { g.page.Set("comp:" + e.page) })
				}
			})
		}
	})
}

// categoryPage 分类页：该分类的控件清单（白底卡片列表）。
func (g *MobileGallery) categoryPage(cat sample.Category) {
	page := ui.Column().Style(s.Padding(16), s.Gap(12), s.AlignSelf(s.Stretch), s.Width(s.Fill))
	page.Children(func() {
		for _, e := range catComponents(cat) {
			card := ui.ButtonBase().Style(
				s.Background(s.Palette.Background), s.Radius(12), s.Padding(14, 12),
				s.Gap(4), s.AlignSelf(s.Stretch), s.Width(s.Fill),
			)
			card.Children(func() {
				ui.Text(compDisplayName(e.page)).Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
				ui.Text(rowCountText(len(e.samples))).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			card.OnClick(func() { g.page.Set("comp:" + e.page) })
		}
	})
}

// componentPage 控件详情页（对齐 mobile.ant.design /components/<name>）：
// 该控件的全部示例逐块展示——标题 + 说明 + 实时预览（变体 / 状态 / 交互）
// + 底部「展开代码 / 复制代码」操作条（代码为 // sample: 标记提取的真实
// 源码，与预览同源；懒加载编辑器，展开才构建）。
func (g *MobileGallery) componentPage(pageKey string) {
	page := ui.Column().Style(s.Padding(16), s.Gap(16), s.AlignSelf(s.Stretch), s.Width(s.Fill))
	page.Children(func() {
		n := 0
		for _, d := range sample.All() {
			for i := range d.Samples {
				if pageOf(&d.Samples[i], d.Name) != pageKey {
					continue
				}
				n++
				smp := &d.Samples[i]
				key := pageKey + "|" + smp.Title
				g.demoCard(n, key, smp)
			}
		}
		if n == 0 {
			ui.Text("没有该控件的示例").Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
		}
	})
}

// demoCard 单个示例卡片：标题 + 说明 + 预览 + 展开的代码区（懒加载）+
// 底部操作条（复制代码 / 展开代码 / 收起代码）。结构对齐桌面 Gallery 的
// demoCard（gallery/app.go），按手机屏宽收紧内边距。
func (g *MobileGallery) demoCard(index int, key string, smp *sample.Sample) {
	card := ui.Column().Style(
		s.Background(s.Palette.Background),
		s.Radius(12),
		s.Gap(8),
		s.AlignSelf(s.Stretch),
		s.Width(s.Fill),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
	card.Children(func() {
		// 标题 + 说明。
		head := ui.Column().Style(s.Width(s.Fill), s.Padding(12, 12, 0, 12), s.Gap(4))
		head.Children(func() {
			ui.Textf("%02d. %s", index, smp.Title).Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
			if smp.Description != "" {
				ui.Text(smp.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}
		})

		// 实时预览。
		body := ui.Box().Style(s.AlignSelf(s.Stretch), s.Width(s.Fill), s.Padding(8, 12))
		body.Children(smp.View)

		// 展开的代码区（懒加载）：展开时才构建编辑器，收起即卸载。
		ui.Show(func() bool { return g.expanded.Has(key) }, func() {
			g.codeView(smp)
		})

		// 底部操作条：右对齐「复制代码 / 展开代码」。
		foot := ui.Row().Style(
			s.Width(s.Fill), s.Padding(6, 12),
			s.Justify(s.End), s.Align(s.Center), s.Gap(12),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		)
		foot.Children(func() {
			copyBtn := ui.ButtonBase().Style(s.Padding(4, 8), s.Radius(6))
			copyBtn.Children(func() {
				ui.Text("复制代码").Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
			})
			copyBtn.OnClick(func() {
				c := ui.Current()
				c.WriteClipboard(smp.Code)
				c.Toast("代码已复制")
			})
			ui.Show(func() bool { return g.expanded.Has(key) }, func() {
				fold := ui.ButtonBase().Style(s.Padding(4, 8), s.Radius(6))
				fold.Children(func() {
					ui.Text("收起代码").Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
				})
				fold.OnClick(func() { g.expanded.Delete(key) })
			}, func() {
				expand := ui.ButtonBase().Style(s.Padding(4, 8), s.Radius(6))
				expand.Children(func() {
					ui.Text("展开代码").Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
				})
				expand.OnClick(func() { g.expanded.Add(key) })
			})
		})
	})
}

// codeView 展开的示例代码区：只读代码编辑器，FitContent 自适应行数、
// 长行软换行（同桌面 Gallery 的 codeView；编辑器需要窗口主题上下文，
// antmobile.Apply 的 ui.Theme 已具备）。
func (g *MobileGallery) codeView(smp *sample.Sample) {
	area := ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12), s.Background(pageBg))
	area.Children(func() {
		buf := editor.NewBuffer(smp.Code)
		buf.SetLanguage(editor.LanguageNamed("go"))
		st := &editor.State{
			Buffer:       buf,
			ReadOnly:     true,
			NoActiveLine: true,
			FitContent:   true,
			// 长行（如内联 SVG 字符串）在编辑器宽度处换行，而不是被右缘硬裁切。
			SoftWrap: true,
		}
		// ant-mobile 不提供代码编辑器——直接用 MyGo 的 ui/editor 原语
		// （只读、语法高亮由编辑器承担），圆角交给外层 area 样式。
		editor.View(st).Style(s.Width(s.Fill))
	})
}
