package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestDividerVariants(t *testing.T) {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(8)
		col.Children(func() {
			ant.Divider(c)
			ant.Divider(c, ant.DividerDashed())
			ant.Divider(c, ant.DividerText("居中"), ant.DividerTextCenter())
			ant.Divider(c, ant.DividerText("靠左"))
			ant.Divider(c, ant.DividerText("靠右"), ant.DividerTextRight())
		})
	}
	tt := ui.NewTester(view, 360, 400)
	tt.Frame()
	for _, want := range []string{"居中", "靠左", "靠右"} {
		if !tt.HasText(want) {
			t.Errorf("分割线文字 %q 未渲染", want)
		}
	}
}

func TestVerticalDivider(t *testing.T) {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		row := ui.Row(c).Gap(8).AlignItems(ui.Center).Height(48)
		row.Children(func() {
			ant.Paragraph(c, "左侧")
			ant.VerticalDivider(c)
			ant.Paragraph(c, "右侧")
			ant.VerticalDivider(c, ant.DividerDashed())
			ant.Paragraph(c, "末尾")
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if !tt.HasText("左侧") || !tt.HasText("右侧") || !tt.HasText("末尾") {
		t.Error("垂直分割线两侧内容未渲染完整")
	}
}

func TestDividerFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact)),
	} {
		token := tk
		view := func(c *ui.Context) {
			ant.Apply(c, token)
			ant.Divider(c, ant.DividerText("分组"), ant.DividerTextLeft())
			ant.Divider(c, ant.DividerDashed())
		}
		tt := ui.NewTester(view, 280, 160)
		tt.Frame()
		if !tt.HasText("分组") {
			t.Errorf("密度 %v 下分割线未渲染完整", token.Density)
		}
	}
}
