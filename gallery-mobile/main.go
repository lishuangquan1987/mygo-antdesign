// Gallery 移动端预览入口（docs/design/16 §8.2）：ant-mobile 控件示例在
// 390×844 手机视口中渲染，主题只有亮 / 暗 + 品牌色（无桌面密度与字号
// 缩放）。桌面上以手机外框预览；Web/WASM 与 iOS / Android 构建用
// mygo build -platform 构建到真机。
//
//	go run ./gallery-mobile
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

// phoneW / phoneH 手机视口尺寸（iPhone 14/15 逻辑分辨率）。
const (
	phoneW = float32(390)
	phoneH = float32(844)
)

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
			Title:   "mygo-antdesign Gallery Mobile " + version,
			Width:   440,
			Height:  920,
			Content: ui.View(g.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// MobileGallery 移动端示例浏览器：左列分组页签 + 右侧手机视口。
type MobileGallery struct {
	// dark 是否暗色主题；切换后重建根视图（同桌面 Gallery 的 themeRev）。
	dark     *ui.Signal[bool]
	themeRev *ui.Signal[int]
	// current 当前分组索引。
	current *ui.Signal[int]
}

// NewMobileGallery 构造移动端示例浏览器。
func NewMobileGallery() *MobileGallery {
	return &MobileGallery{
		dark:     ui.NewSignal(false),
		themeRev: ui.NewSignal(0),
		current:  ui.NewSignal(0),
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

// root 构建根布局：左列分组导航（含亮暗切换）+ 手机视口。
func (g *MobileGallery) root() {
	root := ui.Row().Style(s.Background(s.Palette.Background), s.Align(s.Start))
	root.Children(func() {
		// 左列：分组切换（手机外框之外，桌面预览用）。
		nav := ui.Column().Style(s.Width(200), s.Height(s.Fill), s.Background(s.Palette.Surface), s.Padding(12), s.Gap(8))
		nav.Children(func() {
			ui.Text("Gallery Mobile").Style(s.FontWeight(700), s.FontSize(16), s.TextColor(s.Palette.Text))
			demos := samples.All()
			for i, d := range demos {
				idx := i
				name := d.Name
				btn := ui.ButtonBase().Style(
					s.Padding(8, 12),
					s.Radius(8),
					s.Background(s.Transparent),
					s.AlignSelf(s.Stretch),
				)
				btn.Style(s.Dynamic(func() s.Attr {
					if g.current.Get() == idx {
						return s.Background(s.Palette.Accent.Alpha(0.12))
					}
					return s.Background(s.Transparent)
				}))
				btn.Children(func() {
					ui.Text(name).Style(s.TextColor(s.Palette.Text), s.FontSize(14), s.SingleLine(true))
				})
				btn.OnClick(func() { g.current.Set(idx) })
			}
			// 亮 / 暗切换（移动端主题只有亮暗，无密度与字号缩放）。
			toggle := ui.ButtonBase().Style(
				s.Padding(8, 12),
				s.Radius(8),
				s.Background(s.Palette.Accent.Alpha(0.12)),
				s.AlignSelf(s.Stretch),
			)
			toggle.Children(func() {
				ui.Text(func() string {
					if g.dark.Get() {
						return "切换亮色"
					}
					return "切换暗色"
				}).Style(s.TextColor(s.Palette.Text), s.FontSize(14))
			})
			toggle.OnClick(func() { g.dark.Set(!g.dark.Peek()) })
		})
		// 手机视口：示例内容在 390×844 外框内滚动。
		frame := ui.Box().Style(
			s.Width(phoneW+24), s.Height(phoneH+24),
			s.Margin(24),
			s.Radius(36),
			s.Background(s.Palette.Surface),
			s.BorderWidth(8),
			s.BorderColor(s.Palette.Border),
			s.Shrink(0),
		)
		frame.Children(func() {
			ui.ScrollView().Style(s.Width(phoneW), s.Height(phoneH), s.Shrink(0)).Children(func() {
				// 分组信号驱动视口重建（左侧切换后内容跟随）。
				ui.Dynamic(func() {
					idx := g.current.Get()
					demos := samples.All()
					if idx >= len(demos) {
						idx = 0
					}
					d := demos[idx]
					page := ui.Column().Style(s.Padding(16), s.Gap(24), s.AlignSelf(s.Stretch))
					page.Children(func() {
						ui.Text(d.Name).Style(s.FontWeight(700), s.FontSize(20), s.TextColor(s.Palette.Text))
						for i := range d.Samples {
							smp := &d.Samples[i]
							card := ui.Column().Style(
								s.Background(s.Palette.Surface),
								s.Radius(12),
								s.Padding(12),
								s.Gap(8),
								s.AlignSelf(s.Stretch),
							)
							card.Children(func() {
								ui.Text(smp.Title).Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
								if smp.Description != "" {
									ui.Text(smp.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
								}
								body := ui.Box().Style(s.AlignSelf(s.Stretch))
								body.Children(smp.View)
							})
						}
					})
				})
			})
		})
	})
}
