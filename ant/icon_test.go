package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestIconRender(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact)),
	} {
		token := tk
		view := func() {
			ant.Apply(token)
			row := ui.Row().Style(s.Gap(8), s.Align(s.Center))
			row.Children(func() {
				ant.Icon(ant.Search)
				ant.Icon(ant.Setting, ant.IconColor(s.Palette.Accent))
				ant.Icon(ant.User, ant.IconSizeDIP(24))
				ant.Icon(ant.Cloud)
			})
		}
		tt := ui.NewTester(view, 200, 80)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下图标持续请求帧", token.Density)
		}
	}
}

func TestIconInvalidSVG(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Icon("<not-svg>")
	}
	tt := ui.NewTester(view, 120, 60)
	tt.Frame()
	if !tt.HasText("?") {
		t.Error("非法 SVG 未显示占位符")
	}
}
