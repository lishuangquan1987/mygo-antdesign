package ant_test

import (
	"image"
	"testing"
	"time"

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

// ---------- Round 3: NumberInput / SearchInput / input 域 P2 回归 ----------

// ux3AllNamed 返回无障碍树里所有同名节点（按钮可能同名，如两个 Search 按钮）。
func ux3AllNamed(tt *ui.Tester, name string) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Name == name {
			out = append(out, a)
		}
	}
	return out
}

func ux3DarkAt(img *image.RGBA, x, y int) bool {
	c := img.RGBAAt(x, y)
	return int(c.R)+int(c.G)+int(c.B) < 3*235
}

func ux3AnyDark(img *image.RGBA, x0, y0, x1, y1 int) bool {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if ux3DarkAt(img, x, y) {
				return true
			}
		}
	}
	return false
}

func ux3Near(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 0.6
}

// ux3Inside 判断 r 是否完全落在给定外框内（容差 tol）。
func ux3Inside(r ui.Rect, x, y, w, h, tol float32) bool {
	return r.X >= x-tol && r.Y >= y-tol && r.X+r.W <= x+w+tol && r.Y+r.H <= y+h+tol
}

func ux3FocusedName(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a.Name
		}
	}
	return ""
}

func ux3Center(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// TestUIUXNumberInputSteppersAlwaysVisibleInsideFrame 回归用户截图：
// 步进箭头常显（不再 hover/focus 才出现）；小/中/大/紧凑四档外框四边完整；
// 输入框、两枚箭头都在外框内，箭头上下排列；不以指针/焦点为前提。
func TestUIUXNumberInputSteppersAlwaysVisibleInsideFrame(t *testing.T) {
	loc := ant.DefaultLocale()
	cases := []struct {
		name string
		tok  *ant.AntToken
		opts []ant.ControlOption
		h, w float32
	}{
		{"small", ant.Light(), []ant.ControlOption{ant.Size(ant.Small)}, 24, 90},
		{"middle", ant.Light(), []ant.ControlOption{ant.Size(ant.Middle)}, 32, 90},
		{"large", ant.Light(), []ant.ControlOption{ant.Size(ant.Large)}, 40, 90},
		// compact 密度 Spacing=3：中档高 24、宽 22.5×3=67.5。
		{"compact-middle", ant.Light(ant.WithDensity(ant.Compact)), nil, 24, 67.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal(12.0)
			tt := ui.NewTester(func() {
				ant.Apply(tc.tok)
				ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
					opts := append([]ant.ControlOption{ant.AriaLabel("数量"), ant.NumberRange(0, 99)}, tc.opts...)
					ant.NumberInput(v, opts...)
				})
			}, 320, 140)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			const x0, y0 float32 = 20, 20
			in := uxTextAccessNamed(t, tt, "数量")
			if !ux3Inside(in.Bounds, x0, y0, tc.w, tc.h, 1) {
				t.Fatalf("输入区不在 %s 外框内（MinWidth(80)/MinHeight(28) 撑破外框回归）：input=%+v frame=(20,20,%.1f,%.1f)",
					tc.name, in.Bounds, tc.w, tc.h)
			}
			inc := ux3AllNamed(tt, loc.NumberIncrease)
			dec := ux3AllNamed(tt, loc.NumberDecrease)
			if len(inc) != 1 || len(dec) != 1 {
				t.Fatalf("默认静止态应始终可见且唯一：增加=%d 减少=%d（不能依赖 hover/focus 才出现）", len(inc), len(dec))
			}
			for _, b := range []ui.AccessInfo{inc[0], dec[0]} {
				if !b.Focusable {
					t.Errorf("步进按钮 %q 应可键盘聚焦", b.Name)
				}
				if !ux3Inside(b.Bounds, x0, y0, tc.w, tc.h, 1) {
					t.Errorf("步进按钮 %q 不在 %s 外框内（箭头游离）：button=%+v frame=(20,20,%.1f,%.1f)",
						b.Name, tc.name, b.Bounds, tc.w, tc.h)
				}
			}
			if inc[0].Bounds.Y >= dec[0].Bounds.Y {
				t.Errorf("箭头顺序：增加 %q 应在减少 %q 上方：inc=%+v dec=%+v",
					loc.NumberIncrease, loc.NumberDecrease, inc[0].Bounds, dec[0].Bounds)
			}
			// 两枚半高按钮合起来铺满外框内容高：上沿贴内框顶、下沿贴内框底、
			// 两者在正中相接（即 antd 的 actions 22px 列：24/32/40 高内扣掉 2px 描边）。
			if !ux3Near(inc[0].Bounds.Y, y0+1) ||
				!ux3Near(inc[0].Bounds.Y+inc[0].Bounds.H, dec[0].Bounds.Y) ||
				!ux3Near(dec[0].Bounds.Y+dec[0].Bounds.H, y0+tc.h-1) {
				t.Errorf("步进列未铺满外框内容高：inc=%+v dec=%+v frame=(%.1f,%.1f)", inc[0].Bounds, dec[0].Bounds, tc.w, tc.h)
			}
			if tc.name == "compact-middle" {
				return
			}
			img := tt.Image()
			if img == nil {
				t.Fatal("无渲染帧")
			}
			// 四边描边：在中间一段（避开圆角）每个采样点都能找到深色像素。
			for _, x := range []int{int(x0) + 20, int(x0 + tc.w/2), int(x0+tc.w) - 24} {
				if !ux3AnyDark(img, x, int(y0)-2, x, int(y0)+2) {
					t.Errorf("外框上描边缺失：%s x=%d", tc.name, x)
				}
				if !ux3AnyDark(img, x, int(y0+tc.h)-2, x, int(y0+tc.h)+2) {
					t.Errorf("外框下描边缺失：%s x=%d", tc.name, x)
				}
			}
			for _, y := range []int{int(y0) + 5, int(y0+tc.h/2) + 1, int(y0+tc.h) - 6} {
				if !ux3AnyDark(img, int(x0)-2, y, int(x0)+2, y) {
					t.Errorf("外框左描边缺失：%s y=%d", tc.name, y)
				}
				if !ux3AnyDark(img, int(x0+tc.w)-2, y, int(x0+tc.w)+2, y) {
					t.Errorf("外框右描边缺失：%s y=%d", tc.name, y)
				}
			}
			// 框外不应有“游离”的箭头/括号残片：上、下、右三侧留白处无深色像素。
			if ux3AnyDark(img, int(x0)+6, int(y0)-9, int(x0+tc.w)-6, int(y0)-3) {
				t.Errorf("外框上方出现框外绘制（箭头/文字游离）：%s", tc.name)
			}
			if ux3AnyDark(img, int(x0)+6, int(y0+tc.h)+3, int(x0+tc.w)-6, int(y0+tc.h)+9) {
				t.Errorf("外框下方出现框外绘制：%s", tc.name)
			}
			if ux3AnyDark(img, int(x0+tc.w)+3, int(y0)+3, int(x0+tc.w)+10, int(y0+tc.h)-3) {
				t.Errorf("外框右侧出现框外绘制（箭头游离）：%s", tc.name)
			}
		})
	}
}

// TestUIUXNumberInputHiddenSteppersWhenDisabledOrReadonly 禁用/只读不显示步进
// 按钮（antd &:disabled / &-readonly actions 隐藏），并且外框仍然完整。
func TestUIUXNumberInputHiddenSteppersWhenDisabledOrReadonly(t *testing.T) {
	loc := ant.DefaultLocale()
	for _, tc := range []struct {
		name string
		opt  ant.ControlOption
	}{
		{"disabled", ant.Disabled(true)},
		{"readonly", ant.InputReadOnly()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal(24.0)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
					ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"), tc.opt)
				})
			}, 320, 140)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			if got := ux3AllNamed(tt, loc.NumberIncrease); len(got) != 0 {
				t.Errorf("%s 态不应出现增加数值按钮：%+v", tc.name, got)
			}
			if got := ux3AllNamed(tt, loc.NumberDecrease); len(got) != 0 {
				t.Errorf("%s 态不应出现减少数值按钮：%+v", tc.name, got)
			}
			in := uxTextAccessNamed(t, tt, "数量")
			switch tc.name {
			case "disabled":
				if !in.Disabled {
					t.Error("Disabled(true) 的 NumberInput 输入区应带 Disabled 语义")
				}
			case "readonly":
				if !in.ReadOnly {
					t.Error("InputReadOnly 的 NumberInput 输入区应带 ReadOnly 语义")
				}
			}
			img := tt.Image()
			for _, x := range []int{40, 60, 90} {
				if !ux3AnyDark(img, x, 18, x, 22) || !ux3AnyDark(img, x, 50, x, 54) {
					t.Errorf("%s 态外框上下描边缺失 x=%d", tc.name, x)
				}
			}
		})
	}
}

// TestUIUXNumberInputSteppersNoJumpAndClickSteps：hover / 聚焦不改变输入区或箭头
// 的位置（常显 → 无跳位），点箭头按 NumberStep 增减并触发 OnChange。
func TestUIUXNumberInputSteppersNoJumpAndClickSteps(t *testing.T) {
	loc := ant.DefaultLocale()
	v := ui.NewSignal(3.0)
	changes := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 10), ant.NumberStep(1), ant.AriaLabel("数量"),
				ant.OnChange(func() { changes++ }))
		})
	}, 320, 140)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	snapshot := func() (ui.Rect, ui.Rect, ui.Rect) {
		in := uxTextAccessNamed(t, tt, "数量")
		inc := ux3AllNamed(tt, loc.NumberIncrease)
		dec := ux3AllNamed(tt, loc.NumberDecrease)
		if len(inc) != 1 || len(dec) != 1 {
			t.Fatalf("snapshot: 步进按钮数不对 inc=%d dec=%d", len(inc), len(dec))
		}
		return in.Bounds, inc[0].Bounds, dec[0].Bounds
	}
	in0, inc0, dec0 := snapshot()
	// hover 输入区：形状/位置不得变化（旧实现 hover 才把 22px 动作列插进来）。
	tt.MoveTo(ux3Center(in0))
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	inH, incH, decH := snapshot()
	if inH != in0 || incH != inc0 || decH != dec0 {
		t.Errorf("hover 引发步进列/输入区跳位：before=%+v,%+v,%+v after=%+v,%+v,%+v", in0, inc0, dec0, inH, incH, decH)
	}
	// 聚焦输入区：同样不得改变布局。
	tt.ClickAt(ux3Center(in0))
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	inF, incF, decF := snapshot()
	if inF != in0 || incF != inc0 || decF != dec0 {
		t.Errorf("聚焦引发步进列/输入区跳位：before=%+v,%+v,%+v after=%+v,%+v,%+v", in0, inc0, dec0, inF, incF, decF)
	}
	// 点击增加 → 4；点击减少 → 3。
	tt.ClickAt(ux3Center(inc0))
	tt.Frame()
	if got := v.Get(); got != 4 {
		t.Fatalf("点击「增加数值」后 value=%v，want 4", got)
	}
	tt.ClickAt(ux3Center(dec0))
	tt.Frame()
	if got := v.Get(); got != 3 {
		t.Fatalf("点击「减少数值」后 value=%v，want 3", got)
	}
	if changes != 2 {
		t.Errorf("两次步进后 OnChange=%d，want 2", changes)
	}
}

// TestUIUXNumberInputSteppersKeyboardReachable：Tab 能从输入区进入两枚步进按钮
// （增加 → 减少），Enter 激活按钮即可步进；不再因 hover/focus 门控而无法键盘到达。
func TestUIUXNumberInputSteppersKeyboardReachable(t *testing.T) {
	loc := ant.DefaultLocale()
	v := ui.NewSignal(3.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 10), ant.NumberStep(1), ant.AriaLabel("数量"))
		})
	}, 320, 140)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	in := uxTextAccessNamed(t, tt, "数量")
	tt.ClickAt(ux3Center(in.Bounds))
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := ux3FocusedName(tt); got != loc.NumberIncrease {
		t.Fatalf("输入框 Tab 后焦点 = %q，want %q（步进按钮应可键盘到达）", got, loc.NumberIncrease)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := v.Get(); got != 4 {
		t.Fatalf("聚焦「增加数值」按 Enter 后 value=%v，want 4", got)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := ux3FocusedName(tt); got != loc.NumberDecrease {
		t.Fatalf("再 Tab 后焦点 = %q，want %q", got, loc.NumberDecrease)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := v.Get(); got != 3 {
		t.Fatalf("聚焦「减少数值」按 Enter 后 value=%v，want 3", got)
	}
}

// TestUIUXSearchInputDefaultOutlinedAndEnterButtonPrimary：antd Input.Search 默认
// 是白底描边的方形 icon-only 按钮；SearchEnterButton() 才是主色实底。
func TestUIUXSearchInputDefaultOutlinedAndEnterButtonPrimary(t *testing.T) {
	loc := ant.DefaultLocale()
	q := ui.NewSignal("abc")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ant.SearchInput(q, ant.AriaLabel("搜索内容"))
			ant.SearchInput(q, ant.SearchEnterButton(), ant.AriaLabel("搜索内容2"))
		})
	}, 480, 160)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btns := ux3AllNamed(tt, loc.Search)
	if len(btns) != 2 {
		t.Fatalf("两个 SearchInput 应各有 1 个可访问名 %q 的按钮，got %d", loc.Search, len(btns))
	}
	b0, b1 := btns[0], btns[1]
	for i, b := range btns {
		if !ux3Near(b.Bounds.W, b.Bounds.H) || !ux3Near(b.Bounds.H, 32) {
			t.Errorf("第 %d 个搜索按钮应为 32×32 的方形 icon-only：bounds=%+v", i+1, b.Bounds)
		}
	}
	img := tt.Image()
	// 取按钮顶部中间（避开图标本身）的底色：默认 = colorBgContainer / 白；Enter = colorPrimary。
	p0 := img.RGBAAt(int(b0.Bounds.X+b0.Bounds.W/2), int(b0.Bounds.Y)+3)
	if p0.R < 235 || p0.G < 235 || p0.B < 235 {
		t.Errorf("默认搜索按钮应是白底描边（antd color=default）：采样=%v", p0)
	}
	p1 := img.RGBAAt(int(b1.Bounds.X+b1.Bounds.W/2), int(b1.Bounds.Y)+3)
	if p1.R >= 80 || p1.G <= 80 || p1.G >= 170 || p1.B <= 220 {
		t.Errorf("SearchEnterButton() 按钮应是主色实底（antd enterButton primary solid）：采样=%v", p1)
	}
}

// TestUIUXSearchInputClearSubmits：清除按钮也触发 OnSubmit（antd onSearch source
// = 'clear'），Enter / 按钮仍各提交一次。
func TestUIUXSearchInputClearSubmits(t *testing.T) {
	loc := ant.DefaultLocale()
	q := ui.NewSignal("abc")
	submitted, changed := 0, 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.SearchInput(q, ant.AllowClear(), ant.AriaLabel("关键词"),
				ant.OnSubmit(func() { submitted++ }),
				ant.OnChange(func() { changed++ }))
		})
	}, 480, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	clearInfo := uxTextAccessNamed(t, tt, loc.Clear)
	tt.ClickAt(ux3Center(clearInfo.Bounds))
	tt.Frame()
	tt.Frame()
	if q.Get() != "" {
		t.Errorf("清除后 q=%q，want 空", q.Get())
	}
	if submitted != 1 {
		t.Errorf("点击清除后 OnSubmit=%d，want 1（antd onSearch source='clear'）", submitted)
	}
	if changed == 0 {
		t.Errorf("清除也应照常走 OnChange")
	}
	// Enter 提交
	field := uxTextAccessNamed(t, tt, "关键词")
	tt.ClickAt(ux3Center(field.Bounds))
	tt.Frame()
	tt.Type("go")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 2 || q.Get() != "go" {
		t.Errorf("清除后 Enter 提交：submitted=%d q=%q，want 2 / go", submitted, q.Get())
	}
	// 按钮提交
	btn, ok := tt.AccessByRole(ui.RoleButton, loc.Search)
	if !ok {
		t.Fatal("找不到搜索按钮")
	}
	tt.ClickAt(ux3Center(btn.Bounds))
	tt.Frame()
	if submitted != 3 {
		t.Errorf("点击搜索按钮后 OnSubmit=%d，want 3", submitted)
	}
}

// TestUIUXTextInputShowCount：单行 TextInput 的 InputShowCount 在框内右侧显示
// 「当前 / 上限」（UTF-16 口径），随输入更新；未设上限时只显示当前数。
func TestUIUXTextInputShowCount(t *testing.T) {
	v := ui.NewSignal("😀")
	v2 := ui.NewSignal("abcdefg")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ant.TextInput(v, ant.InputShowCount(), ant.InputMaxLength(10), ant.AriaLabel("单行"))
			ant.TextInput(v2, ant.InputShowCount(), ant.AriaLabel("只计数"))
		})
	}, 480, 140)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	field := uxTextAccessNamed(t, tt, "单行")
	cnt := uxTextAccessNamed(t, tt, "2 / 10")
	if cnt.Bounds.X < field.Bounds.X+field.Bounds.W-1 {
		t.Errorf("showCount 应在输入区右侧（affix suffix）：count=%+v field=%+v", cnt.Bounds, field.Bounds)
	}
	if cnt.Bounds.Y < 20 || cnt.Bounds.Y+cnt.Bounds.H > 20+32+1 {
		t.Errorf("showCount 应在 32px 框内：count=%+v", cnt.Bounds)
	}
	tt.ClickAt(ux3Center(field.Bounds))
	tt.Frame()
	tt.Type("x")
	tt.Frame()
	if !tt.HasText("3 / 10") {
		t.Errorf("输入后计数应更新为 3 / 10")
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "2 / 10"); ok {
		t.Errorf("旧计数 2 / 10 仍在")
	}
	// 无上限：只显示当前数（7），v2 变 8 后跟随。
	if got := ux3AllNamed(tt, "7"); len(got) == 0 {
		t.Errorf("未设 InputMaxLength 时 showCount 应只显示当前数 7")
	}
	v2.Set("abcdefgh")
	tt.Frame()
	if got := ux3AllNamed(tt, "8"); len(got) == 0 {
		t.Errorf("v2 改为 8 个字符后计数应显示 8")
	}
}

// TestUIUXTextAreaAntdRowHeight：TextArea 行高对齐 antd lineHeight 1.5715
// （14×1.5715≈22）→ rows 1/2/3/6 总高 32/54/76/142（旧 1.7×14=24：32/56/80/152）。
func TestUIUXTextAreaAntdRowHeight(t *testing.T) {
	measure := func(rows int, extra ...ant.ControlOption) float32 {
		v := ui.NewSignal("")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(0)).Children(func() {
				opts := append([]ant.ControlOption{ant.TextAreaRows(rows), ant.AriaLabel("ta")}, extra...)
				ant.TextArea(v, opts...)
				ui.Text("sentinel").Label("sentinel")
			})
		}, 360, 420)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		for _, a := range tt.AccessAll() {
			if a.Name == "sentinel" {
				return a.Bounds.Y - 20
			}
		}
		t.Fatalf("rows=%d: 找不到 sentinel", rows)
		return 0
	}
	for _, tc := range []struct {
		rows int
		want float32
	}{{1, 32}, {2, 54}, {3, 76}, {6, 142}} {
		got := measure(tc.rows)
		if d := got - tc.want; d < -0.75 || d > 0.75 {
			t.Errorf("TextArea rows=%d 总高=%.2f，want ≈%.0f（antd lineHeight 1.5715）", tc.rows, got, tc.want)
		}
	}
	// 三档尺寸（rows=2）：large 走 antd fontSizeLG 16 / lineHeightLG 1.5(24) /
	// paddingBlockLG 7 → 2 + 14 + 48 = 64；small 沿用仓库 small 字号 14 → 54。
	if got := measure(2, ant.Size(ant.Large)); got < 63.25 || got > 64.75 {
		t.Errorf("Large TextArea rows=2 总高=%.2f，want ≈64（antd large 24px 行高 + 7px 上下 padding）", got)
	}
	if got := measure(2, ant.Size(ant.Small)); got < 53.25 || got > 54.75 {
		t.Errorf("Small TextArea rows=2 总高=%.2f，want ≈54", got)
	}
}

// TestUIUXInputStatusHoverBorderChanges：Invalid / Warning 输入框悬停仍有语义色
// hover 阶变化（antd colorErrorBorderHover / colorWarningBorderHover），不再停
// 在静态色上没反馈。
func TestUIUXInputStatusHoverBorderChanges(t *testing.T) {
	v := ui.NewSignal("bad")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ant.TextInput(v, ant.Invalid(true), ant.AriaLabel("邮箱"))
			ant.TextInput(v, ant.Warning(), ant.AriaLabel("警告"))
		})
	}, 480, 180)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	email := uxTextAccessNamed(t, tt, "邮箱")
	warn := uxTextAccessNamed(t, tt, "警告")
	ex, ey := int(email.Bounds.X)+60, int(email.Bounds.Y+email.Bounds.H)+6
	wx, wy := int(warn.Bounds.X)+60, int(warn.Bounds.Y+warn.Bounds.H)+6
	img := tt.Image()
	errBefore := img.RGBAAt(ex, ey)
	warnBefore := img.RGBAAt(wx, wy)

	tt.MoveTo(ux3Center(email.Bounds))
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	errAfter := tt.Image().RGBAAt(ex, ey)
	if errAfter == errBefore {
		t.Errorf("Invalid 输入框 hover 后描边未变（仍停在静态色）：%v", errBefore)
	}
	if errAfter.G <= errBefore.G+10 {
		t.Errorf("Invalid hover 应走向 colorErrorBorderHover（更亮）：before=%v after=%v", errBefore, errAfter)
	}

	tt.MoveTo(ux3Center(warn.Bounds))
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	warnAfter := tt.Image().RGBAAt(wx, wy)
	if warnAfter == warnBefore {
		t.Errorf("Warning 输入框 hover 后描边未变：%v", warnBefore)
	}
	if warnAfter.G <= warnBefore.G+10 {
		t.Errorf("Warning hover 应走向 colorWarningBorderHover（更亮）：before=%v after=%v", warnBefore, warnAfter)
	}
}

// TestUIUXClearIconHoverTone：allowClear 清除圆叉 hover 取 colorIcon 45%
// （antd colorTextQuaternary → colorIcon），不再一悬停就跳到正文色（88%）。
func TestUIUXClearIconHoverTone(t *testing.T) {
	loc := ant.DefaultLocale()
	v := ui.NewSignal("abc")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.TextInput(v, ant.AllowClear(), ant.AriaLabel("名称"))
		})
	}, 480, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	clearInfo := uxTextAccessNamed(t, tt, loc.Clear)
	px, py := int(clearInfo.Bounds.X)+8, int(clearInfo.Bounds.Y)+3
	before := tt.Image().RGBAAt(px, py)
	if before.R != before.G || before.G != before.B {
		t.Fatalf("25%% 文本色圆底应是无彩色：%v", before)
	}
	if before.R < 170 || before.R > 215 {
		t.Errorf("清除圆底默认应为 25%% 文本色（≈191）：%v", before)
	}
	tt.MoveTo(ux3Center(clearInfo.Bounds))
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	after := tt.Image().RGBAAt(px, py)
	if after.R != after.G || after.G != after.B {
		t.Fatalf("hover 圆底应是无彩色：%v", after)
	}
	if after.R >= before.R {
		t.Errorf("清除圆底 hover 应变深：before=%v after=%v", before, after)
	}
	if after.R < 110 {
		t.Errorf("清除圆底 hover 过深（旧实现跳到 Text 88%% ≈31）：%v", after)
	}
}

// TestUIUXPasswordToggleRevealsValue：密码框眼睛按钮切换明文/密文；匹配 antd
// 的二态语义（显示密码 ↔ 隐藏密码），明文值进入可访问 Value。
func TestUIUXPasswordToggleRevealsValue(t *testing.T) {
	loc := ant.DefaultLocale()
	v := ui.NewSignal("secret")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.PasswordInput(v, ant.AriaLabel("密码"))
		})
	}, 480, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	before := uxTextAccessNamed(t, tt, "密码")
	if before.Value == "secret" {
		t.Errorf("掩码态不应把明文放进可访问 Value：%q", before.Value)
	}
	show, ok := tt.AccessByRole(ui.RoleButton, loc.PasswordShow)
	if !ok {
		t.Fatal("找不到「显示密码」眼睛按钮")
	}
	tt.ClickAt(ux3Center(show.Bounds))
	tt.Frame()
	after := uxTextAccessNamed(t, tt, "密码")
	if after.Value != "secret" {
		t.Errorf("切到明文后 Value=%q，want secret", after.Value)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, loc.PasswordHide); !ok {
		t.Errorf("明文态眼睛按钮应读作 %q", loc.PasswordHide)
	}
	hide, _ := tt.AccessByRole(ui.RoleButton, loc.PasswordHide)
	tt.ClickAt(ux3Center(hide.Bounds))
	tt.Frame()
	if back := uxTextAccessNamed(t, tt, "密码"); back.Value == "secret" {
		t.Errorf("再点隐藏后 Value 不应再是明文：%q", back.Value)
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

// TestUIUXTextInputFrameAllDensities：标准三档与紧凑三档（Spacing=3）的
// 外框上下描边都必须完整。紧凑 Small 外框仅18px，旧的 Fill 内层按自然行高
// 溢出，不透明底色盖住上下边，只留下左右括号。
func TestUIUXTextInputFrameAllDensities(t *testing.T) {
	cases := []struct {
		name string
		tok  *ant.AntToken
		opts []ant.ControlOption
		h    float32
	}{
		{"standard-small", ant.Light(), []ant.ControlOption{ant.Size(ant.Small)}, 24},
		{"standard-middle", ant.Light(), nil, 32},
		{"standard-large", ant.Light(), []ant.ControlOption{ant.Size(ant.Large)}, 40},
		{"compact-small", ant.Light(ant.WithDensity(ant.Compact)), []ant.ControlOption{ant.Size(ant.Small)}, 18},
		{"compact-middle", ant.Light(ant.WithDensity(ant.Compact)), nil, 24},
		{"compact-large", ant.Light(ant.WithDensity(ant.Compact)), []ant.ControlOption{ant.Size(ant.Large)}, 30},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal("abc")
			tt := ui.NewTester(func() {
				ant.Apply(tc.tok)
				ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
					opts := append([]ant.ControlOption{ant.AriaLabel("输入框")}, tc.opts...)
					ant.TextInput(v, opts...)
				})
			}, 360, 110)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			img := tt.Image()
			const x0, y0, w = 20, 20, 320
			for _, x := range []int{x0 + 40, x0 + w/2, x0 + w - 40} {
				if !ux3AnyDark(img, x, int(y0)-2, x, int(y0)+2) {
					t.Errorf("%s 外框上描边缺失，x=%d", tc.name, x)
				}
				if !ux3AnyDark(img, x, int(y0+tc.h)-2, x, int(y0+tc.h)+2) {
					t.Errorf("%s 外框下描边缺失，x=%d", tc.name, x)
				}
			}
			tt.Close()
		})
	}
}
