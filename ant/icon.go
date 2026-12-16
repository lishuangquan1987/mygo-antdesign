// 图标：Ant Design 图标的 SVG 源码常量（outlined 子集，常量本体在 icons_gen.go，
// 由 tools/genicons 生成）。图标 fill=currentColor，颜色跟随所在
// 文本环境（主题色系自动生效）。
package ant

import (
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// svgCache 缓存解析后的 SVG。ui.ParseSVG 每次返回新指针，而 MyGo 的
// 图片缓存以 *SVG 指针为键——不缓存则同一图标每帧都要重新解析并重新
// 栅格化（Gallery 一帧数十次）。key 为 SVG 源码常量，进程内不可变。
var svgCache sync.Map // map[string]*ui.SVG（nil 表示解析失败）

// parseSVG 返回缓存中的解析结果；同一源码只解析一次。
func parseSVG(svgData string) (*ui.SVG, bool) {
	if v, ok := svgCache.Load(svgData); ok {
		s, _ := v.(*ui.SVG)
		return s, s != nil
	}
	s, err := ui.ParseSVG([]byte(svgData))
	if err != nil {
		svgCache.Store(svgData, (*ui.SVG)(nil))
		return nil, false
	}
	svgCache.Store(svgData, s)
	return s, true
}

// Icon 渲染一个图标（默认 16 DIP）。svgData 为包内图标常量的值（SVG 源码，
// 如 Search / Home / IconCalendar），不是图标名字符串。与原生
// ui.Icon(c, *ui.SVG) 不同：这里直接收内置图标常量，自定义 SVG 请用
// SVGIcon。颜色跟随文本色（ui.Image 对 SVG 以其 TextColor 作为 currentColor），
// 即主题色自动生效；也可显式指定：
//
//	Icon(c, Search)                      // 16 DIP，跟随文本色
//	Icon(c, Search, IconSizeDIP(20))   // 指定尺寸
//	Icon(c, Search, IconColor(t.Accent)) // 指定色
func Icon(svgData string, opts ...IconOption) ui.Element {
	cfg := &iconConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	size := cfg.size
	if size <= 0 {
		size = 16
	}
	svg, ok := parseSVG(svgData)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !ok {
		return ui.Text("?").Style(style.FontSize(10))
	}
	// TODO(mygo 1.0): .Width(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Image(svg).Style(style.Width(size), style.Height(size))
	if cfg.color != nil {
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		el.TextColor(*cfg.color)
	}
	return el
}

// IconOption 定制图标。
type IconOption func(*iconConfig)

type iconConfig struct {
	color *style.Color
	size  float32 // DIP；0 表示默认 16
}

// IconColor 显式指定图标颜色（默认跟随文本色）。
func IconColor(c style.Color) IconOption { return func(cfg *iconConfig) { cfg.color = &c } }

// IconSizeDIP 设置图标尺寸（裸 DIP，默认 16）。图标跟随文字的 1em 尺寸，
// 没有对应的 SizeKind 档位，因此直接以 DIP 给值并以 DIP 后缀标明单位。
func IconSizeDIP(dip float32) IconOption { return func(cfg *iconConfig) { cfg.size = dip } }
