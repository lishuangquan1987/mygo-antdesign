package mobiledemo

import (
	_ "embed"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// 本地扩展控件（antd-mobile v5.43 上游没有对应组件，属于 ant-mobile 的补充）：
// LineChart、Statistic、SectionHeader、ColorSwatchPicker，以及 Button / Tag /
// Avatar / Card / Divider 的新增选项。示例片段同样由 // sample: 标记同源提取。

//go:embed demos_extensions.go
var demosExtensionsSrc string

// extensionDemo 返回本地扩展控件示例分组。
func extensionDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Extensions",
		Package:  "ant-mobile",
		Category: sample.CatOther,
		Summary:  "本地扩展：LineChart / Statistic / SectionHeader / ColorSwatchPicker 与新增选项",
		Samples: []sample.Sample{
			{
				Title:       "趋势曲线 LineChart",
				Description: "7 点平滑曲线：点按 / 键盘选点与读数，跨度与高度走选项",
				Code:        sample.Extract(demosExtensionsSrc, "extLineChart"),
				View:        LineChartDemo,
				Page:        "M-LineChart",
			},
			{
				Title:       "统计格 Statistic",
				Description: "三列统计格：累计 / 打卡 / 日均，默认 token 配色（可覆盖底色与文字色）",
				Code:        sample.Extract(demosExtensionsSrc, "extStatistic"),
				View:        StatisticDemo,
				Page:        "M-Statistic",
			},
			{
				Title:       "章节标题 SectionHeader",
				Description: "页面内大标题 + 说明，标题暴露 Heading 语义",
				Code:        sample.Extract(demosExtensionsSrc, "extSectionHeader"),
				View:        SectionHeaderDemo,
				Page:        "M-SectionHeader",
			},
			{
				Title:       "色块选择 ColorSwatchPicker",
				Description: "圆形色块单选：选中环 + 对勾，点击回显",
				Code:        sample.Extract(demosExtensionsSrc, "extSwatchPicker"),
				View:        ColorSwatchPickerDemo,
				Page:        "M-ColorSwatchPicker",
			},
			{
				Title:       "ButtonContent / TagAccent / AvatarBackground",
				Description: "仅图标按钮、主题强调色标签与彩色底头像",
				Code:        sample.Extract(demosExtensionsSrc, "extSmallOptions"),
				View:        SmallOptionsDemo,
				Page:        "M-SurfaceExtras",
			},
			{
				Title:       "Card 变体与紧凑 Divider",
				Description: "CardBackground / CardRadiusDIP / CardBordered / CardFlush，DividerMarginDIP(0)",
				Code:        sample.Extract(demosExtensionsSrc, "extCardOptions"),
				View:        CardOptionsDemo,
				Page:        "M-SurfaceExtras",
			},
		},
	}
}

// sample:extLineChart
// LineChartDemo 交互式平滑曲线：点按或聚焦后 ← → 选点。
func LineChartDemo() {
	sel := ui.NewSignal(-1)
	points := []antmobile.LineChartPoint{
		{Label: "周一", FullLabel: "周一", Value: 30, Count: 1},
		{Label: "周二", FullLabel: "周二", Value: 45, Count: 1},
		{Label: "周三", FullLabel: "周三", Value: 0, Count: 0},
		{Label: "周四", FullLabel: "周四", Value: 60, Count: 1},
		{Label: "周五", FullLabel: "周五", Value: 40, Count: 1},
		{Label: "周六", FullLabel: "周六", Value: 25, Count: 1},
		{Label: "周日", FullLabel: "周日", Value: 50, Count: 1},
	}
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.LineChart(sel, points,
			antmobile.LineChartColor(s.Palette.Accent),
			antmobile.LineChartHeightDIP(200),
			antmobile.LineChartAriaLabel("示例学习趋势图"),
			antmobile.LineChartOverview("示例学习趋势图：最近 7 天，峰值 60 分钟。"),
			antmobile.LineChartXTicks([]int{0, 2, 4, 6}),
			antmobile.LineChartDescribePoint(func(i int, p antmobile.LineChartPoint) string {
				if p.Count == 0 {
					return p.FullLabel + "：无打卡记录"
				}
				return p.FullLabel + "：" + strconv.Itoa(int(p.Value)) + " 分钟"
			}),
		)
		ui.Text(func() string {
			i := sel.Get()
			if i < 0 {
				return "点按曲线，或聚焦图表后按 ← → 查看每个点的数据"
			}
			if points[i].Count == 0 {
				return points[i].FullLabel + "：无打卡记录"
			}
			return points[i].FullLabel + "：" + strconv.Itoa(int(points[i].Value)) + " 分钟"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:extStatistic
// StatisticDemo 三列统计格：按主题 token 默认配色。
func StatisticDemo() {
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Grid(3, func(i int) {
			labels := []string{"累计", "打卡", "日均"}
			values := []string{"135", "3", "19.29"}
			units := []string{"分钟", "次", "分钟"}
			antmobile.Statistic(labels[i], values[i], units[i])
		}, 3, antmobile.GridGap(2))
		ui.Text("Statistic 的背景、圆角与间距默认取主题 token，可覆盖底色 / 数值色 / 次要文字色。").Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:extSectionHeader
// SectionHeaderDemo 章节标题与可选说明。
func SectionHeaderDemo() {
	ui.Column().Style(s.Gap(14), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.SectionHeader("今日主题", antmobile.SectionHeaderSubtitle("轻点打卡，记录今天的一小步"))
		antmobile.SectionHeader("今日记录")
		ui.Text("标题为 17px 粗体并暴露 Heading 语义；说明可选。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:extSwatchPicker
// ColorSwatchPickerDemo 色块单选：选中项回显名称。
func ColorSwatchPickerDemo() {
	sel := ui.NewSignal(1)
	swatches := []antmobile.ColorSwatch{
		{Color: s.Hex("#ec4899"), Label: "主题颜色：粉色"},
		{Color: s.Hex("#06b6d4"), Label: "主题颜色：青色"},
		{Color: s.Hex("#22c55e"), Label: "主题颜色：绿色"},
		{Color: s.Hex("#f59e0b"), Label: "主题颜色：橙色"},
	}
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.ColorSwatchPicker(sel, swatches, antmobile.ColorSwatchOnChange(func(int) {}))
		ui.Text(func() string { return "当前选中：" + swatches[sel.Get()].Label }).Style(
			s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:extSmallOptions
// SmallOptionsDemo ButtonContent 图标按钮、TagAccent 主题标签、AvatarBackground 彩色底头像。
func SmallOptionsDemo() {
	hits := ui.NewSignal(0)
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			antmobile.Tag("主题强调色", antmobile.TagAccent(s.Palette.Accent, s.Palette.Accent.Alpha(0.14)), antmobile.TagRound(true))
			antmobile.AvatarIcon(
				antmobile.Icon(antmobile.IconHeartOutline, antmobile.IconColor(s.Palette.Accent), antmobile.IconSizeDIP(22)),
				antmobile.AvatarSizeDIP(42), antmobile.AvatarRadiusDIP(13),
				antmobile.AvatarBackground(s.Palette.Accent.Alpha(0.14)),
			)
			antmobile.Button("",
				antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall),
				antmobile.ButtonAriaLabel("增加计数"),
				antmobile.ButtonContent(func() {
					antmobile.Icon(antmobile.IconAddOutline, antmobile.IconColor(s.Palette.Accent), antmobile.IconSizeDIP(20))
				}),
				antmobile.ButtonOnClick(func() { hits.Set(hits.Get() + 1) }),
			)
		})
		ui.Text(func() string { return "图标按钮已点击 " + strconv.Itoa(hits.Get()) + " 次" }).Style(
			s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:extCardOptions
// CardOptionsDemo Card 的 flush / 背景 / 圆角 / 描边选项与紧凑分隔线。
func CardOptionsDemo() {
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Card(func() {
			ui.Column().Style(s.Padding(16), s.Gap(6)).Children(func() {
				ui.Text("主色概览卡").Style(s.FontSize(17), s.FontWeight(700), s.TextColor(s.Hex("#ffffff")))
				ui.Text("CardBackground + CardRadiusDIP(20) + CardFlush(true)").Style(
					s.FontSize(12), s.TextColor(s.Hex("#ffffff").Alpha(0.84)))
			})
		}, antmobile.CardBackground(s.Palette.Accent), antmobile.CardRadiusDIP(20), antmobile.CardFlush(true))
		antmobile.Card(func() {
			ui.Column().Style(s.Padding(14), s.Gap(8)).Children(func() {
				ui.Text("描边卡片").Style(s.FontSize(15), s.FontWeight(600))
				antmobile.Divider("", antmobile.DividerMarginDIP(0))
				ui.Text("CardBordered(true) + CardRadiusDIP(16) + 无额外间距分隔线").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, antmobile.CardBordered(true), antmobile.CardRadiusDIP(16), antmobile.CardFlush(true))
	})
}

// /sample
