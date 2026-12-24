package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uxTextAccessNamed 按可访问名取第一个无障碍节点（没有则失败）。测试内的
// 「可访问名」来自 ant.DefaultLocale()，与控件使用同一份文案快照。
func uxTextAccessNamed(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Name == name {
			return a
		}
	}
	t.Fatalf("无障碍树中找不到名为 %q 的节点", name)
	return ui.AccessInfo{}
}

// TestUIUXTextAreaClearTopRightInsideFrame 回归 IN-P1-01：TextArea 的
// AllowClear 按钮必须叠在框内右上角（antd TextArea 的 clear 位置：
// textarea.js 里 top = paddingXS、inline-end = paddingInline），不得掉到框外
// 下方。旧实现把 clearControl 作为外层 Row 的第二个子项，宽度被 Width(Fill)
// 占满的 TextArea 挤到下一行，按钮落在框下方左侧。
func TestUIUXTextAreaClearTopRightInsideFrame(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	bio := ui.NewSignal("多行内容")
	note := ui.NewSignal("备注内容")
	changed := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ant.TextArea(bio, ant.TextAreaRows(3), ant.AllowClear(), ant.AriaLabel("简介"),
				ant.OnChange(func() { changed++ }))
			ant.TextArea(note, ant.TextAreaRows(3), ant.AriaLabel("备注"))
		})
	}
	tt := ui.NewTester(view, 480, 240)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	clearInfo := uxTextAccessNamed(t, tt, clearText)
	field := uxTextAccessNamed(t, tt, "简介")
	if field.Role != ui.RoleTextField {
		t.Fatalf("简介的无障碍角色 = %v，want RoleTextField", field.Role)
	}
	// 1) clear 在字段的右侧（不在左侧、不在下方）。
	if clearInfo.Bounds.X+clearInfo.Bounds.W/2 <= field.Bounds.X+field.Bounds.W/2 {
		t.Fatalf("清除按钮应在输入区右侧：clear=%+v field=%+v", clearInfo.Bounds, field.Bounds)
	}
	// 2) clear 在框内上部（旧 bug 时位于 textarea 下方，center.Y 会超过字段底边）。
	cy := clearInfo.Bounds.Y + clearInfo.Bounds.H/2
	if cy >= field.Bounds.Y+field.Bounds.H/2 {
		t.Fatalf("清除按钮应在框内上半部（右上角）：clearCenterY=%.1f field=%+v", cy, field.Bounds)
	}
	// 3) 整体位于字段的纵向范围附近（不是框下方的另一行）：不高于字段顶太多，
	//    且底边不超过字段底边。
	if clearInfo.Bounds.Y < field.Bounds.Y-10 || clearInfo.Bounds.Y+clearInfo.Bounds.H > field.Bounds.Y+field.Bounds.H+2 {
		t.Fatalf("清除按钮不贴近字段上部：clear=%+v field=%+v", clearInfo.Bounds, field.Bounds)
	}
	// 4) 有 AllowClear 的字段要为按钮预留右侧空间：一定比同宽、无 AllowClear 的
	//    「备注」输入区窄，否则文字会画到按钮下面。
	if field.Bounds.W >= uxTextAccessNamed(t, tt, "备注").Bounds.W {
		t.Fatalf("带 AllowClear 的 TextArea 未预留右侧空间：with=%.1f without=%.1f",
			field.Bounds.W, uxTextAccessNamed(t, tt, "备注").Bounds.W)
	}

	// 5) 点清除：值清空、OnChange 触发、按钮消失（其余字段不受影响）。
	before := changed
	tt.ClickAt(ui.Point{X: clearInfo.Bounds.X + clearInfo.Bounds.W/2, Y: cy})
	tt.Frame()
	tt.Frame()
	if bio.Get() != "" {
		t.Errorf("点击清除后 TextArea 值 = %q，want 空", bio.Get())
	}
	if changed != before+1 {
		t.Errorf("点击清除后 OnChange 触发 %d 次，want %d", changed-before, 1)
	}
	if note.Get() != "备注内容" {
		t.Errorf("清除简介不应影响备注：%q", note.Get())
	}
	for _, a := range tt.AccessAll() {
		if a.Name == clearText {
			t.Fatalf("清除后仍有无障碍树中的清除按钮：%+v", a)
		}
	}
}

// TestUIUXTextAreaClearWithShowCount 组合回归：AllowClear + TextAreaShowCount
// 时清除按钮仍在框内右上角，计数仍在框下方右对齐，二者不互相遮挡/不折行。
func TestUIUXTextAreaClearWithShowCount(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	bio := ui.NewSignal("介绍一下自己")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.TextArea(bio, ant.TextAreaRows(3), ant.AllowClear(), ant.TextAreaShowCount(),
				ant.InputMaxLength(50), ant.AriaLabel("简介"))
		})
	}
	tt := ui.NewTester(view, 480, 200)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	clearInfo := uxTextAccessNamed(t, tt, clearText)
	field := uxTextAccessNamed(t, tt, "简介")
	if cy := clearInfo.Bounds.Y + clearInfo.Bounds.H/2; cy >= field.Bounds.Y+field.Bounds.H/2 {
		t.Fatalf("showCount 组合下清除按钮掉到下方：clearCenterY=%.1f field=%+v", cy, field.Bounds)
	}
	if clearInfo.Bounds.X <= field.Bounds.X+field.Bounds.W/2 {
		t.Fatalf("showCount 组合下清除按钮不在右侧：clear=%+v field=%+v", clearInfo.Bounds, field.Bounds)
	}
	countInfo := uxTextAccessNamed(t, tt, "6 / 50")
	if countInfo.Bounds.Y <= field.Bounds.Y+field.Bounds.H {
		t.Errorf("计数应在输入框下方：count=%+v field=%+v", countInfo.Bounds, field.Bounds)
	}
}

// TestUIUXTextInputBufferClipsMultilineToSingleLineFrame 回归 IN-P1-02：
// 单行 TextInputBuffer 即使绑定到含换行的 TextBuffer（旧示例就是这样），也
// 只能占满 32px 外框内容区并裁剪溢出——文字不得画到框外上方，外框上/下描边
// 不得被内层不透明底色盖掉。
func TestUIUXTextInputBufferClipsMultilineToSingleLineFrame(t *testing.T) {
	buf := ui.NewTextBuffer("package main\n\nfunc main() {}\n")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.TextInputBuffer(buf, ant.AllowClear(), ant.AriaLabel("缓冲文本"))
		})
	}
	tt := ui.NewTester(view, 480, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}

	dark := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return int(c.R)+int(c.G)+int(c.B) < 3*235
	}
	// 外框：Column padding 20 + 32px 高的行，故 top ≈ 20、bottom ≈ 51。
	// 上、下描边在中间一段（避开圆角与文字）必须有深色像素行。
	for _, yRange := range [][2]int{{15, 25}, {46, 58}} {
		hits := 0
		for _, x := range []int{80, 140, 200, 260, 320, 380, 430} {
			found := false
			for y := yRange[0]; y <= yRange[1]; y++ {
				if dark(x, y) {
					found = true
					break
				}
			}
			if found {
				hits++
			}
		}
		if hits < 5 {
			t.Errorf("外框描边缺失（旧 bug：被内层 Surface 覆盖）：y∈%v，7 个采样点仅 %d 个找到边框像素", yRange, hits)
		}
	}
	// 框顶上方（y 4..15）不应有任何文字/边框像素：旧 bug 把第一行文字
	// “package main” 画在框顶上方。页面底色为 #f5f5f5（通道和 735）。
	for y := 4; y <= 15; y++ {
		for x := 40; x <= 440; x += 4 {
			if dark(x, y) {
				t.Fatalf("单行缓冲输入在框顶上方仍有内容绘制（x=%d,y=%d）；应裁剪到 32px 外框内", x, y)
			}
		}
	}
	// 框底下方（y 56..70）也不应出现文字。
	for y := 56; y <= 70; y++ {
		for x := 40; x <= 440; x += 4 {
			if dark(x, y) {
				t.Fatalf("单行缓冲输入在框底下方仍有内容绘制（x=%d,y=%d）", x, y)
			}
		}
	}
	// clear 按钮（如果有）留在框内右侧（中心垂直居中于 32px 行）。
	clearInfo := uxTextAccessNamed(t, tt, ant.DefaultLocale().Clear)
	if clearInfo.Bounds.X <= 300 {
		t.Errorf("缓冲输入的清除按钮不在右侧：%+v", clearInfo.Bounds)
	}
	if cy := clearInfo.Bounds.Y + clearInfo.Bounds.H/2; cy < 20 || cy > 52 {
		t.Errorf("缓冲输入的清除按钮不在 32px 行内：centerY=%.1f", cy)
	}
}

// TestUIUXFindBarAccessibleStatusAndNames 回归 NAT-01：FindBar 的匹配计数
// 应是状态公告（RoleStatus，读屏会播报），两个导航按钮读作查找语义的
// 「上一个 / 下一个」，而不是分页的「上一页 / 下一页」。
func TestUIUXFindBarAccessibleStatusAndNames(t *testing.T) {
	loc := ant.DefaultLocale()
	open := ui.NewSignal(true)
	query := ui.NewSignal("abc")
	cur := ui.NewSignal(0)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.FindBar(open, query, ant.FindBarMatches(3), ant.FindBarCurrent(cur))
		})
	}
	tt := ui.NewTester(view, 640, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	status, ok := tt.AccessByRole(ui.RoleStatus, "1 / 3")
	if !ok {
		var names []string
		for _, a := range tt.AccessAll() {
			names = append(names, a.Name)
		}
		t.Fatalf("FindBar 的匹配计数未以 RoleStatus 公告「1 / 3」；无障碍树名称：%v", names)
	}
	if status.Role != ui.RoleStatus {
		t.Errorf("匹配计数角色 = %v，want RoleStatus", status.Role)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, loc.FindPrevious); !ok {
		t.Errorf("未找到读作 %q 的上一个匹配按钮", loc.FindPrevious)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, loc.FindNext); !ok {
		t.Errorf("未找到读作 %q 的下一个匹配按钮", loc.FindNext)
	}
	if loc.FindPrevious == loc.PaginationPrev || loc.FindNext == loc.PaginationNext {
		t.Errorf("查找语义的按钮名不应等于分页名：FindPrev=%q PaginationPrev=%q", loc.FindPrevious, loc.PaginationPrev)
	}
	for _, a := range tt.AccessAll() {
		if a.Name == loc.PaginationPrev || a.Name == loc.PaginationNext {
			t.Errorf("FindBar 中仍出现分页朗读名 %q（查找语义错误）", a.Name)
		}
	}
	if status.Bounds.W == 0 || status.Bounds.H == 0 {
		t.Errorf("匹配计数不可见（0 尺寸）：%+v", status.Bounds)
	}

	// 无匹配态：状态位仍为 RoleStatus，读作「无匹配项」。
	nomatchOpen := ui.NewSignal(true)
	nomatchCur := ui.NewSignal(0)
	nomatch := ui.NewSignal("")
	view2 := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.FindBar(nomatchOpen, nomatch, ant.FindBarMatches(0), ant.FindBarCurrent(nomatchCur))
		})
	}
	tt2 := ui.NewTester(view2, 640, 120)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tt2.Frame()
	nomatch.Set("abc")
	tt2.Frame()
	tt2.Frame()
	if _, ok := tt2.AccessByRole(ui.RoleStatus, loc.NoMatches); !ok {
		var names []string
		for _, a := range tt2.AccessAll() {
			names = append(names, a.Name)
		}
		t.Errorf("FindBar 无匹配时未以 RoleStatus 公告 %q；无障碍树名称：%v", loc.NoMatches, names)
	}
}
