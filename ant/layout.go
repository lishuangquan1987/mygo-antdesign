package ant

import (
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// SpaceOption 定制 Space。
type SpaceOption func(*spaceConfig)

type spaceConfig struct {
	size      SizeKind // 间距档：Small 2 / Middle 4（默认）/ Large 6 单位
	custom    bool
	gapUnits  float32
	vertical  bool
	align     s.Alignment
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
		c.align = s.Stretch
	}
}

// SpaceAlign 对齐方式（默认 ui.Center，对齐 antd align="center"）。
func SpaceAlign(a s.Alignment) SpaceOption { return func(c *spaceConfig) { c.align = a } }

// SpaceFillWidth 宽度撑满。
func SpaceFillWidth() SpaceOption { return func(c *spaceConfig) { c.fillWidth = true } }

// SpaceWrap 子元素超出时自动换行（antd wrap）。
func SpaceWrap() SpaceOption { return func(c *spaceConfig) { c.wrap = true } }

// Space 间距容器（antd Space）：给一组子元素统一加间距，子元素通过
// 返回值的 .Children(func() { ... }) 提供：
//
//	ant.Space(ant.SpaceAlign(s.Center)).Children(func() {
//	    ant.Button("取消")
//	    ant.Button("确定", ant.Primary())
//	})
func Space(opts ...SpaceOption) ui.Element {
	c := ui.Current()
	cfg := &spaceConfig{size: Middle, align: s.Center}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	gap := spaceUnits(cfg.size)
	if cfg.custom {
		gap = cfg.gapUnits
	}

	attrs := []s.Attr{s.Gap(t.Space(gap)), s.Align(cfg.align)}
	if cfg.fillWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	if cfg.vertical {
		return ui.Column().Style(attrs...)
	}
	if cfg.wrap {
		attrs = append(attrs, s.Wrap(true))
	}
	return ui.Row().Style(attrs...)
}

// compactCell 紧密组合（SpaceCompact）的一个子项：grow 为 true 时占满剩余宽度
// （输入 Addon 内部组合用），否则按内容宽（SpaceCompact 默认）。相邻项以 -1px
// 重叠描边，看起来是一体的组合。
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

var compactJoin atomic.Uint32

// joinRadius 按紧凑组合位置收口圆角：首项只留左侧圆角、末项只留右侧、中间项直角。
func joinRadius(el ui.Element, r float32) ui.Element {
	switch joinPos(compactJoin.Load()) {
	case joinFirst:
		return el.Style(s.Radius(r, 0, 0, r))
	case joinLast:
		return el.Style(s.Radius(0, r, r, 0))
	case joinMiddle:
		return el.Style(s.Radius(0))
	}
	return el
}

func compactGroup(cells []compactCell) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Align(s.Stretch))
	row.Children(func() {
		for i, cell := range cells {
			var attrs []s.Attr
			if cell.grow {
				attrs = append(attrs, s.Grow(1))
			}
			if i > 0 {
				// 相邻子项重叠 1px：抵消描边宽度，贴合 antd Compact 的负外边距。
				attrs = append(attrs, s.MarginStart(-internal.LineWidth))
			}
			switch {
			case i == 0 && i == len(cells)-1:
				// 单子项：保持完整圆角（antd 单子项 Compact 不改圆角；此前
				// 只留左侧圆角，右侧被裁成直角）。
				attrs = append(attrs, s.Radius(t.Radius), s.Overflow(s.Clip))
			case i == 0:
				attrs = append(attrs, s.Radius(t.Radius, 0, 0, t.Radius), s.Overflow(s.Clip))
			case i == len(cells)-1:
				attrs = append(attrs, s.Radius(0, t.Radius, t.Radius, 0), s.Overflow(s.Clip))
			default:
				attrs = append(attrs, s.Radius(0), s.Overflow(s.Clip))
			}
			box := ui.Box().Style(attrs...)
			switch {
			case i == 0 && i == len(cells)-1:
				compactJoin.Store(uint32(joinNone))
			case i == 0:
				compactJoin.Store(uint32(joinFirst))
			case i == len(cells)-1:
				compactJoin.Store(uint32(joinLast))
			default:
				compactJoin.Store(uint32(joinMiddle))
			}
			// defer 复位：子项构建闭包 panic 时 compactJoin 不残留到后续构建。
			defer compactJoin.Store(uint32(joinNone))
			box.Children(cell.fn)
		}
	})
	return row
}

// SpaceCompact 紧凑组合（antd Space.Compact）：多个控件无间隙拼接，相邻处
// 共用 1px 描边并只保留外侧圆角。默认按 antd 的 inline-flex 语义：子项按自身
// 内容宽度排列、不拉伸，按钮组紧邻贴合：
//
//	ant.SpaceCompact(func() { ant.Button("操作") }, func() { ant.Button("", ant.ButtonIcon(ant.Down)) })
//
// 输入类子项（TextInput / Select 等根节点为 Width Fill、在按内容定宽的包装盒
// 里没有宽度基准，实测会被压成 0 宽）不要直接传给 SpaceCompact；输入 + 按钮
// 组合请用 SpaceCompactGrowFirst（撑满父容器并使首项占满剩余宽度）：
//
//	ant.SpaceCompactGrowFirst(func() { ant.TextInput(q) }, func() { ant.Button("搜索", ant.Primary()) })
//
// 行为提示（v2.0.0 前）：此前 SpaceCompact 会强制首项 Grow，按钮组因此出现
// 空隙；现在默认不改任何子项宽度（与 antd inline-flex 一致），输入 + 按钮
// 组合请改用 SpaceCompactGrowFirst。
//
// 子项需自带描边与圆角（TextInput / Button / Select 等均满足）。
func SpaceCompact(items ...func()) ui.Element {
	cells := make([]compactCell, len(items))
	for i, it := range items {
		cells[i] = compactCell{fn: it}
	}
	return compactGroup(cells)
}

// SpaceCompactGrowFirst 撑满父容器（Width Fill）并让首个子项占满剩余宽度
// （Grow(1)），其余按内容宽相邻——antd Space.Compact 的 block 配合
// Input + Button 的常见组合。**首项必须是 TextInput / Select / NumberInput 等
// 输入类**；首项若是 Button 等定宽控件，其包装会被 Grow 撑宽、按钮自身不拉伸，
// 会在按钮与后续项之间留下空隙（误用）。纯按钮组请用 SpaceCompact；需要整行
// 撑满但子项不拉伸，可用 ant.SpaceCompact(...).Style(s.Width(s.Fill))。
//
//	ant.SpaceCompactGrowFirst(func() { ant.TextInput(q) }, func() { ant.Button("搜索", ant.Primary()) })
func SpaceCompactGrowFirst(items ...func()) ui.Element {
	cells := make([]compactCell, len(items))
	for i, it := range items {
		cells[i] = compactCell{fn: it, grow: i == 0 && len(items) > 1}
	}
	return compactGroup(cells).Style(s.Width(s.Fill))
}

// SpaceCompactBlock 是 SpaceCompactGrowFirst 的旧名（行为完全相同：撑满父容器
// 并让首项占满）。保留仅为兼容上一轮已在用的调用；新代码请用
// SpaceCompactGrowFirst，纯按钮组用 SpaceCompact。
//
// Deprecated: 用 SpaceCompactGrowFirst。SpaceCompactBlock 的名字容易被当作
// antd 的 block（只拉满容器、不拉伸子项）而误传 Button 首项，结果是包装被
// Grow 撑宽、按钮分离；SpaceCompactGrowFirst 的名字明确了“首项占满”，误用
// 只会在首项本应是输入类时发生。
func SpaceCompactBlock(items ...func()) ui.Element {
	return SpaceCompactGrowFirst(items...)
}

// RowOption 定制 Row。
type RowOption func(*rowConfig)

type rowConfig struct {
	gutter  float32 // 主题单位数（antd gutter，0 表示无间距）
	justify s.Alignment
	align   s.Alignment
	wrap    bool
}

// RowGutter 栅格间距（主题单位数，如 ant.RowGutter(4) 为 16px；antd gutter）。
func RowGutter(units float32) RowOption { return func(c *rowConfig) { c.gutter = units } }

// RowJustify 主轴对齐（Start / Center / End / SpaceBetween / SpaceAround）。
func RowJustify(a s.Alignment) RowOption { return func(c *rowConfig) { c.justify = a } }

// RowAlign 交叉轴对齐（Start / Center / End / Stretch）。
func RowAlign(a s.Alignment) RowOption { return func(c *rowConfig) { c.align = a } }

// RowWrap 允许换行（antd wrap）。antd 的默认值是换行，本库默认不换行
// （窄窗口下栅格不会意外折行），需要换行时显式传入——这是有意的差异。
func RowWrap() RowOption { return func(c *rowConfig) { c.wrap = true } }

// Row 24 栅格行（antd Row）：子元素用 Col 声明占比；默认不换行、顶对齐。
// 与原生 ui.Row() 同名不同义：原生是普通的 flex 行，这里是 antd 的 24 栅格
// （子项用 Col 的 span 占比）；只要横排请直接用 ui.Row：
//
//	ant.Row(ant.RowGutter(4)).Children(func() {
//	    ant.Col(12).Children(func() { ... })
//	    ant.Col(6, ant.ColOffset(6)).Children(func() { ... })
//	})
func Row(opts ...RowOption) ui.Element {
	c := ui.Current()
	cfg := &rowConfig{align: s.Start}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	attrs := []s.Attr{s.Width(s.Fill), s.Align(cfg.align), s.Justify(cfg.justify)}
	if cfg.gutter > 0 {
		attrs = append(attrs, s.Gap(t.Space(cfg.gutter)))
	}
	if cfg.wrap {
		attrs = append(attrs, s.Wrap(true))
	}
	return ui.Row().Style(attrs...)
}

// ColOption 定制 Col。
type ColOption func(*colConfig)

type colConfig struct {
	offset int // 左侧空出的格数（antd offset）
}

// ColOffset 左侧偏移格数（antd offset）。
func ColOffset(n int) ColOption { return func(c *colConfig) { c.offset = n } }

// Col 栅格列（antd Col）：span 为 1–24 的占比（24 为整行）；每列最多占行宽的
// span/24（另加 ColOffset 的格数），不随兄弟列的 span 之和放大：单独的
// Col(12) 是半行、两个 Col(6) 各占四分之一（封顶后余下的空间留空，由 Row 的
// 对齐方式分配）。
//
// 实现为 Grow(span+offset) + 隐式 0 基准 + MaxWidth((span+offset)/24)：
// Grow>0 时 MyGo 的 flex 基准是 0，所以 RowWrap 的换行判定不会因「百分比基准 +
// 列间距超过 100%」提前折行；增长后再由 MaxWidth 封顶。兄弟之和 <=24 时各列
// 不超过自己的栅格占比；和为 24 的行（含与 RowGutter 合用、RowWrap 换行）仍
// 像旧版 grow 分配那样分摊扣除列间距后的宽度，保持既有几何。兄弟之和 >24 时
// 按 Grow 权重分摊行宽（不会超出整行）。span 限制在 1..24，offset 在 0..24。
//
//	ant.Col(8).Children(func() { ... })
//	ant.Col(8, ant.ColOffset(8)).Children(func() { ... })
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
	if span > 24 {
		span = 24
	}
	offset := cfg.offset
	if offset < 0 {
		offset = 0
	}
	if offset > 24 {
		offset = 24
	}
	// 关键：不设显式 Basis，只设 Grow。MyGo 在 Grow>0 且无 Basis 时用 0 基准
	// （等价 CSS flex:1），RowWrap 按内容/0 基准决定折行，不会在百分比基准 +
	// 列间距超过 100% 时提前换行；增长结果再由 MaxWidth 封顶到本列栅格占比。
	share := float32(span+offset) / 24 * 100
	col := ui.Row().Style(
		s.Grow(float32(span+offset)),
		s.NoShrink(true),
		s.MaxWidth(s.Percent(share)),
	)
	if offset > 0 {
		// 偏移用一段按格数加权的空白占位；以最小宽度（占本列的 offset/(span+offset)）
		// 锁定，避免子项的 FillWidth（100%）把占位挤成 0 而让 offset 失效。
		total := float32(span + offset)
		col.Children(func() {
			ui.Box().Style(s.MinWidth(s.Percent(float32(offset)/total*100)), s.NoShrink(true))
		})
	}
	return col
}

// FlexOption 定制 Flex。
type FlexOption func(*flexConfig)

type flexConfig struct {
	vertical bool
	justify  s.Alignment
	align    s.Alignment
	gapUnits float32
	wrap     bool
	grow     float32
	hasGrow  bool
	fill     bool
}

// FlexVertical 主轴改为纵向（antd vertical）。
func FlexVertical() FlexOption { return func(c *flexConfig) { c.vertical = true } }

// FlexJustify 主轴对齐（Start/Center/End/SpaceBetween…）。
func FlexJustify(a s.Alignment) FlexOption { return func(c *flexConfig) { c.justify = a } }

// FlexAlign 交叉轴对齐。
func FlexAlign(a s.Alignment) FlexOption { return func(c *flexConfig) { c.align = a } }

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
//	ant.Flex(ant.FlexJustify(s.SpaceBetween), ant.FlexAlign(s.Center)).Children(func() {
//	    ant.Title("标题", ant.H4)
//	    ant.Button("新建", ant.Primary())
//	})
func Flex(opts ...FlexOption) ui.Element {
	c := ui.Current()
	cfg := &flexConfig{align: s.Stretch}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	attrs := []s.Attr{s.Justify(cfg.justify), s.Align(cfg.align)}
	if cfg.gapUnits > 0 {
		attrs = append(attrs, s.Gap(t.Space(cfg.gapUnits)))
	}
	if cfg.wrap && !cfg.vertical {
		attrs = append(attrs, s.Wrap(true))
	}
	if cfg.hasGrow {
		attrs = append(attrs, s.Grow(cfg.grow))
	}
	if cfg.fill {
		attrs = append(attrs, s.Width(s.Fill), s.Height(s.Fill))
	}
	if cfg.vertical {
		return ui.Column().Style(attrs...)
	}
	return ui.Row().Style(attrs...)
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
// ui.Grid（v1）/ 带 s.Columns 的 ui.Box（v2）同名：ant 把列数与间距做成 Option
// （原生由样式属性设置），其余一致：
//
//	ant.Grid(ant.GridColumns(3)).Children(func() {
//	    ant.Card("卡片一", func() { ant.Paragraph("内容") })
//	    ant.Card("卡片二", func() { ant.Paragraph("内容") })
//	})
func Grid(opts ...GridOption) ui.Element {
	c := ui.Current()
	cfg := &gridLayoutConfig{columns: 3, gap: 3}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	if cfg.columns < 1 {
		// 列数至少 1：0 / 负数在 MyGo 的 Repeat 里会折成空轨道，整个网格
		// 静默失效，退化为普通 Box 布局。
		cfg.columns = 1
	}
	return ui.Box().Style(s.Columns(s.Repeat(cfg.columns, s.Fr(1))), s.Gap(t.Space(cfg.gap)), s.Width(s.Fill))
}

// SplitOption 定制分隔面板（Split / SplitVertical / SplitPercent /
// SplitVerticalPercent 共用）的首栏位置。
type SplitOption func(*splitConfig)

type splitConfig struct {
	size  *ui.Signal[float32] // Split / SplitVertical 的首栏尺寸（DIP），受控
	ratio *ui.Signal[float32] // SplitPercent / SplitVerticalPercent 的首栏百分比，受控
}

// SplitSizeDIP 绑定首栏尺寸（裸 DIP，与 MyGo 1.0 ui.Split *ui.Signal[float32]
// 的 size 同一单位）：由调用方持有（ui.NewSignal(200)），程序修改即可移动
// 分隔条；不传时位置由控件内创建的 ui.NewSignal 保存。首栏尺寸没有 SizeKind
// 档位，按 R5 以 DIP 给值并带 DIP 后缀（同 AffixTopDIP / IconSizeDIP）。
func SplitSizeDIP(size *ui.Signal[float32]) SplitOption {
	return func(c *splitConfig) { c.size = size }
}

// SplitRatio 绑定首栏所占的百分比（0–100；SplitPercent 与 SplitVerticalPercent
// 读取）：由调用方持有（ui.NewSignal(50)），程序修改即可移动分隔条；不传时
// 位置由控件内创建的 ui.NewSignal 保存。
func SplitRatio(p *ui.Signal[float32]) SplitOption {
	return func(c *splitConfig) { c.ratio = p }
}

func applySplitOptions(cfg *splitConfig, opts []SplitOption) {
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
}

// splitHost 分隔面板的宿主。受控时直接返回分隔面板本身；非受控时在组件内
// 用 ui.NewSignal 保存分隔条位置（调用方不必声明状态）。v2 不再有链式
// .Fill()，返回的元素默认撑满父容器（MyGo 1.0 的 ui.Split 惯例
// .Style(s.Width(s.Fill), s.Height(s.Fill))），需要别的尺寸时可在返回值上再
// .Style(…) 覆盖。initial 是库内状态的初始值：inUnits 时是主题单位数（经
// t.Space 换算），否则是百分比。
func splitHost(bound *ui.Signal[float32], initial float32, inUnits, vertical bool, split func(size *ui.Signal[float32]) ui.Element) ui.Element {
	c := ui.Current()
	if bound != nil {
		// 受控：分隔面板直接读写调用方的信号。
		return split(bound)
	}
	t := ui.Untrack(c.Theme)
	start := initial
	if inUnits {
		start = t.Space(initial)
	}
	size := ui.NewSignal(start)
	var host ui.Element
	if vertical {
		host = ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	} else {
		host = ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	host.Children(func() { split(size) })
	return host
}

// Split 水平分隔面板（antd Split）：左右两栏，中间分隔条拖拽调整。分隔条的
// 位置默认由控件自己保存（初始左栏 50 个主题单位，标准密度下 200 DIP、
// 紧凑密度下 150 DIP），需要程序控制或记住它时用 SplitSizeDIP 绑定信号；
// 返回的元素默认撑满父容器（v2 无链式 .Fill()）：
//
//	ant.Split(func() {
//	    ant.Sidebar(...)
//	}, func() {
//	    ant.Card(...)
//	})
//	ant.Split(app.files, app.editor, ant.SplitSizeDIP(app.leftWidth))
//
// 引擎边界（MyGo ui.Split，ant 层无法覆盖；见 docs/design/20-ui-ux-audit-v2.md
// §6「Layout」）：分隔条由 MyGo 绘制为 1px colorBorder、悬停/拖拽变主色
// Accent，并带 6 DIP 拖拽热区与键盘方向键 / 可访问值；antd Splitter 则是
// 2px 分隔条 + 浅蓝色阶（controlItemBgHover → controlItemBgActive →
// controlItemBgActiveHover）。分隔条的读屏名由 MyGo 固定为英文 "Divider"
// （未走 ant.Locale）。待 MyGo 上游提供分隔条颜色 / 粗细 / 标签选项后再收紧
// 对齐；SplitVertical / SplitPercent / SplitVerticalPercent 同样适用。
func Split(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.size, 50, true, false, func(size *ui.Signal[float32]) ui.Element {
		return ui.Split(size, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// SplitVertical 垂直分隔面板（上下两栏，分隔条位置默认由控件自己保存，
// 初始上栏 25 个主题单位，标准密度下 100 DIP；SplitSizeDIP 绑定它）。
func SplitVertical(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.size, 25, true, true, func(size *ui.Signal[float32]) ui.Element {
		return ui.SplitVertical(size, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// SplitPercent 水平分隔面板（百分比 0–100，两栏随容器等比缩放）。分隔条的
// 位置默认由控件自己保存（初始左栏 50%），SplitRatio 绑定它：
//
//	ant.SplitPercent(func() { ... }, func() { ... })
//	ant.SplitPercent(app.files, app.editor, ant.SplitRatio(app.sidebarPercent))
func SplitPercent(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.ratio, 50, false, false, func(p *ui.Signal[float32]) ui.Element {
		return ui.SplitPercent(p, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// SplitVerticalPercent 垂直分隔面板（百分比；分隔条位置默认由控件自己保存，
// 初始上栏 50%，SplitRatio 绑定它）。
func SplitVerticalPercent(first, second func(), opts ...SplitOption) ui.Element {
	cfg := &splitConfig{}
	applySplitOptions(cfg, opts)
	return splitHost(cfg.ratio, 50, false, true, func(p *ui.Signal[float32]) ui.Element {
		return ui.SplitVerticalPercent(p, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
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
// 吸底（v2 用样式属性 s.Position(s.Sticky) 实现，无需额外状态）：
//
//	ant.Affix(func() { ant.Title("日志", ant.H4) }, ant.AffixTopDIP(8))
func Affix(fn func(), opts ...AffixOption) ui.Element {
	cfg := &affixConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	attrs := []s.Attr{s.Width(s.Fill), s.Position(s.Sticky)}
	if cfg.atBottom {
		attrs = append(attrs, s.Bottom(cfg.bottom))
	} else {
		attrs = append(attrs, s.Top(cfg.top))
	}
	el := ui.Row().Style(attrs...)
	el.Children(fn)
	return el
}
