package ant

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// native_skins.go —— 「原生补充」控件：MyGo 有、antd 没有的控件，统一放在 ant 包内
// 并套用 antd 主题（颜色 / 间距 / 圆角全部取自 c.Theme()，亮暗与密度切换同样生效）。
//
// 与 antd 重名的控件一律只保留 antd 命名的入口（见 02-widget-mapping §9.1）；
// 本文件只收纳**没有 antd 对应物**、因此无法按 antd 命名的控件。示例在
// samples/native（「原生补充」分组），每个控件一页并注明「无 antd 对应物」。
//
// 分类与保留理由：
//
//	┌ 容器与布局 ───────────────────────────────────────────────────────────────┐
//	│ Toolbar     工具条容器。antd 没有 Toolbar 组件（官网用 Space / Flex 排按钮），│
//	│             本项目把「间距 + 圆角 + 描边 + 容器色」封装成一个入口。           │
//	│ GridView    等宽网格视图（虚拟滚动）。antd 的 List grid 是另一种结构，无 1:1。  │
//	│ Scroll /    纵向 / 双向 / 横向滚动容器。antd 靠 CSS overflow，没有组件。      │
//	│ ScrollBoth / ScrollHorizontal                                               │
//	├ 导航 ──────────────────────────────────────────────────────────────────────┤
//	│ BackButton / ForwardButton  历史后退 / 前进（配合 ui.Router），antd 无。     │
//	├ 文本与图标 ────────────────────────────────────────────────────────────────┤
//	│ RichText    多段落富文本片段渲染（ui.Span 列表）。antd 用 Typography.Text 嵌套│
//	│             实现，结构不同；排印类需求请用 Title / Paragraph。                 │
//	│ SVGIcon     渲染调用方自己解析的 *ui.SVG（antd Icon 的「自定义 SVG 组件」）。 │
//	│             内置图标请用 ant.Icon(c, ant.IconXxx, ant.IconSizeDIP(size))。     │
//	├ 数据录入 ──────────────────────────────────────────────────────────────────┤
//	│ TextInputBuffer /  百万行级大文本输入，绑定 *ui.TextBuffer 而非 *string；    │
//	│ TextAreaBuffer     外观复用 Input / TextArea 的外框、悬停与焦点环。           │
//	├ 编辑器 ────────────────────────────────────────────────────────────────────┤
//	│ FindBar     编辑器查找栏（上一个 / 下一个 / 匹配计数），antd 无。            │
//	└ 媒体与平台视图 ────────────────────────────────────────────────────────────┘
//	  Video / WebView / NativeView  视频画面、网页视图、平台原生视图；按主题圆角裁切。
//
// 同类的子包适配（Markdown / CodeEditor / ChartPlot / RichTextEditor / RemoteImage）
// 在 subpackages.go。

// Toolbar 工具条容器（无 antd 对应物）：antd 没有 Toolbar 组件（官网用 Space / Flex
// 排按钮），这里把「间距 + 圆角 + 描边 + 容器色」封装成一个入口，内部放文字按钮：
//
//	ant.Toolbar(c, func() {
//	    ant.Button(c, "新建")
//	    ant.Button(c, "打开")
//	})
func Toolbar(fn func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Toolbar(fn).
		Style(style.Gap(t.Space(1)), style.Padding(t.Space(1)), style.Radius(t.Radius), style.Background(style.Palette.
			Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border))
}

// GridViewOption 定制 GridView。
type GridViewOption func(*gridConfig)

type gridConfig struct{ minWidth, height float32 }

// GridViewMinWidthDIP 网格项最小宽度（裸 DIP；小于它时自动降列数）。
func GridViewMinWidthDIP(dip float32) GridViewOption {
	return func(c *gridConfig) { c.minWidth = dip }
}

// GridViewHeightDIP 网格项固定高度（裸 DIP）。原生把高度直传单元格：0 会把
// 项钉成 0 高（非「随内容」），需要内容自适应时不要传本选项。
func GridViewHeightDIP(dip float32) GridViewOption {
	return func(c *gridConfig) { c.height = dip }
}

// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
// GridView 网格视图（无 antd 对应物）：等宽网格 + 虚拟滚动；antd 的 List grid
// 是按行列断点的另一种结构。列数由 n 与 GridViewMinWidthDIP 决定：
//
//	ant.GridView(c, &state, 200, func(i int) { ant.Card(c, "项", func() {}) },
//	    ant.GridViewMinWidthDIP(160), ant.GridViewHeightDIP(120))
func GridView(s *ui.GridState, n int, item func(i int), opts ...GridViewOption) ui.Element {
	c := ui.Current()
	cfg := &gridConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.GridView(s, n, cfg.minWidth, cfg.height, item).Style(style.Gap(c.Theme().Space(2)))
}

// FindBarOption 定制 FindBar。
type FindBarOption func(*findBarConfig)

type findBarConfig struct {
	matches int
	current *int
}

// FindBarMatches 匹配总数（显示「第 n / 总数」）。
func FindBarMatches(n int) FindBarOption { return func(c *findBarConfig) { c.matches = n } }

// FindBarCurrent 当前匹配下标（可写：点上一个/下一个会修改它）。
func FindBarCurrent(cur *int) FindBarOption { return func(c *findBarConfig) { c.current = cur } }

// FindBar 查找栏（无 antd 对应物）：编辑器内「查找 / 上一个 / 下一个 / 匹配计数」，
// antd 没有此组件。匹配数与当前下标走 FindBarMatches / FindBarCurrent：
//
//	ant.FindBar(c, &app.findOpen, &app.query, ant.FindBarMatches(n), ant.FindBarCurrent(&app.match))
func FindBar(open *bool, query *string, opts ...FindBarOption) ui.Element {
	c := ui.Current()
	cfg := &findBarConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.FindBar(open, query, cfg.matches, cfg.current).
		Style(style.Padding(t.Space(1)), style.Radius(t.Radius), style.Background(style.Palette.
			Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border))
}

// BackButton 历史后退按钮（无 antd 对应物，配合 ui.Router）：
//
//	ant.BackButton(c, r)
func BackButton(r *ui.Router) ui.Element {
	return ui.BackButton(r)
}

// ForwardButton 历史前进按钮（无 antd 对应物，配合 ui.Router）。
func ForwardButton(r *ui.Router) ui.Element {
	return ui.ForwardButton(r)
}

// RichText 富文本片段（无 antd 对应物）：把 ui.Span 列表渲染为统一字号 / 正文色的
// 一段文字；antd 用 Typography.Text 嵌套实现同样效果，排印需求请优先用 Title / Paragraph：
//
//	ant.RichText(c, ui.Span{Text: "共 "}, ui.Span{Text: "12", Weight: 600}, ui.Span{Text: " 项"})
func RichText(spans ...ui.Span) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Spans(spans).Style(style.FontSize(t.FontSize), style.TextColor(style.Palette.Text))
}

// SVGIcon 渲染调用方自己解析的 *ui.SVG（antd Icon 的「自定义 SVG 组件」场景，
// 无独立 antd 控件）。与原生 ui.Icon(c, *ui.SVG) 等价，仅因包内 Icon 留给
// antd 内置图标常量而另名。内置图标请用 Icon(c, Search, IconSizeDIP(20))。
func SVGIcon(svg *ui.SVG) ui.Element {
	return ui.Icon(svg)
}

// TextInputBuffer 大文本单行输入（无 antd 对应物）：绑定索引化的 *ui.TextBuffer，
// 适合百万行级文档的局部编辑；外观复用 Input 的外框、悬停与焦点环。
// 共享选项中 Size / Disabled / OnChange / OnSubmit / AriaLabel / Invalid（含
// Warning）与 Placeholder / AllowClear 生效；Loading / OnClick 与 InputMaxLength /
// InputPrefix / InputSuffix / InputAddon* 暂不支持：
//
//	buf := ui.NewTextBuffer("…")
//	ant.TextInputBuffer(c, buf)
func TextInputBuffer(value *ui.TextBuffer, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := c.Theme()

	build := func() ui.Element {
		el := inputFrame(t, cfg)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if st := inputEffectiveStatus(cfg.inputStatus()); st != "" && !cfg.disabled && !el.Hovered() {
			// 校验态静态描边，与 TextInput 一致。
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			el.Border(1, inputStatusBase(t, st))
		}
		var inp ui.Element
		el.Children(func() {
			// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			inp = ui.TextInputBuffer(value).Style(style.Grow(1), style.Background(style.Palette.Surface), style.FontSize(internal.ControlFont(t, cfg.size)), style.BorderWidth(0), style.BorderColor(style.Transparent), style.Padding(0), style.Radius(0))
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.ph != "" {
				// Placeholder 与 TextAreaBuffer 同款接线（此前 godoc 与矩阵
				// 声称生效、实现漏接）。
				// TODO(mygo 1.0): .PlaceholderColor is an attribute now: put s.PlaceholderColor(…) in the element's Style, given a signal or a function of the state
				inp.Placeholder(cfg.ph).PlaceholderColor(inputPlaceholderColor(t, cfg))
			}
			// 清除按钮（antd allowClear）：有内容即显示，不依赖悬停（同 TextInput）。
			if cfg.allowClear && !cfg.disabled && !cfg.readonly && value.Len() > 0 {
				clearControl(t, func() {
					value.Replace(0, value.Len(), "")
					if cfg.onChg != nil {
						cfg.onChg()
					}
				})
			}
		})
		el.Disabled(cfg.disabled).DimDisabled(false)
		if cfg.readonly {
			el.ReadOnly(true)
		}
		if !cfg.disabled && inp.Focused() {
			inputFocusRing(el, t, cfg)
		}
		fireInputEvents(inp, cfg)
		return el
	}
	return build()
}

// TextAreaBuffer 大文本多行输入（无 antd 对应物）：绑定 *ui.TextBuffer，
// 外观复用 TextArea 的外框、悬停与焦点环；antd 没有这种性能变体。共享选项
// 的生效范围同 TextInputBuffer，另支持 TextAreaRows 与 Placeholder。
func TextAreaBuffer(value *ui.TextBuffer, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := c.Theme()

	rows := cfg.rows
	if rows < 2 {
		rows = 2
	}
	// TODO(mygo 1.0): .MinHeight(t.Space(2) + internal.Rem(t, 1.7)*float32(rows)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().
		Style(style.MinHeight(t.Space(2)+internal.Rem(t, 1.7)*float32(rows)), style.Padding(t.Space(1), internal.InputPaddingX(t, cfg.size)), style.Radius(t.Radius), style.Background(style.Palette.
			Surface), style.Align(style.Start))
	if cfg.disabled {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Background(internal.FillDisabled(t)).Border(1, style.Palette.Border)
	} else {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		el.Border(1, style.Palette.Border)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if el.Hovered() {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			el.Border(1, inputStatusColor(t, cfg.inputStatus()))
		}
	}
	var inp ui.Element
	el.Children(func() {
		// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		inp = ui.TextAreaBuffer(value).Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0), style.Background(style.Palette.Surface), style.BorderWidth(0), style.BorderColor(style.Transparent), style.Padding(0), style.Radius(0), style.FontSize(internal.ControlFont(t, cfg.size)))
		if cfg.disabled {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			inp.TextColor(internal.TextDisabled(t))
		}
		if cfg.label != "" {
			inp.Label(cfg.label)
		}
		if cfg.ph != "" {
			// TODO(mygo 1.0): .PlaceholderColor is an attribute now: put s.PlaceholderColor(…) in the element's Style, given a signal or a function of the state
			inp.Placeholder(cfg.ph).PlaceholderColor(inputPlaceholderColor(t, cfg))
		}
		// 清除按钮（antd allowClear）：有内容即显示，不依赖悬停（同 TextArea）。
		if cfg.allowClear && !cfg.disabled && !cfg.readonly && value.Len() > 0 {
			clearControl(t, func() {
				value.Replace(0, value.Len(), "")
				if cfg.onChg != nil {
					cfg.onChg()
				}
			})
		}
	})
	el.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.readonly {
		el.ReadOnly(true)
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if st := inputEffectiveStatus(cfg.inputStatus()); st != "" && !cfg.disabled && !el.Hovered() {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		el.Border(1, inputStatusBase(t, st))
	}
	if !cfg.disabled && inp.Focused() {
		inputFocusRing(el, t, cfg)
	}
	fireInputEvents(inp, cfg)
	return el
}

// Scroll 纵向滚动容器（无 antd 对应物：antd 靠 CSS overflow，没有滚动容器组件）。
func Scroll() ui.Element { return ui.ScrollView() }

// ScrollBoth 双向滚动容器（无 antd 对应物）。
func ScrollBoth() ui.Element { return ui.ScrollView().Style(style.Overflow(style.ScrollBoth)) }

// ScrollHorizontal 横向滚动容器（无 antd 对应物）。
func ScrollHorizontal() ui.Element {
	return ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX))
}

// Video 视频播放器画面（无 antd 对应物）：按主题圆角裁切。
func Video(p *ui.VideoPlayer) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Video(p).Style(style.Radius(c.Theme().Radius))
}

// WebView 网页视图（无 antd 对应物）：按主题圆角裁切。
func WebView(v ui.NativeWebView) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.WebView(v).Style(style.Radius(c.Theme().Radius))
}

// NativeView 平台原生视图（无 antd 对应物）：按主题圆角裁切。
func NativeView(v ui.PlatformView) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.NativeView(v).Style(style.Radius(c.Theme().Radius))
}
