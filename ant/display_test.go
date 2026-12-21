package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestTagVariants(t *testing.T) {
	closed := 0
	view := func() {
		ant.Apply(ant.Light())
		row := ui.Row().Style(s.Gap(8), s.Wrap(true))
		row.Children(func() {
			ant.Tag("默认")
			ant.Tag("成功", ant.TagSuccess())
			ant.Tag("警告", ant.TagWarning())
			ant.Tag("错误", ant.TagError())
			ant.Tag("品牌", ant.TagPrimary())
			ant.Tag("可关闭", ant.TagClosable(), ant.TagOnClose(func() { closed++ }))
		})
	}
	tt := ui.NewTester(view, 480, 160)
	tt.Frame()
	for _, want := range []string{"默认", "成功", "警告", "错误", "品牌", "可关闭"} {
		if !tt.HasText(want) {
			t.Errorf("标签 %q 未渲染", want)
		}
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点击关闭失败: %v", err)
	}
	if closed != 1 {
		t.Errorf("TagClosable 触发 %d 次, want 1", closed)
	}
}

func TestBadgeAndAvatar(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		row := ui.Row().Style(s.Gap(16), s.Align(s.Center))
		row.Children(func() {
			ant.Badge(5, func() { ant.Button("消息") })
			ant.Badge(120, func() { ant.Button("通知") })
			ant.BadgeDot(func() { ant.Avatar("李") })
			ant.Avatar("Wang")
		})
	}
	tt := ui.NewTester(view, 480, 160)
	tt.Frame()
	if !tt.HasText("消息") || !tt.HasText("通知") {
		t.Error("Badge 内容未渲染")
	}
	if !tt.HasText("5") || !tt.HasText("99+") {
		t.Error("徽标数字未渲染（5 与 99+）")
	}
}

func TestBadgeOverflowZero(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Badge(5, func() { ant.Button("消息") }, ant.BadgeOverflow(0))
	}
	tt := ui.NewTester(view, 360, 160)
	tt.Frame()
	if !tt.HasText("0+") {
		t.Fatalf("BadgeOverflow(0) 应封顶显示 0+，texts=%v", tt.Texts())
	}
	if tt.HasText("5") {
		t.Error("BadgeOverflow(0) 后不应显示原始数字 5")
	}
}

func TestBadgeNegativeOverflowDisplaysRawCount(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Badge(5, func() { ant.Button("消息") }, ant.BadgeOverflow(-1))
	}
	tt := ui.NewTester(view, 360, 160)
	tt.Frame()
	if !tt.HasText("5") {
		t.Fatalf("负 overflow 应忽略封顶并显示原值，texts=%v", tt.Texts())
	}
	if tt.HasText("-1+") {
		t.Error("负 overflow 不应被拼成 -1+")
	}
}

func TestCardLayout(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Card("卡片标题",
			func() {
				ant.Paragraph("卡片内容第一行")
				ant.Paragraph("卡片内容第二行", ant.TextSecondary())
			},
			ant.CardExtra(func() {
				ant.Button("更多", ant.ButtonText())
			}),
			ant.CardActions(func() {
				ant.Button("取消")
				ant.Button("确定", ant.Primary())
			}))
	}
	tt := ui.NewTester(view, 400, 260)
	tt.Frame()
	for _, want := range []string{"卡片标题", "卡片内容第一行", "更多", "取消", "确定"} {
		if !tt.HasText(want) {
			t.Errorf("卡片元素 %q 未渲染", want)
		}
	}
}

func TestDisplayFollowsThemeAndDensity(t *testing.T) {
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
				ant.Tag("标签", ant.TagPrimary())
				ant.Tag("青色", ant.TagCyan())
				ant.Tag("金色", ant.TagGold())
				ant.Badge(3, func() { ant.Avatar("王") })
				ant.Card("标题", func() { ant.Paragraph("内容") })
			})
		}
		tt := ui.NewTester(view, 360, 320)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下数据展示控件持续请求帧", token.Density)
		}
	}
}
