// Package native 提供「原生补充」控件示例：MyGo 有、antd 没有的控件，统一放在 ant 包内
// （ant/native_skins.go 与 ant/subpackages.go）并套用 antd 主题；每个示例注明无 antd 对应物的原因。
package native

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回「原生补充」控件的示例集合（无 antd 对应物，见 ant/native_skins.go 头注释的分类表）。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "原生补充",
		Package:  "ant",
		Category: samples.CatOther,
		Summary:  "MyGo 有、antd 没有的控件，统一放在 ant 包内并套用 antd 主题：容器与布局（Toolbar / GridView / Scroll）、文本与图标（RichText / SVGIcon）、大文本缓冲输入、编辑器查找栏（FindBar），以及 Markdown / CodeEditor / ChartPlot / RichTextEditor / RemoteImage 子包适配。BackButton / ForwardButton 需配合 ui.Router，Video / WebView / NativeView 需要平台资源，这四类不提供截图示例（用法见 ant/native_skins.go 注释）。",
		Samples: []samples.Sample{
			{
				Title:       "Toolbar 工具条",
				Description: "无 antd 对应物：把一组操作按钮排成一条工具栏，次要操作用 Spacer 推到右侧。",
				Code:        samples.Extract(demoSrc, "toolbar"),
				View:        ToolbarDemo,
			},
			{
				Title:       "GridView 网格视图",
				Description: "无 antd 对应物：等宽网格 + 虚拟滚动；antd List 的 grid 模式是按断点断行的另一种结构。",
				Code:        samples.Extract(demoSrc, "gridview"),
				View:        GridViewDemo,
			},
			{
				Title:       "Scroll 滚动容器",
				Description: "无 antd 对应物：antd 靠 CSS overflow，没有滚动容器组件；提供纵向 / 双向 / 横向三种。",
				Code:        samples.Extract(demoSrc, "scroll"),
				View:        ScrollDemo,
			},
			{
				Title:       "RichText 富文本片段",
				Description: "无 antd 对应物：多段 Span 拼成一行不同字重 / 颜色的文字。",
				Code:        samples.Extract(demoSrc, "richtext"),
				View:        RichTextDemo,
			},
			{
				Title:       "SVGIcon 自定义图标",
				Description: "无独立 antd 控件：渲染调用方自己解析的 *ui.SVG（antd Icon 的自定义 SVG 场景）；内置图标请用 ant.Icon。",
				Code:        samples.Extract(demoSrc, "svgicon"),
				View:        SVGIconDemo,
			},
			{
				Title:       "大文本缓冲输入",
				Description: "无 antd 对应物：绑定 *ui.TextBuffer 的单行 / 多行输入，适合百万行级文档的局部编辑；外观复用 Input / TextArea，支持 AllowClear。",
				Code:        samples.Extract(demoSrc, "bufferinput"),
				View:        BufferInputDemo,
			},
			{
				Title:       "FindBar 查找栏",
				Description: "无 antd 对应物：编辑器查找栏（上一个 / 下一个 / 匹配计数）。",
				Code:        samples.Extract(demoSrc, "findbar"),
				View:        FindBarDemo,
			},
			{
				Title:       "Markdown 文档",
				Description: "无 antd 对应物：MyGo ui/markdown 子包适配——标题、列表、行内代码与链接。",
				Code:        samples.Extract(demoSrc, "markdown"),
				View:        MarkdownDemo,
			},
			{
				Title:       "CodeEditor 代码编辑器",
				Description: "无 antd 对应物：MyGo ui/editor 子包适配——语法高亮、行号、只读浏览。",
				Code:        samples.Extract(demoSrc, "codeeditor"),
				View:        CodeEditorDemo,
			},
			{
				Title:       "ChartPlot 坐标图",
				Description: "无 antd 对应物：MyGo ui/chart 子包适配——轴刻度 + 绘图区，绘制折线。",
				Code:        samples.Extract(demoSrc, "chartplot"),
				View:        ChartPlotDemo,
			},
			{
				Title:       "RichTextEditor 富文本",
				Description: "无 antd 对应物：富文本编辑器，支持段落与加粗，可设为只读浏览。",
				Code:        samples.Extract(demoSrc, "richtexteditor"),
				View:        RichTextEditorDemo,
			},
			{
				Title:       "RemoteImage 网络图片",
				Description: "无 antd 对应物：网络图片先显示占位图，加载完成后淡入。",
				Code:        samples.Extract(demoSrc, "remoteimage"),
				View:        RemoteImageDemo,
			},
			{
				Title:       "路由前进 / 后退",
				Description: "BackButton / ForwardButton 配合 ui.Router 的历史栈；示例用 ui.Local 持有路由并预置两条记录。",
				Code:        samples.Extract(demoSrc, "backforward"),
				View:        BackForwardDemo,
				Page:        "BackButton",
			},
			{
				Title:       "差异视图 DiffView",
				Description: "DiffView 对照两段文本（无 antd 对应物）；状态 DiffViewState 持有两个 editor.Buffer。",
				Code:        samples.Extract(demoSrc, "diffview"),
				View:        DiffViewDemo,
				Page:        "DiffView",
			},
			{
				Title:       "双向滚动 ScrollBoth",
				Description: "ScrollBoth 横向与纵向都可滚动（antd 靠 CSS overflow，无对应组件）。",
				Code:        samples.Extract(demoSrc, "scrollboth"),
				View:        ScrollBothDemo,
				Page:        "Scroll",
			},
			{
				Title:       "Markdown 语法扩展",
				Description: "MarkdownSyntax 开启 GFM 扩展（如表格），类型 MarkdownExtensions 是 parser.Extensions 的别名。",
				Code:        samples.Extract(demoSrc, "markdownsyntax"),
				View:        MarkdownSyntaxDemo,
				Page:        "Markdown",
			},
			{
				Title:       "仪表量程 MeterRange",
				Description: "MeterRange 设定仪表的量程（默认 0–100），超出 100 的取值需要显式放宽。",
				Code:        samples.Extract(demoSrc, "meterrange"),
				View:        MeterRangeDemo,
				Page:        "Meter",
			},
		},
	}
}

// sample:toolbar
func ToolbarDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	col.Children(func() {
		// FillWidth：工具条铺满一行，Spacer 才有剩余宽度可占，「设置」才会被推到右端。
		ant.Toolbar(func() {
			ant.Button("新建", ant.ButtonText())
			ant.Button("打开", ant.ButtonText())
			ant.Button("保存", ant.ButtonText())
			ui.Spacer()
			ant.Button("设置", ant.ButtonText())
		}).FillWidth()
		// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("工具条内的按钮以文字按钮呈现，悬停才显示底色。").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.86)))
	})
}

// /sample

// sample:scroll
func ScrollDemo() {
	c := ui.Current()
	t := c.Theme()
	// 上下排列并各加小标题：并排时两个容器挤在一行，分不清哪种滚动对应哪个。
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	col.Children(func() {
		ui.Text("纵向滚动").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.FontSize))
		// 纵向滚动：固定高度容器内放 12 行。
		ant.Scroll().Height(t.Space(30)).Width(t.Space(40)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Padding(t.Space(2)), s.Gap(t.Space(1))).Children(func() {
				for i := 1; i <= 12; i++ {
					ui.Textf("第 %d 行", i).Style(s.FontSize(t.FontSize))
				}
			})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("横向滚动").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.FontSize), s.Padding(0, t.Space(1)))
		// 横向滚动：一行超宽内容。
		ant.ScrollHorizontal().Width(t.Space(40)).Children(func() {
			ui.Text("→ 这是一段很长的横向内容，容器宽度不足时出现横向滚动条 →").Style(s.FontSize(t.FontSize))
		})
	})
}

// /sample

// sample:richtext
func RichTextDemo() {
	ant.RichText(
		ui.Span{Text: "共 "},
		ui.Span{Text: "128", Style: s.FontWeight(600)},
		ui.Span{Text: " 项，其中 "},
		ui.Span{Text: "3", Style: s.Of(s.FontWeight(600), s.TextColor(s.Palette.Danger))}, // 待处理数用危险色，与描述「不同字重 / 颜色」一致
		ui.Span{Text: " 项待处理"},
	)
}

// /sample

// sample:svgicon
func SVGIconDemo() {
	c := ui.Current()
	t := c.Theme()
	// 调用方自己解析的 SVG（例如来自资源文件），交给 ant.SVGIcon 渲染；
	// 内置 antd 图标请直接用 ant.Icon(c, ant.IconCalendar, ant.IconSizeDIP(size))。
	svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="2"/></svg>`))
	if err != nil {
		return
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	col.Children(func() {
		// 尺寸：SVGIcon 返回 ui.Element，用 Width / Height（DIP）指定；默认跟随字号（1em）。
		// 4 / 6 / 8 单位在标准密度下即 16 / 24 / 32 DIP，标签按实际尺寸显示。
		sizes := []float32{t.Space(4), t.Space(6), t.Space(8)}
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(4)), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, size := range sizes {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					ant.SVGIcon(svg).Width(size).Height(size)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("%v DIP", size).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.86)))
				})
			}
		})
		// 颜色：SVG 内 stroke="currentColor"，跟随元素的 TextColor（默认正文色）。
		colors := []struct {
			label string
			color s.Color
		}{{"正文色", s.Palette.Text}, {"主色", s.Palette.Accent}, {"危险色", s.Palette.Danger}}
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(4)), s.Align(s.End)).Children(func() {
			for _, cl := range colors {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					ant.SVGIcon(svg).Width(t.Space(6)).Height(t.Space(6)).TextColor(cl.color)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(cl.label).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.86)))
				})
			}
		})
	})
}

// /sample

// sample:bufferinput
func BufferInputDemo() {
	c := ui.Current()
	t := c.Theme()
	// *ui.TextBuffer 为索引化文本（rope），适合大文档的局部编辑。
	buf := ui.NewTextBuffer("package main\n\nfunc main() {}\n")
	area := ui.NewTextBuffer("第一行\n第二行\n第三行\n")
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		ant.TextInputBuffer(buf, ant.AllowClear()).FillWidth()
		ant.TextAreaBuffer(area, ant.AllowClear()).FillWidth().Height(t.Space(20))
	})
}

// /sample

// sample:findbar
func FindBarDemo() {
	// open 为 true 时显示查找栏；query 绑定输入框，匹配数与当前下标由调用方维护。
	// 查询非空时才显示「当前 / 匹配数」（与原生一致），示例预置一个查询词。
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.sample.findbar.open", func() bool { return true })
	query := ui.Local(host, "ant.sample.findbar.query", func() string { return "report" })
	cur := 0
	host.Children(func() {
		ant.FindBar(open, query, ant.FindBarMatches(3), ant.FindBarCurrent(&cur)).FillWidth()
	})
}

// /sample

// sample:gridview
func GridViewDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
	var st ui.GridState
	// FillWidth：不给容器定宽时网格按内容宽（333px）硬分 12 列，瓦片会被
	// 压成 17px 的细竖条、整行只占预览区 36%；铺满后由 minWidth 决定列数。
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		// 60 项：超过视口高度（40 单位）后出现纵向滚动条，才能看出虚拟滚动。
		ant.GridView(&st, 60, func(i int) {
			box := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.
				SurfaceHover), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center))
			box.Children(func() {
				// 两位编号宽度稳定，不会因 10/11/12 多一位数字而折行，
				// 避免瓦片高度参差。
				ui.Textf("%02d", i+1).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		}, ant.GridViewMinWidthDIP(t.Space(24)), ant.GridViewHeightDIP(t.Space(20))).FillWidth().Height(t.Space(40))
	})
}

// /sample

// sample:markdown
func MarkdownDemo() {
	// MarkdownOnLink：点击正文中的链接时回调（示例中弹 Message 提示，不打开外部浏览器）。
	ant.Markdown("## 版本说明\n\n- 新增 `Toolbar` / `GridView`\n- 修正 **Select** 内边距\n\n> 详见 [MyGo 文档](https://github.com/egoist/mygo)\n",
		ant.MarkdownOnLink(func(url string) { ant.Message("打开链接：" + url) }))
}

// /sample

// sample:codeeditor
func CodeEditorDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(host, "sample.codeeditor.state", func() editor.State {
		buf := editor.NewBuffer("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello mygo\")\n}\n")
		// 开启 Go 语法高亮（页面简介与示例描述都写了「语法高亮」）。
		buf.SetLanguage(editor.LanguageNamed("go"))
		return editor.State{
			Buffer:     buf,
			ReadOnly:   true,
			SoftWrap:   true,
			FitContent: true,
		}
	})
	host.Children(func() {
		// 高度随内容自适应（FitContent）：写死高度在紧凑密度下会缩小而行高不变，
		// 把收尾的 "}" 整行裁掉。
		ant.CodeEditor(st).FillWidth()
	})
}

// /sample

// sample:chartplot
func ChartPlotDemo() {
	c := ui.Current()
	t := c.Theme()
	axes := ant.ChartAxes{
		Left: []ant.ChartTick{
			{At: 0.0, Value: 0, Label: "0"},
			{At: 0.5, Value: 50, Label: "50"},
			{At: 1.0, Value: 100, Label: "100"},
		},
		Bottom: []ant.ChartTick{
			// 刻度落在第 1 / 3 / 6 个数据点上（横坐标 0 / 0.4 / 1），标签与点对齐。
			{At: 0.0, Value: 0, Label: "周一"},
			{At: 0.4, Value: 2, Label: "周三"},
			{At: 1.0, Value: 5, Label: "周六"},
		},
	}
	ant.ChartPlot(axes, func(area ui.Element) {
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			// 网格线（Painter.Line 只画水平/垂直线）。
			for _, at := range []float32{0, 0.5, 1} {
				p.Line(r.X, chart.Y(r, at), r.X+r.W, chart.Y(r, at), 1, s.Palette.Border)
			}
			// 折线用 StrokePolyline：Painter.Line 不支持斜线，直接连点会被
			// 画成外接矩形的一条边。
			p.StrokePolyline([][2]float32{
				{chart.X(r, 0.0), chart.Y(r, 0.2)},
				{chart.X(r, 0.2), chart.Y(r, 0.6)},
				{chart.X(r, 0.4), chart.Y(r, 0.4)},
				{chart.X(r, 0.6), chart.Y(r, 0.75)},
				{chart.X(r, 0.8), chart.Y(r, 0.55)},
				{chart.X(r, 1.0), chart.Y(r, 0.9)},
			}, 2, s.Palette.Accent)
		})
	}).Height(t.Space(45)).Width(t.Space(90)).Gap(t.Space(3))
}

// /sample

// sample:richtexteditor
func RichTextEditorDemo() {
	c := ui.Current()
	t := c.Theme()
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	doc := ui.Local(host, "sample.richtext.doc", func() richtext.Document {
		text := richtext.Text{}
		text = text.Append("富文本示例\n", richtext.Attributes{Weight: 700})
		text = text.Append("支持段落、加粗。\n", richtext.Attributes{})
		return *richtext.NewDocument(text)
	})
	host.Children(func() {
		ant.RichTextEditor(doc, ant.RichTextEditorOptions{ReadOnly: true}).
			Height(t.Space(24)).FillWidth()
	})
}

// /sample

// sample:remoteimage
func RemoteImageDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
		ant.RemoteImage(RemoteImageURL,
			ant.RemoteImageOptions{MaxSide: 128}).
			Width(t.Space(16)).Height(t.Space(16)).Radius(t.Space(8))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("网络图片：占位图加载完成后淡入").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.86)))
	})
}

// /sample

// RemoteImageURL 网络图片示例加载的地址。测试里会换成本地服务
// （CI 无外网时下载会一直重试、帧不收敛），示例源码保持真实的用法。
var RemoteImageURL = "https://avatars.githubusercontent.com/u/15365329?v=4"

// sample:backforward
func BackForwardDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	// 路由由调用方持有；BackButton / ForwardButton 操作它的历史栈。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	rt := ui.Local(col, "ant.sample.native.router", func() *ui.Router {
		r := ui.NewRouter("/")
		r.Push("/inbox")
		r.Push("/inbox/42")
		return r
	})
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Align(s.Center)).Children(func() {
			ant.BackButton(*rt)
			ant.ForwardButton(*rt)
			ant.TextMuted("当前位置：" + (*rt).Location())
		})
	})
}

// /sample

// sample:diffview
func DiffViewDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(col, "ant.sample.native.diff", func() *ant.DiffViewState {
		return &ant.DiffViewState{
			Old: editor.NewBuffer("const port = 8080\n// TODO: read from env\n"),
			New: editor.NewBuffer("const port = 8081\n// TODO: read from env\n"),
		}
	})
	col.Children(func() {
		ant.DiffView(*st).Height(c.Theme().Space(24))
	})
}

// /sample

// sample:scrollboth
func ScrollBothDemo() {
	c := ui.Current()
	t := c.Theme()
	// 内容比视口更宽、更高，两个方向都出现滚动条。
	ant.ScrollBoth().Height(t.Space(22)).Children(func() {
		// TODO(mygo 1.0): .Size(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(80)), s.Height(t.Space(40)), s.Background(s.Palette.SurfaceHover)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("双向滚动区域").Style(s.Padding(t.Space(4)))
		})
	})
}

// /sample

// sample:markdownsyntax
func MarkdownSyntaxDemo() {
	// 显式指定扩展：只开表格与删除线。默认 parser.Default 已含 GFM（表格、
	// 任务列表等）+ 脚注 + 数学 + 告示 + 提及 + 引用，比这里更宽。
	ant.Markdown("| 控件 | 状态 |\n| --- | --- |\n| Button | 完成 |\n| Table | 完成 |\n\n~~已废弃~~",
		ant.MarkdownSyntax(parser.ExtTables|parser.ExtStrikethrough))
}

// /sample

// sample:meterrange
func MeterRangeDemo() {
	// 不加水平内边距：电平条左右边缘与同页其它示例的边线对齐；Gap 让数值说明与条拉开。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	v := ui.Local(col, "ant.sample.native.meterrange", func() float64 { return 160 })
	col.Children(func() {
		ant.Meter(*v, ant.MeterRange(0, 200), ant.MeterLevels(&ui.MeterLevels{Warning: 120, Critical: 180}))
		// 量程放宽到 200 后，160 落在警告区而非顶满；下方标出当前值 / 量程。
		ui.Textf("%v / 200", *v).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample
