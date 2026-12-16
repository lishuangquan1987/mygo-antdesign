package ant

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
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
//	ant.Empty(c, ant.EmptyDescription("暂无数据"))
//	ant.Empty(c, ant.EmptyFooter(func() { ant.Button(c, "新建", ant.Primary()) }))
func Empty(opts ...EmptyOption) ui.Element {
	c := ui.Current()
	cfg := &emptyConfig{description: loc().Empty}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if cfg.footer != nil {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
//	ant.Result(c, ant.StatusSuccess, "操作成功", ant.ResultSubTitle("订单已提交"))
//	ant.Result(c, ant.StatusError, "提交失败", ant.ResultExtra(func() {
//	    ant.Button(c, "重试", ant.Primary())
//	}))
func Result(status Status, title string, opts ...ResultOption) ui.Element {
	c := ui.Current()
	cfg := &resultConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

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

	// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(8), t.Space(4)), style.Align(style.Center), style.Gap(t.Space(2)))
	el.Children(func() {
		// antd Result：72px 实心语义色圆 + 白色字形（CheckCircleFilled 观感），
		// 标题 24px 常规字重，副标题 14px colorTextDescription，操作区上留 24px。
		// TODO(mygo 1.0): .Size(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Margin(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		holder := ui.Box().Style(style.Width(t.Space(18)), style.Height(t.Space(18)), style.Radius(t.Space(9)), style.Background(color), style.Margin(0, 0, t.Space(4), 0), style.Align(style.Center), style.Justify(style.Center))
		holder.Children(func() {
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch status {
			case StatusWarning:
				// 感叹号（ExclamationCircleFilled）：白色竖条 + 圆点。
				// TODO(mygo 1.0): .Size(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				g := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)))
				g.Draw(func(p *ui.Painter, r ui.Rect) {
					w := r.W * 0.14
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.22, W: w, H: r.H * 0.36}, style.Palette.AccentText, w/2)
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.66, W: w, H: w}, style.Palette.AccentText, w/2)
				})
				g.Children(func() {})
			case StatusInfo:
				// 信息（InfoCircleFilled）：白色「i」。
				// TODO(mygo 1.0): .Size(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
		ui.Text(title).Style(style.FontSize(internal.Rem(t, 1.71)), style.LineHeight(1.4), style.TextColor(style.Palette.Text), style.SingleLine(true))
		if cfg.subTitle != "" {
			ui.Text(cfg.subTitle).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize), style.SingleLine(true))
		}
		if cfg.extra != nil {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(6), 0, 0, 0)) // antd extra：margin 24px 0 0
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

// SkeletonActive 呼吸动画（antd active）。默认关闭（静态骨架，保证截图
// 基线稳定）；开启后骨架条透明度在 0.4–1 之间往复渐变，系统开启
// 「减少动态效果」时自动保持静态。
func SkeletonActive() SkeletonOption { return func(c *skeletonConfig) { c.active = true } }

// Skeleton 骨架屏（antd Skeleton）。默认静态骨架，SkeletonActive()
// 开启呼吸动画：
//
//	ant.Skeleton(c, ant.SkeletonAvatar(), ant.SkeletonRows(4), ant.SkeletonActive())
func Skeleton(opts ...SkeletonOption) ui.Element {
	c := ui.Current()
	cfg := &skeletonConfig{rows: 3, title: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	fill := internal.FillContent(t) // antd Skeleton 骨架条填充 colorFillContent（亮 0.06 / 暗 0.08）

	// barPct 按容器百分比宽度的骨架条（antd 标题 / 末行按百分比取宽）。百分比
	// 必须在 Row 的主轴上按 Grow 比例分配：BasisPercent 作用于父容器主轴，
	// 放在 Column 里会作用到高度上、宽度塌缩为 0。
	barPct := func(pct float32) {
		row := ui.Row().Style(style.Width(style.Fill))
		row.Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.Box().Style(style.Height(t.Space(4)), style.Grow(pct), style.Radius(t.Radius*0.5), style.Background(fill))
			b.Children(func() {})
			if pct < 100 {
				ui.Box().Style(style.Grow(100 - pct)).Children(func() {})
			}
		})
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Start))

	// 呼吸动画：透明度在 0.4–1 之间往复（到达端点后翻转目标）。
	animate := cfg.active && !c.Preferences().ReduceMotion
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if animate {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		target := ui.Local(el, "ant.skeleton.pulse.target", func() float32 { return 0.4 })
		key := "ant.skeleton.pulse"
		// TODO(mygo 1.0): Arrived is gone: read the animated value's Settled, or a timeline's Playing
		if el.Arrived(key) {
			// 到达当前端点后翻转：0.4 ↔ 1.0。
			if *target < 0.7 {
				*target = 1
			} else {
				*target = 0.4
			}
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		op := el.AnimateTo(key, *target, ui.Animation{Duration: 1200 * time.Millisecond, Ease: ui.EaseInOut, NonMotion: true})
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		el.Style(ui.LiveOpacity(op))
	}

	el.Children(func() {
		if cfg.avatar {
			// TODO(mygo 1.0): .Size(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			av := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)), style.Radius(t.Space(5)), style.Background(fill))
			av.Children(func() {})
		}
		// 标题→段落间距：antd 无头像 12px、有头像 28px。
		bodyGap := t.Space(3)
		if cfg.avatar {
			bodyGap = t.Space(7)
		}
		// TODO(mygo 1.0): .Gap(bodyGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(style.Gap(bodyGap), style.Grow(1), style.Align(style.Start))
		body.Children(func() {
			if cfg.title {
				// antd getTitleBasicProps：有头像 + 段落 50%、无头像有段落 38%、仅标题 100%。
				titlePct := float32(38)
				switch {
				case cfg.rows == 0:
					titlePct = 100
				case cfg.avatar:
					titlePct = 50
				}
				barPct(titlePct)
			}
			for i := 0; i < cfg.rows; i++ {
				if i == cfg.rows-1 {
					// antd：三行及以上时段落末行宽 61%，其余满宽。
					lastPct := float32(100)
					if cfg.rows >= 3 {
						lastPct = 61
					}
					barPct(lastPct)
				} else {
					// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					line := ui.Box().Style(style.Height(t.Space(4)), style.Width(style.Fill), style.Radius(t.Radius*0.5), style.Background(fill))
					line.Children(func() {})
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
//	ant.Statistic(c, "销售额", 126560, ant.StatisticPrefix("¥"), ant.StatisticTrendUp())
//	ant.Statistic(c, "转化率", 12.3, ant.StatisticSuffix("%"), ant.StatisticPrecision(1))
func Statistic(title string, value float64, opts ...StatisticOption) ui.Element {
	c := ui.Current()
	cfg := &statisticConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Column().Style(style.Gap(t.Space(1)))
	el.Children(func() {
		// antd Statistic：标题 14px colorTextDescription；内容 24px/600；前后缀 colorText。
		ui.Text(title).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

// descriptionsLabel 描述列表的标签：默认带冒号（antd colon 默认 true）；带边框
// 时为 colorTextSecondary，否则 colorTextTertiary。
func descriptionsLabel(label string, t *ui.Theme, bordered bool) ui.Element {
	col := internal.TextTertiary(t)
	if bordered {
		col = t.TextMuted
	}
	// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Textf("%s:", label).Style(style.TextColor(col), style.FontSize(t.FontSize))
}

// Descriptions 描述列表（antd Descriptions）：标签 / 值成对布局，支持列数与标题。
//
//	ant.Descriptions(c, []ant.DescriptionItem{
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
	t := c.Theme()

	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	el.Children(func() {
		if cfg.title != "" {
			ui.Text(cfg.title).Style(style.FontSize(internal.Rem(t, 1.14)), style.FontWeight(600), style.TextColor(style.Palette.Text))
		}
		// TODO(mygo 1.0): .Columns(cfg.columns) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(style.Columns(style.Repeat(cfg.columns, style.Fr(1))), style.Gap(t.Space(2)), style.Width(style.Fill))
		if cfg.bordered {
			// antd 带边框描述列表：外框 + 内部网格线（单元格右/下边线，
			// 首行与最左列的线由外框补齐），标签列浅灰底。
			// TODO(mygo 1.0): .Columns(cfg.columns) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid = ui.Box().Style(style.Columns(style.Repeat(cfg.columns, style.Fr(1))), style.Gap(0), style.Width(style.Fill), style.Radius(internal.ControlRadius(t, Large)), style.BorderWidth(1), style.BorderColor(internal.SplitColor(t)), style.Background(style.Palette.
				Surface))
		}
		grid.Children(func() {
			for _, it := range items {
				if cfg.bordered {
					cell := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch))
					cell.Children(func() {
						// 标签列最小 72px、随内容增宽（antd 标签列宽随内容）：内边距 8px 16px。
						// TODO(mygo 1.0): .MinWidth(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						label := ui.Box().Style(style.MinWidth(t.Space(18)), style.NoShrink(true), style.Padding(t.Space(4), t.Space(6)), style.Background(internal.FillAlter(t)), style.BorderWidth(1), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
						label.Children(func() {
							descriptionsLabel(it.Label, t, cfg.bordered)
						})
						// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						val := ui.Box().Style(style.Grow(1), style.Padding(t.Space(4), t.Space(6)), style.BorderWidth(1), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
						val.Children(func() {
							ui.Text(it.Value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
						})
					})
					continue
				}
				// 默认水平布局（antd layout="horizontal"）：标签与值同一行，标签
				// colorTextTertiary；上下堆叠是需显式开启的 vertical，这里不提供。
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
				cell.Children(func() {
					descriptionsLabel(it.Label, t, cfg.bordered).Style(style.SingleLine(true))
					ui.Text(it.Value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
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

// TimelineItem 时间轴的一项。
type TimelineItem struct {
	// Title 节点标题。
	Title string
	// Description 节点描述（可选）。
	Description string
	// Color 节点颜色（默认 TimelineDefault = 主色）。
	Color TimelineColor
}

// TimelineOption 定制 Timeline。
type TimelineOption func(*timelineConfig)

type timelineConfig struct{ pending string }

// TimelinePending 在末尾追加一个待办节点（antd Timeline pending）：
// 空心灰点 + 次要色文字，表示尚未发生的步骤。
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

// Timeline 时间轴（antd Timeline）：竖向节点 + 连接线。
//
//	ant.Timeline(c, []ant.TimelineItem{
//	    {Title: "创建订单", Description: "09:00"},
//	    {Title: "已发货", Description: "12:30", Color: ant.TimelineGreen},
//	})
func Timeline(items []TimelineItem, opts ...TimelineOption) ui.Element {
	c := ui.Current()
	cfg := &timelineConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// antd Timeline：2px 连接线（colorSplit）、10px 节点（白底 + 2px 语义色描边）。
	tail := t.Space(0.5)

	el := ui.Column().Style(style.Width(style.Fill))
	el.Children(func() {
		for i, it := range items {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(t.Space(2)))
			row.Children(func() {
				// 左列：节点 + 向下连接线（最后一项不画线）。
				// TODO(mygo 1.0): .Width(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				rail := ui.Column().Style(style.Width(t.Space(3)), style.Align(style.Center))
				rail.Children(func() {
					// antd 6：Timeline 是 type="dot" 的 Steps 且 current 指向最后一项，
					// 未指定颜色的节点一律 finish（主色）；灰色等语义色须显式指定。
					dotColor := it.Color
					if dotColor == "" {
						dotColor = TimelineDefault
					}
					// TODO(mygo 1.0): .Size(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Border(timelineDotColor(t, dotColor)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					dot := ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5)), style.Radius(t.Space(1.25)), style.Background(style.Palette.
						Surface), style.BorderWidth(2), style.BorderColor(timelineDotColor(t, dotColor)))
					dot.Children(func() {})
					if i < len(items)-1 || cfg.pending != "" {
						// TODO(mygo 1.0): .Width(tail) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						line := ui.Box().Style(style.Width(tail), style.Grow(1), style.Background(internal.SplitColor(t)))
						line.Children(func() {})
					}
				})
				// 右列：标题（colorText）与描述（colorTextDescription）。
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				body := ui.Column().Style(style.Gap(t.Space(1)), style.Grow(1), style.Padding(0, 0, t.Space(5), t.Space(3)))
				body.Children(func() {
					ui.Text(it.Title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
					if it.Description != "" {
						ui.Text(it.Description).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
					}
				})
			})
		}
		// 待办节点：白底灰描边空心点 + 描述色文字（antd pending）。
		if cfg.pending != "" {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(t.Space(2)))
			row.Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				rail := ui.Column().Style(style.Width(t.Space(3)), style.Align(style.Center))
				rail.Children(func() {
					// TODO(mygo 1.0): .Size(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					dot := ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5)), style.Radius(t.Space(1.25)), style.BorderWidth(2), style.BorderColor(internal.PlaceholderColor(t)), style.Background(style.Palette.
						Surface))
					dot.Children(func() {})
				})
				ui.Text(cfg.pending).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
			})
		}
	})
	return el
}
