package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestTagVariants(t *testing.T) {
	closed := 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		row := ui.Row(c).Gap(8).Wrap()
		row.Children(func() {
			ant.Tag(c, "默认")
			ant.Tag(c, "成功", ant.TagSuccess())
			ant.Tag(c, "警告", ant.TagWarning())
			ant.Tag(c, "错误", ant.TagError())
			ant.Tag(c, "品牌", ant.TagPrimary())
			ant.Tag(c, "可关闭", ant.TagClosable(), ant.TagOnClose(func() { closed++ }))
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
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		row := ui.Row(c).Gap(16).AlignItems(ui.Center)
		row.Children(func() {
			ant.Badge(c, 5, func() { ant.Button(c, "消息") })
			ant.Badge(c, 120, func() { ant.Button(c, "通知") })
			ant.BadgeDot(c, func() { ant.Avatar(c, "李") })
			ant.Avatar(c, "Wang")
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

func TestCardLayout(t *testing.T) {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Card(c, "卡片标题",
			func() {
				ant.Paragraph(c, "卡片内容第一行")
				ant.Paragraph(c, "卡片内容第二行", ant.TextSecondary())
			},
			ant.CardExtra(func(c *ui.Context) {
				ant.Button(c, "更多", ant.ButtonText())
			}),
			ant.CardActions(func(c *ui.Context) {
				ant.Button(c, "取消")
				ant.Button(c, "确定", ant.Primary())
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
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(ui.Hex("#7c3aed"))),
	} {
		token := tk
		view := func(c *ui.Context) {
			ant.Apply(c, token)
			col := ui.Column(c).Gap(8)
			col.Children(func() {
				ant.Tag(c, "标签", ant.TagPrimary())
				ant.Tag(c, "青色", ant.TagCyan())
				ant.Tag(c, "金色", ant.TagGold())
				ant.Badge(c, 3, func() { ant.Avatar(c, "王") })
				ant.Card(c, "标题", func() { ant.Paragraph(c, "内容") })
			})
		}
		tt := ui.NewTester(view, 360, 320)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("密度 %v 下数据展示控件持续请求帧", token.Density)
		}
	}
}
