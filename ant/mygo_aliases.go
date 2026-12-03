package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// 本文件收纳没有 antd 对应物、直接基于 MyGo 原语换肤的控件（StepSlider /
// Toolbar / GridView / FindBar / 导航按钮 / RichText / SVGIcon / 大文本输入 /
// 滚动容器 / 媒体视图）。有 antd 对应物的控件一律只保留 antd 命名的入口，
// 不再提供 MyGo 命名的别名（0.7 起 API 以 antd 为准）。

// StepSlider 带刻度滑动条。区间与步长走 NumberRange / NumberStep。
func StepSlider(c *ui.Context, value *float64, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	lo, hi, step := cfg.numberBounds()
	el := ui.StepSlider(c, value, lo, hi, step)
	applyControl(el, cfg)
	return el
}

// Toolbar 工具条容器：间距与圆角随主题。
func Toolbar(c *ui.Context, fn func()) ui.Element {
	t := c.Theme()
	return ui.Toolbar(c, fn).
		Gap(t.Space(1)).
		Padding(t.Space(1)).
		Radius(t.Radius).
		Background(t.Surface).
		Border(1, t.Border)
}

// GridOption 定制 GridView。
type GridOption func(*gridConfig)

type gridConfig struct{ minWidth, height float32 }

// GridMinWidth 网格项最小宽度（小于它时自动降列数）。
func GridMinWidth(w float32) GridOption { return func(c *gridConfig) { c.minWidth = w } }

// GridHeight 网格项固定高度（0 表示随内容）。
func GridHeight(h float32) GridOption { return func(c *gridConfig) { c.height = h } }

// GridView 网格视图：等宽网格 + 主题间距。列数由 n 与 GridMinWidth 决定。
func GridView(c *ui.Context, s *ui.GridState, n int, item func(i int), opts ...GridOption) ui.Element {
	cfg := &gridConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return ui.GridView(c, s, n, cfg.minWidth, cfg.height, item).Gap(c.Theme().Space(2))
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

// FindBar 查找栏：与 antd 无对应，保留原生交互并套主题面。
// 匹配数与当前下标走 FindBarMatches / FindBarCurrent。
func FindBar(c *ui.Context, open *bool, query *string, opts ...FindBarOption) ui.Element {
	cfg := &findBarConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	return ui.FindBar(c, open, query, cfg.matches, cfg.current).
		Padding(t.Space(1)).
		Radius(t.Radius).
		Background(t.Surface).
		Border(1, t.Border)
}

// BackButton 历史后退按钮。
func BackButton(c *ui.Context, r *ui.Router) ui.Element {
	return ui.BackButton(c, r)
}

// ForwardButton 历史前进按钮。
func ForwardButton(c *ui.Context, r *ui.Router) ui.Element {
	return ui.ForwardButton(c, r)
}

// RichText 富文本片段：统一字号与正文色。
func RichText(c *ui.Context, spans ...ui.Span) ui.Element {
	t := c.Theme()
	return ui.RichText(c, spans...).FontSize(t.FontSize).TextColor(t.Text)
}

// SVGIcon 渲染已解析的 *ui.SVG（图标常量请用 Icon）。
func SVGIcon(c *ui.Context, svg *ui.SVG) ui.Element {
	return ui.Icon(c, svg)
}

// TextInputBuffer 大文本单行输入：复用 Input 的外框与焦点环，
// 内部使用索引化 TextBuffer，适合百万行文档的局部编辑。
func TextInputBuffer(c *ui.Context, value *ui.TextBuffer, opts ...InputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	build := func(c *ui.Context) ui.Element {
		el := inputFrame(c, t, cfg)
		var inp ui.Element
		el.Children(func() {
			inp = ui.TextInputBuffer(c, value).Grow(1).Background(t.Surface).
				FontSize(internal.ControlFont(t, cfg.size)).
				Border(0, ui.Transparent).Padding(0).Radius(0)
			if cfg.label != "" {
				inp.Label(cfg.label)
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
	return build(c)
}

// TextAreaBuffer 大文本多行输入：复用 TextArea 的外框与焦点环。
func TextAreaBuffer(c *ui.Context, value *ui.TextBuffer, opts ...InputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	rows := cfg.rows
	if rows < 2 {
		rows = 2
	}
	el := ui.Row(c).
		MinHeight(t.Space(2)+internal.Rem(t, 1.7)*float32(rows)).
		Padding(t.Space(1), internal.InputPaddingX(t, cfg.size)).
		Radius(t.Radius).
		Background(t.Surface).
		AlignItems(ui.Start)
	if cfg.disabled {
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Border(1, t.Border)
		if el.Hovered() {
			el.Border(1, inputStatusColor(t, cfg.status))
		}
	}
	var inp ui.Element
	el.Children(func() {
		inp = ui.TextAreaBuffer(c, value).Grow(1).FillWidth().Background(t.Surface).
			Border(0, ui.Transparent).Padding(0).Radius(0).
			FontSize(internal.ControlFont(t, cfg.size))
		if cfg.disabled {
			inp.TextColor(internal.TextDisabled(t))
		}
		if cfg.label != "" {
			inp.Label(cfg.label)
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

// Scroll 纵向滚动容器。
func Scroll(c *ui.Context) ui.Element { return ui.Scroll(c) }

// ScrollBoth 双向滚动容器。
func ScrollBoth(c *ui.Context) ui.Element { return ui.ScrollBoth(c) }

// ScrollHorizontal 横向滚动容器。
func ScrollHorizontal(c *ui.Context) ui.Element { return ui.ScrollHorizontal(c) }

// Video 视频播放器画面：按主题圆角裁切。
func Video(c *ui.Context, p *ui.VideoPlayer) ui.Element {
	return ui.Video(c, p).Radius(c.Theme().Radius)
}

// WebView 网页视图：按主题圆角裁切。
func WebView(c *ui.Context, v ui.NativeWebView) ui.Element {
	return ui.WebView(c, v).Radius(c.Theme().Radius)
}

// NativeView 平台原生视图：按主题圆角裁切。
func NativeView(c *ui.Context, v ui.PlatformView) ui.Element {
	return ui.NativeView(c, v).Radius(c.Theme().Radius)
}

// SplitButton 分裂按钮（antd Dropdown.Button 的原生形态）。
func SplitButton(c *ui.Context, label string) ui.SplitButtonParts {
	parts := ui.SplitButton(c, label)
	parts.Group.Radius(c.Theme().Radius)
	return parts
}

// PrimarySplitButton 主色分裂按钮。
func PrimarySplitButton(c *ui.Context, label string) ui.SplitButtonParts {
	parts := ui.PrimarySplitButton(c, label)
	parts.Group.Radius(c.Theme().Radius)
	return parts
}
