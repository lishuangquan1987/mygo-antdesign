package ant

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpaceOption 定制 Space。
type SpaceOption func(*spaceConfig)

type spaceConfig struct {
	size      SizeKind // 间距档：Small 2 / Middle 4（默认）/ Large 6 单位
	custom    bool
	gapUnits  float32
	vertical  bool
	align     style.Alignment
	fillWidth bool
	wrap      bool
}

// spaceUnits 间距档对应的主题单位数（antd size：small 8 / middle 16 / large 24px）。
func spaceUnits(s SizeKind) float32 {
	switch s {
	case Small:
		return 2
	case Large:
		return 6
	default:
		return 4
	}
}

// SpaceSize 设置间距档（antd size）：Small 8 / Middle 16（默认）/ Large 24px。
// antd 的默认值是 small（8px），本库默认 middle——有意的差异。
func SpaceSize(s SizeKind) SpaceOption { return func(c *spaceConfig) { c.size = s } }

// SpaceGap 覆盖间距（单位数，经 t.Space 换算，随密度缩放；antd size 传数字）。
func SpaceGap(units float32) SpaceOption {
	return func(c *spaceConfig) { c.custom = true; c.gapUnits = units }
}

// SpaceVertical 纵向排列（antd orientation="vertical"）；纵向时子项默认交叉轴
// 拉伸（antd 仅横向 Space 默认 align-items: center），需要居中请在其后传 SpaceAlign。
func SpaceVertical() SpaceOption {
	return func(c *spaceConfig) {
		c.vertical = true
		c.align = style.Stretch
	}
}

// SpaceAlign 对齐方式（默认 ui.Center，对齐 antd align="center"）。
func SpaceAlign(a style.Alignment) SpaceOption { return func(c *spaceConfig) { c.align = a } }

// SpaceFillWidth 宽度撑满。
func SpaceFillWidth() SpaceOption { return func(c *spaceConfig) { c.fillWidth = true } }

// SpaceWrap 子元素超出时自动换行（antd wrap）。
func SpaceWrap() SpaceOption { return func(c *spaceConfig) { c.wrap = true } }

// Space 间距容器（antd Space）：给一组子元素统一加间距，子元素通过
// 返回值的 .Children(func() { ... }) 提供：
//
//	ant.Space(c, ant.SpaceAlign(ui.Center)).Children(func() {
//	    ant.Button(c, "取消")
//	    ant.Button(c, "确定", ant.Primary())
//	})
func Space(opts ...SpaceOption) ui.Element {
	c := ui.Current()
	cfg := &spaceConfig{size: Middle, align: style.Center}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	gap := spaceUnits(cfg.size)
	if cfg.custom {
		gap = cfg.gapUnits
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if cfg.vertical {
		// TODO(mygo 1.0): .Gap(t.Space(gap)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .AlignItems(cfg.align) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Align(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		el := ui.Column().Style(style.Gap(t.Space(gap)), style.Align(cfg.align))
		if cfg.fillWidth {
			// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
			el.FillWidth()
		}
		return el
	}
	// TODO(mygo 1.0): .Gap(t.Space(gap)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .AlignItems(cfg.align) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Align(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().Style(style.Gap(t.Space(gap)), style.Align(cfg.align))
	if cfg.wrap {
		// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(true) in the element's Style, given a signal or a function of the state
		el.Wrap()
	}
	if cfg.fillWidth {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
		el.FillWidth()
	}
	return el
}

// compactCell 紧密组合（SpaceCompact）的一个子项：grow 为 true 时占满剩余宽度
// （输入类），否则按内容宽（按钮 / 标签块）。相邻项以 -1px 重叠描边，看起来
// 是一体的组合。
type compactCell struct {
	fn   func()
	grow bool
}

// compactJoin 记录正在构建的紧凑组合子项的位置（构建期同步设置），让 Button /
// 输入框 / 选择类触发器把接缝一侧的圆角改为直角——只靠外层裁切无法去掉子项自身
// 的圆角描边，否则接缝处会露出两个圆角形成的缺口。
type joinPos uint8

const (
	joinNone joinPos = iota
	joinFirst
	joinMiddle
	joinLast
)

var compactJoin joinPos

// joinRadius 按紧凑组合位置收口圆角：首项只留左侧圆角、末项只留右侧、中间项直角。
func joinRadius(el ui.Element, r float32) ui.Element {
	switch compactJoin {
	case joinFirst:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		return el.Radius(r, 0, 0, r)
	case joinLast:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		return el.Radius(0, r, r, 0)
	case joinMiddle:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		return el.Radius(0)
	}
	return el
}

func compactGroup(cells []compactCell) ui.Element {
	c := ui.Current()
	t := c.Theme()
	row := ui.Row().Style(style.Align(style.Stretch))
	row.Children(func() {
		for i, cell := range cells {
			box := ui.Box()
			if cell.grow {
				// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
				box.Grow(1)
			}
			if i > 0 {
				// TODO(mygo 1.0): .MarginStart is an attribute now: put s.MarginStart(…) in the element's Style, given a signal or a function of the state
				box.MarginStart(-1)
			}
			switch {
			case i == 0 && i == len(cells)-1:
				// 单子项：保持完整圆角（antd 单子项 Compact 不改圆角；此前
				// 只留左侧圆角，右侧被裁成直角）。
				// TODO(mygo 1.0): .Clip is an attribute now: put s.Overflow(s.Clip) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				box.Radius(t.Radius).Clip()
			case i == 0:
				// TODO(mygo 1.0): .Clip is an attribute now: put s.Overflow(s.Clip) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				box.Radius(t.Radius, 0, 0, t.Radius).Clip()
			case i == len(cells)-1:
				// TODO(mygo 1.0): .Clip is an attribute now: put s.Overflow(s.Clip) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				box.Radius(0, t.Radius, t.Radius, 0).Clip()
			default:
				// TODO(mygo 1.0): .Clip is an attribute now: put s.Overflow(s.Clip) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				box.Radius(0).Clip()
			}
			switch {
			case i == 0 && i == len(cells)-1:
				compactJoin = joinNone
			case i == 0:
				compactJoin = joinFirst
			case i == len(cells)-1:
				compactJoin = joinLast
			default:
				compactJoin = joinMiddle
			}
			// defer 复位：子项构建闭包 panic 时 compactJoin 不残留到后续构建。
			defer func() { compactJoin = joinNone }()
			box.Children(cell.fn)
		}
	})
	return row
}

// SpaceCompact 紧凑组合（antd Space.Compact）：多个控件无间隙拼接，相邻处
// 共用 1px 描边并只保留外侧圆角。首个子项视为输入类、占满剩余宽度，其余按
// 内容宽（antd Input + Button 的常见组合）：
//
//	ant.SpaceCompact(c, func() { ant.TextInput(c, &q) }, func() { ant.Button(c, "搜索", ant.Primary()) })
//
// 子项需自带描边与圆角（TextInput / Button / Select 等均满足）。
func SpaceCompact(items ...func()) ui.Element {
	// 公共入口：首个子项视为输入类占满剩余宽度，其余按内容宽（antd Input + Button
	// 的紧凑组合）；需要别的伸缩分配时用 withAddons 等内部组合。
	cells := make([]compactCell, len(items))
	for i, it := range items {
		cells[i] = compactCell{fn: it, grow: i == 0 && len(items) > 1}
	}
	return compactGroup(cells)
}

// RowOption 定制 Row。
type RowOption func(*rowConfig)

type rowConfig struct {
	gutter  float32 // 主题单位数（antd gutter，0 表示无间距）
	justify style.Alignment
	align   style.Alignment
	wrap    bool
}

// RowGutter 栅格间距（主题单位数，如 ant.RowGutter(4) 为 16px；antd gutter）。
func RowGutter(units float32) RowOption { return func(c *rowConfig) { c.gutter = units } }

// RowJustify 主轴对齐（Start / Center / End / SpaceBetween / SpaceAround）。
func RowJustify(a style.Alignment) RowOption { return func(c *rowConfig) { c.justify = a } }

// RowAlign 交叉轴对齐（Start / Center / End / Stretch）。
func RowAlign(a style.Alignment) RowOption { return func(c *rowConfig) { c.align = a } }

// RowWrap 允许换行（antd wrap）。antd 的默认值是换行，本库默认不换行
// （窄窗口下栅格不会意外折行），需要换行时显式传入——这是有意的差异。
func RowWrap() RowOption { return func(c *rowConfig) { c.wrap = true } }

// Row 24 栅格行（antd Row）：子元素用 Col 声明占比；默认不换行、顶对齐。
// 与原生 ui.Row(c) 同名不同义：原生是普通的 flex 行，这里是 antd 的 24 栅格
// （子项用 Col 的 span 占比）；只要横排请直接用 ui.Row：
//
//	ant.Row(c, ant.RowGutter(4)).Children(func() {
//	    ant.Col(c, 12).Children(func() { ... })
//	    ant.Col(c, 6, ant.ColOffset(6)).Children(func() { ... })
//	})
func Row(opts ...RowOption) ui.Element {
	c := ui.Current()
	cfg := &rowConfig{align: style.Start}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .AlignItems(cfg.align) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Align(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Justify(cfg.justify) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Justify(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.Align(cfg.align), style.Justify(cfg.justify))
	if cfg.gutter > 0 {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		row.Gap(t.Space(cfg.gutter))
	}
	if cfg.wrap {
		// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(true) in the element's Style, given a signal or a function of the state
		row.Wrap()
	}
	return row
}

// ColOption 定制 Col。
type ColOption func(*colConfig)

type colConfig struct {
	offset int // 左侧空出的格数（antd offset）
}

// ColOffset 左侧偏移格数（antd offset）。
func ColOffset(n int) ColOption { return func(c *colConfig) { c.offset = n } }

// Col 栅格列（antd Col）：span 为 1–24 的占比（24 为整行）：
//
//	ant.Col(c, 8).Children(func() { ... })
func Col(span int, opts ...ColOption) ui.Element {
	cfg := &colConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	if span < 1 {
		span = 1
	}
	// TODO(mygo 1.0): .Grow(float32(span + cfg.offset)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Row().Style(style.Grow(float32(span+cfg.offset)), style.NoShrink(true))
	if cfg.offset > 0 {
		// 偏移用一段按格数加权的空白占位；以最小宽度（占本列的 offset/(span+offset)）
		// 锁定，避免子项的 FillWidth（100%）把占位挤成 0 而让 offset 失效。
		total := float32(span + cfg.offset)
		col.Children(func() {
			// TODO(mygo 1.0): .MinWidthPercent(float32(cfg.offset) / total * 100) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.MinWidth(style.Percent(float32(cfg.offset)/total*100)), style.NoShrink(true))
		})
	}
	return col
}

// FlexOption 定制 Flex。
type FlexOption func(*flexConfig)

type flexConfig struct {
	vertical bool
	justify  style.Alignment
	align    style.Alignment
	gapUnits float32
	wrap     bool
	grow     float32
	hasGrow  bool
	fill     bool
}

// FlexVertical 主轴改为纵向（antd vertical）。
func FlexVertical() FlexOption { return func(c *flexConfig) { c.vertical = true } }

// FlexJustify 主轴对齐（Start/Center/End/SpaceBetween…）。
func FlexJustify(a style.Alignment) FlexOption { return func(c *flexConfig) { c.justify = a } }

// FlexAlign 交叉轴对齐。
func FlexAlign(a style.Alignment) FlexOption { return func(c *flexConfig) { c.align = a } }

// FlexGap 间距（单位数，经 t.Space 换算）。
func FlexGap(units float32) FlexOption { return func(c *flexConfig) { c.gapUnits = units } }

// FlexWrap 允许换行（antd wrap）。仅横向 Flex 生效；FlexVertical 时被忽略。
func FlexWrap() FlexOption { return func(c *flexConfig) { c.wrap = true } }

// FlexGrow 拉伸比例。
func FlexGrow(f float32) FlexOption { return func(c *flexConfig) { c.grow, c.hasGrow = f, true } }

// FlexFill 撑满父容器（宽 + 高）。
func FlexFill() FlexOption { return func(c *flexConfig) { c.fill = true } }

// Flex 弹性布局容器（antd Flex）：统一封装主轴方向、对齐与间距：
//
//	ant.Flex(c, ant.FlexJustify(ui.SpaceBetween), ant.FlexAlign(ui.Center)).Children(func() {
//	    ant.Title(c, "标题", ant.H4)
//	    ant.Button(c, "新建", ant.Primary())
//	})
func Flex(opts ...FlexOption) ui.Element {
	c := ui.Current()
	cfg := &flexConfig{align: style.Stretch}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	var el ui.Element
	if cfg.vertical {
		el = ui.Column()
	} else {
		el = ui.Row()
	}
	// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
	el.Justify(cfg.justify).AlignItems(cfg.align)
	if cfg.gapUnits > 0 {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		el.Gap(t.Space(cfg.gapUnits))
	}
	if cfg.wrap && !cfg.vertical {
		// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(true) in the element's Style, given a signal or a function of the state
		el.Wrap()
	}
	if cfg.hasGrow {
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		el.Grow(cfg.grow)
	}
	if cfg.fill {
		// TODO(mygo 1.0): .Fill is an attribute now: put s.Width(s.Fill), s.Height(s.Fill) in the element's Style, given a signal or a function of the state
		el.Fill()
	}
	return el
}

// GridOption 定制 Grid。
type GridOption func(*gridLayoutConfig)

type gridLayoutConfig struct {
	columns int
	gap     float32 // 主题单位数
}

// GridColumns 列数（等宽）。
func GridColumns(n int) GridOption { return func(c *gridLayoutConfig) { c.columns = n } }

// GridGap 列间距 / 行间距（主题单位数，默认 3 即标准密度 12px）。
func GridGap(units float32) GridOption { return func(c *gridLayoutConfig) { c.gap = units } }

// Grid 等宽网格布局（antd Row/Col 的简化版）：默认 3 列等宽，列数用 GridColumns(n)
// 指定、间距用 GridGap；需要 24 栅格占比 / 偏移时用 Row + Col。与原生
// ui.Grid(c) 同名：ant 把列数与间距做成 Option（原生由布局属性设置），其余一致：
//
//	ant.Grid(c, ant.GridColumns(3)).Children(func() {
//	    ant.Card(c, "卡片一", func() { ant.Paragraph(c, "内容") })
//	    ant.Card(c, "卡片二", func() { ant.Paragraph(c, "内容") })
//	})
func Grid(opts ...GridOption) ui.Element {
	c := ui.Current()
	cfg := &gridLayoutConfig{columns: 3, gap: 3}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Columns(cfg.columns) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(cfg.gap)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(style.Columns(style.Repeat(cfg.columns, style.Fr(1))), style.Gap(t.Space(cfg.gap)), style.Width(style.Fill))
}

// SplitOption 定制分隔面板（Split / SplitVertical / SplitPercent /
// SplitVerticalPercent 共用）的首栏位置。
type SplitOption func(*splitConfig)

type splitConfig struct {
	size  *float32 // Split / SplitVertical 的首栏尺寸（DIP），受控
	ratio *float32 // SplitPercent / SplitVerticalPercent 的首栏百分比，受控
}

// SplitSizeDIP 绑定首栏尺寸（裸 DIP，与原生 ui.Split / ui.SplitVertical 的
// size 同一单位；二者读取）：由调用方持有，程序修改即可移动分隔条。不传时
// 位置由控件自己保存。首栏尺寸没有 SizeKind 档位，按 R5 以 DIP 给值并带
// DIP 后缀（同 AffixTopDIP / IconSizeDIP）。
func SplitSizeDIP(size *float32) SplitOption {
	return func(c *splitConfig) { c.size = size }
}

// SplitRatio 绑定首栏所占的百分比（0–100；SplitPercent 与 SplitVerticalPercent
// 读取）：由调用方持有，程序修改即可移动分隔条。不传时位置由控件自己保存。
func SplitRatio(p *float32) SplitOption {
	return func(c *splitConfig) { c.ratio = p }
}

func applySplitOptions(cfg *splitConfig, opts []SplitOption) {
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
}

// splitHost 非受控分隔面板的容器：分隔条位置存在这个元素的局部状态里，
// 调用方不必为它声明状态。返回值作为 ant.Split* 的元素，调用方照常链式
// 设置 .Fill() / .FillWidth().Height()，内部分隔面板撑满它。
// initial 是库内状态的初始值：inUnits 时是主题单位数（经 t.Space 换算），
// 否则是百分比。
func splitHost(bound *float32, initial float32, inUnits, vertical bool, split func(size *float32) ui.Element) ui.Element {
	c := ui.Current()
	if bound != nil {
		// 受控：直接是分隔面板本身。
		return split(bound)
	}
	var host ui.Element
	if vertical {
		host = ui.Column()
	} else {
		host = ui.Row()
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	size := ui.Local(host, "ant.split.size", func() float32 {
		if inUnits {
			return c.Theme().Space(initial)
		}
		return initial
	})
	host.Children(func() { split(size).Fill() })
	return host
}

// Split 水平分隔面板（antd Split）：左右两栏，中间分隔条拖拽调整。分隔条的
// 位置默认由控件自己保存（初始左栏 50 个主题单位，标准密度下 200 DIP、
// 紧凑密度下 150 DIP），需要程序控制或记住它时用 SplitSizeDIP 绑定：
//
//	ant.Split(c, func() {
//	    ant.Sidebar(...)
//	}, func() {
//	    ant.Card(...)
//	}).Fill()
//	ant.Split(c, app.files, app.editor, ant.SplitSizeDIP(&app.leftWidth)).Fill()
func Split(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.size, 50, true, false, func(size *float32) ui.Element {
		return ui.Split(size, first, second)
	})
}

// SplitVertical 垂直分隔面板（上下两栏，分隔条位置默认由控件自己保存，
// 初始上栏 25 个主题单位，标准密度下 100 DIP；SplitSizeDIP 绑定它）。
func SplitVertical(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.size, 25, true, true, func(size *float32) ui.Element {
		return ui.SplitVertical(size, first, second)
	})
}

// SplitPercent 水平分隔面板（百分比 0–100，两栏随容器等比缩放）。分隔条的
// 位置默认由控件自己保存（初始左栏 50%），SplitRatio 绑定它：
//
//	ant.SplitPercent(c, func() { ... }, func() { ... }).Fill()
//	ant.SplitPercent(c, app.files, app.editor, ant.SplitRatio(&app.sidebarPercent)).Fill()
func SplitPercent(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.ratio, 50, false, false, func(p *float32) ui.Element {
		return ui.SplitPercent(p, first, second)
	})
}

// SplitVerticalPercent 垂直分隔面板（百分比；分隔条位置默认由控件自己保存，
// 初始上栏 50%，SplitRatio 绑定它）。
func SplitVerticalPercent(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.ratio, 50, false, true, func(p *float32) ui.Element {
		return ui.SplitVerticalPercent(p, first, second)
	})
}

// AffixOption 定制 Affix。
type AffixOption func(*affixConfig)

type affixConfig struct {
	top      float32
	bottom   float32
	atBottom bool
}

// AffixTopDIP 距离顶部 dip（裸 DIP）处吸顶（默认 0）。吸顶偏移没有
// SizeKind 档位，按 R5 直接以 DIP 给值并带 DIP 后缀。
func AffixTopDIP(dip float32) AffixOption { return func(c *affixConfig) { c.top = dip } }

// AffixBottomDIP 固钉到底部（antd Affix offsetBottom）：滚动容器内让内容在距离
// 底部 dip（裸 DIP）处吸底，常用于底部操作栏。
func AffixBottomDIP(dip float32) AffixOption {
	return func(c *affixConfig) { c.bottom, c.atBottom = dip, true }
}

// Affix 固钉（antd Affix）：滚动容器内让内容吸顶（默认）或经 AffixBottomDIP
// 吸底。元素方法 el.Sticky() 提供能力，无需额外状态：
//
//	ant.Affix(c, func() { ant.Title(c, "日志", ant.H4) }, ant.AffixTopDIP(8))
func Affix(fn func(), opts ...AffixOption) ui.Element {
	cfg := &affixConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	el := ui.Row().Style(style.Width(style.Fill))
	if cfg.atBottom {
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Sticky is an attribute now: put s.Position(s.Sticky) in the element's Style, given a signal or a function of the state
		el.Sticky().Bottom(cfg.bottom)
	} else {
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Sticky is an attribute now: put s.Position(s.Sticky) in the element's Style, given a signal or a function of the state
		el.Sticky().Top(cfg.top)
	}
	el.Children(fn)
	return el
}
