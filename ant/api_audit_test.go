package ant_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestTablePageSizeAlonePaginates 只传 TablePageSize 即分页：页码由控件自己
// 保存，不再要求成对传 TableCurrent（此前单独传入会被静默忽略）。
func TestTablePageSizeAlonePaginates(t *testing.T) {
	rows := make([][]string, 0, 10)
	for i := 1; i <= 10; i++ {
		rows = append(rows, []string{fmt.Sprintf("r%02d", i)})
	}
	cols := []ant.TableColumn{{Title: "名称"}}
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(20).Children(func() {
			ant.Table(c, cols, rows, ant.TablePageSize(3))
		})
	}
	tt := ui.NewTester(view, 480, 360)
	tt.Frame()
	if !tt.HasText("r01") || tt.HasText("r04") {
		t.Fatalf("TablePageSize(3) 单独传入时首页应只含 r01–r03")
	}
	if err := tt.Click("2"); err != nil {
		t.Fatalf("点击第 2 页: %v", err)
	}
	tt.Frame()
	if !tt.HasText("r04") || tt.HasText("r01") {
		t.Fatalf("翻到第 2 页后应显示 r04–r06")
	}
}

// TestTypingDropdownsAllowClear SelectSearch / Combobox / Autocomplete 的
// AllowClear：有值且悬停时出现清除按钮，点击后清空并触发 OnChange。
// 无头测试器的文字表不含输入框里的值，悬停位置按固定内边距推算（首个控件
// 占 x 20–300、y 20–52）。
func TestTypingDropdownsAllowClear(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	builds := map[string]func(c *ui.Context, v *string, opts ...ant.ControlOption) ui.Element{
		"SelectSearch": func(c *ui.Context, v *string, o ...ant.ControlOption) ui.Element {
			return ant.SelectSearch(c, v, []string{"北京", "上海"}, o...)
		},
		"Combobox": func(c *ui.Context, v *string, o ...ant.ControlOption) ui.Element {
			return ant.Combobox(c, v, []string{"北京", "上海"}, o...)
		},
		"Autocomplete": func(c *ui.Context, v *string, o ...ant.ControlOption) ui.Element {
			return ant.Autocomplete(c, v, []string{"北京", "上海"}, o...)
		},
	}
	for name, build := range builds {
		t.Run(name, func(t *testing.T) {
			v := "北京"
			changed := false
			view := func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).Children(func() {
					build(c, &v, ant.AllowClear(), ant.OnChange(func() { changed = true }))
				})
			}
			tt := ui.NewTester(view, 320, 100)
			tt.Frame()
			if _, ok := tt.Find(clearText); ok {
				t.Fatalf("未悬停时不应出现清除按钮")
			}
			tt.Move(150, 36)
			tt.Frame()
			tt.Frame()
			cr, ok := tt.Find(clearText)
			if !ok {
				t.Fatalf("悬停后应出现清除按钮")
			}
			tt.ClickAt(cr.X+cr.W/2, cr.Y+cr.H/2)
			tt.Frame()
			if v != "" {
				t.Fatalf("点击清除后值应为空，实际 %q", v)
			}
			if !changed {
				t.Fatalf("清除应触发 OnChange")
			}
		})
	}
}

// TestBufferInputsAllowClear 大文本缓冲输入的 AllowClear：点击后缓冲区被清空。
func TestBufferInputsAllowClear(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	buf := ui.NewTextBuffer("package main")
	area := ui.NewTextBuffer("第一行\n第二行")
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(20).Children(func() {
			ant.TextInputBuffer(c, buf, ant.AllowClear()).FillWidth()
			ant.TextAreaBuffer(c, area, ant.AllowClear()).FillWidth()
		})
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Frame()
	tt.Move(150, 36) // 单行输入框中部
	tt.Frame()
	cr, ok := tt.Find(clearText)
	if !ok {
		t.Fatalf("悬停单行缓冲输入后应出现清除按钮")
	}
	tt.ClickAt(cr.X+cr.W/2, cr.Y+cr.H/2)
	tt.Frame()
	if buf.Len() != 0 {
		t.Fatalf("点击清除后缓冲区应为空，长度 %d", buf.Len())
	}
	// 多行输入框紧随单行框之后（间距为 0）：悬停其首行所在的下半区域。
	tt.Move(150, 70)
	tt.Frame()
	cr, ok = tt.Find(clearText)
	if !ok {
		t.Fatalf("悬停多行缓冲输入后应出现清除按钮")
	}
	tt.ClickAt(cr.X+cr.W/2, cr.Y+cr.H/2)
	tt.Frame()
	if area.Len() != 0 {
		t.Fatalf("点击清除后多行缓冲区应为空，长度 %d", area.Len())
	}
}

// reddish 判断像素是否为语义红的描边（容差吸收抗锯齿）。
func reddish(col color.Color) bool {
	r, g, b, _ := col.RGBA()
	return r>>8 > 200 && g>>8 < 130 && b>>8 < 130
}

// TestDateInputsInvalidBorder 日期 / 时间 / 范围选择器的 Invalid 与 Warning：
// 静态描边取语义色（此前这两个选项被静默忽略）。
func TestDateInputsInvalidBorder(t *testing.T) {
	probe := func(build func(c *ui.Context)) bool {
		view := func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() { build(c) })
		}
		tt := ui.NewTester(view, 640, 80)
		tt.Frame()
		img := tt.Image()
		// 左边缘中点附近的像素：描边为 1px，逐像素扫过左缘 4px。
		for dx := 0; dx < 5; dx++ {
			for dy := 14; dy < 20; dy++ {
				if reddish(img.RGBAAt(20+dx, 20+dy)) {
					return true
				}
			}
		}
		return false
	}
	var d time.Time
	if probe(func(c *ui.Context) { ant.DateInput(c, &d) }) {
		t.Fatalf("未传 Invalid 时日期框不应是错误色描边")
	}
	if !probe(func(c *ui.Context) { ant.DateInput(c, &d, ant.Invalid(true)) }) {
		t.Fatalf("DateInput 的 Invalid(true) 应显示错误色描边")
	}
	if !probe(func(c *ui.Context) { ant.TimeInput(c, &d, ant.Invalid(true)) }) {
		t.Fatalf("TimeInput 的 Invalid(true) 应显示错误色描边")
	}
}

// TestTagColorCustomFill TagColor 自定义色：实底为该色。
func TestTagColorCustomFill(t *testing.T) {
	custom := ui.RGB(0x87, 0xd0, 0x68)
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(20).Children(func() {
			ant.Tag(c, "自定义", ant.TagColor(custom))
		})
	}
	tt := ui.NewTester(view, 200, 80)
	tt.Frame()
	r, ok := tt.Find("自定义")
	if !ok {
		t.Fatalf("未找到标签")
	}
	img := tt.Image()
	got := img.RGBAAt(int(r.X)-6, int(r.Y+r.H/2)) // 文字左侧的内边距区域
	gr, gg, gb, _ := got.RGBA()
	cr, cg, cb, _ := color.NRGBA{R: custom.R, G: custom.G, B: custom.B, A: 0xff}.RGBA()
	if gr != cr || gg != cg || gb != cb {
		t.Fatalf("TagColor 底色 = (%d,%d,%d)，应为 %v", gr>>8, gg>>8, gb>>8, custom)
	}
}

// TestTokenFieldPlaceholder TokenField 的 Placeholder 显示在标签后的输入位
// （占位文字不进无头测试器的文字表，用「有无占位文字的像素差」判断）。
func TestTokenFieldPlaceholder(t *testing.T) {
	render := func(ph string) *image.RGBA {
		tokens := []string{}
		view := func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.TokenField(c, &tokens, []string{"a"}, ant.Placeholder(ph))
			})
		}
		tt := ui.NewTester(view, 320, 80)
		tt.Frame()
		tt.Frame()
		return tt.Image()
	}
	with, without := render("ph-token"), render("")
	// 占位文字应落在输入框内部（内边距 20，框高约 32）。
	changed := 0
	for y := 20; y < 52; y++ {
		for x := 20; x < 300; x++ {
			if with.RGBAAt(x, y) != without.RGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatalf("占位文字的差异像素应出现在输入框内部")
	}
}
