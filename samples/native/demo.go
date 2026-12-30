// Package native 提供「原生补充」控件示例：MyGo 有、antd 没有的控件，统一放在 ant 包内
// （ant/native_skins.go 与 ant/subpackages.go）并套用 antd 主题；每个示例注明无 antd 对应物的原因。
package native

import (
	_ "embed"
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
				Page:        "Scroll",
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
				Page:        "FindBar",
			},
			{
				Title:       "Markdown 文档",
				Description: "无 antd 对应物：MyGo ui/markdown 子包适配——标题、列表、行内代码与链接。",
				Code:        samples.Extract(demoSrc, "markdown"),
				View:        MarkdownDemo,
				Page:        "Markdown",
			},
			{
				Title:       "CodeEditor 代码编辑器",
				Description: "只读浏览：语法高亮、行号与软换行，不可输入；可编辑示例见本页「可编辑代码」。",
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
				Description: "只读浏览：展示段落与加粗，不可输入；可编辑示例见本页「可编辑富文本」。",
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
				Description: "BackButton / ForwardButton 配合 ui.Router 的历史栈；示例在视图中创建 ui.Router 并预置两条记录。",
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
			{
				Title:       "日期范围输入",
				Description: "MyGo 1.0 原生 DateRangeInput：单框 + 双月范围日历，依次点选起止两天。",
				Code:        samples.Extract(demoSrc, "daterangeinput"),
				View:        DateRangeInputDemo,
				Page:        "DateRangeInput",
			},
			{
				Title:       "范围日历",
				Description: "MyGo 1.0 原生 RangeCalendar：示例固定并排显示 2 个月（RangeCalendarMonths 可设 1–3），OnChoose 报告选完的范围。",
				Code:        samples.Extract(demoSrc, "rangecalendar"),
				View:        RangeCalendarDemo,
				Page:        "RangeCalendar",
			},
			{
				Title:       "验证码输入",
				Description: "OneTimeCodeInput：6 位验证码分 3+3 两组，填满触发 OnComplete，Enter 触发 OnSubmit。",
				Code:        samples.Extract(demoSrc, "otpbasic"),
				View:        OneTimeCodeBasicDemo,
				Page:        "OneTimeCodeInput",
			},
			{
				Title:       "字母数字与掩码",
				Description: "OneTimeCodeAlphanumeric 接受字母与数字，OneTimeCodeMasked 以圆点遮蔽输入内容。",
				Code:        samples.Extract(demoSrc, "otpmasked"),
				View:        OneTimeCodeMaskedDemo,
				Page:        "OneTimeCodeInput",
			},
			{
				Title:       "自定义字符集",
				Description: "OneTimeCodeAccept 自定义接受的字符与归一化规则（示例只接受 A / B / C）。",
				Code:        samples.Extract(demoSrc, "otpaccept"),
				View:        OneTimeCodeAcceptDemo,
				Page:        "OneTimeCodeInput",
			},
			{
				Title:       "快捷键录制",
				Description: "ShortcutRecorder 点击后按组合键录制；含空值占位、校验拒绝与录制状态回调（Ctrl+Space 触发拒绝、Esc 取消）。",
				Code:        samples.Extract(demoSrc, "shortcutrecorder"),
				View:        ShortcutRecorderDemo,
				Page:        "ShortcutRecorder",
			},
			{
				Title:       "预览卡片",
				Description: "PreviewCard 悬停或聚焦延迟弹出内容预览，弹层在触发下方居中偏移 8px；另有受控打开示例验证初始打开与定位。",
				Code:        samples.Extract(demoSrc, "previewcard"),
				View:        PreviewCardDemo,
				Page:        "PreviewCard",
			},
			{
				Title:       "可编辑代码",
				Description: "无 antd 对应物：MyGo ui/editor 子包适配——可编辑代码视图（语法高亮、行号、软换行），点击代码区即可输入。",
				Code:        samples.Extract(demoSrc, "codeeditable"),
				View:        CodeEditorEditableDemo,
				Page:        "CodeEditor",
			},
			{
				Title:       "可编辑富文本",
				Description: "无 antd 对应物：可编辑富文本（段落与加粗），点击输入、选中文字后用快捷键格式化；只读浏览见上一示例。",
				Code:        samples.Extract(demoSrc, "richtexteditable"),
				View:        RichTextEditorEditableDemo,
				Page:        "RichTextEditor",
			},
			{
				Title:       "受控打开预览卡片",
				Description: "PreviewCard 初始 open=true：直接展示弹层及其定位（下方居中、Offset 8）；点外部或 Esc 关闭，按钮可重新打开。",
				Code:        samples.Extract(demoSrc, "previewcardopen"),
				View:        PreviewCardOpenDemo,
				Page:        "PreviewCard",
			},
			{
				Title:       "验证码禁用",
				Description: "OneTimeCodeDisabled(true)：6 位验证码分 3+3 两组，整体置灰、不可输入也不接收粘贴。",
				Code:        samples.Extract(demoSrc, "otpdisabled"),
				View:        OneTimeCodeDisabledDemo,
				Page:        "OneTimeCodeInput",
			},
			{
				Title:       "查找无匹配项",
				Description: "FindBar 无匹配态：查询非空但 FindBarMatches(0) 时显示「无匹配项」，上一个 / 下一个按钮置灰。",
				Code:        samples.Extract(demoSrc, "findbarnomatch"),
				View:        FindBarNoMatchDemo,
				Page:        "FindBar",
			},
			// 以下 4 个示例不填 Page（标题 → 页名由 samples/pages.go 的 pageOverrides 映射）：
			// 「大文本缓冲三档尺寸」「大文本缓冲禁用」→ TextInputBuffer；
			// 「日期范围三档尺寸」「日期范围禁用」→ DateRangeInput。
			{
				Title:       "大文本缓冲三档尺寸",
				Description: "TextInputBuffer 的 Small / Middle / Large 三档：三个独立的单行 TextBuffer，字号与高度随控件尺寸档变化。",
				Code:        samples.Extract(demoSrc, "buffersizes"),
				View:        BufferSizesDemo,
			},
			{
				Title:       "大文本缓冲禁用",
				Description: "TextInputBuffer 禁用态（三档尺寸）：浅灰底、禁用文字色，不可编辑也不可清除。",
				Code:        samples.Extract(demoSrc, "bufferdisabled"),
				View:        BufferDisabledDemo,
			},
			{
				Title:       "日期范围三档尺寸",
				Description: "DateRangeInput 的 Small / Middle / Large 三档：各自绑定日期范围信号，触发器高度随档位变化。",
				Code:        samples.Extract(demoSrc, "drangesizes"),
				View:        DateRangeSizesDemo,
			},
			{
				Title:       "日期范围禁用",
				Description: "DateRangeInput 禁用态（三档尺寸）：灰底禁用色，不可展开范围日历。",
				Code:        samples.Extract(demoSrc, "drangedisabled"),
				View:        DateRangeDisabledDemo,
			},
		},
	}
}

// sample:toolbar
func ToolbarDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	col.Children(func() {
		// FillWidth：工具条铺满一行，Spacer 才有剩余宽度可占，「设置」才会被推到右端。
		ant.Toolbar(func() {
			ant.Button("新建", ant.ButtonText())
			ant.Button("打开", ant.ButtonText())
			ant.Button("保存", ant.ButtonText())
			ui.Spacer()
			ant.Button("设置", ant.ButtonText())
		}).Style(s.Width(s.Fill))
		ui.Text("工具条是带描边与圆角的横向容器；内部按钮以文字按钮呈现，悬停显示底色。").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	})
}

// /sample

// sample:scroll
func ScrollDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 上下排列并各加小标题：并排时两个容器挤在一行，分不清哪种滚动对应哪个。
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	col.Children(func() {
		ui.Text("纵向滚动（固定高度容器，滚轮查看全部 12 行）").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.FontSize))
		// 纵向滚动：固定高度容器内放 12 行。
		ant.Scroll().Style(
			s.Height(t.Space(30)), s.Width(t.Space(40)),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius),
			s.Background(s.Palette.Surface),
		).Children(func() {
			ui.Column().Style(s.Padding(t.Space(2)), s.Gap(t.Space(1))).Children(func() {
				for i := 1; i <= 12; i++ {
					ui.Textf("第 %d 行", i).Style(s.FontSize(t.FontSize))
				}
			})
		})
		ui.Text("横向滚动（容器内可水平滚动）").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.FontSize), s.Padding(0, t.Space(1)))
		// 横向滚动：一行超宽内容。
		ant.ScrollHorizontal().Style(
			s.Width(t.Space(40)),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius),
			s.Background(s.Palette.Surface), s.Padding(0, t.Space(1)),
		).Children(func() {
			ui.Text("→ 这是一段很长的横向内容，容器宽度不足时出现横向滚动条 →").Style(s.FontSize(t.FontSize))
		})
		// MyGo 的滚动条是悬停才显示的叠加条；明确写出边界与可滚动范围，
		// 避免静态截图里看起来像被裁断。
		ui.Text("滚动条在悬停时显示；纵向 12 行、横向长句都超出视口，可用滚轮 / 触控板滚动查看。").Style(
			s.TextColor(s.Palette.TextMuted), s.FontSize(12))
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
	t := ui.Untrack(c.Theme)
	// 调用方自己解析的 SVG（例如来自资源文件），交给 ant.SVGIcon 渲染；
	// 内置 antd 图标请直接用 ant.Icon(c, ant.IconCalendar, ant.IconSizeDIP(size))。
	svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="2"/></svg>`))
	if err != nil {
		return
	}
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	col.Children(func() {
		// 尺寸：SVGIcon 返回 ui.Element，用 Width / Height（DIP）指定；默认跟随字号（1em）。
		// 4 / 6 / 8 单位在标准密度下即 16 / 24 / 32 DIP，标签按实际尺寸显示。
		sizes := []float32{t.Space(4), t.Space(6), t.Space(8)}
		ui.Row().Style(s.Gap(t.Space(4)), s.Align(s.End)).Children(func() {
			for _, size := range sizes {
				ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					ant.SVGIcon(svg).Style(s.Width(size), s.Height(size))
					ui.Textf("%v DIP", size).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
				})
			}
		})
		// 颜色：SVG 内 stroke="currentColor"，跟随元素的 TextColor（默认正文色）。
		colors := []struct {
			label string
			color s.Color
		}{{"正文色", s.Palette.Text}, {"主色", s.Palette.Accent}, {"危险色", s.Palette.Danger}}
		ui.Row().Style(s.Gap(t.Space(4)), s.Align(s.End)).Children(func() {
			for _, cl := range colors {
				ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					ant.SVGIcon(svg).Style(s.Width(t.Space(6)), s.Height(t.Space(6)), s.TextColor(cl.color))
					ui.Text(cl.label).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
				})
			}
		})
	})
}

// /sample

// sample:bufferinput
func BufferInputDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// *ui.TextBuffer 为索引化文本（rope），适合大文档的局部编辑。
	// TextInputBuffer 是单行控件：给它多行文本会画到框外；多行请用下面的
	// TextAreaBuffer。
	buf := ui.NewTextBuffer("单行大文本：适合路径、SQL 与长标题的局部编辑")
	area := ui.NewTextBuffer("第一行\n第二行\n第三行\n")
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		ant.TextInputBuffer(buf, ant.AllowClear()).Style(s.Width(s.Fill))
		ant.TextAreaBuffer(area, ant.AllowClear()).Style(s.Width(s.Fill), s.Height(t.Space(20)))
	})
}

// /sample

// sample:findbar
func FindBarDemo() {
	// open 为 true 时显示查找栏；query 绑定输入框，匹配数与当前下标由调用方维护。
	// 查询非空时才显示「当前 / 匹配数」（与原生一致），示例预置一个查询词。
	host := ui.Column().Style(s.Width(s.Fill))
	open := ui.NewSignal(true)
	query := ui.NewSignal("report")
	cur := ui.NewSignal(0)
	host.Children(func() {
		ant.FindBar(open, query, ant.FindBarMatches(3), ant.FindBarCurrent(cur)).Style(s.Width(s.Fill))
	})
}

// /sample

// sample:gridview
func GridViewDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	items := make([]int, 60)
	for i := range items {
		items[i] = i
	}
	// FillWidth：不给容器定宽时网格按内容宽（333px）硬分 12 列，瓦片会被
	// 压成 17px 的细竖条、整行只占预览区 36%；铺满后由 minWidth 决定列数。
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		// 60 项：超过视口高度（40 单位）后出现纵向滚动条，才能看出虚拟滚动。
		ant.GridView(items, func(i int) int { return i }, func(i int) {
			box := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.
				SurfaceHover), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center))
			box.Children(func() {
				// 两位编号宽度稳定，不会因 10/11/12 多一位数字而折行，
				// 避免瓦片高度参差。
				ui.Textf("%02d", i+1).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		}, ant.GridViewMinWidthDIP(t.Space(24)), ant.GridViewHeightDIP(t.Space(20))).Style(s.Width(s.Fill), s.Height(t.Space(40)))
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
	buf := editor.NewBuffer("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello mygo\")\n}\n")
	// 开启 Go 语法高亮（页面简介与示例描述都写了「语法高亮」）。
	buf.SetLanguage(editor.LanguageNamed("go"))
	st := &editor.State{
		Buffer:     buf,
		ReadOnly:   true,
		SoftWrap:   true,
		FitContent: true,
	}
	host.Children(func() {
		// 高度随内容自适应（FitContent）：写死高度在紧凑密度下会缩小而行高不变，
		// 把收尾的 "}" 整行裁掉。
		ant.CodeEditor(st).Style(s.Width(s.Fill))
	})
}

// /sample

// sample:chartplot
func ChartPlotDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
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
	}).Style(s.Height(t.Space(45)), s.Width(s.Fill), s.Gap(t.Space(3)))
}

// /sample

// sample:richtexteditor
func RichTextEditorDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	host := ui.Column().Style(s.Width(s.Fill))
	text := richtext.Text{}
	text = text.Append("富文本示例\n", richtext.Attributes{Weight: 700})
	text = text.Append("支持段落、加粗。\n", richtext.Attributes{})
	doc := richtext.NewDocument(text)
	host.Children(func() {
		ant.RichTextEditor(doc, ant.RichTextEditorOptions{ReadOnly: true}).
			Style(s.Height(t.Space(24)), s.Width(s.Fill))
	})
}

// /sample

// sample:remoteimage
func RemoteImageDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
		ant.RemoteImage(RemoteImageURL,
			ant.RemoteImageOptions{MaxSide: 256}).
			Style(s.Width(t.Space(16)), s.Height(t.Space(16)), s.Radius(t.Space(8)))
		ui.Text("网络图片：占位图加载完成后淡入").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	})
}

// /sample

// RemoteImageURL 网络图片示例加载的地址。测试里会换成本地服务
// （CI 无外网时下载会一直重试、帧不收敛），示例源码保持真实的用法。
var RemoteImageURL = "https://avatars.githubusercontent.com/u/15365329?v=4"

// sample:backforward
func BackForwardDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// 路由由调用方持有；BackButton / ForwardButton 操作它的历史栈。
	rt := ui.NewRouter("/")
	rt.Push("/inbox")
	rt.Push("/inbox/42")
	col.Children(func() {
		ui.Row().Style(s.Gap(ui.Untrack(ui.Current().Theme).Space(2)), s.Align(s.Center)).Children(func() {
			ant.BackButton(rt)
			ant.ForwardButton(rt)
			// 位置文本用绑定读取路由器位置信号：点击返回 / 前进后随之更新。
			ui.Text(func() string { return "当前位置：" + rt.Location() }).Style(
				s.TextColor(s.Palette.Text.Alpha(0.45)), s.LineHeight(1.5715))
		})
	})
}

// /sample

// sample:diffview
func DiffViewDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	st := &ant.DiffViewState{
		Old: editor.NewBuffer("const port = 8080\n// TODO: read from env\n"),
		New: editor.NewBuffer("const port = 8081\n// TODO: read from env\n"),
	}
	col.Children(func() {
		ant.DiffView(st).Style(s.Height(ui.Untrack(c.Theme).Space(24)))
	})
}

// /sample

// sample:scrollboth
func ScrollBothDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 内容比视口更宽、更高，两个方向都出现滚动条。
	ant.ScrollBoth().Style(
		s.Height(t.Space(22)), s.Width(t.Space(40)),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Box().Style(s.Width(t.Space(80)), s.Height(t.Space(40)), s.Background(s.Palette.SurfaceHover)).Children(func() {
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
	t := ui.Untrack(ui.Current().Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	const v = 160
	// 不只靠颜色表达等级：文字给出当前等级与数值，并用 MeterLabel 关联朗读名。
	level := "正常"
	if v >= 180 {
		level = "危险"
	} else if v >= 120 {
		level = "警告"
	}
	col.Children(func() {
		ant.Meter(v, ant.MeterRange(0, 200), ant.MeterLevels(&ui.MeterLevels{Warning: 120, Critical: 180}),
			ant.MeterLabel(fmt.Sprintf("电平 %d / 200，%s", v, level)))
		// 量程放宽到 200 后，160 落在警告区而非顶满；下方标出当前值 / 量程。
		ui.Textf("%s · %d / 200", level, v).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:daterangeinput
func DateRangeInputDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local)
	rng := ui.NewSignal(ui.DateRange{Start: from, End: to})
	col.Children(func() {
		row := ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Center))
		row.Children(func() {
			ant.DateRangeInput(rng, ant.AriaLabel("订单日期"))
			ui.Text(func() string {
				r := rng.Get()
				if r.IsZero() {
					return "未选择日期范围"
				}
				return "查询区间：" + r.Start.Format("2006-01-02") + " ~ " + r.End.Format("2006-01-02")
			}).Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}

// /sample

// sample:rangecalendar
func RangeCalendarDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	rng := ui.NewSignal(ui.DateRange{
		Start: time.Date(2026, 12, 3, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local),
	})
	chosen := ui.NewSignal("")
	col.Children(func() {
		ant.RangeCalendar(rng,
			ant.RangeCalendarMonths(2),
			ant.RangeCalendarOnChoose(func(r ui.DateRange) {
				chosen.Set(r.Start.Format("2006-01-02") + " ~ " + r.End.Format("2006-01-02"))
			}),
		)
		ui.Text(func() string {
			if v := chosen.Get(); v != "" {
				return "已选择：" + v
			}
			return "点击日历选择起止两天"
		}).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:otpbasic
func OneTimeCodeBasicDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	// 初始留空，填满 6 位时才触发 OnComplete；预填 123456 会与「等待输入」矛盾。
	code := ui.NewSignal("")
	status := ui.NewSignal("尚未输入")
	col.Children(func() {
		ant.OneTimeCodeInput(code,
			ant.OneTimeCodeLength(6),
			ant.OneTimeCodeGroups(3, 3),
			ant.OneTimeCodeMasked(false),
			ant.OneTimeCodeDisabled(false),
			ant.OneTimeCodeAriaLabel("短信验证码"),
			ant.OneTimeCodeOnComplete(func(v string) { status.Set("已填满：" + v) }),
			ant.OneTimeCodeOnSubmit(func() { status.Set("已提交：" + code.Peek()) }),
		)
		ui.Text(func() string { return status.Get() }).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:otpmasked
func OneTimeCodeMaskedDemo() {
	code := ui.NewSignal("K7Q2PX")
	ant.OneTimeCodeInput(code,
		ant.OneTimeCodeLength(6),
		ant.OneTimeCodeAlphanumeric(),
		ant.OneTimeCodeMasked(true),
		ant.OneTimeCodeAriaLabel("字母数字验证码"),
	)
}

// /sample

// sample:otpaccept
func OneTimeCodeAcceptDemo() {
	code := ui.NewSignal("ABC")
	ant.OneTimeCodeInput(code,
		ant.OneTimeCodeLength(3),
		ant.OneTimeCodeAccept(func(r rune) (rune, bool) {
			return r, r == 'A' || r == 'B' || r == 'C'
		}),
		ant.OneTimeCodeAriaLabel("自定义字符验证码"),
	)
}

// /sample

// sample:shortcutrecorder
func ShortcutRecorderDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	keys := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
	empty := ui.NewSignal(ui.KeyShortcut{})
	recording := ui.NewSignal(false)
	col.Children(func() {
		ui.Text("已录制：点击后按组合键").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
		ant.ShortcutRecorder(keys,
			ant.ShortcutRecorderPlaceholder("点击后按下快捷键"),
			ant.ShortcutRecorderAriaLabel("显示启动器快捷键"),
			ant.ShortcutRecorderValidate(func(k ui.KeyShortcut) error {
				if k.Key == ui.KeySpace {
					return fmt.Errorf("空格键保留给播放器")
				}
				return nil
			}),
			ant.ShortcutRecorderOnRecording(func(on bool) { recording.Set(on) }),
		).Style(s.Width(t.Space(80)))
		ui.Text(func() string {
			if recording.Get() {
				return "正在录制：按带修饰键的组合键；Esc 取消，Backspace/Delete 清空"
			}
			return "当前快捷键：" + keys.Get().String()
		}).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text("空值占位：未录制时显示 Placeholder").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
		ant.ShortcutRecorder(empty,
			ant.ShortcutRecorderPlaceholder("点击后按下快捷键"),
			ant.ShortcutRecorderAriaLabel("录制备用快捷键"),
		).Style(s.Width(t.Space(80)))
		ui.Text(func() string { return fmt.Sprintf("备用快捷键：%q", empty.Get().String()) }).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text("校验：在已录制框中按 Ctrl+Space 会被 Validate 拒绝，错误显示为危险色并保持录制。").Style(
			s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	})
}

// /sample

// sample:previewcard
func PreviewCardDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	open := ui.NewSignal(false)
	col.Children(func() {
		ant.PreviewCard(func() {
			ant.Button("悬停查看用户")
		}, func() {
			ant.Title("Ada Lovelace", ant.H5)
			ant.Paragraph("分析机笔记作者，悬停即可预览。")
		},
			ant.PreviewCardOpen(open),
			ant.PreviewCardDelay(200*time.Millisecond),
			ant.PreviewCardCloseDelay(200*time.Millisecond),
			ant.PreviewCardPlacement(ui.Placement{Side: ui.SideBottom, Offset: 8}),
		)
		ui.Text(func() string {
			if open.Get() {
				return "预览卡片已打开"
			}
			return "将指针移到按钮上查看预览"
		}).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:previewcardopen
func PreviewCardOpenDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	open := ui.NewSignal(true)
	col.Children(func() {
		ui.Text("初始 open=true：弹层直接在触发下方居中展示（Offset 8）；点外部或 Esc 关闭，再点按钮可重新打开。").Style(
			s.TextColor(s.Palette.TextMuted), s.FontSize(12))
		ant.PreviewCard(func() {
			ant.Button("受控预览用户")
		}, func() {
			ant.Title("Grace Hopper", ant.H5)
			ant.Paragraph("编译器先驱；弹层由受控信号打开。")
		},
			ant.PreviewCardOpen(open),
			ant.PreviewCardDelay(200*time.Millisecond),
			ant.PreviewCardCloseDelay(200*time.Millisecond),
			ant.PreviewCardPlacement(ui.Placement{Side: ui.SideBottom, Offset: 8}),
		)
		ui.Text(func() string {
			if open.Get() {
				return "预览卡片已打开（受控）"
			}
			return "预览卡片已关闭：点按钮重新打开"
		}).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:codeeditable
func CodeEditorEditableDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	buf := editor.NewBuffer("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"editable mygo\")\n}\n")
	buf.SetLanguage(editor.LanguageNamed("go"))
	st := &editor.State{
		Buffer:   buf,
		ReadOnly: false,
		SoftWrap: true,
	}
	host.Children(func() {
		ant.CodeEditor(st).Style(s.Width(s.Fill), s.Height(t.Space(40)))
		ui.Text("可编辑：点击代码区即可输入；可选中、复制与粘贴。").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	})
}

// /sample

// sample:richtexteditable
func RichTextEditorEditableDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	text := richtext.Text{}
	text = text.Append("可编辑富文本\n", richtext.Attributes{Weight: 700})
	text = text.Append("点击输入，选中文字后按快捷键格式化。\n", richtext.Attributes{})
	doc := richtext.NewDocument(text)
	host.Children(func() {
		ant.RichTextEditor(doc).Style(s.Width(s.Fill), s.Height(t.Space(26)))
		ui.Text("可编辑：点击文档输入；选中文字后使用快捷键格式化（段落与加粗）。").Style(
			s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	})
}

// /sample

// sample:buffersizes
func BufferSizesDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	small := ui.NewTextBuffer("Small：单行缓冲，用于紧凑布局")
	middle := ui.NewTextBuffer("Middle：单行缓冲，默认档位")
	large := ui.NewTextBuffer("Large：单行缓冲，用于大字号界面")
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		ant.TextInputBuffer(small, ant.Size(ant.Small)).Style(s.Width(s.Fill))
		ant.TextInputBuffer(middle, ant.Size(ant.Middle)).Style(s.Width(s.Fill))
		ant.TextInputBuffer(large, ant.Size(ant.Large)).Style(s.Width(s.Fill))
	})
}

// /sample

// sample:bufferdisabled
func BufferDisabledDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	small := ui.NewTextBuffer("Small 禁用：不可编辑")
	middle := ui.NewTextBuffer("Middle 禁用：不可编辑")
	large := ui.NewTextBuffer("Large 禁用：不可编辑")
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		ant.TextInputBuffer(small, ant.Size(ant.Small), ant.Disabled(true)).Style(s.Width(s.Fill))
		ant.TextInputBuffer(middle, ant.Size(ant.Middle), ant.Disabled(true)).Style(s.Width(s.Fill))
		ant.TextInputBuffer(large, ant.Size(ant.Large), ant.Disabled(true)).Style(s.Width(s.Fill))
	})
}

// /sample

// sample:drangesizes
func DateRangeSizesDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local)
	small := ui.NewSignal(ui.DateRange{Start: from, End: to})
	middle := ui.NewSignal(ui.DateRange{Start: from, End: to})
	large := ui.NewSignal(ui.DateRange{Start: from, End: to})
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		row := func(label string, rng *ui.Signal[ui.DateRange], size ant.SizeKind) {
			ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				ant.DateRangeInput(rng, ant.Size(size), ant.AriaLabel("订单日期 "+label))
				ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
			})
		}
		row("Small", small, ant.Small)
		row("Middle", middle, ant.Middle)
		row("Large", large, ant.Large)
	})
}

// /sample

// sample:otpdisabled
func OneTimeCodeDisabledDemo() {
	code := ui.NewSignal("123456")
	ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(ui.Current().Theme).Space(2))).Children(func() {
		ant.OneTimeCodeInput(code,
			ant.OneTimeCodeLength(6),
			ant.OneTimeCodeGroups(3, 3),
			ant.OneTimeCodeDisabled(true),
			ant.OneTimeCodeAriaLabel("禁用的短信验证码"),
		)
		ui.Text("禁用：已填写的 6 位验证码保留显示，格子整体置灰、不可编辑。").Style(
			s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	})
}

// /sample

// sample:findbarnomatch
func FindBarNoMatchDemo() {
	open := ui.NewSignal(true)
	query := ui.NewSignal("zzz")
	cur := ui.NewSignal(0)
	ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(ui.Current().Theme).Space(1))).Children(func() {
		ant.FindBar(open, query, ant.FindBarMatches(0), ant.FindBarCurrent(cur))
		ui.Text("查询 zzz 命中 0 项：显示「无匹配项」，上 / 下按钮置灰。").Style(
			s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	})
}

// /sample

// sample:drangedisabled
func DateRangeDisabledDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local)
	small := ui.NewSignal(ui.DateRange{Start: from, End: to})
	middle := ui.NewSignal(ui.DateRange{Start: from, End: to})
	large := ui.NewSignal(ui.DateRange{Start: from, End: to})
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		row := func(label string, rng *ui.Signal[ui.DateRange], size ant.SizeKind) {
			ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				ant.DateRangeInput(rng, ant.Size(size), ant.Disabled(true), ant.AriaLabel("订单日期禁用 "+label))
				ui.Text(label+" 禁用").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
			})
		}
		row("Small", small, ant.Small)
		row("Middle", middle, ant.Middle)
		row("Large", large, ant.Large)
	})
}

// /sample
