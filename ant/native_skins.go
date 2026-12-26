package ant

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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
//	│             内置图标请用 ant.Icon(ant.IconXxx, ant.IconSizeDIP(size))。        │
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
//	ant.Toolbar(func() {
//	    ant.Button("新建")
//	    ant.Button("打开")
//	})
func Toolbar(fn func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Toolbar(fn).Style(
		style.Gap(t.Space(1)),
		style.Padding(t.Space(1)),
		style.Radius(t.Radius),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
	)
}

// GridViewOption 定制 GridView。
type GridViewOption func(*gridConfig)

type gridConfig struct{ minWidth, height float32 }

// GridViewMinWidthDIP 网格项最小宽度（裸 DIP；小于它时自动降列数）。
func GridViewMinWidthDIP(dip float32) GridViewOption {
	return func(c *gridConfig) { c.minWidth = dip }
}

// GridViewHeightDIP 网格项固定高度（裸 DIP）。只传 GridViewMinWidthDIP 时行高
// 保持 MyGo 默认的 120 DIP；只传本选项时最小列宽同样保持默认 120 DIP（未传的
// 维度不会被 CellSize 的 1 DIP 下限钳掉）。
func GridViewHeightDIP(dip float32) GridViewOption {
	return func(c *gridConfig) { c.height = dip }
}

// GridView 网格视图（无 antd 对应物）：等宽网格 + 虚拟滚动；antd 的 List grid
// 是按行列断点的另一种结构。
//
// v2 按 MyGo 1.0 的数据驱动签名重构：直接接收条目（切片、信号、memo 或函数）、
// 键函数与条目内容回调，不再接收 ui.GridState：
//
//	ant.GridView(items, func(it Item) int { return it.ID }, func(it Item) {
//	    ant.Card(it.Title, func() {})
//	}, ant.GridViewMinWidthDIP(160), ant.GridViewHeightDIP(120))
//
// 与 v1 的差异：v1 的 *ui.GridState 选择态 / 滚动状态在 v2 暂不保留（需要选择
// 能力时请直接用 MyGo 的 ui.GridView(...).Select(...)）；本入口只负责 ant 的
// 间距外观与列宽 / 行高选项。
func GridView[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K,
	item func(T), opts ...GridViewOption) ui.Element {
	c := ui.Current()
	cfg := &gridConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	g := ui.GridView(items, key, func(v T, _ ui.ListRow) { item(v) })
	if cfg.minWidth > 0 || cfg.height > 0 {
		// MyGo 的 CellSize 会把未给的维度钳到 1 DIP（max(x,1)），只传一个
		// 选项时列宽 / 行高会塌成 1px；未传的维度沿用 MyGo GridView 的默认
		// 单元格尺寸（最小列宽 120、行高 120）。
		minW, height := cfg.minWidth, cfg.height
		if minW <= 0 {
			minW = 120
		}
		if height <= 0 {
			height = 120
		}
		g.CellSize(minW, height)
	}
	g.Style(style.Gap(t.Space(2)))
	return g.Element
}

// FindBarOption 定制 FindBar。
type FindBarOption func(*findBarConfig)

type findBarConfig struct {
	matches int
	current *ui.Signal[int]
}

// FindBarMatches 匹配总数（显示「第 n / 总数」）。
func FindBarMatches(n int) FindBarOption { return func(c *findBarConfig) { c.matches = n } }

// FindBarCurrent 当前匹配下标（可写：点上一个/下一个会修改它）。
func FindBarCurrent(cur *ui.Signal[int]) FindBarOption {
	return func(c *findBarConfig) { c.current = cur }
}

// FindBar 查找栏（无 antd 对应物）：编辑器内「查找 / 上一个 / 下一个 / 匹配计数」，
// antd 没有此组件。匹配总数走 FindBarMatches，当前下标走 FindBarCurrent：
//
//	findOpen, query := ui.NewSignal(false), ui.NewSignal("")
//	ant.FindBar(findOpen, query, ant.FindBarMatches(n), ant.FindBarCurrent(match))
//
// v2 说明：MyGo 1.0 的 ui.FindBar 不返回元素、也没有样式钩子，无法叠加 ant 的
// 外框（padding + 圆角 + 描边）。本实现按其交互语义用 v2 原语自绘：Enter 跳到
// 下一项、Shift+Enter 上一项、Esc / 「确定」关闭，当前下标自动钳制在匹配范围内；
// 文案统一走 ant.Locale。
func FindBar(open *ui.Signal[bool], query *ui.Signal[string], opts ...FindBarOption) ui.Element {
	c := ui.Current()
	cfg := &findBarConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	current := cfg.current
	if current == nil {
		current = ui.NewSignal(0)
	}
	total := cfg.matches
	clamp := func(v int) int {
		if total <= 0 {
			return 0
		}
		if v < 0 {
			return 0
		}
		if v >= total {
			return total - 1
		}
		return v
	}
	ui.Watch(current.Get, func(v, _ int) {
		if cv := clamp(v); cv != v {
			current.Set(cv)
		}
	})
	step := func(d int) {
		if total <= 0 {
			return
		}
		cur := clamp(current.Peek())
		current.Set((cur + d + total) % total)
	}

	host := ui.Row()
	host.Children(func() {
		ui.Show(open, func() {
			bar := ui.Row().Style(
				style.Padding(t.Space(1)),
				style.Radius(t.Radius),
				style.Background(style.Palette.Surface),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Gap(t.Space(2)),
				style.Align(style.Center),
			)
			bar.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					open.Set(false)
					return true
				}
				return false
			})
			bar.Children(func() {
				Icon(Search, IconSizeDIP(t.Space(4)), IconColor(internal.TextTertiary(t)))
				inp := ui.TextInput(query)
				inp.Placeholder(loc().Search)
				inp.OnSubmit(func() {
					if ui.Current().Modifiers()&ui.Shift != 0 {
						step(-1)
					} else {
						step(1)
					}
				})
				inp.Style(
					style.Width(t.Space(50)),
					style.Background(style.Transparent),
					style.BorderWidth(0),
					style.Padding(0, t.Space(1)),
					style.FontSize(t.FontSize),
				)
				inp.Label(loc().Search)
				inp.AutoFocus()
				ui.Text(func() string {
					if query.Get() == "" {
						return ""
					}
					if total == 0 {
						return loc().NoMatches
					}
					return fmt.Sprintf("%d / %d", clamp(current.Get())+1, total)
				}).Style(
					style.MinWidth(t.Space(18)),
					style.TextColor(internal.TextTertiary(t)),
					style.FontSize(t.FontSize),
					style.SingleLine(true),
				).Role(ui.RoleStatus)
				prev := ui.ButtonBase().Style(
					style.Width(t.Space(6)),
					style.Height(t.Space(6)),
					style.Radius(t.Radius),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Hover(style.Background(internal.FillSecondary(t))),
				).Label(loc().FindPrevious)
				prev.Children(func() { Icon(Up, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) })
				prev.OnClick(func() { step(-1) })
				next := ui.ButtonBase().Style(
					style.Width(t.Space(6)),
					style.Height(t.Space(6)),
					style.Radius(t.Radius),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Hover(style.Background(internal.FillSecondary(t))),
				).Label(loc().FindNext)
				next.Children(func() { Icon(Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) })
				next.OnClick(func() { step(1) })
				if total == 0 {
					prev.Disabled(true)
					next.Disabled(true)
				}
				Button(loc().Ok, ButtonText(), Size(Small), OnClick(func() {
					open.Set(false)
				}))
			})
		})
	})
	return host
}

// BackButton 历史后退按钮（无 antd 对应物，配合 ui.Router）：
//
//	ant.BackButton(r)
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
//	ant.RichText(ui.Span{Text: "共 "}, ui.Span{Text: "12", Style: style.FontWeight(600)}, ui.Span{Text: " 项"})
func RichText(spans ...ui.Span) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Spans(spans).Style(style.FontSize(t.FontSize), style.TextColor(style.Palette.Text))
}

// SVGIcon 渲染调用方自己解析的 *ui.SVG（antd Icon 的「自定义 SVG 组件」场景，
// 无独立 antd 控件）。与原生 ui.Icon(*ui.SVG) 等价，仅因包内 Icon 留给
// antd 内置图标常量而另名。内置图标请用 Icon(Search, IconSizeDIP(20))。
func SVGIcon(svg *ui.SVG) ui.Element {
	return ui.Icon(svg)
}

// TextInputBuffer 大文本单行输入（无 antd 对应物）：绑定索引化的 *ui.TextBuffer，
// 适合百万行级文档的局部编辑；外观复用 Input 的外框、悬停与焦点环。
// 共享选项中 Size / Disabled / OnChange / OnSubmit / AriaLabel / Invalid（含
// Warning）与 Placeholder / AllowClear / ReadOnly 生效；Loading / OnClick 与 InputMaxLength /
// InputPrefix / InputSuffix / InputAddon* 暂不支持：
//
//	buf := ui.NewTextBuffer("…")
//	ant.TextInputBuffer(buf)
func TextInputBuffer(value *ui.TextBuffer, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	el := inputFrame(t, cfg)
	var inp *ui.TextInputElement
	el.Children(func() {
		// 包一层 Box：MyGo 按树位置复用节点状态，单行 / 多行缓冲区切换时
		// 不让输入节点继承另一种编辑器的滚动偏移（同 input.go 的处理）。
		// 这层 Box 同时是单行溢出的裁剪层：外层 inputFrame 只有固定高度，
		// Box 拿满该高度（Height Fill）并 Clip，内层再填满 Box 并裁剪，多行
		// 文本就只会被画在 32px 框内，不会用 Surface 底色盖掉上下描边。
		wrap := ui.Box().Style(
			style.Grow(1),
			style.Height(style.Fill),
			style.MinHeight(0),
			style.Overflow(style.Clip),
		)
		wrap.Children(func() {
			inp = ui.TextInputBuffer(value)
			if cfg.readonly {
				inp.ReadOnly(true)
			}
			if cfg.ph != "" {
				inp.Placeholder(cfg.ph)
			}
			if cfg.onSub != nil {
				// 与 TextInput / TextAreaBuffer 一致：禁用或只读时拦截 Enter 提交。
				onSub, blocked := cfg.onSub, cfg.disabled || cfg.readonly
				inp.OnSubmit(func() {
					if blocked {
						return
					}
					onSub()
				})
			}
			// 内层原生文本输入自带边框 / 内边距 / 圆角由外层 inputFrame 统一负责，
			// 这里清空，避免双边框。单行字段必须自己裁掉超出一行的绘制：外层
			// inputFrame 是固定 32px 高的 Row，若内层没有高度约束 + 裁剪，多行
			// 缓冲区（示例曾传入多行文本）会把文字画到框外，并用不透明底色盖掉
			// 外框的上下描边。Height(Fill)/MinHeight(0) 让内层只占外框内容区，
			// Overflow(Clip) 兜住换行溢出；紧凑档同样不会被原生 28px 最小高度
			// 撑破。
			attrs := []style.Attr{
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.MinHeight(0),
				style.Background(style.Palette.Surface),
				style.FontSize(internal.ControlFont(t, cfg.size)),
				style.BorderWidth(0),
				style.BorderColor(style.Transparent),
				style.Padding(0),
				style.Radius(0),
				style.Overflow(style.Clip),
			}
			if cfg.disabled {
				// 外层 inputFrame 已铺 colorBgContainerDisabled；内层若继续铺
				// Surface 会把禁用底色盖成白色。与 TextInput / TextArea 一致，
				// 显式写禁用底色与禁用文字色（DimDisabled(false) 下不再自动淡化）。
				attrs = append(attrs,
					style.Background(internal.FillDisabled(t)),
					style.TextColor(internal.TextDisabled(t)),
				)
			}
			if cfg.ph != "" {
				attrs = append(attrs, style.PlaceholderColor(inputPlaceholderColor(t, cfg)))
			}
			inp.Style(attrs...)
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
		})
		// 清除按钮（antd allowClear）：有内容即显示，不依赖悬停（同 TextInput）。
		// TextBuffer 的内容变化经 Edits() 的信号跟踪，供 ui.Show 跟随。
		if cfg.allowClear && !cfg.disabled && !cfg.readonly {
			ui.Show(func() bool {
				value.Edits()
				return value.Len() > 0
			}, func() {
				clearControl(t, func() {
					value.Replace(0, value.Len(), "")
					if cfg.onChg != nil {
						cfg.onChg()
					}
				})
			})
		}
	})
	el.Disabled(cfg.disabled).DimDisabled(false)
	if !cfg.disabled {
		inputFocusRing(el, t, cfg)
	}
	fireInputEvents(inp.Element, cfg)
	return el
}

// TextAreaBuffer 大文本多行输入（无 antd 对应物）：绑定 *ui.TextBuffer，
// 外观复用 TextArea 的外框、悬停与焦点环；antd 没有这种性能变体。共享选项
// 的生效范围同 TextInputBuffer，另支持 TextAreaRows 与 Placeholder。
func TextAreaBuffer(value *ui.TextBuffer, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle, rows: 3}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	rows := cfg.rows
	if rows <= 0 {
		// 默认 3 行（与 TextArea 一致）；显式 TextAreaRows(1) 支持 1 行。
		rows = 3
	}
	el := ui.Row().Style(
		style.MinHeight(t.Space(2)+internal.Rem(t, 1.7)*float32(rows)),
		style.Padding(t.Space(1), internal.InputPaddingX(t, cfg.size)),
		style.Radius(t.Radius),
		style.Background(style.Palette.Surface),
		style.Align(style.Start),
		// 外观复用 TextArea：antd raw textarea 的 all 300ms CSS ease 同样
		// 覆盖边框与焦点阴影。
		ui.Animate(&ui.Transition{Animation: textAreaMotion, Colors: true, Shadow: true}),
	)
	if cfg.disabled {
		el = el.Style(
			style.Background(internal.FillDisabled(t)),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
		)
	} else {
		// 校验态静态描边，与 TextArea 一致：默认 colorBorder，自定义校验态
		// 取状态本色；悬停/聚焦边色交回 inputFocusRing 的互斥 When 层。
		inv := formItemInvalidSnapshot()
		invalid := inv.staticForStyle()
		border := style.Palette.Border
		if st := inputEffectiveStatusWith(cfg.inputStatus(), invalid); st != "" {
			border = inputStatusBaseWith(t, st, invalid)
		}
		el = el.Style(
			style.BorderWidth(1),
			style.BorderColor(border),
		)
	}
	el = bindFormInvalidInput(el, t, cfg, formItemInvalidSnapshot())
	var inp *ui.TextAreaElement
	el.Children(func() {
		wrap := ui.Box().Style(style.Grow(1))
		wrap.Children(func() {
			inp = ui.TextAreaBuffer(value)
			// 同 TextArea：按 rows 固定可见行数，否则原生至少 3 行会把 rows 1/2 吃掉。
			inp.Lines(rows, rows)
			if cfg.readonly {
				inp.ReadOnly(true)
			}
			if cfg.ph != "" {
				inp.Placeholder(cfg.ph)
			}
			if cfg.onSub != nil {
				onSub, blocked := cfg.onSub, cfg.disabled || cfg.readonly
				inp.OnSubmit(func() {
					if blocked {
						return
					}
					onSub()
				})
			}
			attrs := []style.Attr{
				style.Width(style.Fill),
				style.MinHeight(0),
				style.Background(style.Palette.Surface),
				style.BorderWidth(0),
				style.BorderColor(style.Transparent),
				style.Padding(0),
				style.Radius(0),
				style.FontSize(internal.ControlFont(t, cfg.size)),
			}
			if cfg.disabled {
				attrs = append(attrs, style.TextColor(internal.TextDisabled(t)))
			}
			if cfg.ph != "" {
				attrs = append(attrs, style.PlaceholderColor(inputPlaceholderColor(t, cfg)))
			}
			inp.Style(attrs...)
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
		})
		// 清除按钮（antd allowClear）：有内容即显示，不依赖悬停（同 TextArea）。
		if cfg.allowClear && !cfg.disabled && !cfg.readonly {
			ui.Show(func() bool {
				value.Edits()
				return value.Len() > 0
			}, func() {
				clearControl(t, func() {
					value.Replace(0, value.Len(), "")
					if cfg.onChg != nil {
						cfg.onChg()
					}
				})
			})
		}
	})
	el.Disabled(cfg.disabled).DimDisabled(false)
	if !cfg.disabled {
		inputFocusRing(el, t, cfg)
	}
	fireInputEvents(inp.Element, cfg)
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
	return ui.Video(p).Style(style.Radius(ui.Untrack(c.Theme).Radius))
}

// WebView 网页视图（无 antd 对应物）：按主题圆角裁切。
func WebView(v ui.NativeWebView) ui.Element {
	c := ui.Current()
	return ui.WebView(v).Style(style.Radius(ui.Untrack(c.Theme).Radius))
}

// NativeView 平台原生视图（无 antd 对应物）：按主题圆角裁切。
func NativeView(v ui.PlatformView) ui.Element {
	c := ui.Current()
	return ui.NativeView(v).Style(style.Radius(ui.Untrack(c.Theme).Radius))
}
