package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/egoist/mygo/ui/video"
)

// subpackages.go —— MyGo UI 子包的「原生补充」适配（与 native_skins.go 同类：
// MyGo 有、antd 没有的控件，统一放在 ant 包内并套用 antd 主题）。
//
// 适配 ui/markdown、ui/editor、ui/chart、ui/richtext、ui/netimage、ui/video 六个子包：
// 子包保留自身交互与渲染，本文件只统一主题圆角 / 字号 / 描边，不重新实现。
// 示例在 samples/native（「原生补充」分组），每个控件一页并注明「无 antd 对应物」。
//
//	Markdown        Markdown 渲染（标题 / 列表 / 代码块 / 锚点 / 复制）。
//	CodeEditor      只读 / 可编辑代码视图（语法高亮由 ui/editor 提供）。
//	ChartPlot       坐标图（轴 / 刻度 / 绘图区），配色取主题语义色。
//	RichTextEditor  富文本编辑器（工具条 + 文档模型）。
//	RemoteImage     网络图片（占位 / 加载 / 失败态随主题）。
//	Video           见 native_skins.go（视频画面，按主题圆角裁切）。

// MarkdownOptions 是 markdown.Options 的别名（见 MyGo 文档）。
type MarkdownOptions = markdown.Options

// MarkdownOption 定制 Markdown 渲染：对 MarkdownOptions 的字段就地赋值
// （Options 内含 sync.Map，不可按值拷贝，故不提供整份覆盖的入口）。
type MarkdownOption func(*MarkdownOptions)

// MarkdownOnLink 点击链接的回调（替代默认的打开行为）。
func MarkdownOnLink(fn func(url string)) MarkdownOption {
	return func(o *MarkdownOptions) { o.OnLink = fn }
}

// MarkdownLinkMenu 自定义链接右键菜单。
func MarkdownLinkMenu(fn func(m *ui.Menu, url string)) MarkdownOption {
	return func(o *MarkdownOptions) { o.LinkMenu = fn }
}

// MarkdownExtensions 是 markdown/parser.Extensions 的别名（语法扩展位标志）。
type MarkdownExtensions = parser.Extensions

// MarkdownSyntax 设置语法扩展（不传时为 parser.Default：GFM + 脚注 + 数学 +
// 告示 + 提及 + 引用）。取值常量在 MyGo 的 parser 包（parser.GFM /
// parser.ExtFootnotes / parser.ExtTables 等），构造非零值需导入该包；本别名
// 让签名与文档中的扩展类型不必直接引用 parser。
func MarkdownSyntax(e MarkdownExtensions) MarkdownOption {
	return func(o *MarkdownOptions) { o.Extensions = e }
}

// Markdown 渲染 Markdown 文档（MyGo ui/markdown，无 antd 对应物）：锚点、代码块、
// 复制为 Markdown 等交互由原语提供，主题取自当前窗口：
//
//	ant.Markdown(c, "## 标题\n\n- 列表项")
//	ant.Markdown(c, src, ant.MarkdownOnLink(app.open))
func Markdown(src string, opts ...MarkdownOption) ui.Element {
	if len(opts) == 0 {
		return markdown.View(src, nil)
	}
	o := &MarkdownOptions{}
	for _, f := range opts {
		if f != nil { // nil 选项一律跳过（包级契约）
			f(o)
		}
	}
	return markdown.View(src, o)
}

// CodeEditorState 是 editor.State 的别名。
type CodeEditorState = editor.State

// CodeEditor 代码编辑器（MyGo ui/editor，无 antd 对应物）：语法高亮、多光标、
// 查找替换、折叠与补全由原语提供，外层按主题圆角裁切。
func CodeEditor(st *CodeEditorState) ui.Element {
	c := ui.Current()
	return editor.View(st).Radius(c.Theme().Radius)
}

// DiffViewState 是 editor.DiffState 的别名。
type DiffViewState = editor.DiffState

// DiffView 差异视图（MyGo ui/editor，无 antd 对应物）。
func DiffView(st *DiffViewState) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return editor.DiffView(st).Style(s.Radius(c.Theme().Radius))
}

// ChartAxes 是 chart.Axes 的别名。
type ChartAxes = chart.Axes

// ChartTick 是 chart.Tick 的别名。
type ChartTick = chart.Tick

// ChartPlot 坐标图（MyGo ui/chart，无 antd 对应物）：轴刻度与绘图区由原语排布，
// build 在绘图区 area 内绘制网格线与数据标记（配色请取主题语义色）。签名由
// 原生 chart.Plot 决定：build 不接收 *ui.Context、也不返回元素。
func ChartPlot(axes ChartAxes, build func(area ui.Element)) ui.Element {
	c := ui.Current()
	return chart.Plot(axes, build).Radius(c.Theme().Radius)
}

// RemoteImageOptions 是 netimage.Options 的别名（结构体选项，不是函数式选项）。
type RemoteImageOptions = netimage.Options

// RemoteImage 网络图片（MyGo ui/netimage，无 antd 对应物）：占位图 → 加载完成淡入；
// 本地图片请用 ant.Image。选项以结构体字面量给出，只取第一个：
//
//	ant.RemoteImage(c, url, ant.RemoteImageOptions{Fit: ui.Contain, NoFade: true})
func RemoteImage(url string, o ...RemoteImageOptions) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return netimage.Image(url, o...).Style(s.Radius(c.Theme().Radius))
}

// RichTextDocument 是 richtext.Document 的别名。
type RichTextDocument = richtext.Document

// RichTextEditorOptions 是 richtext.EditorOptions 的别名。
type RichTextEditorOptions = richtext.EditorOptions

// RichTextEditor 富文本编辑器（MyGo ui/richtext，无 antd 对应物）：Markdown 快捷键、
// 选区格式化、任务列表等由原语提供。
func RichTextEditor(doc *RichTextDocument, options ...RichTextEditorOptions) ui.Element {
	c := ui.Current()
	return richtext.Editor(doc, options...).Radius(c.Theme().Radius)
}

// OpenVideo 从文件打开视频（MyGo ui/video），交给 ant.Video 显示：
//
//	player, err := ant.OpenVideo("waves.mp4")
//	ant.Video(c, player).FillWidth()
func OpenVideo(path string) (*ui.VideoPlayer, error) {
	return video.Open(path)
}
