package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestIconRender(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact)),
	} {
		token := tk
		view := func(c *ui.Context) {
			ant.Apply(c, token)
			row := ui.Row(c).Gap(8).AlignItems(ui.Center)
			row.Children(func() {
				ant.Icon(c, ant.Search)
				ant.Icon(c, ant.Setting, ant.IconColor(c.Theme().Accent))
				ant.Icon(c, ant.User, ant.IconSizeDIP(24))
				ant.Icon(c, ant.Cloud)
			})
		}
		tt := ui.NewTester(view, 200, 80)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("密度 %v 下图标持续请求帧", token.Density)
		}
	}
}

func TestIconInvalidSVG(t *testing.T) {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Icon(c, "<not-svg>")
	}
	tt := ui.NewTester(view, 120, 60)
	tt.Frame()
	if !tt.HasText("?") {
		t.Error("非法 SVG 未显示占位符")
	}
}
