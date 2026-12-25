package ant_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestEmptyAndResult(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8))
		col.Children(func() {
			ant.Empty()
			ant.Empty(ant.EmptyDescription("没有匹配的记录"),
				ant.EmptyFooter(func() {
					ant.Button("新建", ant.Primary())
				}))
			ant.Result(ant.StatusSuccess, "操作成功",
				ant.ResultSubTitle("订单已提交"))
			ant.Result(ant.StatusError, "提交失败",
				ant.ResultExtra(func() {
					ant.Button("重试", ant.Primary())
				}))
			ant.Result(ant.StatusWarning, "存在风险")
			ant.Result(ant.StatusInfo, "处理中")
		})
	}
	tt := ui.NewTester(view, 560, 900)
	tt.Frame()
	for _, want := range []string{
		"暂无数据", "没有匹配的记录", "新建",
		"操作成功", "订单已提交", "提交失败", "重试", "存在风险", "处理中",
	} {
		if !tt.HasText(want) {
			t.Errorf("未渲染 %q", want)
		}
	}
}

func TestSkeletonAndStatistic(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(12))
		col.Children(func() {
			ant.Skeleton()
			ant.Skeleton(ant.SkeletonAvatar(), ant.SkeletonRows(2))
			row := ui.Row().Style(s.Gap(24))
			row.Children(func() {
				ant.Statistic("销售额", 126560,
					ant.StatisticPrefix("¥"), ant.StatisticTrendUp())
				ant.Statistic("转化率", 12.3,
					ant.StatisticSuffix("%"), ant.StatisticPrecision(1),
					ant.StatisticTrendDown())
				ant.Statistic("订单数", 88)
			})
		})
	}
	tt := ui.NewTester(view, 640, 400)
	tt.Frame()
	for _, want := range []string{"销售额", "¥", "126,560", "转化率", "12.3", "订单数", "88"} {
		if !tt.HasText(want) {
			t.Errorf("未渲染 %q", want)
		}
	}
}

func TestDescriptionsAndTimeline(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(16))
		col.Children(func() {
			ant.Descriptions([]ant.DescriptionItem{
				{Label: "用户名", Value: "张三"},
				{Label: "手机号", Value: "13800000000"},
				{Label: "状态", Value: "已启用"},
			}, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
				ant.DescriptionsBordered())
			ant.Timeline([]ant.TimelineItem{
				{Title: "创建订单", Description: "09:00"},
				{Title: "已支付", Description: "09:05", Color: ant.TimelineGreen},
				{Title: "已发货", Description: "12:30", Color: ant.TimelineRed},
				{Title: "已完成", Color: ant.TimelineGray},
			})
		})
	}
	tt := ui.NewTester(view, 560, 520)
	tt.Frame()
	for _, want := range []string{
		"账号信息", "用户名", "张三", "手机号", "状态", "已启用",
		"创建订单", "已支付", "已发货", "已完成", "09:05",
	} {
		if !tt.HasText(want) {
			t.Errorf("未渲染 %q", want)
		}
	}
}

func TestDataGapsFollowThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		view := func() {
			ant.Apply(token)
			col := ui.Column().Style(s.Gap(8))
			col.Children(func() {
				ant.Empty()
				ant.Result(ant.StatusSuccess, "成功")
				ant.Skeleton(ant.SkeletonAvatar())
				ant.Statistic("数量", 42, ant.StatisticTrendUp())
				ant.Descriptions([]ant.DescriptionItem{
					{Label: "标签", Value: "值"},
				}, ant.DescriptionsColumns(1), ant.DescriptionsBordered())
				ant.Timeline([]ant.TimelineItem{
					{Title: "节点一"},
					{Title: "节点二", Color: ant.TimelineGreen},
				})
			})
		}
		tt := ui.NewTester(view, 480, 760)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下数据展示缺口控件持续请求帧", token.Density)
		}
	}
}

func TestSkeletonActiveRenders(t *testing.T) {
	// antd Skeleton active 是持续 1.4s 的渐变扫光；应请求后续帧且像素随时间变化。
	// 静态骨架仍是默认行为（不请求帧，见 TestDataGapsFollowThemeAndDensity）。
	view := func() {
		ant.Apply(ant.Light())
		ant.Skeleton(ant.SkeletonAvatar(), ant.SkeletonRows(3), ant.SkeletonActive())
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("SkeletonActive 未请求后续帧，1.4s 渐变扫光未启动")
	}
	first := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	second := tt.Image().Pix
	if bytes.Equal(first, second) {
		t.Fatal("SkeletonActive 300ms 后像素无变化，渐变扫光未生效")
	}
}
