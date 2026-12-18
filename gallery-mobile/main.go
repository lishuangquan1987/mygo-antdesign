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
	// current 当前分组索引。
	current *ui.Signal[int]
}

// NewMobileGallery 构造移动端示例浏览器。
func NewMobileGallery() *MobileGallery {
	return &MobileGallery{current: ui.NewSignal(0)}
}

// View 渲染根视图。
func (g *MobileGallery) View() {
	// 移动端主题：Apply 需要窗口上下文，在根视图构建首行调用（同时安装
	// Toast 视口）；之后构建的控件全部拿到 antd-mobile 主题。
	antmobile.Apply(antmobile.Light())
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
}
