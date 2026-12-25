package ant

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// ---------- Empty ----------

// EmptyOption 定制 Empty。
type EmptyOption func(*emptyConfig)

type emptyConfig struct {
	description string
	image       func()
	footer      func()
}

// EmptyDescription 覆盖默认描述文字（antd description）。
func EmptyDescription(s string) EmptyOption { return func(c *emptyConfig) { c.description = s } }

// EmptyImage 自定义插画（替换默认的空状态图形）。
func EmptyImage(fn func()) EmptyOption { return func(c *emptyConfig) { c.image = fn } }

// EmptyFooter 底部操作区（如「新建」按钮）。
func EmptyFooter(fn func()) EmptyOption { return func(c *emptyConfig) { c.footer = fn } }

// Empty 空状态（antd Empty）：居中的插画 + 描述 + 可选操作区。
//
//	ant.Empty(ant.EmptyDescription("暂无数据"))
//	ant.Empty(ant.EmptyFooter(func() { ant.Button("新建", ant.Primary()) }))
func Empty(opts ...EmptyOption) ui.Element {
	c := ui.Current()
	cfg := &emptyConfig{description: loc().Empty}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	el := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(6), t.Space(4)), style.Align(style.Center), style.Gap(t.Space(2)))
	el.Children(func() {
		if cfg.image != nil {
			cfg.image()
		} else {
			// 默认插画：64px 的浅灰线性图标（antd Empty.PRESENTED_IMAGE_SIMPLE 的观感）。
			Icon(Folder, IconSizeDIP(t.Space(16)), IconColor(internal.TextQuaternary(t)))
		}
		// antd：描述 14px colorTextDescription。
		ui.Text(cfg.description).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
		if cfg.footer != nil {
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(2), 0, 0, 0))
			row.Children(cfg.footer)
		}
	})
	return el
}

// ---------- Result ----------

// ResultOption 定制 Result。
type ResultOption func(*resultConfig)

type resultConfig struct {
	subTitle string
	extra    func()
}

// ResultSubTitle 副标题（antd subTitle）。
func ResultSubTitle(s string) ResultOption { return func(c *resultConfig) { c.subTitle = s } }

// ResultExtra 操作区（如「返回首页」按钮）。
func ResultExtra(fn func()) ResultOption { return func(c *resultConfig) { c.extra = fn } }

// Result 结果页（antd Result）：状态图标 + 标题 + 副标题 + 操作区。状态取值
// 同 ant.Status：StatusSuccess / StatusError / StatusWarning，其余（含零值
// StatusInfo）为信息蓝：
//
//	ant.Result(ant.StatusSuccess, "操作成功", ant.ResultSubTitle("订单已提交"))
//	ant.Result(ant.StatusError, "提交失败", ant.ResultExtra(func() {
//	    ant.Button("重试", ant.Primary())
//	}))
func Result(status Status, title string, opts ...ResultOption) ui.Element {
	c := ui.Current()
	cfg := &resultConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	var (
		tip   = InfoCircle
		color = style.Palette.Accent
	)
	switch status {
	case StatusSuccess:
		tip, color = Check, style.Palette.Success
	case StatusError:
		tip, color = Close, style.Palette.Danger
	case StatusWarning:
		tip, color = InfoCircle, style.Palette.Warning
	}

	// antd Result：padding 48/32（paddingLG*2 / paddingXL），图标下 24、
	// 标题上下 8（Collapse 后与外层 gap 合成 24/8/24）、extra 上 24。
	el := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(12), t.Space(8)), style.Align(style.Center), style.Gap(t.Space(2)))
	el.Children(func() {
		// antd Result：72px 实心语义色圆 + 白色字形（CheckCircleFilled 观感），
		// 标题 24px 常规字重，副标题 14px colorTextDescription，操作区上留 24px。
		holder := ui.Box().Style(style.Width(t.Space(18)), style.Height(t.Space(18)), style.Radius(t.Space(9)), style.Background(color), style.Margin(0, 0, t.Space(4), 0), style.Align(style.Center), style.Justify(style.Center))
		holder.Children(func() {
			switch status {
			case StatusWarning:
				// 感叹号（ExclamationCircleFilled）：白色竖条 + 圆点。
				g := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)))
				g.Draw(func(p *ui.Painter, r ui.Rect) {
					w := r.W * 0.14
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.22, W: w, H: r.H * 0.36}, style.Palette.AccentText, w/2)
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.66, W: w, H: w}, style.Palette.AccentText, w/2)
				})
				g.Children(func() {})
			case StatusInfo:
				// 信息（InfoCircleFilled）：白色「i」。
				g := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)))
				g.Draw(func(p *ui.Painter, r ui.Rect) {
					w := r.W * 0.14
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.22, W: w, H: w}, style.Palette.AccentText, w/2)
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.4, W: w, H: r.H * 0.38}, style.Palette.AccentText, w/2)
				})
				g.Children(func() {})
			default:
				Icon(tip, IconSizeDIP(t.Space(10)), IconColor(style.Palette.AccentText))
			}
		})
		// antd Result 的标题 / 副标题在窄容器里会换行（text-align: center），
		// 不能用 SingleLine 截断长结果文案。
		ui.Text(title).Style(style.FontSize(internal.Rem(t, 1.71)), style.LineHeight(1.4), style.TextColor(style.Palette.Text), style.TextAlign(style.Center))
		if cfg.subTitle != "" {
			ui.Text(cfg.subTitle).Style(style.TextColor(t.TextMuted), style.FontSize(t.FontSize), style.TextAlign(style.Center))
		}
		if cfg.extra != nil {
			// 与 Column 的 8px Gap 合成 antd extra 的 24px 上外边距。
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(4), 0, 0, 0))
			row.Children(cfg.extra)
		}
	})
	return el
}

// ---------- Skeleton ----------

// SkeletonOption 定制 Skeleton。
type SkeletonOption func(*skeletonConfig)

type skeletonConfig struct {
	rows   int
	avatar bool
	title  bool
	active bool
}

// SkeletonRows 段落行数（默认 3）。
func SkeletonRows(n int) SkeletonOption { return func(c *skeletonConfig) { c.rows = n } }

// SkeletonAvatar 左侧显示圆形头像占位（antd avatar）。
func SkeletonAvatar() SkeletonOption { return func(c *skeletonConfig) { c.avatar = true } }

// SkeletonTitle 顶部显示标题条（antd title，默认 true）。
func SkeletonTitle(b bool) SkeletonOption { return func(c *skeletonConfig) { c.title = b } }

// SkeletonActive 扫光动画（antd active）。默认关闭（静态骨架，保证截图
// 基线稳定）；开启后按 antd 的 1.4s ease 无限循环做渐变扫光，系统开启
// 「减少动态效果」时自动保持静态。
func SkeletonActive() SkeletonOption { return func(c *skeletonConfig) { c.active = true } }

// Skeleton 骨架屏（antd Skeleton）。默认静态骨架，SkeletonActive()
// 开启渐变扫光动画：
//
//	ant.Skeleton(ant.SkeletonAvatar(), ant.SkeletonRows(4), ant.SkeletonActive())
func Skeleton(opts ...SkeletonOption) ui.Element {
	c := ui.Current()
	cfg := &skeletonConfig{rows: 3, title: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	fill := internal.FillContent(t)                         // antd colorFillContent：渐变起始色（亮 0.06 / 暗 0.08）
	highlight := internal.Fill(t)                           // antd colorFill：渐变高光（亮 0.15 / 暗 0.18）
	radius := internal.ControlRadius(t, internal.SizeSmall) // antd borderRadiusSM（=4）

	// antd Skeleton active：400% 宽的 linear-gradient 扫光，1.4s ease 无限循环，
	// background-position 100% → 0（高光自右向左）。用 ui.Loop 取 0..1 相位，
	// 在 Draw 里铺一条随相位移动的渐变；只重绘，不绑定 / 不重建样式。减少动态
	// 效果时 sweep 为 nil，退化为静态底色。头像在 antd 里同样参与 active 扫光。
	var sweep *ui.Animated
	if cfg.active && !ui.Untrack(c.Preferences).ReduceMotion {
		sweep = ui.Loop(1400*time.Millisecond, internal.EaseCSS)
	}
	paint := func(el ui.Element, rad float32) {
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if sweep == nil {
				p.Fill(r, fill, rad)
				return
			}
			// Draw 里读动画值不会自动让节点随帧重绘；AnimationFrame 把当前
			// 绘制节点挂到帧循环上，扫光才真的逐帧移动。
			p.AnimationFrame()
			// 高光中心随相位从 0.75 移到 0.25，带宽 0.5：相位 0 时在右，
			// 相位 1 时在左，与 antd 的 100%→0 扫光方向一致。
			center := 0.75 - 0.5*sweep.Peek()
			stops := []ui.GradientStop{
				{Color: fill, At: 0},
				{Color: fill, At: center - 0.25},
				{Color: highlight, At: center},
				{Color: fill, At: center + 0.25},
				{Color: fill, At: 1},
			}
			p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: stops}, rad)
		})
	}

	// barPct 按容器百分比宽度的骨架条（antd 标题 / 末行按百分比取宽）。百分比
	// 必须在 Row 的主轴上按 Grow 比例分配：BasisPercent 作用于父容器主轴，
	// 放在 Column 里会作用到高度上、宽度塌缩为 0。
	barPct := func(pct float32) {
		row := ui.Row().Style(style.Width(style.Fill))
		row.Children(func() {
			b := ui.Box().Style(style.Height(t.Space(4)), style.Grow(pct), style.Radius(radius))
			b.Children(func() {})
			paint(b, radius)
			if pct < 100 {
				ui.Box().Style(style.Grow(100 - pct)).Children(func() {})
			}
		})
	}
	el := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Start))

	el.Children(func() {
		if cfg.avatar {
			av := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)), style.Radius(t.Space(5)))
			av.Children(func() {})
			paint(av, t.Space(5))
		}
		// antd：有头像时标题 marginBlockStart=12；标题→段落 无头像 24、有头像 28；
		// 段落行间统一 16（此前 28 同时作用于行间导致三行段落过松）。
		body := ui.Column().Style(style.Grow(1), style.Align(style.Start))
		spacer := func(h float32) {
			ui.Box().Style(style.Width(style.Fill), style.Height(h)).Children(func() {})
		}
		body.Children(func() {
			if cfg.title {
				if cfg.avatar {
					spacer(t.Space(3))
				}
				// antd getTitleBasicProps：有头像 + 段落 50%、无头像有段落 38%、仅标题 100%。
				titlePct := float32(38)
				switch {
				case cfg.rows == 0:
					titlePct = 100
				case cfg.avatar:
					titlePct = 50
				}
				barPct(titlePct)
				if cfg.rows > 0 {
					gap := t.Space(6)
					if cfg.avatar {
						gap = t.Space(7)
					}
					spacer(gap)
				}
			}
			for i := 0; i < cfg.rows; i++ {
				if i > 0 {
					spacer(t.Space(4))
				}
				if i == cfg.rows-1 {
					// antd：三行及以上时段落末行宽 61%，其余满宽。
					lastPct := float32(100)
					if cfg.rows >= 3 {
						lastPct = 61
					}
					barPct(lastPct)
				} else {
					line := ui.Box().Style(style.Height(t.Space(4)), style.Width(style.Fill), style.Radius(radius))
					line.Children(func() {})
					paint(line, radius)
				}
			}
		})
	})
	return el
}

// ---------- Statistic ----------

// StatisticOption 定制 Statistic。
type StatisticOption func(*statisticConfig)

type statisticConfig struct {
	prefix    string
	suffix    string
	trend     int // 1 上升 / -1 下降 / 0 无
	precision int
	formatter func(float64) string
}

// StatisticPrefix 数值前缀（如 "¥"）。
func StatisticPrefix(s string) StatisticOption { return func(c *statisticConfig) { c.prefix = s } }

// StatisticSuffix 数值后缀（如 "%"、"次"）。
func StatisticSuffix(s string) StatisticOption { return func(c *statisticConfig) { c.suffix = s } }

// StatisticPrecision 小数位数（antd precision）。
func StatisticPrecision(n int) StatisticOption { return func(c *statisticConfig) { c.precision = n } }

// StatisticTrendUp 上升趋势（中文习惯：红涨）。
func StatisticTrendUp() StatisticOption { return func(c *statisticConfig) { c.trend = 1 } }

// StatisticTrendDown 下降趋势（中文习惯：绿跌）。
func StatisticTrendDown() StatisticOption { return func(c *statisticConfig) { c.trend = -1 } }

// StatisticFormatter 自定义数值格式（antd formatter）；未设置时按 precision
// 保留小数并加千分位。
func StatisticFormatter(fn func(float64) string) StatisticOption {
	return func(c *statisticConfig) { c.formatter = fn }
}

// formatNumber 千分位格式化（antd Statistic 默认分组），支持负数与小数。
func formatNumber(v float64, precision int) string {
	// 非有限值（±Inf / NaN）没有千分位概念，直接返回原样字符串，避免把
	// "+Inf" 当成普通小数位串插入逗号（此前会输出 "+,Inf"）。
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'f', precision, 64)
	}
	s := strconv.FormatFloat(v, 'f', precision, 64)
	neg := ""
	if len(s) > 0 && s[0] == '-' {
		neg, s = "-", s[1:]
	}
	intPart, frac := s, ""
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			intPart, frac = s[:i], s[i:]
			break
		}
	}
	var b []byte
	for i := 0; i < len(intPart); i++ {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, intPart[i])
	}
	return neg + string(b) + frac
}

// Statistic 统计数值（antd Statistic）：标题 + 大字号数值 + 可选前缀/后缀/趋势。
//
//	ant.Statistic("销售额", 126560, ant.StatisticPrefix("¥"), ant.StatisticTrendUp())
//	ant.Statistic("转化率", 12.3, ant.StatisticSuffix("%"), ant.StatisticPrecision(1))
func Statistic(title string, value float64, opts ...StatisticOption) ui.Element {
	c := ui.Current()
	cfg := &statisticConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	el := ui.Column().Style(style.Gap(t.Space(1)))
	el.Children(func() {
		// antd Statistic：标题 14px colorTextDescription；内容 24px/600；前后缀 colorText。
		ui.Text(title).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
		row := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1)))
		row.Children(func() {
			if cfg.prefix != "" {
				ui.Text(cfg.prefix).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.71))) // antd 前后缀继承数值字号（24px）
			}
			var text string
			if cfg.formatter != nil {
				text = cfg.formatter(value)
			} else {
				text = formatNumber(value, cfg.precision)
			}
			ui.Text(text).
				Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.71)), style.FontWeight(600))
			if cfg.suffix != "" {
				ui.Text(cfg.suffix).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.71)))
			}
			switch cfg.trend {
			case 1:
				Icon(Up, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(style.Palette.Danger))
			case -1:
				Icon(Down, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(style.Palette.Success))
			}
		})
	})
	return el
}

// ---------- Descriptions ----------

// DescriptionItem 描述列表的一项（antd Descriptions.Item）。
type DescriptionItem struct {
	Label string
	Value string
}

// DescriptionsOption 定制 Descriptions。
type DescriptionsOption func(*descriptionsConfig)

type descriptionsConfig struct {
	columns  int
	title    string
	bordered bool
}

// DescriptionsColumns 每行列数（默认 3）。
func DescriptionsColumns(n int) DescriptionsOption {
	return func(c *descriptionsConfig) { c.columns = n }
}

// DescriptionsTitle 列表标题。
func DescriptionsTitle(s string) DescriptionsOption {
	return func(c *descriptionsConfig) { c.title = s }
}

// DescriptionsBordered 带边框（antd bordered）：外框 + 单元格网格线 +
// 浅灰标签列。
func DescriptionsBordered() DescriptionsOption {
	return func(c *descriptionsConfig) { c.bordered = true }
}

// descriptionsLabel 描述列表的标签：非边框带冒号（antd colon 默认 true）；带边框
// 时 antd 隐藏 ::after 冒号，标签为 colorTextSecondary，否则 colorTextTertiary。
func descriptionsLabel(label string, t *ui.Theme, bordered bool) ui.Element {
	col := internal.TextTertiary(t)
	text := label + ":"
	if bordered {
		col = t.TextMuted
		text = label
	}
	return ui.Text(text).Style(style.TextColor(col), style.FontSize(t.FontSize))
}

// Descriptions 描述列表（antd Descriptions）：标签 / 值成对布局，支持列数与标题。
//
//	ant.Descriptions([]ant.DescriptionItem{
//	    {Label: "用户名", Value: "张三"},
//	    {Label: "状态", Value: "已启用"},
//	}, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"))
func Descriptions(items []DescriptionItem, opts ...DescriptionsOption) ui.Element {
	c := ui.Current()
	cfg := &descriptionsConfig{columns: 3}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	if cfg.columns < 1 {
		cfg.columns = 1
	}
	t := ui.Untrack(c.Theme)

	// antd Descriptions：标题与表格的间距由 titleMarginBottom（≈22px）单独承担；
	// 无边框行 / 列间距为 itemPaddingBottom / itemPaddingEnd（16px），不能用同一
	// 个 8px Gap（此前标题下距与行距都只有 antd 的一半左右）。
	el := ui.Column().Style(style.Width(style.Fill))
	el.Children(func() {
		if cfg.title != "" {
			ui.Text(cfg.title).Style(style.FontSize(internal.Rem(t, 1.14)), style.FontWeight(600), style.TextColor(style.Palette.Text), style.Margin(0, 0, t.Space(5.5), 0))
		}
		grid := ui.Box().Style(style.Columns(style.Repeat(cfg.columns, style.Fr(1))), style.GapX(t.Space(4)), style.GapY(t.Space(4)), style.Width(style.Fill))
		if cfg.bordered {
			// antd 带边框描述列表：外框 + 内部网格线（单元格右/下边线，
			// 首行与最左列的线由外框补齐），标签列浅灰底。
			grid = ui.Box().Style(style.Columns(style.Repeat(cfg.columns, style.Fr(1))), style.Gap(0), style.Width(style.Fill), style.Radius(internal.ControlRadius(t, Large)), style.BorderWidth(1), style.BorderColor(internal.SplitColor(t)), style.Background(style.Palette.
				Surface))
		}
		grid.Children(func() {
			for _, it := range items {
				if cfg.bordered {
					cell := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch))
					cell.Children(func() {
						// 标签列最小 72px、随内容增宽（antd 标签列宽随内容）：内边距 8px 16px。
						label := ui.Box().Style(style.MinWidth(t.Space(18)), style.NoShrink(true), style.Padding(t.Space(4), t.Space(6)), style.Background(internal.FillAlter(t)), style.BorderWidth(1), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
						label.Children(func() {
							descriptionsLabel(it.Label, t, cfg.bordered)
						})
						val := ui.Box().Style(style.Grow(1), style.Padding(t.Space(4), t.Space(6)), style.BorderWidth(1), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
						val.Children(func() {
							ui.Text(it.Value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
						})
					})
					continue
				}
				// 默认水平布局（antd layout="horizontal"）：标签与值同一行，标签
				// colorTextTertiary；上下堆叠是需显式开启的 vertical，这里不提供。
				// antd 以 baseline 对齐标签 / 值，且内容用 break-word 换行；此前
				// SingleLine 会把窄列或长文案裁掉。标签不收缩，值占满剩余宽度换行。
				cell := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Baseline), style.MinWidth(style.Px(0)))
				cell.Children(func() {
					descriptionsLabel(it.Label, t, cfg.bordered).Style(style.NoShrink(true))
					ui.Text(it.Value).Style(style.Grow(1), style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
				})
			}
		})
	})
	return el
}

// ---------- Timeline ----------

// TimelineColor 时间轴节点的颜色预设（antd Timeline color：blue / green / red /
// gray / default）。它是颜色预设而非语义状态（default / gray 在 Status 中没有
// 对应），故不复用 ant.Status；TimelineDefault 与 TimelineBlue 等价，均为品牌色。
type TimelineColor string

const (
	TimelineDefault TimelineColor = "default"
	TimelineBlue    TimelineColor = "blue"
	TimelineGreen   TimelineColor = "green"
	TimelineRed     TimelineColor = "red"
	TimelineGray    TimelineColor = "gray"
)

// Timeline 的节点 / 连线 / 待办图标是 antd Steps 的固定视觉基准，不随密度
// 缩放（紧凑档仍为 10px 节点、2px 连线）。
const (
	timelineDotSizeDIP     float32 = 10
	timelineTailWidthDIP   float32 = 2
	timelinePendingIconDIP float32 = 14
)

// TimelineItem 时间轴的一项。
type TimelineItem struct {
	// Title 左列标题（antd 6.7.2 Timeline item.title；右对齐，如时间 / 阶段名）。
	Title string
	// Description 右列内容（antd 6.7.2 item.content；可选）。
	Description string
	// Color 节点颜色（默认 TimelineDefault = 主色）。
	Color TimelineColor
}

// TimelineOption 定制 Timeline。
type TimelineOption func(*timelineConfig)

type timelineConfig struct{ pending string }

// TimelinePending 在末尾追加一个待办节点（antd Timeline pending）：
// 主色旋转的 loading 图标 + 次要色文字，表示尚未发生的步骤。
func TimelinePending(text string) TimelineOption {
	return func(c *timelineConfig) { c.pending = text }
}

func timelineDotColor(t *ui.Theme, c TimelineColor) style.Color {
	switch c {
	case TimelineGreen:
		return t.Success
	case TimelineRed:
		return t.Danger
	case TimelineGray:
		// antd 灰色节点 = colorTextDisabled（.25 浅灰），不是次要文字色。
		return internal.PlaceholderColor(t)
	case TimelineDefault, TimelineBlue:
		return t.Accent
	default:
		return t.Accent
	}
}

// Timeline 时间轴（antd 6.7.2 Timeline）：竖向三列——左列 Title（右对齐）、
// 中间节点 + 连接线、右列 Description（次要用色）。有 Title 的项按 6.7.2
// 的 layout-alternate 形态分列，而非 v5 的标题 / 描述上下堆叠。
//
//	ant.Timeline([]ant.TimelineItem{
//	    {Title: "09:00", Description: "创建订单"},
//	    {Title: "12:30", Description: "已发货", Color: ant.TimelineGreen},
//	})
func Timeline(items []TimelineItem, opts ...TimelineOption) ui.Element {
	c := ui.Current()
	cfg := &timelineConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	// 待办 loading 图标：antd pending 是旋转的 LoadingOutlined（主色）。
	var spin *ui.Animated
	if cfg.pending != "" && !ui.Untrack(c.Preferences).ReduceMotion {
		spin = ui.Loop(time.Second, ui.Linear)
	}

	el := ui.Column().Style(style.Width(style.Fill))
	el.Children(func() {
		for i, it := range items {
			// 三列：左列 Grow(1) 右对齐 Title、10px 轨道、右列 Grow(1) 内容。
			// 两侧各 16px Gap → antd alternate-gap = margin*2 + dot（16+10+16）。
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(t.Space(4)))
			row.Children(func() {
				left := ui.Column().Style(style.Grow(1), style.Align(style.End), style.Padding(0, 0, t.Space(5), 0))
				left.Children(func() {
					if it.Title != "" {
						ui.Text(it.Title).Style(style.TextColor(t.Text), style.FontSize(t.FontSize), style.TextAlign(style.End))
					}
				})
				// 中列：节点 + 向下连接线（最后一项不画线）；固定 10px / 2px。
				rail := ui.Column().Style(style.Width(timelineDotSizeDIP), style.Align(style.Center))
				rail.Children(func() {
					// antd 6：Timeline 是 type="dot" 的 Steps 且 current 指向最后一项，
					// 未指定颜色的节点一律 finish（主色）；灰色等语义色须显式指定。
					dotColor := it.Color
					if dotColor == "" {
						dotColor = TimelineDefault
					}
					dot := ui.Box().Style(style.Width(timelineDotSizeDIP), style.Height(timelineDotSizeDIP), style.Radius(timelineDotSizeDIP/2), style.Background(style.Palette.
						Surface), style.BorderWidth(2), style.BorderColor(timelineDotColor(t, dotColor)))
					dot.Children(func() {})
					if i < len(items)-1 || cfg.pending != "" {
						line := ui.Box().Style(style.Width(timelineTailWidthDIP), style.Grow(1), style.Background(internal.SplitColor(t)))
						line.Children(func() {})
					}
				})
				// 右列：内容（antd item.content）。文字用 colorTextDescription 一档
				// （0.65），保证 14px 时间副文对白底 ≥4.5:1；不再用 0.45 第三级色。
				body := ui.Column().Style(style.Grow(1), style.Padding(0, 0, t.Space(5), 0))
				body.Children(func() {
					if it.Description != "" {
						ui.Text(it.Description).Style(style.TextColor(t.TextMuted), style.FontSize(t.FontSize))
					}
				})
			})
		}
		// 待办节点：主色 loading 图标 + 次要色文字（antd pending）。
		if cfg.pending != "" {
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(t.Space(4)))
			row.Children(func() {
				left := ui.Column().Style(style.Grow(1), style.Padding(0, 0, t.Space(5), 0))
				left.Children(func() {})
				rail := ui.Column().Style(style.Width(timelineDotSizeDIP), style.Align(style.Center))
				rail.Children(func() {
					pend := Icon(IconLoading, IconSizeDIP(timelinePendingIconDIP), IconColor(t.Accent))
					if spin != nil {
						pend.Style(style.Rotate(func() float32 { return spin.Get() * 360 }))
					}
				})
				body := ui.Column().Style(style.Grow(1), style.Padding(0, 0, t.Space(5), 0))
				body.Children(func() {
					ui.Text(cfg.pending).Style(style.TextColor(t.TextMuted), style.FontSize(t.FontSize))
				})
			})
		}
	})
	return el
}
