package ant_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestTablePageSizeAlonePaginates 只传 TablePageSize 即分页：页码由控件自己
// 保存，不再要求成对传 TableCurrent（此前单独传入会被静默忽略）。
func TestTablePageSizeAlonePaginates(t *testing.T) {
	rows := make([][]string, 0, 10)
	for i := 1; i <= 10; i++ {
		rows = append(rows, []string{fmt.Sprintf("r%02d", i)})
	}
	cols := []ant.TableColumn{{Title: "名称"}}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20)).Children(func() {
			ant.Table(cols, rows, ant.TablePageSize(3))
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
// AllowClear：v2 起有值即显示清除按钮（selectClearVisible 恒 true，不再由
// 悬停 / 焦点门控），点击后清空并触发 OnChange。
func TestTypingDropdownsAllowClear(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	builds := map[string]func(v *ui.Signal[string], opts ...ant.ControlOption) ui.Element{
		"SelectSearch": func(v *ui.Signal[string], o ...ant.ControlOption) ui.Element {
			return ant.SelectSearch(v, []string{"北京", "上海"}, o...)
		},
		"Combobox": func(v *ui.Signal[string], o ...ant.ControlOption) ui.Element {
			return ant.Combobox(v, []string{"北京", "上海"}, o...)
		},
		"Autocomplete": func(v *ui.Signal[string], o ...ant.ControlOption) ui.Element {
			return ant.Autocomplete(v, []string{"北京", "上海"}, o...)
		},
	}
	for name, build := range builds {
		t.Run(name, func(t *testing.T) {
			v := ui.NewSignal("北京")
			changed := false
			view := func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() {
					build(v, ant.AllowClear(), ant.OnChange(func() { changed = true }))
				})
			}
			tt := ui.NewTester(view, 320, 100)
			tt.Frame()
			// v2 语义：有值时清除按钮即出现，无需先悬停。
			cr, ok := tt.Find(clearText)
			if !ok {
				t.Fatalf("有值时即应出现清除按钮")
			}
			tt.ClickAt(cr.Center())
			// 多帧确认：可键入控件的输入缓冲可能把旧值写回 *value。
			for i := 0; i < 4; i++ {
				tt.Frame()
				if v.Peek() != "" {
					t.Fatalf("点击清除后第 %d 帧值回弹为 %q", i+1, v.Peek())
				}
			}
			if !changed {
				t.Fatalf("清除应触发 OnChange")
			}
		})
	}
}

// TestBufferInputsAllowClear 大文本缓冲输入的 AllowClear：v2 起有内容即显示
// 清除按钮（不依赖悬停），点击后缓冲区被清空。
func TestBufferInputsAllowClear(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	buf := ui.NewTextBuffer("package main")
	area := ui.NewTextBuffer("第一行\n第二行")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20)).Children(func() {
			ant.TextInputBuffer(buf, ant.AllowClear()).Style(s.Width(s.Fill))
			ant.TextAreaBuffer(area, ant.AllowClear()).Style(s.Width(s.Fill))
		})
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Frame()
	// v2 语义：有内容即显示清除按钮，无需先悬停。
	cr, ok := tt.Find(clearText)
	if !ok {
		t.Fatalf("有内容时单行缓冲输入即应出现清除按钮")
	}
	tt.ClickAt(cr.Center())
	tt.Frame()
	if buf.Len() != 0 {
		t.Fatalf("点击清除后缓冲区应为空，长度 %d", buf.Len())
	}
	// 单行缓冲清空后其清除按钮隐藏，此时页面上只剩多行缓冲输入的清除按钮。
	cr, ok = tt.Find(clearText)
	if !ok {
		t.Fatalf("多行缓冲输入有内容时应出现清除按钮")
	}
	tt.ClickAt(cr.Center())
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

// rgbaOf 把主题色转成与 image 取样可比的 16 位 RGBA（ui.Color 不带 RGBA 方法）。
func rgbaOf(col s.Color) (uint32, uint32, uint32, uint32) {
	a := col.A
	if a == 0 {
		a = 0xff
	}
	return color.NRGBA{R: col.R, G: col.G, B: col.B, A: a}.RGBA()
}

// goldish 判断像素是否为警告黄（colorWarning #faad14，容差吸收抗锯齿）。
func goldish(col color.Color) bool {
	r, g, b, _ := col.RGBA()
	return r>>8 > 200 && g>>8 > 140 && b>>8 < 100
}

// TestDateInputsInvalidBorder 日期 / 时间 / 范围选择器的 Invalid 与 Warning：
// 静态描边取语义色（此前这两个选项被静默忽略）。
func TestDateInputsInvalidBorder(t *testing.T) {
	probe := func(build func(), hit func(color.Color) bool) bool {
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20)).Children(func() { build() })
		}
		tt := ui.NewTester(view, 640, 80)
		tt.Frame()
		img := tt.Image()
		// 左边缘中点附近的像素：描边为 1px，逐像素扫过左缘 4px。
		for dx := 0; dx < 5; dx++ {
			for dy := 14; dy < 20; dy++ {
				if hit(img.RGBAAt(20+dx, 20+dy)) {
					return true
				}
			}
		}
		return false
	}
	date := ui.NewSignal(time.Time{})
	end := ui.NewSignal(time.Time{})
	if probe(func() { ant.DateInput(date) }, reddish) {
		t.Fatalf("未传 Invalid 时日期框不应是错误色描边")
	}
	if !probe(func() { ant.DateInput(date, ant.Invalid(true)) }, reddish) {
		t.Fatalf("DateInput 的 Invalid(true) 应显示错误色描边")
	}
	if !probe(func() { ant.TimeInput(date, ant.Invalid(true)) }, reddish) {
		t.Fatalf("TimeInput 的 Invalid(true) 应显示错误色描边")
	}
	if !probe(func() { ant.DateRangePicker(date, end, ant.Warning()) }, goldish) {
		t.Fatalf("DateRangePicker 的 Warning() 应显示警告色描边")
	}
}

// TestPaginationPageSizeOwnState PaginationPageSize 传初始值即可：每页条数由
// 控件自己保存（与 TablePageSize 一致）；v2 起当前页由调用方用 *ui.Signal[int]
// 持有，翻页写回该信号。
func TestPaginationPageSizeOwnState(t *testing.T) {
	page := ui.NewSignal(1)
	view := func() {
		ant.Apply(ant.Light())
		ant.Pagination(page, 30, ant.PaginationPageSize(20), ant.PaginationShowTotal())
	}
	tt := ui.NewTester(view, 720, 120)
	tt.Frame()
	if !tt.HasText("共 30 条") {
		t.Fatalf("应显示条目总数「共 30 条」")
	}
	// 30 条 / 每页 20 条 = 2 页：只应有 1、2 两个页码（按元素文案精确查找，
	// HasText 是子串匹配，「共 30 条」会误命中「3」）。
	if _, ok := tt.Find("2"); !ok {
		t.Fatalf("应出现第 2 页页码")
	}
	if _, ok := tt.Find("3"); ok {
		t.Fatalf("每页 20 条时 30 条数据应只有 2 页")
	}
	if err := tt.Click("2"); err != nil {
		t.Fatalf("点击第 2 页: %v", err)
	}
	if page.Peek() != 2 {
		t.Fatalf("翻页后 current = %d，应为 2", page.Peek())
	}
}

// TestTitleTypographyOptions 标题与正文共用文本属性：可复制、可省略。
func TestTitleTypographyOptions(t *testing.T) {
	render := func(opts ...ant.TypographyOption) bool {
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20)).Children(func() {
				ant.Title("可复制的标题", ant.H4, opts...)
			})
		}
		tt := ui.NewTester(view, 360, 120)
		tt.Frame()
		_, ok := tt.Find(ant.DefaultLocale().Copy)
		return ok
	}
	if render() {
		t.Fatalf("未传 TextCopyable 时标题不应出现复制按钮")
	}
	if !render(ant.TextCopyable()) {
		t.Fatalf("TextCopyable 应让标题出现复制按钮")
	}
}

// TestPopoverTitle 气泡标题（antd Popover 的 title）。
func TestPopoverTitle(t *testing.T) {
	render := func(opts ...ant.PopoverOption) bool {
		open := ui.NewSignal(true)
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20)).Children(func() {
				ant.Popover(func() { ant.Button("详情") }, open, func() {
					ant.Paragraph("气泡内容")
				}, opts...)
			})
		}
		tt := ui.NewTester(view, 480, 240)
		tt.Frame()
		tt.Advance(300 * time.Millisecond) // 等气泡进入动效结束
		tt.Frame()
		return tt.HasText("气泡标题")
	}
	if render() {
		t.Fatalf("未传 PopoverTitle 时不应出现标题")
	}
	if !render(ant.PopoverTitle("气泡标题")) {
		t.Fatalf("PopoverTitle 应渲染标题")
	}
}

// TestTagPresetFill TagPreset 取色板预设色：底色为该预设的 1 阶淡底。
func TestTagPresetFill(t *testing.T) {
	var theme *ui.Theme
	view := func() {
		c := ui.Current()
		ant.Apply(ant.Light())
		theme = c.Theme()
		ui.Column().Style(s.Padding(20)).Children(func() {
			ant.Tag("紫色", ant.TagPreset(ant.PresetPurple))
		})
	}
	tt := ui.NewTester(view, 240, 80)
	tt.Frame()
	r, ok := tt.Find("紫色")
	if !ok {
		t.Fatalf("未找到标签")
	}
	want := ant.BgColor(theme, ant.PresetColor(theme, ant.PresetPurple))
	wr, wg, wb, _ := rgbaOf(want)
	gr, gg, gb, _ := tt.Image().RGBAAt(int(r.X)-6, int(r.Y+r.H/2)).RGBA()
	if gr != wr || gg != wg || gb != wb {
		t.Fatalf("TagPreset 底色 = (%d,%d,%d)，应为 (%d,%d,%d)", gr>>8, gg>>8, gb>>8, wr>>8, wg>>8, wb>>8)
	}
}

// TestBadgeDotColor 红点颜色可用 BadgeColor 覆盖。
func TestBadgeDotColor(t *testing.T) {
	var want s.Color
	view := func() {
		c := ui.Current()
		ant.Apply(ant.Light())
		// v2：s.Palette.* 是动态色板引用（静态取值为占位），像素比对取主题解析后的实色。
		want = c.Theme().Success
		ui.Column().Style(s.Padding(20)).Children(func() {
			ant.BadgeDot(func() { ui.Box().Style(s.Width(40), s.Height(40)) }, ant.BadgeColor(want))
		})
	}
	tt := ui.NewTester(view, 200, 120)
	tt.Frame()
	wr, wg, wb, _ := rgbaOf(want)
	img := tt.Image()
	found := false
	for y := 10; y < 30 && !found; y++ {
		for x := 50; x < 75; x++ {
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			if r == wr && g == wg && b == wb {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatalf("未在右上角找到成功色的圆点")
	}
}

// TestSidebarItemIDFallback 侧栏条目 id 留空时用 label 作为选中值。
func TestSidebarItemIDFallback(t *testing.T) {
	selected := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.Sidebar(selected, func() {
			ant.SidebarItem("", "收件箱")
		})
	}
	tt := ui.NewTester(view, 240, 120)
	tt.Frame()
	if err := tt.Click("收件箱"); err != nil {
		t.Fatalf("点击条目: %v", err)
	}
	tt.Frame()
	if selected.Peek() != "收件箱" {
		t.Fatalf("selected = %q，应为「收件箱」", selected.Peek())
	}
}

// TestTagColorCustomFill TagColor 自定义色：实底为该色。
func TestTagColorCustomFill(t *testing.T) {
	custom := s.RGB(0x87, 0xd0, 0x68)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20)).Children(func() {
			ant.Tag("自定义", ant.TagColor(custom))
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
		tokens := ui.NewSignalFunc([]string{}, nil)
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20)).Children(func() {
				ant.TokenField(tokens, []string{"a"}, ant.Placeholder(ph))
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

// TestUncontrolledStateIsolation 同页放两个自管状态控件时，操作一个不应影响另一个。
// ui.Local 状态挂在各自新建的宿主元素上，本测试固化这一隔离契约。
func TestUncontrolledStateIsolation(t *testing.T) {
	t.Run("Collapsible", func(t *testing.T) {
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Gap(10)).Children(func() {
				ant.Collapsible("第一个", func() { ui.Text("甲内容") })
				ant.Collapsible("第二个", func() { ui.Text("乙内容") })
			})
		}
		tt := ui.NewTester(view, 320, 240)
		tt.Frame()
		if err := tt.Click("第一个"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
		if tt.HasText("乙内容") {
			t.Fatalf("展开第一个折叠块后，第二个的内容也显示了——状态串台")
		}
	})
	t.Run("Accordion", func(t *testing.T) {
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Gap(10)).Children(func() {
				ant.Accordion(func() {
					ant.AccordionItem("甲项", func() { ui.Text("甲内容") })
				})
				ant.Accordion(func() {
					ant.AccordionItem("乙项", func() { ui.Text("乙内容") })
				})
			})
		}
		tt := ui.NewTester(view, 320, 240)
		tt.Frame()
		if err := tt.Click("甲项"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
		if tt.HasText("乙内容") {
			t.Fatalf("展开第一个手风琴项后，第二个的内容也显示了——状态串台")
		}
	})
}
