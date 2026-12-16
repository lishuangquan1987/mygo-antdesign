package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestSpaceLayouts(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8))
		col.Children(func() {
			ant.Space().Children(func() {
				ant.Button("取消")
				ant.Button("确定", ant.Primary())
			})
			ant.Space(ant.SpaceSize(ant.Small)).Children(func() {
				ant.Button("小间距一")
				ant.Button("小间距二")
			})
			ant.Space(ant.SpaceVertical(), ant.SpaceFillWidth()).Children(func() {
				ant.Paragraph("纵向一")
				ant.Paragraph("纵向二")
			})
		})
	}
	tt := ui.NewTester(view, 360, 360)
	tt.Frame()
	for _, want := range []string{"取消", "确定", "小间距一", "纵向一", "纵向二"} {
		if !tt.HasText(want) {
			t.Errorf("Space 子元素 %q 未渲染", want)
		}
	}
}

func TestFlexLayouts(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
		col.Children(func() {
			flex := ant.Flex(ant.FlexJustify(s.SpaceBetween), ant.FlexAlign(s.Center), ant.FlexFill())
			flex.Children(func() {
				ant.Title("左标题", ant.H4)
				ant.Button("右按钮", ant.Primary())
			})
			wrap := ant.Flex(ant.FlexWrap(), ant.FlexGap(2), ant.FlexFill())
			wrap.Children(func() {
				for _, label := range []string{"换行一", "换行二", "换行三", "换行四"} {
					ant.Button(label, ant.ButtonText())
				}
			})
		})
	}
	tt := ui.NewTester(view, 320, 300)
	tt.Frame()
	if !tt.HasText("左标题") || !tt.HasText("右按钮") || !tt.HasText("换行一") {
		t.Error("Flex 子元素未渲染完整")
	}
}

func TestGridLayout(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		grid := ant.Grid(ant.GridColumns(2))
		grid.Children(func() {
			for _, name := range []string{"格子一", "格子二", "格子三", "格子四"} {
				ant.Paragraph(name)
			}
		})
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Frame()
	for _, want := range []string{"格子一", "格子二", "格子三", "格子四"} {
		if !tt.HasText(want) {
			t.Errorf("Grid 子元素 %q 未渲染", want)
		}
	}
}

func TestLayoutFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact)),
	} {
		token := tk
		view := func() {
			ant.Apply(token)
			ant.Space(ant.SpaceSize(ant.Large)).Children(func() {
				ant.Button("间距")
			})
			ant.Flex(ant.FlexVertical(), ant.FlexGap(1)).Children(func() {
				ant.Paragraph("纵向")
			})
			ant.Grid(ant.GridColumns(2)).Children(func() {
				ant.Paragraph("网格")
			})
		}
		tt := ui.NewTester(view, 320, 220)
		tt.Frame()
		if !tt.HasText("间距") || !tt.HasText("纵向") || !tt.HasText("网格") {
			t.Errorf("密度 %v 下布局控件未渲染完整", token.Density)
		}
	}
}
