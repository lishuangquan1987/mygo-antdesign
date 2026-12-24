package ant_test

import (
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (fx prefix: no collision with other audit test files) ----------

func fxField(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Name == name {
			return a
		}
	}
	t.Fatalf("未找到可访问名 %q 的文本框", name)
	return ui.AccessInfo{}
}

func fxTextCount(tt *ui.Tester, want string) int {
	n := 0
	for _, tx := range tt.Texts() {
		if tx == want {
			n++
		}
	}
	return n
}

func fxBlueBlock(t *testing.T, im image.Image, r ui.Rect) (int, int) {
	t.Helper()
	x0, y0, x1, y1 := -1, -1, -1, -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			rr, gg, bb, _ := im.At(x, y).RGBA()
			r8, g8, b8 := rr>>8, gg>>8, bb>>8
			if b8 > 200 && r8 < 100 && g8 < 180 && int(b8) > int(g8)+60 {
				if x0 < 0 || x < x0 {
					x0 = x
				}
				if x > x1 {
					x1 = x
				}
				if y0 < 0 || y < y0 {
					y0 = y
				}
				if y > y1 {
					y1 = y
				}
			}
		}
	}
	if x0 < 0 {
		t.Fatalf("未在 %v 内找到蓝色色块", r)
	}
	return x1 - x0 + 1, y1 - y0 + 1
}

func fxNavButton(t *testing.T, tt *ui.Tester, next bool) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleButton {
			continue
		}
		n := strings.ToLower(a.Name)
		if next {
			if strings.Contains(n, "next") && strings.Contains(n, "month") || strings.Contains(a.Name, "下月") || strings.Contains(a.Name, "下个月") {
				return a
			}
		} else {
			if strings.Contains(n, "previous") && strings.Contains(n, "month") || strings.Contains(a.Name, "上月") || strings.Contains(a.Name, "上个月") {
				return a
			}
		}
	}
	t.Fatalf("未找到 RangeCalendar 的 next=%v 翻月按钮", next)
	return ui.AccessInfo{}
}

// ---------- F01: Autocomplete 键入触发 OnChange；Combobox 仍只在落定时触发 ----------

func TestUXFormsAutocompleteTypingOnChange(t *testing.T) {
	// Autocomplete: 每字符值变化一次；候选落定造成值变化时补一次；值未变不重复。
	{
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Autocomplete(q, []string{"北京", "上海", "广州"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 360, 240)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北")
		tt.Frame()
		if q.Peek() != "北" || fired != 1 {
			t.Fatalf("Autocomplete 键入「北」：q=%q fired=%d, want 北 / 1", q.Peek(), fired)
		}
		tt.Type("京")
		tt.Frame()
		if q.Peek() != "北京" || fired != 2 {
			t.Fatalf("Autocomplete 再键入「京」：q=%q fired=%d, want 北京 / 2", q.Peek(), fired)
		}
		// 值已是完整候选原文：Enter 不再改变值，不应额外触发。
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if q.Peek() != "北京" || fired != 2 {
			t.Fatalf("Autocomplete 完整文本 + Enter：q=%q fired=%d, want 北京 / 2（不重复）", q.Peek(), fired)
		}
		tt.Close()
	}
	// 键入前缀后选择候选（值从 北 → 北京）：总共 2 次（键入一次 + 落定一次）。
	{
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Autocomplete(q, []string{"北京", "上海", "广州"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 360, 240)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("北")
		tt.Frame()
		if fired != 1 {
			t.Fatalf("Autocomplete 键入前缀：fired=%d, want 1", fired)
		}
		if err := tt.Click("北京"); err != nil {
			t.Fatalf("点击候选失败：%v", err)
		}
		tt.Frame()
		if q.Peek() != "北京" || fired != 2 {
			t.Fatalf("Autocomplete 键入前缀后点选候选：q=%q fired=%d, want 北京 / 2", q.Peek(), fired)
		}
		tt.Close()
	}
	// Combobox: 自由键入不触发；只有候选落定（点选）一次。
	{
		q := ui.NewSignal("")
		fired := 0
		view := func() {
			ant.Apply(ant.Light())
			ant.Combobox(q, []string{"重启服务", "重启网关"}, ant.OnChange(func() { fired++ }))
		}
		tt := ui.NewTester(view, 360, 240)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 100, Y: 16})
		tt.Frame()
		tt.Type("重启网关")
		tt.Frame()
		if fired != 0 {
			t.Fatalf("Combobox 自由键入不应触发 OnChange，fired=%d", fired)
		}
		if err := tt.Click("重启网关"); err != nil {
			t.Fatalf("点击候选失败：%v", err)
		}
		tt.Frame()
		if q.Peek() != "重启网关" || fired != 1 {
			t.Fatalf("Combobox 点选候选：q=%q fired=%d, want 重启网关 / 1", q.Peek(), fired)
		}
		tt.Close()
	}
}

// ---------- F03: Inline Form 的 DateInput 不再溢出 160px 控件列 ----------

func TestUXFormsInlineDateFitsColumn(t *testing.T) {
	d := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	kw := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(880)).Children(func() {
			ant.Form(func() {
				ant.FormItem("关键字", func() { ant.TextInput(kw, ant.Placeholder("用户名 / 手机号")) })
				ant.FormItem("状态", func() { ant.Select(ui.NewSignal("全部"), []string{"全部", "启用", "停用"}) })
				ant.FormItem("日期", func() { ant.DateInput(d, ant.AriaLabel("日期输入")) })
				ant.Button("查询", ant.Primary())
			}, ant.FormLayout(ant.FormLayoutInline))
		})
	}
	tt := ui.NewTester(view, 940, 220)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	date, ok := tt.Find("日期输入")
	if !ok {
		t.Fatal("inline Form 中未找到 DateInput")
	}
	btn, ok := tt.Find("查询")
	if !ok {
		t.Fatal("inline Form 中未找到「查询」按钮")
	}
	if date.W <= 0 || date.W > 161 {
		t.Errorf("inline Form 的 DateInput 宽度 = %.1f，应受 160px 控件列约束（不得溢出）", date.W)
	}
	dateRight := date.X + date.W
	if dateRight > btn.X {
		t.Errorf("DateInput 右缘 %.1f 盖到「查询」按钮左缘 %.1f（应 <=）", dateRight, btn.X)
	}
	tt.Close()

	// 非 inline（纵向）表单中的 DateInput 仍保持 224px 自然宽度。
	view2 := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Form(func() {
				ant.FormItem("日期", func() { ant.DateInput(d, ant.AriaLabel("日期输入")) })
			})
		})
	}
	tt2 := ui.NewTester(view2, 620, 180)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if r, ok := tt2.Find("日期输入"); !ok {
		t.Fatal("纵向 Form 中未找到 DateInput")
	} else if r.W < 220 || r.W > 228 {
		t.Errorf("纵向 Form 的 DateInput 宽度 = %.1f，应仍为 224px 自然宽", r.W)
	}
	tt2.Close()
}

// ---------- F04 + F05: 初始无错 / touched 后校验 / label→可访问名 / 错误 alert ----------

func TestUXFormsValidationTimingAndAccessibility(t *testing.T) {
	name := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
			ant.Form(func() {
				ant.FormItem("用户名", func() {
					ant.TextInput(name, ant.Placeholder("请输入用户名"))
				}, ant.FormItemRequired(), ant.FormItemValue(name.Get), ant.FormItemHelp("4-16 个字符"))
			})
		})
	}
	tt := ui.NewTester(view, 620, 240)
	tt.UseScreenReader()
	tt.Frame()

	// F04：未触碰不报必填，无 alert。
	if tt.HasText("此项为必填项") {
		t.Fatal("未触碰的空字段不应显示必填错误")
	}
	fa := fxField(t, tt, "用户名")
	if fa.Invalid {
		t.Fatal("未触碰的空字段不应带 invalid")
	}
	// F05：label 成为输入的可访问名（不是 placeholder），帮助文案来自 DescribedBy。
	if fa.Placeholder != "请输入用户名" {
		t.Errorf("placeholder = %q, want 请输入用户名", fa.Placeholder)
	}
	if !strings.Contains(fa.Description, "4-16 个字符") {
		t.Errorf("help 未关联为可访问描述：Description=%q", fa.Description)
	}
	// 点击标签聚焦输入（label click -> focus control）。
	if err := tt.Click("用户名"); err != nil {
		t.Fatalf("点击标签失败：%v", err)
	}
	tt.Frame()
	if fa := fxField(t, tt, "用户名"); !fa.Focused {
		t.Fatal("点击 FormItem 标签后输入框未获得焦点")
	}

	// F04：首次值变化触发 touched；合法值不报错；清空后才报必填并进入 invalid。
	name.Set("x")
	tt.Frame()
	if tt.HasText("此项为必填项") {
		t.Fatal("合法值不应显示必填错误")
	}
	name.Set("")
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("此项为必填项") {
		t.Fatal("首次值变化后清空应显示必填错误")
	}
	fa = fxField(t, tt, "用户名")
	if !fa.Invalid {
		t.Fatal("校验失败后控件应带 invalid")
	}
	if !strings.Contains(fa.Description, "此项为必填项") {
		t.Errorf("错误文案未关联为可访问描述：Description=%q", fa.Description)
	}
	// 错误为 live region（RoleAlert）：启用读屏时进入 Alerts。
	if alerts := tt.Alerts(); len(alerts) == 0 || !strings.Contains(strings.Join(alerts, "|"), "此项为必填项") {
		t.Errorf("错误文案未作为 RoleAlert 播报：Alerts=%v", alerts)
	}
	// 不重复：同一错误文案只渲染一次。
	if n := fxTextCount(tt, "此项为必填项"); n != 1 {
		t.Errorf("错误文案渲染 %d 次，want 1（避免重复读屏/重复消息）", n)
	}
	// 错误显示时 help 收起（错误替代帮助）。
	if tt.HasText("4-16 个字符") {
		t.Error("错误显示时帮助文案应让位")
	}

	// 修正后错误消失、invalid 清除、help 回来。
	name.Set("abc")
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tt.HasText("此项为必填项") {
		t.Fatal("修正后错误文案应消失")
	}
	if fa := fxField(t, tt, "用户名"); fa.Invalid {
		t.Fatal("修正后 invalid 应清除")
	}
	if !tt.HasText("4-16 个字符") {
		t.Error("校验通过后帮助文案应回来")
	}
	tt.Close()

	// 静态 FormItemErrorText（validateStatus="error"）仍立即显示，不受 touched 门控。
	viewStatic := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
			ant.Form(func() {
				ant.FormItem("邮箱", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("name@example.com"))
				}, ant.FormItemRequired(), ant.FormItemErrorText("邮箱格式不正确"))
			})
		})
	}
	st := ui.NewTester(viewStatic, 620, 200)
	st.Frame()
	if !st.HasText("邮箱格式不正确") {
		t.Fatal("静态 FormItemErrorText 应仍立即显示（显式 validateStatus=error）")
	}
	st.Close()
}

// 显式 AriaLabel 优先于 FormItem 的 label（antd aria-label 也覆盖 <label for>），
// 同时 DescribedBy / ErrorMessage 仍要关联。
func TestUXFormsFormItemAriaLabelWins(t *testing.T) {
	v := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
			ant.Form(func() {
				ant.FormItem("标题", func() {
					ant.TextInput(v, ant.AriaLabel("自定义字段"), ant.Placeholder("请输入"))
				}, ant.FormItemRequired(), ant.FormItemValue(v.Get), ant.FormItemHelp("帮助文字"))
			})
		})
	}
	tt := ui.NewTester(view, 620, 240)
	tt.UseScreenReader()
	tt.Frame()
	fa := fxField(t, tt, "自定义字段")
	if fa.Placeholder != "请输入" {
		t.Errorf("显式 AriaLabel 被 FormItem label 覆盖：placeholder=%q", fa.Placeholder)
	}
	if !strings.Contains(fa.Description, "帮助文字") {
		t.Errorf("显式 AriaLabel 时帮助文案仍应 DescribedBy 关联：Description=%q", fa.Description)
	}
	// 触碰后清空 → 仍应 ErrorMessage 关联 + RoleAlert 播报。
	v.Set("x")
	tt.Frame()
	v.Set("")
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	fa = fxField(t, tt, "自定义字段")
	if !fa.Invalid {
		t.Fatal("显式 AriaLabel 时 invalid 仍应随校验失败传递")
	}
	if !strings.Contains(fa.Description, "此项为必填项") {
		t.Errorf("显式 AriaLabel 时错误文案应仍 ErrorMessage 关联：Description=%q", fa.Description)
	}
	if alerts := tt.Alerts(); len(alerts) == 0 || !strings.Contains(strings.Join(alerts, "|"), "此项为必填项") {
		t.Errorf("显式 AriaLabel 时错误仍应以 RoleAlert 播报：Alerts=%v", alerts)
	}
	tt.Close()
}

// ---------- F12: ColorPicker 三档色块尺寸 / 圆角 + 打开态光环 ----------

func TestUXFormsColorPickerSizesAndActiveRing(t *testing.T) {
	col := ui.NewSignal(s.Hex("#1677ff"))
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(40), s.Gap(24)).Children(func() {
			ant.ColorPicker(col, ant.AriaLabel("主色"))
			ant.ColorPicker(col, ant.Size(ant.Small), ant.AriaLabel("小号"))
			ant.ColorPicker(col, ant.Size(ant.Large), ant.AriaLabel("大号"))
		})
	}
	tt := ui.NewTester(view, 520, 320)
	tt.Frame()
	im := tt.Image()
	for _, tc := range []struct {
		name string
		side float32
	}{
		{"主色", 32},
		{"小号", 24},
		{"大号", 40},
	} {
		r, ok := tt.Find(tc.name)
		if !ok {
			t.Fatalf("未找到 ColorPicker(%s)", tc.name)
		}
		if r.W != tc.side || r.H != tc.side {
			t.Errorf("ColorPicker(%s) 触发器尺寸 = %.0f×%.0f, want %.0f×%.0f", tc.name, r.W, r.H, tc.side, tc.side)
		}
		w, h := fxBlueBlock(t, im, r)
		// antd genSizeStyle: small=16 / medium=24 / large=32（大号此前仍是 24）。
		wantInner := map[string]int{"主色": 24, "小号": 16, "大号": 32}[tc.name]
		if w != wantInner || h != wantInner {
			t.Errorf("ColorPicker(%s) 内色块 = %d×%d, want %d×%d", tc.name, w, h, wantInner, wantInner)
		}
	}
	tt.Close()

	// 打开态：触发器外围出现 2px controlOutline 光环（亮色 ≈ #e7f0ff）。
	view2 := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(40)).Children(func() {
			ant.ColorPicker(col, ant.AriaLabel("主色"))
		})
	}
	tt2 := ui.NewTester(view2, 520, 320)
	tt2.Frame()
	r, ok := tt2.Find("主色")
	if !ok {
		t.Fatal("未找到主色 ColorPicker")
	}
	px := func(x, y int) (uint32, uint32, uint32) {
		rr, gg, bb, _ := tt2.Image().At(x, y).RGBA()
		return rr >> 8, gg >> 8, bb >> 8
	}
	cx, cy := int(r.X+r.W/2), int(r.Y+r.H/2)
	r0, g0, b0 := px(cx-int(r.W/2)-2, cy)
	if r0 < 245 || g0 < 245 || b0 < 245 {
		t.Fatalf("打开前触发器外应为空白，got (%d,%d,%d)", r0, g0, b0)
	}
	tt2.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt2.Frame()
	tt2.Advance(300 * time.Millisecond)
	tt2.Frame()
	r1, g1, b1 := px(cx-int(r.W/2)-2, cy)
	if r1 >= 245 && g1 >= 245 && b1 >= 245 {
		t.Fatalf("打开后面板触发按钮外围未出现 controlOutline 光环：got (%d,%d,%d)", r1, g1, b1)
	}
	if int(b1) <= int(r1)+8 || int(b1) <= int(g1)+4 {
		t.Fatalf("打开态光环应为主色 10%% 系的冷色（≈#e7f0ff），got (%d,%d,%d)", r1, g1, b1)
	}
	tt2.Close()
}

// ---------- F14: RangeCalendar 收拢到内容宽度，下月箭头贴近月份 ----------

func TestUXFormsRangeCalendarContentWidth(t *testing.T) {
	rng := ui.NewSignal(ui.DateRange{
		Start: time.Date(2026, 12, 3, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local),
	})
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(20)).Children(func() {
			ant.RangeCalendar(rng, ant.RangeCalendarMonths(2))
		})
	}
	tt := ui.NewTester(view, 1000, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	prev := fxNavButton(t, tt, false)
	next := fxNavButton(t, tt, true)
	// 两个月份网格 + 间距合计约 468px；修正前 Next 会落在 ~960px 的卡片右缘。
	if next.Bounds.X > 520 {
		t.Errorf("RangeCalendar 的下月箭头 X=%.1f 仍被撑到远右（应贴近两个月网格，约 < 500）", next.Bounds.X)
	}
	if gap := next.Bounds.X - (prev.Bounds.X + prev.Bounds.W); gap > 480 {
		t.Errorf("翻月箭头间距 = %.1f，应随内容宽度（≈432），不再横跨整个 Fill 容器", gap)
	}
	tt.Close()
}

// ---------- F17: 水平 Form 标签冒号（antd colon 默认 true，仅 horizontal） ----------

func TestUXFormsHorizontalFormColon(t *testing.T) {
	name := ui.NewSignal("")
	mk := func(layout ant.FormLayoutKind) *ui.Tester {
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(500)).Children(func() {
				ant.Form(func() {
					ant.FormItem("用户名", func() { ant.TextInput(name) })
				}, ant.FormLayout(layout))
			})
		}
		tt := ui.NewTester(view, 560, 160)
		tt.Frame()
		return tt
	}
	th := mk(ant.FormLayoutHorizontal)
	if !th.HasText(":") {
		t.Error("水平 Form 标签后应有冒号（antd Form.colon 默认 true）")
	}
	th.Close()
	tv := mk(ant.FormLayoutVertical)
	if tv.HasText(":") {
		t.Error("纵向 Form 不应显示标签冒号（antd colon 只对 horizontal 生效）")
	}
	tv.Close()
}

// Round 2 F-05b：FormItem 的 LabelledBy 不能夺走自带可见文案控件（Checkbox /
// SwitchWithLabel 等）的可访问名；读屏名必须与屏幕上勾选项文字一致，FormItem
// 标签改为外层 group 名称（同 MyGo ui.Field 对 namesItself 的语义）。
func TestUXFormsSelfNamedControlKeepsOwnLabel(t *testing.T) {
	agree := ui.NewSignal(false)
	notify := ui.NewSignal(true)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(560)).Children(func() {
			ant.Form(func() {
				ant.FormItem("同意协议", func() {
					ant.Checkbox(agree, "我已阅读并同意")
				})
				ant.FormItem("通知方式", func() {
					ant.SwitchWithLabel(notify, "接收邮件通知")
				})
			})
		})
	}
	tt := ui.NewTester(view, 620, 240)
	tt.UseScreenReader()
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "我已阅读并同意"); !ok {
		t.Error("FormItem 内的 Checkbox 丢失了自己的可见文案（可访问名被 FormItem 标签覆盖）")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议"); ok {
		t.Error("FormItem 标签不应成为 Checkbox 的可访问名")
	}
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "接收邮件通知"); !ok {
		t.Error("FormItem 内的 SwitchWithLabel 丢失了自己的可访问名")
	}
	// FormItem 标签仍以命名 group 暴露，读屏能分辨字段分组。
	if _, ok := tt.AccessByRole(ui.RoleGroup, "同意协议"); !ok {
		t.Error("自带文案控件的 FormItem 缺少以标签命名的 group")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "通知方式"); !ok {
		t.Error("SwitchWithLabel 的 FormItem 缺少以标签命名的 group")
	}
}
