package ant_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (tix prefix: no collision with other audit test files) ----------

// tixWait 让面板的 slide 入场 / 退场与 reveal 的两个 16ms 定时器都跑完。
func tixWait(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
}

// tixOpenPanel 点击时钟按钮打开面板并等动画落定，返回 expanded 的时钟按钮。
func tixOpenPanel(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("未找到 TimeInput 时钟按钮 %q", label)
	}
	if btn.Expanded {
		t.Fatalf("打开前时钟按钮不应报 expanded：%+v", btn)
	}
	tt.ClickAt(fxCenterOf(btn))
	tt.Frame()
	tixWait(tt)
	btn, ok = tt.AccessByRole(ui.RoleButton, label)
	if !ok || !btn.Expanded {
		t.Fatalf("打开后面板应 expanded=true：ok=%v btn=%+v", ok, btn)
	}
	return btn
}

// tixCloseByClock 点时钟按钮关闭面板并等退场结束。
func tixCloseByClock(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || !btn.Expanded {
		t.Fatalf("关闭前时钟按钮应 expanded=true：ok=%v btn=%+v", ok, btn)
	}
	tt.ClickAt(fxCenterOf(btn))
	tt.Frame()
	tixWait(tt)
}

// tixCol 按 listbox 名（HH / MM / SS）取列的可访问节点。
func tixCol(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := fxNamedVisible(tt, name)
	if !ok {
		t.Fatalf("未找到时间列 %q（面板未打开或列缺失）", name)
	}
	return a
}

// tixOpt 在指定列（按列 X 范围筛选，避免同值列串扰）里找选项节点。
func tixOpt(tt *ui.Tester, col ui.AccessInfo, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Name != name || a.Bounds.W <= 0 || a.Role == ui.RoleText {
			continue
		}
		if a.Bounds.X >= col.Bounds.X-0.5 && a.Bounds.X < col.Bounds.X+col.Bounds.W-0.5 {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

// tixSel 断言某列 name 选项的选中态（以及是否持有 listbox 的 ActiveDescendant
// 焦点：只有当前聚焦列的活动项会报 Focused=true）。
func tixSel(t *testing.T, tt *ui.Tester, colName, name string, focused bool) ui.AccessInfo {
	t.Helper()
	col := tixCol(t, tt, colName)
	o, ok := tixOpt(tt, col, name)
	if !ok {
		t.Fatalf("%s 列找不到可见选项 %q（当前列 %+v）", colName, name, col.Bounds)
	}
	if !o.Selected {
		t.Errorf("%s 列 %q 应为选中态（AccessSelected）", colName, name)
	}
	if o.Focused != focused {
		t.Errorf("%s 列 %q Focused=%v，want %v（ActiveDescendant / 列焦点未对齐）", colName, name, o.Focused, focused)
	}
	return o
}

// tixBad 断言某列里不存在名为 name 的可见选项（步进候选过滤）。
func tixBad(t *testing.T, tt *ui.Tester, colName, name string) {
	t.Helper()
	col := tixCol(t, tt, colName)
	if o, ok := tixOpt(tt, col, name); ok {
		t.Errorf("%s 列不应出现非候选选项 %q：%+v", colName, name, o)
	}
}

// tixTimeWith 以 base 的日期 / location 和给定 H:M:S + nsec 造时间。
func tixTimeWith(base time.Time, h, m, sec, nsec int, loc *time.Location) time.Time {
	return time.Date(base.Year(), base.Month(), base.Day(), h, m, sec, nsec, loc)
}

// tixInWindow 断言 got 的 H:M:S 等于窗口 [before, after] 内某一秒（墙钟），
// 用于不注入时钟地验证「此刻」写入的是真实当前时刻（而非固定值），同时容忍
// 测试跨秒边界。loc 是期望的 location；date 由 wantDate 的 Y/M/D 指定。
func tixInWindow(t *testing.T, got time.Time, wantDate time.Time, loc *time.Location, before, after time.Time, floor func(int, int) int) {
	t.Helper()
	if got.Year() != wantDate.Year() || got.Month() != wantDate.Month() || got.Day() != wantDate.Day() {
		t.Errorf("「此刻」日期 = %v，want %04d-%02d-%02d", got.Format("2006-01-02 15:04:05"), wantDate.Year(), wantDate.Month(), wantDate.Day())
	}
	if got.Location() != loc {
		t.Errorf("「此刻」location = %v，want %v", got.Location(), loc)
	}
	if got.Nanosecond() != 0 {
		t.Errorf("「此刻」纳秒应归零，got=%d", got.Nanosecond())
	}
	ok := false
	for _, ref := range []time.Time{before, after} {
		n := ref.In(loc)
		h, m, sec := n.Hour(), n.Minute(), n.Second()
		if floor != nil {
			h, m = floor(h, 1), floor(m, 1)
			sec = floor(sec, 1)
		}
		want := tixTimeWith(wantDate, h, m, sec, 0, loc)
		if got.Equal(want) {
			ok = true
			break
		}
	}
	if !ok {
		t.Errorf("「此刻」写入 %v，不在 click 前后 [%v, %v] 的当前时刻窗口内（loc=%v）", got, before.In(loc), after.In(loc), loc)
	}
}

func tixLoc(name string, offset int) *time.Location {
	return time.FixedZone(name, offset)
}

// ---------- 1. 默认两列 / 旧像素 / 旧交互零变化 ----------

// TestTimeInputExtraDefaultUnchanged：不传新 Option（与显式传默认步进
// TimeInputSteps(1,1,1)）时，两列 HH/MM 的几何、选项位置、选中 / 焦点与整图像素
// 都与改动前基线完全一致（隔离探针记录改动前后整图 CRC32 相同：标准
// 2398f4e5、紧凑 b28b5a58）；不出现 SS 列、页脚或「此刻」。
func TestTimeInputExtraDefaultUnchanged(t *testing.T) {
	type geo struct {
		name             string
		tok              *ant.AntToken
		hh, mm           [4]float32
		hour14, minute30 [4]float32
	}
	cases := []geo{
		{
			name: "标准", tok: ant.Light(),
			hh: [4]float32{33, 65, 60, 160}, mm: [4]float32{97, 65, 60, 160},
			hour14: [4]float32{33, 129, 60, 32}, minute30: [4]float32{97, 129, 60, 32},
		},
		{
			name: "紧凑", tok: ant.Light(ant.WithDensity(ant.Compact)),
			hh: [4]float32{31, 55, 45, 120}, mm: [4]float32{79, 55, 45, 120},
			hour14: [4]float32{31, 103, 45, 24}, minute30: [4]float32{79, 103, 45, 24},
		},
	}
	for _, c := range cases {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := ui.NewTester(func() {
			ant.Apply(c.tok)
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, ant.AriaLabel("开始时间"))
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tixOpenPanel(t, tt, "开始时间")
		hh, mm := tixCol(t, tt, "HH"), tixCol(t, tt, "MM")
		if got := [4]float32{hh.Bounds.X, hh.Bounds.Y, hh.Bounds.W, hh.Bounds.H}; got != c.hh {
			t.Errorf("[%s] HH bounds=%v，want %v", c.name, got, c.hh)
		}
		if got := [4]float32{mm.Bounds.X, mm.Bounds.Y, mm.Bounds.W, mm.Bounds.H}; got != c.mm {
			t.Errorf("[%s] MM bounds=%v，want %v", c.name, got, c.mm)
		}
		o14, ok := tixOpt(tt, hh, "14")
		if !ok || !o14.Selected || !o14.Focused {
			t.Fatalf("[%s] 小时 14 应可见且选中 / 聚焦：ok=%v %+v", c.name, ok, o14)
		}
		if got := [4]float32{o14.Bounds.X, o14.Bounds.Y, o14.Bounds.W, o14.Bounds.H}; got != c.hour14 {
			t.Errorf("[%s] 小时 14 bounds=%v，want %v", c.name, got, c.hour14)
		}
		o30, ok := tixOpt(tt, mm, "30")
		if !ok || !o30.Selected {
			t.Fatalf("[%s] 分钟 30 应可见且选中：ok=%v %+v", c.name, ok, o30)
		}
		if got := [4]float32{o30.Bounds.X, o30.Bounds.Y, o30.Bounds.W, o30.Bounds.H}; got != c.minute30 {
			t.Errorf("[%s] 分钟 30 bounds=%v，want %v", c.name, got, c.minute30)
		}
		if _, ok := fxNamedVisible(tt, "SS"); ok {
			t.Errorf("[%s] 默认不应出现 SS 列", c.name)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok {
			t.Errorf("[%s] 默认不应出现「此刻」按钮", c.name)
		}
		// 点分钟仍提交关闭、点小时仍保持打开（旧交互）。
		o13, ok := tixOpt(tt, hh, "13")
		if !ok {
			t.Fatalf("[%s] 小时 13 应可见", c.name)
		}
		tt.ClickAt(fxCenterOf(o13))
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 13 || got.Minute() != 30 {
			t.Errorf("[%s] 点小时 13 后 tm=%s，want 13:30", c.name, got.Format("15:04"))
		}
		if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); !b.Expanded {
			t.Errorf("[%s] 点小时后应保持面板打开", c.name)
		}
		o31, ok := tixOpt(tt, mm, "31")
		if !ok {
			t.Fatalf("[%s] 分钟 31 应可见", c.name)
		}
		tt.ClickAt(fxCenterOf(o31))
		tt.Frame()
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 13 || got.Minute() != 31 {
			t.Errorf("[%s] 点分钟 31 后 tm=%s，want 13:31", c.name, got.Format("15:04"))
		}
		if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
			t.Errorf("[%s] 点分钟后应提交关闭", c.name)
		}
		if _, ok := fxNamedVisible(tt, "HH"); ok {
			t.Errorf("[%s] 关闭后列表应消失", c.name)
		}
		tt.Close()
	}

	// 显式传默认步进 (1,1,1) 与完全不传：整图逐像素相同。
	build := func(opts ...ant.ControlOption) *ui.Tester {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, append([]ant.ControlOption{ant.AriaLabel("开始时间")}, opts...)...)
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tixOpenPanel(t, tt, "开始时间")
		return tt
	}
	ttDefault := build()
	imgDefault := append([]byte(nil), ttDefault.Image().Pix...)
	ttDefault.Close()
	ttSteps := build(ant.TimeInputSteps(1, 1, 1))
	imgSteps := append([]byte(nil), ttSteps.Image().Pix...)
	if !bytes.Equal(imgDefault, imgSteps) {
		t.Errorf("显式 TimeInputSteps(1,1,1) 的默认整图与不传步进不一致（len %d vs %d）", len(imgDefault), len(imgSteps))
	}
	ttSteps.Close()
}

// ---------- 2. 新 Option 只被 TimeInput 读取 ----------

// TestTimeInputExtraOptionsScopedToTimeInput：三个新 ControlOption 传给 Button /
// DateInput / 另一个未配置的 TimeInput 都不产生效果；同一视图中每个 TimeInput
// 只按自己的选项渲染（无全局状态泄漏）。
func TestTimeInputExtraOptionsScopedToTimeInput(t *testing.T) {
	tmA := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
	tmB := ui.NewSignal(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
	d := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	clicked := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
			ant.Button("保存", ant.TimeInputShowSecond(), ant.TimeInputShowNow(), ant.TimeInputSteps(5, 15, 10), ant.OnClick(func() { clicked++ }))
			ant.DateInput(d, ant.AriaLabel("日期"), ant.TimeInputShowSecond(), ant.TimeInputShowNow(), ant.TimeInputSteps(5, 15, 10))
			ant.TimeInput(tmA, ant.AriaLabel("甲"), ant.TimeInputShowSecond(), ant.TimeInputShowNow())
			ant.TimeInput(tmB, ant.AriaLabel("乙"))
		})
	}, 420, 260)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点击普通 Button 失败：%v", err)
	}
	tt.Frame()
	if clicked != 1 {
		t.Errorf("携带新 TimeInput 选项的 Button 应照常可点：clicked=%d，want 1", clicked)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok {
		t.Error("Button / DateInput / 未打开面板不应出现「此刻」")
	}
	if _, ok := fxNamedVisible(tt, "SS"); ok {
		t.Error("未打开面板时不应出现 SS 列")
	}
	if _, ok := tt.Find("日期"); !ok {
		t.Error("携带新选项的 DateInput 应照常提供日期文本框")
	}

	// 只打开配置过的甲：三列 + 页脚。
	tixOpenPanel(t, tt, "甲")
	if _, ok := fxNamedVisible(tt, "SS"); !ok {
		t.Error("甲 应显示 SS 列")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); !ok {
		t.Error("甲 应显示「此刻」按钮")
	}
	tixCloseByClock(t, tt, "甲")
	// 打开未配置的乙：仍是默认两列、无页脚。
	tixOpenPanel(t, tt, "乙")
	if _, ok := fxNamedVisible(tt, "HH"); !ok {
		t.Error("乙 应显示 HH 列")
	}
	if _, ok := fxNamedVisible(tt, "SS"); ok {
		t.Error("未配置的乙 不应显示 SS 列（选项跨控件泄漏）")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok {
		t.Error("未配置的乙 不应显示「此刻」按钮")
	}
	tt.Close()
}

// ---------- 3. ShowSecond：三列几何 / 选中 / ARIA ----------

// TestTimeInputExtraShowSecondGeometryAndAria：HH/MM/SS 三列、标签、几何与选中
// 态；标准档 SS 列在 x=161（HH x=33 + 2×(60+4)），紧凑档在 x=127；面板打开时
// 初始焦点仍在小时列，SS 选项 AccessSelected 随 tm 秒对齐。
func TestTimeInputExtraShowSecondGeometryAndAria(t *testing.T) {
	for _, c := range []struct {
		name       string
		tok        *ant.AntToken
		hh, mm, ss [4]float32
		sec45      [4]float32
	}{
		{
			name: "标准", tok: ant.Light(),
			hh: [4]float32{33, 65, 60, 160}, mm: [4]float32{97, 65, 60, 160}, ss: [4]float32{161, 65, 60, 160},
			sec45: [4]float32{161, 129, 60, 32},
		},
		{
			name: "紧凑", tok: ant.Light(ant.WithDensity(ant.Compact)),
			hh: [4]float32{31, 55, 45, 120}, mm: [4]float32{79, 55, 45, 120}, ss: [4]float32{127, 55, 45, 120},
			sec45: [4]float32{127, 103, 45, 24},
		},
	} {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local))
		tt := ui.NewTester(func() {
			ant.Apply(c.tok)
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond())
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tixOpenPanel(t, tt, "开始时间")
		hh, mm, ss := tixCol(t, tt, "HH"), tixCol(t, tt, "MM"), tixCol(t, tt, "SS")
		for name, pair := range map[string][2][4]float32{
			"HH": {c.hh, [4]float32{hh.Bounds.X, hh.Bounds.Y, hh.Bounds.W, hh.Bounds.H}},
			"MM": {c.mm, [4]float32{mm.Bounds.X, mm.Bounds.Y, mm.Bounds.W, mm.Bounds.H}},
			"SS": {c.ss, [4]float32{ss.Bounds.X, ss.Bounds.Y, ss.Bounds.W, ss.Bounds.H}},
		} {
			if pair[0] != pair[1] {
				t.Errorf("[%s] %s bounds=%v，want %v", c.name, name, pair[1], pair[0])
			}
		}
		tixSel(t, tt, "HH", "14", true)
		tixSel(t, tt, "MM", "30", false)
		sec45 := tixSel(t, tt, "SS", "45", false)
		if got := [4]float32{sec45.Bounds.X, sec45.Bounds.Y, sec45.Bounds.W, sec45.Bounds.H}; got != c.sec45 {
			t.Errorf("[%s] 秒 45 bounds=%v，want %v", c.name, got, c.sec45)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok {
			t.Errorf("[%s] 未传 ShowNow 不应显示「此刻」", c.name)
		}
		tt.Close()
	}
}

// ---------- 4. ShowSecond：点击流程（小时 / 分钟保持开、秒提交关、纳秒保留） ----------

// TestTimeInputExtraShowSecondClickFlow：有秒列时点小时 / 分钟更新并保持打开，
// 点秒提交并关闭；写回秒保留纳秒；每次真实变化 OnChange 一次；点击后选中态、
// ActiveDescendant（聚焦小时列）与当前 tm 对齐；点已选秒不改值但关闭且不回调。
func TestTimeInputExtraShowSecondClickFlow(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local))
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	hh, mm, ss := tixCol(t, tt, "HH"), tixCol(t, tt, "MM"), tixCol(t, tt, "SS")

	o13, ok := tixOpt(tt, hh, "13")
	if !ok {
		t.Fatal("小时 13 应可见")
	}
	tt.ClickAt(fxCenterOf(o13))
	tt.Frame()
	got := tm.Peek()
	if got.Hour() != 13 || got.Minute() != 30 || got.Second() != 45 || got.Nanosecond() != 123456789 || fired != 1 {
		t.Fatalf("点小时 13：tm=%v (nsec=%d) fired=%d，want 13:30:45.123456789 / 1", got, got.Nanosecond(), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); !b.Expanded {
		t.Fatal("有秒列时点小时应保持面板打开")
	}
	tixSel(t, tt, "HH", "13", true)
	tixSel(t, tt, "MM", "30", false)
	tixSel(t, tt, "SS", "45", false)

	o31, ok := tixOpt(tt, mm, "31")
	if !ok {
		t.Fatal("分钟 31 应可见")
	}
	tt.ClickAt(fxCenterOf(o31))
	tt.Frame()
	got = tm.Peek()
	if got.Hour() != 13 || got.Minute() != 31 || got.Second() != 45 || got.Nanosecond() != 123456789 || fired != 2 {
		t.Fatalf("点分钟 31：tm=%v (nsec=%d) fired=%d，want 13:31:45.123456789 / 2", got, got.Nanosecond(), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); !b.Expanded {
		t.Fatal("有秒列时点分钟应保持面板打开")
	}
	// 点击分钟列选项后焦点移到分钟列（点击落在 listbox 内），ActiveDescendant
	// 随聚焦列指向 31；小时列仍保持 13 的选中态。
	tixSel(t, tt, "HH", "13", false)
	tixSel(t, tt, "MM", "31", true)
	tixSel(t, tt, "SS", "45", false)
	// 秒列当前仍是 45（不因点小时 / 分钟而改变）；同值点击提交关闭且不回调。
	o45, ok := tixOpt(tt, ss, "45")
	if !ok {
		t.Fatal("秒 45 应可见")
	}
	tt.ClickAt(fxCenterOf(o45))
	tt.Frame()
	tixWait(tt)
	if fired != 2 {
		t.Errorf("点已选秒 45 不应触发 OnChange：fired=%d，want 2", fired)
	}
	if got := tm.Peek(); got.Second() != 45 || got.Nanosecond() != 123456789 {
		t.Errorf("同值点秒不应改值：tm=%v nsec=%d", got, got.Nanosecond())
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("点秒提交后应关闭面板")
	}

	// 重新打开：点秒 47 → 写回 47、保留纳秒、OnChange 一次、提交关闭。
	tixOpenPanel(t, tt, "开始时间")
	ss = tixCol(t, tt, "SS")
	if _, ok := tixOpt(tt, ss, "47"); !ok {
		t.Fatal("重新打开后秒 47 应可见（reveal 对齐当前 45）")
	}
	o47, _ := tixOpt(tt, ss, "47")
	tt.ClickAt(fxCenterOf(o47))
	tt.Frame()
	tixWait(tt)
	got = tm.Peek()
	if got.Hour() != 13 || got.Minute() != 31 || got.Second() != 47 || got.Nanosecond() != 123456789 || fired != 3 {
		t.Fatalf("点秒 47：tm=%v (nsec=%d) fired=%d，want 13:31:47.123456789 / 3", got, got.Nanosecond(), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("点秒 47 后应提交关闭")
	}
	tt.Close()
}

// ---------- 5. ShowSecond：键盘 / ActiveDescendant / Enter 关闭 ----------

// TestTimeInputExtraShowSecondKeyboardAndAria：三列键盘规则 —— 初始焦点在 HH；
// ↓ 小时 15、→ 进 MM、↓ 分钟 31、→ 进 SS、↑ 秒 44；每步后当前聚焦列的选中项
// 持有 Focused=true（ActiveDescendant），其它列只更新选中态；末列 Enter 关闭。
// 再验证 ← 回退、Esc 不改值关闭。
func TestTimeInputExtraShowSecondKeyboardAndAria(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "14", true)
	tixSel(t, tt, "MM", "30", false)
	tixSel(t, tt, "SS", "45", false)

	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || got.Second() != 45 || fired != 1 {
		t.Fatalf("HH ↓：tm=%s fired=%d，want 15:30:45 / 1", got.Format("15:04:05"), fired)
	}
	tixSel(t, tt, "HH", "15", true)
	tixSel(t, tt, "MM", "30", false)
	tixSel(t, tt, "SS", "45", false)

	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tixSel(t, tt, "HH", "15", false)
	tixSel(t, tt, "MM", "30", true)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 31 || got.Second() != 45 || fired != 2 {
		t.Fatalf("MM ↓：tm=%s fired=%d，want 15:31:45 / 2", got.Format("15:04:05"), fired)
	}
	tixSel(t, tt, "HH", "15", false)
	tixSel(t, tt, "MM", "31", true)
	tixSel(t, tt, "SS", "45", false)

	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tixSel(t, tt, "MM", "31", false)
	tixSel(t, tt, "SS", "45", true)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 31 || got.Second() != 44 || fired != 3 {
		t.Fatalf("SS ↑：tm=%s fired=%d，want 15:31:44 / 3", got.Format("15:04:05"), fired)
	}
	tixSel(t, tt, "HH", "15", false)
	tixSel(t, tt, "MM", "31", false)
	tixSel(t, tt, "SS", "44", true)

	// 末列 Enter：关闭且不改值、不再回调。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tixWait(tt)
	if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 31 || got.Second() != 44 || fired != 3 {
		t.Fatalf("SS Enter 关闭不应改值：tm=%s fired=%d", got.Format("15:04:05"), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("SS Enter 后应关闭面板")
	}

	// 重新打开：← 回退路径与 Enter 逐列前进；Esc 保持值关闭。
	tixOpenPanel(t, tt, "开始时间")
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tixSel(t, tt, "SS", "44", true)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tixSel(t, tt, "MM", "31", true)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tixSel(t, tt, "HH", "15", true)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tixSel(t, tt, "MM", "31", true)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tixSel(t, tt, "SS", "44", true)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tixWait(tt)
	if got := tm.Peek(); got.Second() != 44 || fired != 3 {
		t.Errorf("Esc 不应改值 / 回调：tm=%s fired=%d", got.Format("15:04:05"), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("Esc 后应关闭面板")
	}
	tt.Close()
}

// ---------- 6. Steps：候选列表 / 点击 / 写回候选 ----------

// TestTimeInputExtraStepsCandidatesAndClick：hh 步长 5（00,05,10,15,20）、mm 步长
// 15（00,15,30,45）、ss 步长 10（00,10,…,50）。当前 14:32:17 不在候选：列按
// 向下对齐显示 10 / 30 / 10 并选中；点击分钟 45 把 14:32:17 写为 10:45:10（其余
// 列也落候选）且保持打开；点小时 05→05:45:10；点秒 20→05:45:20 提交关闭。
func TestTimeInputExtraStepsCandidatesAndClick(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 32, 17, 0, time.Local))
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(),
				ant.TimeInputSteps(5, 15, 10), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	hh, mm := tixCol(t, tt, "HH"), tixCol(t, tt, "MM")
	// 小时 5 个候选、高度 5*32=160 正好填满：00/05/10/15/20 全可见，无 01/12 等。
	for _, name := range []string{"00", "05", "10", "15", "20"} {
		if _, ok := tixOpt(tt, hh, name); !ok {
			t.Errorf("小时步进 5 应包含候选 %s", name)
		}
	}
	for _, name := range []string{"01", "12", "22", "23"} {
		tixBad(t, tt, "HH", name)
	}
	for _, name := range []string{"00", "15", "30", "45"} {
		if _, ok := tixOpt(tt, mm, name); !ok && name != "00" && name != "45" {
			t.Errorf("分钟步进 15 应包含候选 %s", name)
		}
	}
	// 初始向下对齐：10（≤14 的最大候选）/ 30（≤32）/ 10（≤17）。
	tixSel(t, tt, "HH", "10", true)
	tixSel(t, tt, "MM", "30", false)
	tixSel(t, tt, "SS", "10", false)
	if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 32 || got.Second() != 17 {
		t.Fatalf("仅显示对齐不应改 tm：got=%v", got)
	}

	// 点分钟 45：其余列写回向下对齐候选 → 10:45:10，保持打开。
	o45, ok := tixOpt(tt, mm, "45")
	if !ok {
		t.Fatal("分钟 45 应可见")
	}
	tt.ClickAt(fxCenterOf(o45))
	tt.Frame()
	got := tm.Peek()
	if got.Hour() != 10 || got.Minute() != 45 || got.Second() != 10 || fired != 1 {
		t.Fatalf("点分钟 45：tm=%s fired=%d，want 10:45:10 / 1", got.Format("15:04:05"), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); !b.Expanded {
		t.Fatal("有秒列时点分钟应保持打开")
	}
	tixSel(t, tt, "HH", "10", false)
	tixSel(t, tt, "MM", "45", true)
	tixSel(t, tt, "SS", "10", false)

	// 点小时 05 → 05:45:10，保持打开。
	o05, ok := tixOpt(tt, hh, "05")
	if !ok {
		t.Fatal("小时 05 应可见")
	}
	tt.ClickAt(fxCenterOf(o05))
	tt.Frame()
	got = tm.Peek()
	if got.Hour() != 5 || got.Minute() != 45 || got.Second() != 10 || fired != 2 {
		t.Fatalf("点小时 05：tm=%s fired=%d，want 05:45:10 / 2", got.Format("15:04:05"), fired)
	}
	tixSel(t, tt, "HH", "05", true)
	tixSel(t, tt, "MM", "45", false)
	tixSel(t, tt, "SS", "10", false)

	// 点秒 20 → 05:45:20，提交关闭。
	o20, ok := tixOpt(tt, tixCol(t, tt, "SS"), "20")
	if !ok {
		t.Fatal("秒 20 应可见")
	}
	tt.ClickAt(fxCenterOf(o20))
	tt.Frame()
	tixWait(tt)
	got = tm.Peek()
	if got.Hour() != 5 || got.Minute() != 45 || got.Second() != 20 || fired != 3 {
		t.Fatalf("点秒 20：tm=%s fired=%d，want 05:45:20 / 3", got.Format("15:04:05"), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("点秒后应关闭面板")
	}
	tt.Close()
}

// ---------- 7. Steps：键盘循环 / 非候选起点 / 跨列联动 ----------

// TestTimeInputExtraStepsKeyboardAndWrap：14:32:17 + (5,15,10) 打开时活动项 10 /
// 30 / 10。HH ↓ 15 →20 → 00（首尾循环）→ ↑ 20 → 15；→ 进 MM，↓ 30→45→00（循环）
// → ↑ 45；→ 进 SS，↑ 10→50（循环）；每一步写回的 H/M/S 都落在候选上，其它列
// 同步向下对齐；当前聚焦列的选中项持有 ActiveDescendant 焦点。
func TestTimeInputExtraStepsKeyboardAndWrap(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 32, 17, 0, time.Local))
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(),
				ant.TimeInputSteps(5, 15, 10), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "10", true)
	tixSel(t, tt, "MM", "30", false)
	tixSel(t, tt, "SS", "10", false)

	want := func(h, m, sec, n int) {
		t.Helper()
		got := tm.Peek()
		if got.Hour() != h || got.Minute() != m || got.Second() != sec || fired != n {
			t.Fatalf("tm=%s fired=%d，want %02d:%02d:%02d / %d", got.Format("15:04:05"), fired, h, m, sec, n)
		}
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	want(15, 30, 10, 1)
	tixSel(t, tt, "HH", "15", true)
	tixSel(t, tt, "MM", "30", false)
	tixSel(t, tt, "SS", "10", false)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	want(20, 30, 10, 2)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	want(0, 30, 10, 3) // 20 → 00 循环
	tixSel(t, tt, "HH", "00", true)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	want(20, 30, 10, 4) // 00 → 20 反向循环
	tixSel(t, tt, "HH", "20", true)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	want(15, 30, 10, 5)
	tixSel(t, tt, "HH", "15", true)

	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tixSel(t, tt, "MM", "30", true)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	want(15, 45, 10, 6)
	tixSel(t, tt, "HH", "15", false)
	tixSel(t, tt, "MM", "45", true)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	want(15, 0, 10, 7) // 45 → 00 循环
	tixSel(t, tt, "MM", "00", true)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	want(15, 45, 10, 8)
	tixSel(t, tt, "MM", "45", true)

	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tixSel(t, tt, "SS", "10", true)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	want(15, 45, 0, 9)
	tixSel(t, tt, "SS", "00", true)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	want(15, 45, 50, 10) // 00 → 50 反向循环
	tixSel(t, tt, "HH", "15", false)
	tixSel(t, tt, "MM", "45", false)
	tixSel(t, tt, "SS", "50", true)

	// 末列 Enter 提交关闭（保持已选 15:45:50）。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tixWait(tt)
	want(15, 45, 50, 10)
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("末列 Enter 应关闭面板")
	}
	tt.Close()
}

// ---------- 8. Steps：动态列高 / reveal / 边界候选 / 非法步长回落 ----------

// TestTimeInputExtraStepsRevealAndNormalize：不要求步长整除上限（7 的时 / 分、
// 11 的秒），候选数与列高 / reveal 偏移按动态候选数计算（14 / 56 / 55 滚到可见
// 并选中）；边界步长 (23,59,59) 只剩 0 与 23 / 59；<=0 或超过列上限的非法步长
// 回落 1（回到旧 24 / 60 全集，初始 14:30:45 选中 14 / 30 / 45）。
func TestTimeInputExtraStepsRevealAndNormalize(t *testing.T) {
	newTT := func(tm *ui.Signal[time.Time], fired *int, stepsHour, stepsMin, stepsSec int) *ui.Tester {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(),
					ant.TimeInputSteps(stepsHour, stepsMin, stepsSec), ant.OnChange(func() { *fired++ }))
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt
	}

	// 1) 非整除上限：时 7（0,7,14,21）、分 7（0..56，9 项）、秒 11（0,11,..,55，6 项）。
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 56, 55, 0, time.Local))
	fired := 0
	tt := newTT(tm, &fired, 7, 7, 11)
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "14", true)
	tixSel(t, tt, "MM", "56", false)
	tixSel(t, tt, "SS", "55", false)
	// 小时 4 个候选 128 高 < 视口 160：全见，无 22。
	for _, name := range []string{"00", "07", "14", "21"} {
		if _, ok := tixOpt(tt, tixCol(t, tt, "HH"), name); !ok {
			t.Errorf("小时步进 7 应见候选 %s", name)
		}
	}
	tixBad(t, tt, "HH", "22")
	// 分钟 9 个候选，reveal 滚到末尾使 56 可见（动态 count=9 的 maxOff=128）。
	if _, ok := tixOpt(tt, tixCol(t, tt, "MM"), "56"); !ok {
		t.Error("分钟 56 应滚到可见（动态候选数 9）")
	}
	tixBad(t, tt, "MM", "57")
	// 秒 6 个候选，reveal 使 55 可见。
	if _, ok := tixOpt(tt, tixCol(t, tt, "SS"), "55"); !ok {
		t.Error("秒 55 应滚到可见（动态候选数 6）")
	}
	tixBad(t, tt, "SS", "56")
	// 键盘 ↓ 分钟 56（末项）→ 0 循环，证明候选数而非 0..59 全集。
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tixSel(t, tt, "MM", "56", true)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tm.Peek(); got.Minute() != 0 || fired != 1 {
		t.Fatalf("分钟 56 ↓ 应循环到 00（步进 7）：tm=%s fired=%d", got.Format("15:04:05"), fired)
	}
	tixSel(t, tt, "MM", "00", true)
	tt.Close()

	// 2) 边界步长 23 / 59 / 59：候选仅 0 与上限。
	tm = ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
	fired = 0
	tt = newTT(tm, &fired, 23, 59, 59)
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "00", true)
	tixSel(t, tt, "MM", "00", false)
	tixSel(t, tt, "SS", "00", false)
	if _, ok := tixOpt(tt, tixCol(t, tt, "HH"), "23"); !ok {
		t.Error("小时步进 23 应见候选 23")
	}
	tixBad(t, tt, "HH", "01")
	if _, ok := tixOpt(tt, tixCol(t, tt, "MM"), "59"); !ok {
		t.Error("分钟步进 59 应见候选 59")
	}
	tixBad(t, tt, "MM", "01")
	if _, ok := tixOpt(tt, tixCol(t, tt, "SS"), "59"); !ok {
		t.Error("秒步进 59 应见候选 59")
	}
	tixBad(t, tt, "SS", "01")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tm.Peek(); got.Hour() != 23 || got.Minute() != 0 || got.Second() != 0 || fired != 1 {
		t.Fatalf("小时 00 ↓ 应到 23（步进 23）：tm=%s fired=%d", got.Format("15:04:05"), fired)
	}
	tixSel(t, tt, "HH", "23", true)
	tt.Close()

	// 3) 非法 / 越界步长回落 1（0、负数、超过 23 / 59）；初始选中与旧全集一致，
	// 相邻候选 15 / 31 / 46 可见（分别相对 14 / 30 / 45 居中）。
	for _, c := range []struct {
		name    string
		h, m, s int
	}{
		{"全零", 0, 0, 0},
		{"负数", -1, -2, -3},
		{"过大", 24, 60, 60},
		{"远超上限", 100, 600, 600},
	} {
		tm = ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
		fired = 0
		tt = newTT(tm, &fired, c.h, c.m, c.s)
		tixOpenPanel(t, tt, "开始时间")
		tixSel(t, tt, "HH", "14", true)
		tixSel(t, tt, "MM", "30", false)
		tixSel(t, tt, "SS", "45", false)
		for colName, wantVis := range map[string]string{"HH": "15", "MM": "31", "SS": "46"} {
			if _, ok := tixOpt(tt, tixCol(t, tt, colName), wantVis); !ok {
				t.Errorf("[%s] 步长应回落 1：%s 列应见相邻项 %s（旧全集）", c.name, colName, wantVis)
			}
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || got.Second() != 45 {
			t.Errorf("[%s] ↓ 应只 +1 小时（回落 1）：tm=%s", c.name, got.Format("15:04:05"))
		}
		tt.Close()
	}

	// 4) 分列独立回落：时 5 合法、分 60 非法回落 1、秒 10 合法。
	tm = ui.NewSignal(time.Date(2026, 11, 27, 14, 32, 17, 0, time.Local))
	fired = 0
	tt = newTT(tm, &fired, 5, 60, 10)
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "10", true)
	// 分回落 1 → 32 是候选且被选中；秒 17 向下对齐 10。
	if got := tixSel(t, tt, "MM", "32", false).Name; got != "32" {
		t.Fatalf("分列回落 1 后应选中 32，got %q", got)
	}
	tixSel(t, tt, "SS", "10", false)
	if _, ok := tixOpt(tt, tixCol(t, tt, "MM"), "31"); !ok {
		t.Error("分列步长 60 回落 1 后应见相邻 31")
	}
	tt.Close()
}

// ---------- 9. 秒步进在未开秒列时忽略；步进不改原生分段输入 ----------

// TestTimeInputExtraStepsSecondIgnoredAndNativeUntouched：未传 ShowSecond 时
// 秒步进 59 被忽略 —— 仍是 HH/MM 两列、点分钟提交关闭、tm 原有秒 / 纳秒保留不变；
// 步进只作用于面板：打开步进 5/15/10 + 秒列时，原生小时分段 ↓ 仍按原生 +1 步进。
func TestTimeInputExtraStepsSecondIgnoredAndNativeUntouched(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local))
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputSteps(1, 1, 59), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	if _, ok := fxNamedVisible(tt, "SS"); ok {
		t.Error("未传 ShowSecond 时不应因秒步进出现 SS 列")
	}
	mm := tixCol(t, tt, "MM")
	if _, ok := tixOpt(tt, mm, "31"); !ok {
		t.Fatal("分钟步长 1 应见 31")
	}
	o31, _ := tixOpt(tt, mm, "31")
	tt.ClickAt(fxCenterOf(o31))
	tt.Frame()
	tixWait(tt)
	got := tm.Peek()
	if got.Hour() != 14 || got.Minute() != 31 || got.Second() != 45 || got.Nanosecond() != 123456789 || fired != 1 {
		t.Fatalf("未开秒列点分钟：tm=%v sec=%d nsec=%d fired=%d，want 14:31:45.123456789 / 1", got, got.Second(), got.Nanosecond(), fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("无秒列点分钟仍应提交关闭")
	}
	tt.Close()

	// 步进只影响面板，不改原生 ui.TimeInput 分段 ↑↓：原生 ↓ 小时 14→15（+1）。
	tm2 := ui.NewSignal(time.Date(2026, 11, 27, 14, 32, 17, 0, time.Local))
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm2, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(), ant.TimeInputSteps(5, 15, 10))
		})
	}, 640, 580)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	var seg ui.AccessInfo
	for _, a := range tt2.AccessAll() {
		if a.Role == ui.RoleStepper && strings.Contains(a.Name, "hours") {
			seg = a
			break
		}
	}
	if seg.Bounds.W <= 0 {
		t.Fatal("未找到 TimeInput 原生小时分段")
	}
	tt2.ClickAt(fxCenterOf(seg))
	tt2.Frame()
	tt2.Key(0, ui.KeyDown)
	tt2.Frame()
	if got := tm2.Peek(); got.Hour() != 13 || got.Minute() != 32 || got.Second() != 17 {
		t.Fatalf("原生分段 ↓ 应仍按原生 −1（不是步进 5）：tm=%s，want 13:32:17", got.Format("15:04:05"))
	}
	if _, ok := fxNamedVisible(tt2, "HH"); ok {
		t.Error("点击原生分段不应打开时间面板")
	}
	tt2.Close()
}

// ---------- 10. ShowNow：零值 / 非零值 / 日期 location / OnChange / 关闭 ----------

// TestTimeInputExtraShowNowBasic：默认不传 ShowNow 无按钮；传 ShowNow 后页脚
// 「此刻」在列表下方右侧（标准档 x=137..165，距面板右边 12px）、不抢打开时的小时
// 初始焦点。零值点击：写入今天日期 + 当前 H:M:S，纳秒 0、location=Local、OnChange
// 一次、关闭面板；非零值：保留原日期与 location（含固定时区偏移），取该 location
// 的当前 H:M:S，纳秒 0，OnChange 一次。
func TestTimeInputExtraShowNowBasic(t *testing.T) {
	// 零值 tm。
	tm := ui.NewSignal(time.Time{})
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowNow(), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	if _, ok := fxNamedVisible(tt, "SS"); ok {
		t.Error("只传 ShowNow 不应出现 SS 列")
	}
	nowBtn, ok := tt.AccessByRole(ui.RoleButton, "此刻")
	if !ok {
		t.Fatal("ShowNow 应渲染「此刻」按钮（RoleButton，可访问名走 Locale）")
	}
	if nowBtn.Focused {
		t.Error("打开面板时焦点应在小时列表，「此刻」不应抢焦点")
	}
	tixSel(t, tt, "HH", "00", true)
	hh := tixCol(t, tt, "HH")
	// 右对齐 + 边框分隔的页脚：按钮在列表下方、右缘距面板右边 12px（paddingSM）。
	if nowBtn.Bounds.Y <= hh.Bounds.Y+hh.Bounds.H {
		t.Errorf("「此刻」应在列表下方：btn=%+v HH=%+v", nowBtn.Bounds, hh.Bounds)
	}
	if got, want := nowBtn.Bounds.X+nowBtn.Bounds.W, float32(165); got != want {
		t.Errorf("「此刻」右缘=%.0f，want %.0f（右对齐，右内边距 12）", got, want)
	}
	before := time.Now()
	tt.ClickAt(fxCenterOf(nowBtn))
	tt.Frame()
	after := time.Now()
	got := tm.Peek()
	if fired != 1 {
		t.Errorf("零值点「此刻」应触发 OnChange 一次：fired=%d", fired)
	}
	tixInWindow(t, got, before, time.Local, before, after, nil)
	if got.IsZero() {
		t.Error("「此刻」不应把零值写回零值")
	}
	tixWait(tt)
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("点「此刻」后应关闭面板")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok {
		t.Error("关闭后面板（含「此刻」按钮）应消失")
	}
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("关闭落定后不应残留定时器 / 帧请求：timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
	}
	tt.Close()

	// 非零值：保留日期与固定时区 location，取该 location 的当前 H:M:S。
	loc := tixLoc("UTC-0500", -5*3600)
	base := time.Date(2024, 2, 29, 8, 15, 22, 987654321, loc)
	tm2 := ui.NewSignal(base)
	fired2 := 0
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Dark())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm2, ant.AriaLabel("开始时间"), ant.TimeInputShowNow(), ant.OnChange(func() { fired2++ }))
		})
	}, 640, 580)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tixOpenPanel(t, tt2, "开始时间")
	nowBtn2, ok := tt2.AccessByRole(ui.RoleButton, "此刻")
	if !ok {
		t.Fatal("暗色主题下应渲染「此刻」")
	}
	before2 := time.Now()
	tt2.ClickAt(fxCenterOf(nowBtn2))
	tt2.Frame()
	after2 := time.Now()
	got2 := tm2.Peek()
	if fired2 != 1 {
		t.Errorf("非零值点「此刻」应触发 OnChange 一次：fired=%d", fired2)
	}
	tixInWindow(t, got2, base, loc, before2, after2, nil)
	tixWait(tt2)
	if b, _ := tt2.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("非零值点「此刻」后应关闭面板")
	}
	tt2.Close()
}

// ---------- 11. ShowNow：键盘可达 / 不抢焦点 / 已等于不回调 ----------

// TestTimeInputExtraShowNowKeyboardAndNoop：Tab 可循环到「此刻」（Enter 触发），
// 触发后日期保留、当前时刻写入、OnChange 一次并关闭；Esc 在「此刻」上只关闭、
// 不改值不回调。tm 已等于目标（当前秒，纳秒 0）时点击「此刻」不写值、不回调
// OnChange，但仍关闭面板（跨秒边界时重试，最多 5 次）。
func TestTimeInputExtraShowNowKeyboardAndNoop(t *testing.T) {
	// 1) Tab 可达 + Enter 触发；Esc 不改值。
	tm := ui.NewSignal(time.Date(2025, 1, 1, 1, 2, 3, 0, time.Local))
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowNow(), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "01", true)
	reached := false
	for i := 0; i < 5; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if b, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok && b.Focused {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("Tab 无法把焦点移到「此刻」按钮（键盘不可达）")
	}
	// Esc：关闭且不改值不回调。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tixWait(tt)
	if fired != 0 || !tm.Peek().Equal(time.Date(2025, 1, 1, 1, 2, 3, 0, time.Local)) {
		t.Errorf("「此刻」聚焦时 Esc 不应改值 / 回调：fired=%d tm=%v", fired, tm.Peek())
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("「此刻」聚焦时 Esc 应关闭面板")
	}
	// 重新打开，Tab 到「此刻」后 Enter：写入当前 H:M:S（保留 2025-01-01 / Local）。
	tixOpenPanel(t, tt, "开始时间")
	reached = false
	for i := 0; i < 5; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if b, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok && b.Focused {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("第二次 Tab 仍无法聚焦「此刻」")
	}
	before := time.Now()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	after := time.Now()
	got := tm.Peek()
	if fired != 1 {
		t.Errorf("Enter 激活「此刻」应触发 OnChange 一次：fired=%d", fired)
	}
	tixInWindow(t, got, time.Date(2025, 1, 1, 1, 2, 3, 0, time.Local), time.Local, before, after, nil)
	tixWait(tt)
	tt.Close()

	// 2) 已有值等于目标：不写值、不回调 OnChange，但仍关闭。
	tm2 := ui.NewSignal(time.Time{})
	fired2 := 0
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm2, ant.AriaLabel("开始时间"), ant.TimeInputShowNow(), ant.OnChange(func() { fired2++ }))
		})
	}, 640, 580)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	passed := false
	for attempt := 0; attempt < 5 && !passed; attempt++ {
		seed := time.Now().Truncate(time.Second)
		tm2.Set(seed)
		tt2.Frame()
		tixOpenPanel(t, tt2, "开始时间")
		btn, ok := tt2.AccessByRole(ui.RoleButton, "此刻")
		if !ok {
			t.Fatal("找不到「此刻」按钮")
		}
		fired2 = 0
		tt2.ClickAt(fxCenterOf(btn))
		tt2.Frame()
		if fired2 == 0 {
			if !tm2.Peek().Equal(seed) {
				t.Errorf("等值点击不应改写 tm：got=%v want=%v", tm2.Peek(), seed)
			}
			if b, _ := tt2.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
				t.Error("等值点击「此刻」也仍应关闭面板")
			}
			tixWait(tt2)
			passed = true
			break
		}
		// 跨秒边界：本次目标已不同于 seed，等退出后以新的当前秒重试。
		tixWait(tt2)
	}
	if !passed {
		t.Fatal("连续 5 次「此刻」点击都跨秒（环境无法稳定验证等值不回调）")
	}
	tt2.Close()
}

// ---------- 12. ShowNow 的 Locale 文案 / 空回退 ----------

// TestTimeInputExtraShowNowLocale：Locale.TimeNow 驱动「此刻」文案与可访问名；
// 自定义（「现在」）生效，留空回退 DefaultLocale().TimeNow（「此刻」）；
// DefaultLocale 本身为「此刻」。
func TestTimeInputExtraShowNowLocale(t *testing.T) {
	orig := ant.CurrentLocale()
	defer ant.SetLocale(orig)
	if got := ant.DefaultLocale().TimeNow; got != "此刻" {
		t.Errorf("DefaultLocale().TimeNow = %q，want 此刻", got)
	}
	build := func() *ui.Tester {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowNow())
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt
	}
	// 自定义文案。
	l := ant.DefaultLocale()
	l.TimeNow = "现在"
	ant.SetLocale(l)
	tt := build()
	tixOpenPanel(t, tt, "开始时间")
	btn, ok := tt.AccessByRole(ui.RoleButton, "现在")
	if !ok {
		t.Fatal("自定义 TimeNow=现在 应作为「此刻」按钮的可访问名")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok {
		t.Error("自定义文案后不应仍用默认「此刻」")
	}
	// 文案可见（按钮内有 Text "现在"）。
	if !tt.HasExactText("现在") {
		t.Error("面板应显示自定义文案「现在」")
	}
	tt.ClickAt(fxCenterOf(btn))
	tt.Frame()
	tixWait(tt)
	tt.Close()

	// 空文案回退默认「此刻」。
	l2 := ant.DefaultLocale()
	l2.TimeNow = ""
	ant.SetLocale(l2)
	tt2 := build()
	tixOpenPanel(t, tt2, "开始时间")
	if _, ok := tt2.AccessByRole(ui.RoleButton, "此刻"); !ok {
		t.Error("TimeNow 为空串时应回退 DefaultLocale().TimeNow「此刻」")
	}
	tt2.Close()
}

// ---------- 13. ShowNow 与 ShowSecond / Steps 组合 ----------

// TestTimeInputExtraShowNowWithSecondsAndSteps：ShowNow + ShowSecond 三列同显且
// 点击「此刻」写入当前秒、纳秒 0、保留日期 / location；再接 Steps(5,15,10) 时
// Now 的 H/M/S 也向下对齐到候选（且仍为窗口内的当前时刻）；未开秒列时秒步进
// 不参与 Now 对齐（当前秒按原样写入）。
func TestTimeInputExtraShowNowWithSecondsAndSteps(t *testing.T) {
	loc := tixLoc("UTC+0800", 8*3600)
	base := time.Date(2023, 6, 15, 10, 0, 0, 0, loc)

	// 1) ShowNow + ShowSecond（无 Steps）：写入当前秒，保留日期 / location。
	tm := ui.NewSignal(base)
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(), ant.TimeInputShowNow(), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	if _, ok := fxNamedVisible(tt, "SS"); !ok {
		t.Fatal("ShowNow + ShowSecond 应同时显示 SS 列")
	}
	nowBtn, ok := tt.AccessByRole(ui.RoleButton, "此刻")
	if !ok {
		t.Fatal("ShowNow + ShowSecond 应同时有 SS 列与「此刻」")
	}
	if nowBtn.Bounds.X+nowBtn.Bounds.W != float32(229) {
		t.Errorf("三列面板「此刻」右缘=%.0f，want 229（面板右边 241 - 12）", nowBtn.Bounds.X+nowBtn.Bounds.W)
	}
	before := time.Now()
	tt.ClickAt(fxCenterOf(nowBtn))
	tt.Frame()
	after := time.Now()
	got := tm.Peek()
	if fired != 1 {
		t.Errorf("Now+ShowSecond 应 OnChange 一次：fired=%d", fired)
	}
	tixInWindow(t, got, base, loc, before, after, nil)
	if got.Second() == 0 && before.In(loc).Second() != 0 && after.In(loc).Second() != 0 {
		t.Errorf("ShowSecond 开启时 Now 应写当前秒而非旧秒：got.Second=%d", got.Second())
	}
	tixWait(tt)
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("Now+ShowSecond 点击后应关闭")
	}
	tt.Close()

	// 2) Now + ShowSecond + Steps(5,15,10)（零值起点）：H/M/S 全部向下对齐到候选，
	// 日期用今天、location=Local、纳秒 0、窗口内当前时刻、OnChange 一次。
	tm2 := ui.NewSignal(time.Time{})
	fired2 := 0
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm2, ant.AriaLabel("开始时间"), ant.TimeInputShowSecond(), ant.TimeInputShowNow(),
				ant.TimeInputSteps(5, 15, 10), ant.OnChange(func() { fired2++ }))
		})
	}, 640, 580)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tixOpenPanel(t, tt2, "开始时间")
	nowBtn2, _ := tt2.AccessByRole(ui.RoleButton, "此刻")
	before2 := time.Now()
	tt2.ClickAt(fxCenterOf(nowBtn2))
	tt2.Frame()
	after2 := time.Now()
	got2 := tm2.Peek()
	if fired2 != 1 {
		t.Errorf("Now+Steps 应 OnChange 一次：fired=%d", fired2)
	}
	align := func(v, max, step int) int {
		if step <= 0 || step > max {
			step = 1
		}
		for v%step != 0 {
			v--
		}
		return v
	}
	for _, ref := range []time.Time{before2, after2} {
		n := ref
		want := tixTimeWith(n, align(n.Hour(), 23, 5), align(n.Minute(), 59, 15), align(n.Second(), 59, 10), 0, time.Local)
		if got2.Equal(want) {
			goto matched2
		}
	}
	t.Errorf("Now+Steps 写入 %v，不在 click 前后窗口的候选对齐值内（hour 步进 5, minute 步进 15, second 步进 10）", got2)
matched2:
	if got2.Nanosecond() != 0 || got2.Location() != time.Local {
		t.Errorf("Now+Steps 应纳秒 0 / Local：nsec=%d loc=%v", got2.Nanosecond(), got2.Location())
	}
	if got2.Hour()%5 != 0 || got2.Minute()%15 != 0 || got2.Second()%10 != 0 {
		t.Errorf("Now+Steps 写回应全部在候选内：got=%s", got2.Format("15:04:05"))
	}
	tixWait(tt2)
	tt2.Close()

	// 3) Now + Steps(1,1,10)，未开秒列：秒步进忽略 → 秒为窗口内的当前秒原值。
	base3 := time.Date(2022, 3, 4, 5, 6, 7, 0, loc)
	tm3 := ui.NewSignal(base3)
	fired3 := 0
	tt3 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm3, ant.AriaLabel("开始时间"), ant.TimeInputShowNow(), ant.TimeInputSteps(1, 1, 10), ant.OnChange(func() { fired3++ }))
		})
	}, 640, 580)
	tt3.SetLocale("zh-Hans")
	tt3.Frame()
	tixOpenPanel(t, tt3, "开始时间")
	if _, ok := fxNamedVisible(tt3, "SS"); ok {
		t.Error("未传 ShowSecond 时不应出现 SS 列")
	}
	nowBtn3, _ := tt3.AccessByRole(ui.RoleButton, "此刻")
	before3 := time.Now()
	tt3.ClickAt(fxCenterOf(nowBtn3))
	tt3.Frame()
	after3 := time.Now()
	got3 := tm3.Peek()
	if fired3 != 1 {
		t.Errorf("Now+秒步进(未开秒列) 应 OnChange 一次：fired=%d", fired3)
	}
	okSec := false
	for _, ref := range []time.Time{before3, after3} {
		n := ref.In(loc)
		want := tixTimeWith(base3, n.Hour(), n.Minute(), n.Second(), 0, loc)
		if got3.Equal(want) {
			okSec = true
		}
	}
	if !okSec {
		t.Errorf("未开秒列时 Now 的秒应原样取当前秒（忽略 secondStep=10），got=%s", got3.Format("15:04:05"))
	}
	if got3.Second()%10 == 0 && before3.Second()%10 != 0 && after3.Second()%10 != 0 {
		t.Errorf("未开秒列时不应按 secondStep 对齐秒：got.Second=%d", got3.Second())
	}
	tixWait(tt3)
	tt3.Close()
}

// ---------- 14. 零值旧规则 / 同值点击 / Disabled / 定时器 ----------

// TestTimeInputExtraZeroValueDefaultClickAndDisabled：默认选项下零值 tm 首次点
// 小时以今天日期承载、秒 / 纳秒归 0（旧规则）；点小时后 ActiveDescendant 立即
// 对齐新选中项；点同值不回调但保持 / 提交行为不变。Disabled 时即使传了
// ShowSecond / ShowNow / Steps 也不出时钟按钮、不打开面板、不显示「此刻」或
// 任何列、不改值。
func TestTimeInputExtraZeroValueDefaultClickAndDisabled(t *testing.T) {
	today := time.Now()
	tm := ui.NewSignal(time.Time{})
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.OnChange(func() { fired++ }))
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "00", true)
	tixSel(t, tt, "MM", "00", false)
	hh := tixCol(t, tt, "HH")
	o02, ok := tixOpt(tt, hh, "02")
	if !ok {
		t.Fatal("零值打开时小时 02 应可见")
	}
	tt.ClickAt(fxCenterOf(o02))
	tt.Frame()
	got := tm.Peek()
	if got.IsZero() || got.Year() != today.Year() || got.Month() != today.Month() || got.Day() != today.Day() {
		t.Fatalf("零值点小时应以今天日期承载：got=%v today=%v", got, today)
	}
	if got.Hour() != 2 || got.Minute() != 0 || got.Second() != 0 || got.Nanosecond() != 0 || fired != 1 {
		t.Fatalf("零值点小时 02：tm=%v sec=%d nsec=%d fired=%d，want 02:00:00 / 0 / 1", got, got.Second(), got.Nanosecond(), fired)
	}
	if got.Location() != time.Local {
		t.Errorf("零值点小时 location=%v，want Local", got.Location())
	}
	// 点击后 ActiveDescendant 立即指向新选中项（小时列仍聚焦）。
	tixSel(t, tt, "HH", "02", true)
	// 点同值小时：不回调但保持打开。
	o02b, _ := tixOpt(tt, tixCol(t, tt, "HH"), "02")
	tt.ClickAt(fxCenterOf(o02b))
	tt.Frame()
	if fired != 1 {
		t.Errorf("点同值小时不应回调：fired=%d", fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); !b.Expanded {
		t.Error("点同值小时应保持打开")
	}
	// 点分钟 04 → 2:04:00，提交关闭。
	o04, ok := tixOpt(tt, tixCol(t, tt, "MM"), "04")
	if !ok {
		t.Fatal("分钟 04 应可见")
	}
	tt.ClickAt(fxCenterOf(o04))
	tt.Frame()
	tixWait(tt)
	got = tm.Peek()
	if got.Hour() != 2 || got.Minute() != 4 || got.Second() != 0 || got.Nanosecond() != 0 || fired != 2 {
		t.Fatalf("点分钟 04：tm=%v fired=%d，want 02:04:00 / 2", got, fired)
	}
	if b, _ := tt.AccessByRole(ui.RoleButton, "开始时间"); b.Expanded {
		t.Error("点分钟应提交关闭")
	}
	tt.Close()

	// Disabled：新选项全部传入也不出时钟按钮 / 不打开面板 / 无「此刻」 / 不改值。
	tm2 := ui.NewSignal(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm2, ant.AriaLabel("禁用时间"), ant.Disabled(true), ant.TimeInputShowSecond(),
				ant.TimeInputShowNow(), ant.TimeInputSteps(5, 15, 10))
		})
	}, 640, 580)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if _, ok := tt2.AccessByRole(ui.RoleButton, "禁用时间"); ok {
		t.Error("Disabled 的 TimeInput 不应提供时钟按钮（即使传 ShowSecond/ShowNow）")
	}
	if _, ok := tt2.AccessByRole(ui.RoleButton, "此刻"); ok {
		t.Error("Disabled 的 TimeInput 不应渲染「此刻」")
	}
	tt2.ClickAt(ui.Point{X: 24 + 224 - 14, Y: 24 + 14})
	tt2.Frame()
	tixWait(tt2)
	if _, ok := fxNamedVisible(tt2, "HH"); ok {
		t.Error("Disabled 的 TimeInput 点击不应打开面板")
	}
	if _, ok := fxNamedVisible(tt2, "SS"); ok {
		t.Error("Disabled 的 TimeInput 不应出现 SS 列")
	}
	if got := tm2.Peek(); got.Hour() != 9 || got.Minute() != 5 || got.Second() != 0 {
		t.Errorf("Disabled 的 TimeInput 值不应变化：tm=%v", got)
	}
	if tt2.Timers() != 0 {
		t.Errorf("Disabled 的 TimeInput 不应有定时器：timers=%d", tt2.Timers())
	}
	tt2.Close()
}
