package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestTitleRendersAllLevels(t *testing.T) {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(8)
		col.Children(func() {
			ant.Title(c, "一级标题", ant.H1)
			ant.Title(c, "二级标题", ant.H2)
			ant.Title(c, "三级标题", ant.H3)
			ant.Title(c, "四级标题", ant.H4)
			ant.Title(c, "五级标题", ant.H5)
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
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(4)
		col.Children(func() {
			ant.Paragraph(c, "默认文本")
			ant.Paragraph(c, "次要文本", ant.TextSecondary())
			ant.Paragraph(c, "加粗文本", ant.TextStrong())
			ant.Paragraph(c, "删除文本", ant.TextDelete())
			ant.Paragraph(c, "下划线", ant.TextUnderline())
			ant.Code(c, "go run .")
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
		view := func(c *ui.Context) {
			ant.Apply(c, token)
			ant.Title(c, "标题", ant.H2)
			ant.Paragraph(c, "正文", ant.TextSecondary())
			ant.Code(c, "code")
		}
		tt := ui.NewTester(view, 280, 160)
		tt.Frame()
		if !tt.HasText("标题") || !tt.HasText("正文") || !tt.HasText("code") {
			t.Errorf("密度 %v 下排版控件未渲染完整", token.Density)
		}
	}
}
