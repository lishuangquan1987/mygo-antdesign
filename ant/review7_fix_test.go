package ant_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// review7 回归测试：round-7 代码审查确认项（D1–D8、O1、O3）。

func near7(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= 1.0
}

// optionCenter7 返回下拉候选行的中心点：同名节点里取最宽的一个（候选行本身
// 比其中的文字节点宽得多），避免点到面板内同名的文字叶子。
func optionCenter7(t *testing.T, tt *ui.Tester, name string) ui.Point {
	t.Helper()
	var best ui.Rect
	found := false
	for _, a := range tt.AccessAll() {
		if a.Name == name && (!found || a.Bounds.W > best.W) {
			best, found = a.Bounds, true
		}
	}
	if !found {
		t.Fatalf("candidate option %q not found after typing exact text", name)
	}
	return ui.Point{X: best.X + best.W/2, Y: best.Y + best.H/2}
}

// inkInRect7 统计矩形内与窗口背景不同的像素数（判断文字/控件是否真的画出来，
// 而不只是存在于无障碍树/布局矩形里）。
func inkInRect7(img *image.RGBA, r ui.Rect) int {
	if img == nil {
		return 0
	}
	bg := img.RGBAAt(2, 2)
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			if img.RGBAAt(x, y) != bg {
				n++
			}
		}
	}
	return n
}

// D1：只传 GridViewMinWidthDIP / GridViewHeightDIP 之一时，另一个维度沿用 MyGo
// 默认（120），不能被 CellSize 的 1 DIP 下限钳成 1px（行高塌陷 / 列宽 1px 重叠）。
func TestGridViewSingleDimensionOptionKeepsDefault(t *testing.T) {
	items := []string{"alpha", "beta", "gamma", "delta"}
	render := func(it string) { ui.Text(it) }
	run := func(t *testing.T, opts ...ant.GridViewOption) (*ui.Tester, ui.Rect, ui.Rect) {
		t.Helper()
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
				ant.GridView(items, func(v string) string { return v }, render, opts...)
			})
		}
		tt := ui.NewTester(view, 480, 420)
		tt.Frame()
		a, ok := tt.Find("alpha")
		if !ok {
			t.Fatalf("item alpha not found")
		}
		b, ok := tt.Find("beta")
		if !ok {
			t.Fatalf("item beta not found")
		}
		return tt, a, b
	}

	t.Run("minwidth-only", func(t *testing.T) {
		tt, alpha, _ := run(t, ant.GridViewMinWidthDIP(160))
		defer tt.Close()
		// 行高应保持默认 120：文字完整渲染（塌成 1px 时只剩约 12 个墨点）。
		if ink := inkInRect7(tt.Image(), alpha); ink < 150 {
			t.Errorf("GridViewMinWidthDIP-only clipped item text: ink=%d (want >=150, row height collapsed)", ink)
		}
	})

	t.Run("height-only", func(t *testing.T) {
		tt, alpha, beta := run(t, ant.GridViewHeightDIP(80))
		defer tt.Close()
		// 最小列宽应保持默认 120：容器内宽 440、gap 8 → 3 列；alpha/beta 应分列
		// 排布（塌成 1px 列时 beta.X-alpha.X 只有约 23）。
		if gap := beta.X - alpha.X; gap < 60 {
			t.Errorf("GridViewHeightDIP-only collapsed columns: beta.X-alpha.X=%.2f (want >=60, default min width 120)", gap)
		}
		if ink := inkInRect7(tt.Image(), alpha); ink < 150 {
			t.Errorf("GridViewHeightDIP-only clipped item text: ink=%d (want >=150)", ink)
		}
	})
}

// D2：CollapseGhost 的内容区也必须透明（此前只有外框与头部透明，内容区仍画
// Surface，在彩色底上留下白块）。
func TestCollapseGhostContentAreaTransparent(t *testing.T) {
	run := func(t *testing.T, ghost bool) (color.RGBA, color.RGBA) {
		t.Helper()
		view := func() {
			ant.Apply(ant.Light())
			ui.Box().Style(s.Padding(20), s.Background(s.Hex("#ff0000"))).Children(func() {
				opts := []ant.CollapseOption{ant.CollapseDefaultOpen([]string{"标题"})}
				if ghost {
					opts = append(opts, ant.CollapseGhost())
				}
				ant.Collapse([]ant.CollapseItem{{Header: "标题", Content: func() {
					ui.Box().Style(s.Width(120), s.Height(40)).Label("collapse-body")
				}}}, opts...)
			})
		}
		tt := ui.NewTester(view, 400, 260)
		tt.Frame()
		r := rectOrFail(t, tt, "collapse-body")
		img := tt.Image()
		body := img.RGBAAt(int(r.X+4), int(r.Y+4))
		page := img.RGBAAt(5, 5)
		tt.Close()
		return body, page
	}
	if body, page := run(t, true); body != page {
		t.Errorf("CollapseGhost content background = %v, want parent background %v (ghost must stay transparent)", body, page)
	}
	if body, _ := run(t, false); body.R != 255 || body.G != 255 || body.B != 255 {
		t.Errorf("non-ghost Collapse content background = %v, want Surface white", body)
	}
}

// D3：Upload 列表的移除按钮不得按悬停状态置 Disabled；键盘可 Tab 到它、聚焦时
// 显现，并能用 Enter 移除文件。
func TestUploadListRemoveKeyboardReachable(t *testing.T) {
	files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.txt", Path: "/tmp/a.txt"}}, nil)
	changed := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.Upload(files, ant.UploadOnChange(func([]ant.UploadFile) { changed++ }))
		})
	}
	tt := ui.NewTester(view, 420, 240)
	tt.Frame()
	name := fmt.Sprintf(ant.CurrentLocale().UploadRemoveFormat, "a.txt")

	info, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("remove control %q not exposed to accessibility tree while not hovered", name)
	}
	if info.Disabled {
		t.Fatalf("remove control %q is Disabled while not hovered (keyboard cannot reach it)", name)
	}
	if !info.Focusable {
		t.Fatalf("remove control %q is not focusable", name)
	}

	before := imageCopy(tt.Image())
	if err := tt.Focus(name); err != nil {
		t.Fatalf("keyboard focus on remove control failed: %v", err)
	}
	tt.Frame()
	if !tt.Focused(name) {
		t.Fatalf("remove control not focused")
	}
	// 聚焦后按钮应显现（此前 opacity 0，仅悬停才显示）。
	if changedPx := diffPixels(before, tt.Image()); changedPx <= 0 {
		t.Errorf("focused remove control did not become visible (no pixel change)")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := files.Peek(); len(got) != 0 {
		t.Fatalf("Enter on focused remove control did not remove the file: files=%v", got)
	}
	if changed != 1 {
		t.Errorf("UploadOnChange fired %d times after keyboard removal, want 1", changed)
	}
	tt.Close()
}

// D4：经 ui.Show 延迟构建的 AccordionItem 仍是同一个手风琴的分区：几何与同步
// 项一致（不再退化为内嵌描边的独立 Collapsible），并参与上下方向键导航。
func TestAccordionDelayedItemKeepsAccordionContext(t *testing.T) {
	show := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.Accordion(func() {
				ant.AccordionItem("同步项", func() { ui.Text("同步内容") })
				ui.Show(show, func() {
					ant.AccordionItem("动态项", func() { ui.Text("动态内容") })
				})
			})
		})
	}
	tt := ui.NewTester(view, 420, 320)
	tt.Frame()
	syncRect := rectOrFail(t, tt, "同步项")

	show.Set(true)
	tt.Frame()
	dynRect := rectOrFail(t, tt, "动态项")
	if !near7(dynRect.X, syncRect.X) || !near7(dynRect.W, syncRect.W) {
		t.Errorf("delayed AccordionItem geometry = X %.2f W %.2f, want same as sync header X %.2f W %.2f (degraded to nested Collapsible)",
			dynRect.X, dynRect.W, syncRect.X, syncRect.W)
	}

	// 方向键导航：焦点在同步项头部时按 ↓ 应移到延迟构建的分区头部。
	if err := tt.Focus("同步项"); err != nil {
		t.Fatalf("focus sync header failed: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.Focused("动态项") {
		t.Errorf("ArrowDown from sync header did not focus delayed AccordionItem (not part of accordion navigation)")
	}

	// 反复收起 / 展开后几何不变（分隔线与索引不依赖构建次序，不重复错位）。
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	again := rectOrFail(t, tt, "动态项")
	if !near7(again.X, syncRect.X) || !near7(again.W, syncRect.W) || !near7(again.Y, dynRect.Y) {
		t.Errorf("rebuilt delayed AccordionItem geometry drifted: %+v vs first %+v", again, dynRect)
	}
	tt.Close()
}

// D5（antd 6.7.2 语义）：Autocomplete 的 OnChange 在 input 的 value 变化时触发
// （键入每个字符/粘贴/清空），候选落定若使文本从「北」变成「北京」也触发；若文本
// 已是候选原文（值未变）则 Enter/点选不再补发。Combobox 仍只在候选落定时触发。
func TestComboboxAutocompleteExactTypedCandidateOnChange(t *testing.T) {
	t.Run("autocomplete-enter", func(t *testing.T) {
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Autocomplete(q, []string{"北京", "上海", "广州"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 320, 200)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北京")
		tt.Frame()
		typed := fired
		if q.Peek() != "北京" || typed == 0 {
			t.Fatalf("Autocomplete 键入「北京」应触发 OnChange：q=%q fired=%d", q.Peek(), typed)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		// 文本已是候选原文、值没有变化：Enter 不应再补发第二次。
		if q.Peek() != "北京" || fired != typed {
			t.Errorf("Autocomplete 键入完整候选后 Enter：q=%q fired=%d, want 北京 / 与键入后相同(%d)", q.Peek(), fired, typed)
		}
		// 单字符自由键入 = 一次值变化 = 一次 OnChange（antd：input value 变化）。
		q.Set("")
		tt.Frame()
		fired = 0
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北")
		tt.Frame()
		if fired != 1 {
			t.Errorf("Autocomplete single-char typing fired OnChange %d times, want 1", fired)
		}
		tt.Close()
	})

	t.Run("autocomplete-click", func(t *testing.T) {
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Autocomplete(q, []string{"北京", "上海", "广州"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 320, 220)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北京")
		tt.Frame()
		typed := fired
		if typed == 0 {
			t.Fatalf("Autocomplete 键入「北京」应触发 OnChange")
		}
		tt.ClickAt(optionCenter7(t, tt, "北京"))
		tt.Frame()
		if q.Peek() != "北京" || fired != typed {
			t.Errorf("Autocomplete 键入完整候选后点选：q=%q fired=%d, want 北京 / 与键入后相同(%d)", q.Peek(), fired, typed)
		}
		tt.Close()
	})

	t.Run("combobox-click", func(t *testing.T) {
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Combobox(q, []string{"重启服务", "重启网关"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 320, 220)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("重启网关")
		tt.Frame()
		// 候选面板在键入后可能已高亮第一项；按候选行的 bounds 精确定位「重启网关」。
		tt.ClickAt(optionCenter7(t, tt, "重启网关"))
		tt.Frame()
		if q.Peek() != "重启网关" || fired != 1 {
			t.Errorf("Combobox type exact candidate + click: q=%q fired=%d, want 重启网关 / 1", q.Peek(), fired)
		}
		tt.Close()
	})

	// 外部把信号重置后再次选择同一个候选，必须按新值重新触发 OnChange；
	// committed 不能在外写后仍停在旧候选上。
	t.Run("external-reset-then-click", func(t *testing.T) {
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Autocomplete(q, []string{"北京", "上海", "广州"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 320, 220)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北京")
		tt.Frame()
		typed := fired
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if q.Peek() != "北京" || typed == 0 || fired != typed {
			t.Fatalf("首次键入并选择候选：q=%q fired=%d, want 北京 / 与键入后相同(%d)", q.Peek(), fired, typed)
		}
		q.Set("")
		tt.Frame()
		fired = 0
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.ClickAt(optionCenter7(t, tt, "北京"))
		tt.Frame()
		if q.Peek() != "北京" || fired != 1 {
			t.Errorf("外部重置后点选同一候选：q=%q fired=%d, want 北京 / 1", q.Peek(), fired)
		}
		tt.Close()
	})

	t.Run("external-reset-then-type-enter", func(t *testing.T) {
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Autocomplete(q, []string{"北京", "上海", "广州"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 320, 220)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北京")
		tt.Frame()
		typed := fired
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if q.Peek() != "北京" || typed == 0 || fired != typed {
			t.Fatalf("首次键入并选择候选：q=%q fired=%d, want 北京 / 与键入后相同(%d)", q.Peek(), fired, typed)
		}
		q.Set("")
		tt.Frame()
		fired = 0
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北京")
		tt.Frame()
		typed = fired
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if q.Peek() != "北京" || typed == 0 || fired != typed {
			t.Errorf("外部重置后键入完整候选并回车：q=%q fired=%d, want 北京 / 与键入后相同(%d)", q.Peek(), fired, typed)
		}
		tt.Close()
	})

	// 用户把已落定候选改成别的自由文本，再选回原候选：值已从自由文本变为候选，
	// 仍应触发一次 OnChange。
	t.Run("typed-away-then-reselect", func(t *testing.T) {
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Autocomplete(q, []string{"北京", "上海", "广州"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 320, 220)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北京")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		fired = 0
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("北")
		tt.Frame()
		// 自由编辑使 value 从「北京」变为「北」：Autocomplete 必须触发一次 OnChange。
		if q.Peek() != "北" || fired != 1 {
			t.Fatalf("Autocomplete 自由编辑：q=%q fired=%d, want 北 / 1", q.Peek(), fired)
		}
		tt.ClickAt(optionCenter7(t, tt, "北京"))
		tt.Frame()
		// 再次选择候选使 value「北」→「北京」：再触发一次（累计 2）。
		if q.Peek() != "北京" || fired != 2 {
			t.Errorf("自由编辑后选回原候选：q=%q fired=%d, want 北京 / 2", q.Peek(), fired)
		}
		tt.Close()
	})
}

// D6：NumberInput 的 AllowClear 在「清除目标 == 当前值」（区间不含 0，值已在
// 最近边界）时不应触发 OnChange，也不应继续显示清除按钮。
func TestNumberInputAllowClearAtClampedZero(t *testing.T) {
	clearLabel := ant.CurrentLocale().Clear
	v := ui.NewSignal(10.0)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(10, 20), ant.AllowClear(), ant.OnChange(func() { fired++ }))
		})
	}
	tt := ui.NewTester(view, 360, 160)
	tt.Frame()
	if _, ok := tt.Find(clearLabel); ok {
		t.Fatalf("clear button shown at value=10 which already equals the clamped clear target (10)")
	}
	v.Set(15)
	tt.Frame()
	if _, ok := tt.Find(clearLabel); !ok {
		t.Fatalf("clear button missing at value=15 (can clear to 10)")
	}
	if err := tt.Click(clearLabel); err != nil {
		t.Fatalf("click clear: %v", err)
	}
	tt.Frame()
	if v.Peek() != 10 || fired != 1 {
		t.Fatalf("clear 15 -> 10: value=%v fired=%d, want 10 / 1", v.Peek(), fired)
	}
	if _, ok := tt.Find(clearLabel); ok {
		t.Errorf("clear button still visible after value reached clamped clear target 10")
	}
	tt.Close()

	// 默认（不限区间）清除到 0：仍应显示、触发一次并随后隐藏。
	v2 := ui.NewSignal(42.0)
	fired = 0
	view2 := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.NumberInput(v2, ant.AllowClear(), ant.OnChange(func() { fired++ }))
		})
	}
	tt2 := ui.NewTester(view2, 360, 160)
	tt2.Frame()
	if _, ok := tt2.Find(clearLabel); !ok {
		t.Fatalf("clear button missing for default-range NumberInput=42")
	}
	if err := tt2.Click(clearLabel); err != nil {
		t.Fatalf("click clear: %v", err)
	}
	tt2.Frame()
	if v2.Peek() != 0 || fired != 1 {
		t.Errorf("default clear 42 -> 0: value=%v fired=%d, want 0 / 1", v2.Peek(), fired)
	}
	if _, ok := tt2.Find(clearLabel); ok {
		t.Errorf("clear button still visible at 0")
	}
	tt2.Close()
}

// D7：TextInputBuffer 只读时 Enter 不得触发 OnSubmit（与 TextInput / TextAreaBuffer 一致）。
func TestTextInputBufferReadonlyBlocksSubmit(t *testing.T) {
	run := func(t *testing.T, readonly bool) int {
		t.Helper()
		submitted := 0
		buf := ui.NewTextBuffer("abc")
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(40), s.Width(s.Fill)).Children(func() {
				opts := []ant.ControlOption{ant.OnSubmit(func() { submitted++ })}
				if readonly {
					opts = append(opts, ant.InputReadOnly())
				}
				ant.TextInputBuffer(buf, opts...)
			})
		}
		tt := ui.NewTester(view, 340, 160)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 56})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Close()
		return submitted
	}
	if got := run(t, true); got != 0 {
		t.Errorf("readonly TextInputBuffer fired OnSubmit %d times on Enter, want 0", got)
	}
	if got := run(t, false); got != 1 {
		t.Errorf("editable TextInputBuffer fired OnSubmit %d times on Enter, want 1 (control)", got)
	}
}

// D8：TextAreaShowCount 与 MyGo MaxLength 同口径按 UTF-16 码元计数（emoji 算 2）。
func TestTextAreaShowCountCountsUTF16Units(t *testing.T) {
	val := ui.NewSignal("😀😀")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.TextArea(val, ant.TextAreaShowCount(), ant.InputMaxLength(5), ant.TextAreaRows(2))
		})
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	if !tt.HasText("4 / 5") {
		t.Errorf("counter for two emoji (4 UTF-16 units) with maxlength 5: want text %q", "4 / 5")
	}
	if tt.HasText("2 / 5") {
		t.Errorf("counter still counts runes (shows 2 / 5 for two emoji)")
	}
	val.Set("😀")
	tt.Frame()
	if !tt.HasText("2 / 5") {
		t.Errorf("counter for one emoji: want text %q", "2 / 5")
	}
	tt.Close()
}

// O1：Col(span) 恒占行宽 span/24，不随兄弟 span 之和缩放；和为 24 + RowGutter 时
// 与旧版 grow 分配得到同一组几何（各列分摊扣除间距后的宽度）；ColOffset 保持有效。
func TestColSpanOf24AndOffsets(t *testing.T) {
	box := func(name string) {
		ui.Box().Style(s.Width(s.Fill), s.Height(24)).Label(name)
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(0)).Children(func() {
			// 单独 Col(6)：占 1/4 行宽，而不是被拉满整行。
			ant.Row().Children(func() {
				ant.Col(6).Children(func() { box("single-q") })
			})
			// 单独 Col(12)：半行。
			ant.Row().Children(func() {
				ant.Col(12).Children(func() { box("half") })
			})
			// 三个 Col(8) 各 1/3 行宽（无 gutter）。
			ant.Row().Children(func() {
				ant.Col(8).Children(func() { box("t1") })
				ant.Col(8).Children(func() { box("t2") })
				ant.Col(8).Children(func() { box("t3") })
			})
			// 两个 Col(6)：各占 1/4 行宽（不随兄弟之和缩放），gutter 16 后仍不溢出。
			ant.Row(ant.RowGutter(4)).Children(func() {
				ant.Col(6).Children(func() { box("q1") })
				ant.Col(6).Children(func() { box("q2") })
			})
			// 和为 24 + gutter(4=16px)：两列各占 (480-16)/2 = 232（旧版 grow 同几何）。
			ant.Row(ant.RowGutter(4)).Children(func() {
				ant.Col(12).Children(func() { box("h1") })
				ant.Col(12).Children(func() { box("h2") })
			})
			// ColOffset：8 + (offset 8 + span 8)：内容各占 (480-16)/3。
			ant.Row(ant.RowGutter(4)).Children(func() {
				ant.Col(8).Children(func() { box("a8") })
				ant.Col(8, ant.ColOffset(8)).Children(func() { box("b8") })
			})
			// offset 6 + span 6 两列：内容各占 (480-16)/4，起点分别在 1/4 与 3/4 处。
			ant.Row(ant.RowGutter(4)).Children(func() {
				ant.Col(6, ant.ColOffset(6)).Children(func() { box("c6") })
				ant.Col(6, ant.ColOffset(6)).Children(func() { box("d6") })
			})
		})
	}
	tt := ui.NewTester(view, 520, 420)
	tt.Frame()
	rect := func(name string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("column content %q not found", name)
		}
		return r
	}
	// 行内容宽 = 520 - 2*20 = 480；gutter 16。
	if r := rect("single-q"); !near7(r.W, 120) || !near7(r.X, 20) {
		t.Errorf("single Col(6): X=%.2f W=%.2f, want X=20 W=120", r.X, r.W)
	}
	if r := rect("half"); !near7(r.W, 240) || !near7(r.X, 20) {
		t.Errorf("single Col(12): X=%.2f W=%.2f, want X=20 W=240", r.X, r.W)
	}
	for i, name := range []string{"t1", "t2", "t3"} {
		r := rect(name)
		if !near7(r.W, 160) || !near7(r.X, 20+float32(i)*160) {
			t.Errorf("three Col(8) #%d: X=%.2f W=%.2f, want X=%.2f W=160", i, r.X, r.W, 20+float32(i)*160)
		}
	}
	q1, q2 := rect("q1"), rect("q2")
	if !near7(q1.W, 120) || !near7(q1.X, 20) || !near7(q2.W, 120) || !near7(q2.X, 156) {
		t.Errorf("two Col(6)+gutter: q1 X=%.2f W=%.2f, q2 X=%.2f W=%.2f; want q1 20/120, q2 156/120", q1.X, q1.W, q2.X, q2.W)
	}
	h1, h2 := rect("h1"), rect("h2")
	if !near7(h1.W, 232) || !near7(h1.X, 20) || !near7(h2.W, 232) || !near7(h2.X, 268) {
		t.Errorf("sum=24 two Col(12)+gutter: h1 X=%.2f W=%.2f, h2 X=%.2f W=%.2f; want h1 20/232, h2 268/232 (old grow geometry)",
			h1.X, h1.W, h2.X, h2.W)
	}
	a8, b8 := rect("a8"), rect("b8")
	const third = (480.0 - 16.0) / 3.0
	if !near7(a8.W, third) || !near7(b8.W, third) || !near7(a8.X, 20) || !near7(b8.X, 20+third+16+third) {
		t.Errorf("Col(8)+Col(8,offset 8): a8 X=%.2f W=%.2f, b8 X=%.2f W=%.2f; want a8 20/%.2f, b8 %.2f/%.2f",
			a8.X, a8.W, b8.X, b8.W, third, 20+2*third+16, third)
	}
	c6, d6 := rect("c6"), rect("d6")
	const quarter = (480.0 - 16.0) / 4.0
	if !near7(c6.W, quarter) || !near7(d6.W, quarter) || !near7(c6.X, 20+quarter) || !near7(d6.X, 20+2*quarter+16+quarter) {
		t.Errorf("two Col(6,offset 6)+gutter: c6 X=%.2f W=%.2f, d6 X=%.2f W=%.2f; want c6 %.2f/%.2f, d6 %.2f/%.2f",
			c6.X, c6.W, d6.X, d6.W, 20+quarter, quarter, 20+3*quarter+16, quarter)
	}
	tt.Close()
}

// O1 回归：RowWrap + RowGutter 下的合法 sum=24 栅格（4×Col(6)）必须保持一行，
// 不得因「百分比基准 + 列间距超过 100%」而提前折行；部分 span（sum<24）封顶后
// 留空、不拉伸；单列 Col(12) 仍为半行。
func TestColWrapWithGutterKeepsRow(t *testing.T) {
	box := func(name string) {
		ui.Box().Style(s.Width(s.Fill), s.Height(24)).Label(name)
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(0)).Children(func() {
			// 行内容宽 320，gutter 2 单位 = 8px；4×Col(6) 和=24 → 各 (320-3*8)/4 = 74，同行。
			ant.Row(ant.RowWrap(), ant.RowGutter(2)).Children(func() {
				for _, n := range []string{"w1", "w2", "w3", "w4"} {
					ant.Col(6).Children(func() { box(n) })
				}
			})
			// 部分 span：两个 Col(6) 各封顶在 25%*320 = 80，余量留空，不拉满一行。
			ant.Row(ant.RowWrap(), ant.RowGutter(2)).Children(func() {
				ant.Col(6).Children(func() { box("p1") })
				ant.Col(6).Children(func() { box("p2") })
			})
			// 单列 Col(12) + wrap + gutter：半行 160。
			ant.Row(ant.RowWrap(), ant.RowGutter(2)).Children(func() {
				ant.Col(12).Children(func() { box("s12") })
			})
		})
	}
	tt := ui.NewTester(view, 360, 300)
	tt.Frame()
	rect := func(name string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("column content %q not found", name)
		}
		return r
	}
	w := []ui.Rect{rect("w1"), rect("w2"), rect("w3"), rect("w4")}
	for i := range w {
		if i > 0 && !near7(w[i].Y, w[0].Y) {
			t.Errorf("4×Col(6)+RowWrap+RowGutter wrapped: w1.Y=%.2f w%d.Y=%.2f (want one row)", w[0].Y, i+1, w[i].Y)
		}
		if !near7(w[i].W, 74) {
			t.Errorf("4×Col(6)+RowWrap+RowGutter col %d width=%.2f, want 74", i+1, w[i].W)
		}
	}
	for i, wantX := range []float32{20, 102, 184, 266} {
		if !near7(w[i].X, wantX) {
			t.Errorf("4×Col(6)+RowWrap+RowGutter col %d X=%.2f, want %.2f", i+1, w[i].X, wantX)
		}
	}
	p1, p2 := rect("p1"), rect("p2")
	if !near7(p1.Y, p2.Y) {
		t.Errorf("partial spans wrapped: p1.Y=%.2f p2.Y=%.2f", p1.Y, p2.Y)
	}
	if !near7(p1.W, 80) || !near7(p2.W, 80) || !near7(p1.X, 20) || !near7(p2.X, 108) {
		t.Errorf("partial spans Col(6)+Col(6)+gutter: p1 X=%.2f W=%.2f, p2 X=%.2f W=%.2f; want p1 20/80, p2 108/80",
			p1.X, p1.W, p2.X, p2.W)
	}
	if p1.Y <= w[0].Y {
		t.Errorf("partial-span row Y=%.2f not below first row Y=%.2f", p1.Y, w[0].Y)
	}
	s12 := rect("s12")
	if !near7(s12.W, 160) || !near7(s12.X, 20) {
		t.Errorf("single Col(12)+wrap+gutter: X=%.2f W=%.2f, want X=20 W=160", s12.X, s12.W)
	}
	if s12.Y <= p1.Y {
		t.Errorf("single-Col row Y=%.2f not below partial-span row Y=%.2f", s12.Y, p1.Y)
	}
	tt.Close()
}

// O3：TextAreaRows(1) 不再被抬到 2 行；0 / 负数按默认 3 行处理；高度随行数线性变化。
func TestTextAreaRowsOneAndDefaults(t *testing.T) {
	measure := func(t *testing.T, opts ...ant.ControlOption) float32 {
		t.Helper()
		v := ui.NewSignal("")
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(0)).Children(func() {
				ant.TextArea(v, opts...)
				ui.Text("sentinel").Label("sentinel")
			})
		}
		tt := ui.NewTester(view, 360, 420)
		tt.Frame()
		r := rectOrFail(t, tt, "sentinel")
		tt.Close()
		return r.Y - 20
	}
	h1 := measure(t, ant.TextAreaRows(1))
	h2 := measure(t, ant.TextAreaRows(2))
	h3 := measure(t, ant.TextAreaRows(3))
	h0 := measure(t, ant.TextAreaRows(0))
	hDef := measure(t)
	hNeg := measure(t, ant.TextAreaRows(-2))
	if !(h1 < h2-1 && h2 < h3-1) {
		t.Errorf("TextArea height not monotonic in rows: rows1=%.2f rows2=%.2f rows3=%.2f", h1, h2, h3)
	}
	if !near7(h2-h1, h3-h2) {
		t.Errorf("TextArea row height step not linear: h2-h1=%.2f h3-h2=%.2f", h2-h1, h3-h2)
	}
	if !near7(h0, h3) || !near7(hDef, h3) || !near7(hNeg, h3) {
		t.Errorf("TextAreaRows(0)/omitted/negative should all default to 3 rows: h0=%.2f default=%.2f neg=%.2f h3=%.2f", h0, hDef, hNeg, h3)
	}
}
