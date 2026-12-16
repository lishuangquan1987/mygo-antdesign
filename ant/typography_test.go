package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestTitleRendersAllLevels(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8))
		col.Children(func() {
			ant.Title("一级标题", ant.H1)
			ant.Title("二级标题", ant.H2)
			ant.Title("三级标题", ant.H3)
			ant.Title("四级标题", ant.H4)
			ant.Title("五级标题", ant.H5)
		})
	}
	tt := ui.NewTester(view, 360, 480)
	tt.Frame()
	for _, want := range []string{"一级标题", "二级标题", "三级标题", "四级标题", "五级标题"} {
		if !tt.HasText(want) {
			t.Errorf("标题 %q 未渲染", want)
		}
	}
}

func TestParagraphVariants(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(4))
		col.Children(func() {
			ant.Paragraph("默认文本")
			ant.Paragraph("次要文本", ant.TextSecondary())
			ant.Paragraph("加粗文本", ant.TextStrong())
			ant.Paragraph("删除文本", ant.TextDelete())
			ant.Paragraph("下划线", ant.TextUnderline())
			ant.Code("go run .")
		})
	}
	tt := ui.NewTester(view, 320, 300)
	tt.Frame()
	for _, want := range []string{"默认文本", "次要文本", "加粗文本", "删除文本", "下划线", "go run ."} {
		if !tt.HasText(want) {
			t.Errorf("文本 %q 未渲染", want)
		}
	}
}

func TestTypographyThemeAndDensity(t *testing.T) {
	// 4 种主题组合下排版控件渲染不 panic。
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact)),
	} {
		token := tk
		view := func() {
			ant.Apply(token)
			ant.Title("标题", ant.H2)
			ant.Paragraph("正文", ant.TextSecondary())
			ant.Code("code")
		}
		tt := ui.NewTester(view, 280, 160)
		tt.Frame()
		if !tt.HasText("标题") || !tt.HasText("正文") || !tt.HasText("code") {
			t.Errorf("密度 %v 下排版控件未渲染完整", token.Density)
		}
	}
}
