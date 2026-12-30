package ant_test

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (mti prefix: TimeInput more tests) ----------

// mtiBuild 建一个标准窗口：浅色主题、24 边距、当前时间输入带 AriaLabel「开始时间」。
func mtiBuild(t *testing.T, tm *ui.Signal[time.Time], opts ...ant.ControlOption) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, append([]ant.ControlOption{ant.AriaLabel("开始时间")}, opts...)...)
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	return tt
}

// mtiOpt 取某列里的可见选项（不存在直接 fatal）。
func mtiOpt(t *testing.T, tt *ui.Tester, colName, name string) ui.AccessInfo {
	t.Helper()
	col := tixCol(t, tt, colName)
	o, ok := tixOpt(tt, col, name)
	if !ok {
		t.Fatalf("%s 列找不到选项 %q（列 bounds=%+v）", colName, name, col.Bounds)
	}
	return o
}

// mtiSel 断言某列选项的选中态。
func mtiSel(t *testing.T, tt *ui.Tester, colName, name string, want bool) ui.AccessInfo {
	t.Helper()
	o := mtiOpt(t, tt, colName, name)
	if o.Selected != want {
		t.Errorf("%s 列 %q Selected=%v，want %v", colName, name, o.Selected, want)
	}
	return o
}

// mtiDisabled 断言某列选项的 AccessDisabled。
func mtiDisabled(t *testing.T, tt *ui.Tester, colName, name string, want bool) ui.AccessInfo {
	t.Helper()
	o := mtiOpt(t, tt, colName, name)
	if o.Disabled != want {
		t.Errorf("%s 列 %q Disabled=%v，want %v", colName, name, o.Disabled, want)
	}
	return o
}

// mtiClick 点某列选项并跑一帧。
func mtiClick(t *testing.T, tt *ui.Tester, colName, name string) {
	t.Helper()
	tt.ClickAt(fxCenterOf(mtiOpt(t, tt, colName, name)))
	tt.Frame()
}

// mtiButton 取指定可访问名的 RoleButton。
func mtiButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("找不到按钮 %q", name)
	}
	return b
}

// mtiClickButton 点按钮并跑一帧。
func mtiClickButton(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	tt.ClickAt(fxCenterOf(mtiButton(t, tt, name)))
	tt.Frame()
}

// mtiTabTo 用 Tab 走到指定按钮聚焦（面板内按钮在列之后）。
func mtiTabTo(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for i := 0; i < 12; i++ {
		if b, ok := tt.AccessByRole(ui.RoleButton, name); ok && b.Focused {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatalf("Tab 无法聚焦按钮 %q", name)
}

// mtiExpanded 返回时钟按钮是否报告 expanded。
func mtiExpanded(tt *ui.Tester, label string) bool {
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	return ok && b.Expanded
}

// mtiAllExcept 返回 0..max 中除 keep 外的全部值，供「只允许某值」的禁用回调。
func mtiAllExcept(max int, keep ...int) []int {
	allowed := map[int]bool{}
	for _, k := range keep {
		allowed[k] = true
	}
	out := make([]int, 0, max+1)
	for v := 0; v <= max; v++ {
		if !allowed[v] {
			out = append(out, v)
		}
	}
	return out
}

// mtiCapture 取默认 / 指定选项下窗口整图（opened 时等面板动画与 reveal 落定）。
func mtiCapture(t *testing.T, tok *ant.AntToken, opened bool, opts ...ant.ControlOption) (uint32, []byte) {
	t.Helper()
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	tt := ui.NewTester(func() {
		ant.Apply(tok)
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, append([]ant.ControlOption{ant.AriaLabel("开始时间")}, opts...)...)
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if opened {
		tixOpenPanel(t, tt, "开始时间")
	} else {
		tt.Frame()
	}
	img := append([]byte(nil), tt.Image().Pix...)
	h := crc32.ChecksumIEEE(img)
	tt.Close()
	return h, img
}

// ---------- 1. 默认整图 hash 零变化 + 新禁用的 nil / 零效果等价 ----------

// TestTimeInputMoreDefaultPixelHashes：改动前采集的整图 CRC32（标准/紧凑 ×
// 字段关闭 / 默认面板打开 / ShowNow 页脚打开）全部保持不变；显式传 nil 的
// 三个禁用回调与默认整图逐字节相同，NeedConfirm 默认关闭也不改变字段与面板。
func TestTimeInputMoreDefaultPixelHashes(t *testing.T) {
	std := ant.Light()
	cmp := ant.Light(ant.WithDensity(ant.Compact))

	t.Run("closed", func(t *testing.T) {
		if h, _ := mtiCapture(t, std, false); h != 0xa8ecad11 {
			t.Errorf("标准字段关闭整图 hash=%08x，want a8ecad11", h)
		}
		if h, _ := mtiCapture(t, cmp, false); h != 0xd436e59d {
			t.Errorf("紧凑字段关闭整图 hash=%08x，want d436e59d", h)
		}
		if h, _ := mtiCapture(t, std, false, ant.TimeInputNeedConfirm(),
			ant.TimeInputDisabledHours(nil), ant.TimeInputDisabledMinutes(nil),
			ant.TimeInputDisabledSeconds(nil)); h != 0xa8ecad11 {
			t.Errorf("NeedConfirm 未打开面板时字段 hash=%08x，want a8ecad11（字段不变）", h)
		}
	})

	t.Run("open-default", func(t *testing.T) {
		if h, _ := mtiCapture(t, std, true); h != 0x2398f4e5 {
			t.Errorf("标准默认面板整图 hash=%08x，want 2398f4e5", h)
		}
		if h, _ := mtiCapture(t, cmp, true); h != 0xb28b5a58 {
			t.Errorf("紧凑默认面板整图 hash=%08x，want b28b5a58", h)
		}
		_, def := mtiCapture(t, std, true)
		_, nilOpts := mtiCapture(t, std, true,
			ant.TimeInputDisabledHours(nil), ant.TimeInputDisabledMinutes(nil),
			ant.TimeInputDisabledSeconds(nil))
		if !bytes.Equal(def, nilOpts) {
			t.Error("三个 nil 禁用回调应等价未传：默认面板整图逐字节不一致")
		}
	})

	t.Run("open-now", func(t *testing.T) {
		if h, _ := mtiCapture(t, std, true, ant.TimeInputShowNow()); h != 0xe579b057 {
			t.Errorf("标准 ShowNow 面板整图 hash=%08x，want e579b057", h)
		}
		if h, _ := mtiCapture(t, cmp, true, ant.TimeInputShowNow()); h != 0x6b6c70c3 {
			t.Errorf("紧凑 ShowNow 面板整图 hash=%08x，want 6b6c70c3", h)
		}
	})
}

// ---------- 2. 新选项只被 TimeInput 读取 + nil 回调等价未传 ----------

// TestTimeInputMoreOptionsScopedToTimeInput：NeedConfirm 与禁用回调传给 Button /
// DateInput 不产生任何效果；nil 禁用回调的 TimeInput 与未传时面板一致；同视图
// 里的另一个未配置 TimeInput 仍是旧两列、无页脚、无禁用。
func TestTimeInputMoreOptionsScopedToTimeInput(t *testing.T) {
	tmOn := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	tmOff := ui.NewSignal(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
	date := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	clicked := 0
	opts := []ant.ControlOption{
		ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(), ant.TimeInputShowNow(),
		ant.TimeInputSteps(5, 15, 10),
		ant.TimeInputDisabledHours(func() []int { return mtiAllExcept(23, 0) }),
		ant.TimeInputDisabledMinutes(func(int) []int { return mtiAllExcept(59) }),
		ant.TimeInputDisabledSeconds(func(int, int) []int { return mtiAllExcept(59) }),
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
			ant.Button("保存", append(append([]ant.ControlOption{}, opts...), ant.OnClick(func() { clicked++ }))...)
			ant.DateInput(date, append([]ant.ControlOption{ant.AriaLabel("日期")}, opts...)...)
			ant.TimeInput(tmOn, append([]ant.ControlOption{ant.AriaLabel("甲")}, opts...)...)
			ant.TimeInput(tmOff, ant.AriaLabel("乙"))
		})
	}, 440, 280)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点击携带新 TimeInput 选项的 Button 失败：%v", err)
	}
	tt.Frame()
	if clicked != 1 {
		t.Errorf("Button 应照常可点：clicked=%d，want 1", clicked)
	}
	for _, name := range []string{"此刻", "取消", "确定"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
			t.Errorf("未打开 TimeInput 面板时不应出现 %q 按钮", name)
		}
	}
	if _, ok := fxNamedVisible(tt, "HH"); ok {
		t.Error("未打开 TimeInput 面板时不应出现 HH 列")
	}

	// 只打开甲：三列 + 此刻/取消/确定，且禁用回调生效（小时仅 00 可用）。
	tixOpenPanel(t, tt, "甲")
	for _, name := range []string{"SS", "HH", "MM"} {
		if _, ok := fxNamedVisible(tt, name); !ok {
			t.Errorf("甲 应显示 %s 列", name)
		}
	}
	for _, name := range []string{"此刻", "取消", "确定"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); !ok {
			t.Errorf("甲 应显示 %q 按钮", name)
		}
	}
	mtiDisabled(t, tt, "HH", "00", false)
	mtiDisabled(t, tt, "HH", "05", true)
	tixCloseByClock(t, tt, "甲")

	// 打开未配置的乙：仍是默认两列、无任何页脚按钮、无禁用。
	tixOpenPanel(t, tt, "乙")
	if _, ok := fxNamedVisible(tt, "SS"); ok {
		t.Error("未配置的乙 不应显示 SS 列")
	}
	for _, name := range []string{"此刻", "取消", "确定"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
			t.Errorf("未配置的乙 不应显示 %q", name)
		}
	}
	if o := mtiOpt(t, tt, "HH", "09"); o.Disabled {
		t.Error("未配置的乙 小时 09 不应被禁用（选项跨控件泄漏）")
	}
	tt.Close()
}

// ---------- 3. NeedConfirm：点列只改草稿，确定写回一次并关闭 ----------

// TestTimeInputMoreNeedConfirmDraftThenOK：开启 NeedConfirm 后点小时 / 分钟只改
// 草稿选中态，不写 tm、不调 OnChange、面板保持打开；此时「确定」可用。点「确定」
// 才按旧规则写回（保留日期、秒、纳秒），OnChange 一次并关闭；重开选中态跟随新
// tm。草稿模式下点分钟（旧规则中的提交列）也不会提交关闭。
func TestTimeInputMoreNeedConfirmDraftThenOK(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local)
	tm := ui.NewSignal(base)
	fired := 0
	tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tixOpenPanel(t, tt, "开始时间")
	mtiSel(t, tt, "HH", "14", true)
	mtiSel(t, tt, "MM", "30", true)
	okBtn := mtiButton(t, tt, "确定")
	if okBtn.Disabled {
		t.Fatal("草稿等于当前值时「确定」应可用")
	}

	mtiClick(t, tt, "HH", "13")
	if got := tm.Peek(); !got.Equal(base) || fired != 0 {
		t.Fatalf("点小时后不应写 tm / 回调：tm=%v fired=%d", got, fired)
	}
	if !mtiExpanded(tt, "开始时间") {
		t.Fatal("NeedConfirm 点小时后应保持面板打开")
	}
	mtiSel(t, tt, "HH", "13", true)
	mtiSel(t, tt, "MM", "30", true)

	mtiClick(t, tt, "MM", "31")
	if got := tm.Peek(); !got.Equal(base) || fired != 0 {
		t.Fatalf("点分钟后不应写 tm / 回调（旧规则才提交关闭）：tm=%v fired=%d", got, fired)
	}
	if !mtiExpanded(tt, "开始时间") {
		t.Fatal("NeedConfirm 点分钟后应保持面板打开")
	}
	mtiSel(t, tt, "HH", "13", true)
	mtiSel(t, tt, "MM", "31", true)
	if _, ok := tt.AccessByRole(ui.RoleButton, "确定"); !ok {
		t.Fatal("点选后「确定」应仍在")
	}

	mtiClickButton(t, tt, "确定")
	tixWait(tt)
	got := tm.Peek()
	want := time.Date(2026, 11, 27, 13, 31, 45, 123456789, time.Local)
	if !got.Equal(want) {
		t.Errorf("确定后 tm=%v，want %v", got, want)
	}
	if fired != 1 {
		t.Errorf("确定写回应只回调一次：fired=%d", fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("确定后应关闭面板")
	}
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("关闭落定后不应残留定时器 / 帧请求：timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
	}

	// 重新打开：草稿 = 当前 tm，选中 13:31。
	tixOpenPanel(t, tt, "开始时间")
	mtiSel(t, tt, "HH", "13", true)
	mtiSel(t, tt, "MM", "31", true)
	if b := mtiButton(t, tt, "确定"); b.Disabled {
		t.Error("重开后草稿等于当前值，「确定」应可用")
	}
}

// ---------- 4. NeedConfirm：确定无变化仍关闭、不回调 ----------

// TestTimeInputMoreNeedConfirmOKNoChange：不动草稿直接点「确定」或点已选中的同值
// 项再点「确定」：tm 不变、OnChange 0 次、面板仍关闭；重开正常。
func TestTimeInputMoreNeedConfirmOKNoChange(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
	tm := ui.NewSignal(base)
	fired := 0
	tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.OnChange(func() { fired++ }))
	defer tt.Close()

	tixOpenPanel(t, tt, "开始时间")
	mtiClickButton(t, tt, "确定")
	tixWait(tt)
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Errorf("无变化点确定不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("无变化点确定仍应关闭面板")
	}

	tixOpenPanel(t, tt, "开始时间")
	mtiClick(t, tt, "HH", "14") // 同值选中项
	mtiClick(t, tt, "MM", "30")
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("同值点选不应写 tm / 回调：tm=%v fired=%d", tm.Peek(), fired)
	}
	mtiClickButton(t, tt, "确定")
	tixWait(tt)
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Errorf("同值点选后确定不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("同值点选后确定仍应关闭面板")
	}
}

// ---------- 5. NeedConfirm：取消 / Esc / 外部点击 / 再点时钟都丢弃草稿 ----------

// TestTimeInputMoreNeedConfirmDiscardPaths：四种丢弃路径都只关面板、不写 tm、不
// 回调；重新打开时草稿回到当前 tm（选中 14:30 而非曾点选的 13:31）。
func TestTimeInputMoreNeedConfirmDiscardPaths(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local)
	paths := []struct {
		name string
		drop func(*testing.T, *ui.Tester)
	}{
		{"cancel-button", func(t *testing.T, tt *ui.Tester) { mtiClickButton(t, tt, "取消") }},
		{"escape-on-list", func(t *testing.T, tt *ui.Tester) { tt.Key(0, ui.KeyEscape) }},
		{"outside-click", func(t *testing.T, tt *ui.Tester) {
			tt.ClickAt(ui.Point{X: 5, Y: 5})
			tt.Frame()
		}},
		{"clock-toggle", func(t *testing.T, tt *ui.Tester) { tixCloseByClock(t, tt, "开始时间") }},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			tm := ui.NewSignal(base)
			fired := 0
			tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(),
				ant.TimeInputShowSecond(), ant.OnChange(func() { fired++ }))
			defer tt.Close()
			tixOpenPanel(t, tt, "开始时间")
			mtiClick(t, tt, "HH", "13")
			mtiClick(t, tt, "MM", "31")
			mtiClick(t, tt, "SS", "44") // 点秒也只改草稿（NeedConfirm 下不提交）
			if !tm.Peek().Equal(base) || fired != 0 {
				t.Fatalf("丢弃前草稿点选不应写值：tm=%v fired=%d", tm.Peek(), fired)
			}
			mtiSel(t, tt, "HH", "13", true)
			mtiSel(t, tt, "MM", "31", true)
			mtiSel(t, tt, "SS", "44", true)

			p.drop(t, tt)
			tixWait(tt)
			if !tm.Peek().Equal(base) || fired != 0 {
				t.Errorf("%s 后不应写 tm / 回调：tm=%v fired=%d", p.name, tm.Peek(), fired)
			}
			if mtiExpanded(tt, "开始时间") {
				t.Errorf("%s 后应关闭面板", p.name)
			}

			// 重新打开：草稿重新初始化为当前 tm（14:30:45）。
			tixOpenPanel(t, tt, "开始时间")
			mtiSel(t, tt, "HH", "14", true)
			mtiSel(t, tt, "MM", "30", true)
			mtiSel(t, tt, "SS", "45", true)
			mtiSel(t, tt, "HH", "13", false)
		})
	}
}

// ---------- 6. NeedConfirm：键盘只改草稿、列切换 / Enter / 焦点 / ARIA ----------

// TestTimeInputMoreNeedConfirmKeyboardAndEnter：ShowSecond 三列下 ↑↓ 只移动草稿
// （tm / OnChange 不变），←→ 换列，选项 AccessSelected 与聚焦列 ActiveDescendant
// 都跟随草稿；非末列 Enter 换列，末列 Enter 不再关闭而是聚焦「确定」；在「确定」
// 上 Enter 才写回一次并关闭（保留纳秒）。Esc 丢弃键盘改出的草稿。
func TestTimeInputMoreNeedConfirmKeyboardAndEnter(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local)
	tm := ui.NewSignal(base)
	fired := 0
	tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "14", true)
	if _, ok := tt.AccessByRole(ui.RoleButton, "确定"); !ok {
		t.Fatal("NeedConfirm 应显示「确定」按钮")
	}
	okBtn := mtiButton(t, tt, "确定")
	if okBtn.Focused {
		t.Error("打开面板时焦点应在 HH 列，不应被「确定」抢走")
	}

	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("↑↓ 草稿模式不应写 tm / 回调：tm=%v fired=%d", tm.Peek(), fired)
	}
	tixSel(t, tt, "HH", "15", true)
	tixSel(t, tt, "MM", "30", false)
	tixSel(t, tt, "SS", "45", false)

	tt.Key(0, ui.KeyUp)
	tt.Frame()
	tixSel(t, tt, "HH", "14", true)

	// → 换到分钟列：焦点与 ActiveDescendant 跟随当前草稿选中项。
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tixSel(t, tt, "HH", "14", false)
	tixSel(t, tt, "MM", "30", true)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tixSel(t, tt, "MM", "31", true)
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("分钟列 ↑↓ 也不应写 tm：tm=%v fired=%d", tm.Peek(), fired)
	}

	// Enter 非末列：MM → SS。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tixSel(t, tt, "MM", "31", false)
	tixSel(t, tt, "SS", "45", true)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tixSel(t, tt, "SS", "46", true)
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("秒列 ↑↓ 不应写 tm：tm=%v fired=%d", tm.Peek(), fired)
	}

	// 末列 Enter：不关闭、不提交，聚焦「确定」。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !mtiExpanded(tt, "开始时间") {
		t.Fatal("NeedConfirm 末列 Enter 不应关闭面板")
	}
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("末列 Enter 不应提交：tm=%v fired=%d", tm.Peek(), fired)
	}
	if b := mtiButton(t, tt, "确定"); !b.Focused {
		t.Error("末列 Enter 应把焦点移到「确定」按钮")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tixWait(tt)
	want := time.Date(2026, 11, 27, 14, 31, 46, 123456789, time.Local)
	if !tm.Peek().Equal(want) {
		t.Errorf("「确定」按 Enter 后 tm=%v，want %v", tm.Peek(), want)
	}
	if fired != 1 {
		t.Errorf("「确定」按 Enter 应回调一次：fired=%d", fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("「确定」提交后应关闭面板")
	}

	// 重开：选中的是已提交的 14:31:46；键盘改草稿后 Esc 丢弃。
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "14", true)
	mtiSel(t, tt, "MM", "31", true)
	mtiSel(t, tt, "SS", "46", true)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tixSel(t, tt, "HH", "15", true)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tixWait(tt)
	if !tm.Peek().Equal(want) || fired != 1 {
		t.Errorf("Esc 丢弃草稿不应写 tm / 回调：tm=%v fired=%d", tm.Peek(), fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("Esc 应关闭面板")
	}
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "14", true)
	// NeedConfirm 下 Home / End 也可用于草稿跳转（默认无新选项时仍不处理）。
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	mtiSel(t, tt, "HH", "23", true)
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	mtiSel(t, tt, "HH", "00", true)
	if !tm.Peek().Equal(want) || fired != 1 {
		t.Errorf("NeedConfirm 的 Home / End 只改草稿：tm=%v fired=%d", tm.Peek(), fired)
	}
}

// ---------- 7. NeedConfirm：按钮 Tab 顺序 / Enter / Space / 与此刻顺序 ----------

// TestTimeInputMoreNeedConfirmButtonsTabOrder：ShowNow+NeedConfirm 页脚从左到右
// 此刻 → 取消 → 确定，Tab 也按此顺序到按钮；焦点在「取消」上按 Space 丢弃草稿
// 关闭；在「确定」上按 Enter 或 Space 都写回一次并关闭；按钮不抢打开时 HH 焦点。
func TestTimeInputMoreNeedConfirmButtonsTabOrder(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
	tm := ui.NewSignal(base)
	fired := 0
	tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowNow(),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tixOpenPanel(t, tt, "开始时间")
	tixSel(t, tt, "HH", "14", true)
	for _, name := range []string{"此刻", "取消", "确定"} {
		if b := mtiButton(t, tt, name); b.Focused {
			t.Errorf("打开面板时按钮 %q 不应抢焦点", name)
		}
	}

	// Tab 顺序：此刻 → 取消 → 确定。
	var order []string
	for i := 0; i < 14 && len(order) < 3; i++ {
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Focused {
				switch a.Name {
				case "此刻", "取消", "确定":
					if len(order) == 0 || order[len(order)-1] != a.Name {
						order = append(order, a.Name)
					}
				}
				break
			}
		}
		if len(order) >= 3 {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	wantOrder := []string{"此刻", "取消", "确定"}
	if len(order) != len(wantOrder) || order[0] != wantOrder[0] || order[1] != wantOrder[1] || order[2] != wantOrder[2] {
		t.Errorf("页脚 Tab 顺序=%v，want %v", order, wantOrder)
	}

	// 草稿改动后 Tab 到「取消」按 Space：丢弃、不写、不回调、关闭。
	mtiClick(t, tt, "HH", "13")
	mtiTabTo(t, tt, "取消")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tixWait(tt)
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Errorf("Space 激活取消不应写 tm / 回调：tm=%v fired=%d", tm.Peek(), fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("取消按钮应关闭面板")
	}

	// 草稿改动后 Tab 到「确定」按 Enter：写回一次并关闭。
	tixOpenPanel(t, tt, "开始时间")
	mtiSel(t, tt, "HH", "14", true)
	mtiClick(t, tt, "HH", "13")
	mtiTabTo(t, tt, "确定")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tixWait(tt)
	want := time.Date(2026, 11, 27, 13, 30, 0, 0, time.Local)
	if !tm.Peek().Equal(want) || fired != 1 {
		t.Errorf("Enter 激活确定：tm=%v fired=%d，want %v / 1", tm.Peek(), fired, want)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("确定按钮应关闭面板")
	}

	// 「确定」也支持 Space。
	tixOpenPanel(t, tt, "开始时间")
	mtiClick(t, tt, "HH", "12")
	mtiTabTo(t, tt, "确定")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tixWait(tt)
	want2 := time.Date(2026, 11, 27, 12, 30, 0, 0, time.Local)
	if !tm.Peek().Equal(want2) || fired != 2 {
		t.Errorf("Space 激活确定：tm=%v fired=%d，want %v / 2", tm.Peek(), fired, want2)
	}
}

// ---------- 8. NeedConfirm + ShowNow：此刻立即写值并关闭（核实的上游行为） ----------

// TestTimeInputMoreNeedConfirmShowNowCommitsImmediately：rc-picker 1.17.0 的
// onNow 走 onPresetSubmit → triggerSubmitChange，不经过 needConfirm 草稿。因此
// NeedConfirm 下先点小时改草稿（tm 不变），再点「此刻」仍立即写入当前时刻、保留
// 日期 / location、纳秒归零、OnChange 一次并关闭；草稿被丢弃，重开选中新 tm。
func TestTimeInputMoreNeedConfirmShowNowCommitsImmediately(t *testing.T) {
	loc := tixLoc("UTC-0500", -5*3600)
	base := time.Date(2024, 2, 29, 8, 15, 22, 987654321, loc)
	tm := ui.NewSignal(base)
	fired := 0
	tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowNow(),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tixOpenPanel(t, tt, "开始时间")
	mtiSel(t, tt, "HH", "08", true)
	mtiSel(t, tt, "MM", "15", true)
	mtiClick(t, tt, "HH", "09")
	mtiClick(t, tt, "MM", "16")
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("此刻前草稿点选不应写值：tm=%v fired=%d", tm.Peek(), fired)
	}
	mtiSel(t, tt, "HH", "09", true)
	mtiSel(t, tt, "MM", "16", true)

	before := time.Now()
	mtiClickButton(t, tt, "此刻")
	after := time.Now()
	got := tm.Peek()
	if fired != 1 {
		t.Errorf("NeedConfirm 下点此刻应立即 OnChange 一次：fired=%d", fired)
	}
	tixInWindow(t, got, base, loc, before, after, nil)
	if got.Nanosecond() != 0 {
		t.Errorf("此刻应纳秒归零：got=%d", got.Nanosecond())
	}
	tixWait(tt)
	if mtiExpanded(tt, "开始时间") {
		t.Error("NeedConfirm 下点此刻应立即关闭面板")
	}

	// 重开：草稿 = 新的当前 tm，而不是曾点选的 09:16。
	tixOpenPanel(t, tt, "开始时间")
	mtiSel(t, tt, "HH", fmt.Sprintf("%02d", got.Hour()), true)
	mtiSel(t, tt, "MM", fmt.Sprintf("%02d", got.Minute()), true)
	// 重开后不动草稿直接确定：草稿已归位到新 tm，无变化关闭且不回调。
	mtiClickButton(t, tt, "确定")
	tixWait(tt)
	if !tm.Peek().Equal(got) || fired != 1 {
		t.Errorf("此刻后重开并直接确定不应再写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("重开后确定应关闭")
	}
}

// ---------- 9. NeedConfirm + ShowSecond / Steps（含零值、与 Now 组合） ----------

// TestTimeInputMoreNeedConfirmWithShowSecondSteps：Steps 下草稿初始为当前 tm 向下
// 对齐的候选（14:31:45.123456789 → 10:30:40）；点分钟 / 秒只改草稿，
// 「确定」写回时保留纳秒；零值直接确定以今天日期承载 00:00:00；NeedConfirm +
// ShowNow + Steps 时「此刻」立即写入并按步进对齐。
func TestTimeInputMoreNeedConfirmWithShowSecondSteps(t *testing.T) {
	t.Run("draft-steps-write", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 31, 45, 123456789, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(),
			ant.TimeInputSteps(5, 15, 10), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "HH", "10", true)
		mtiSel(t, tt, "MM", "30", true)
		mtiSel(t, tt, "SS", "40", true)

		mtiClick(t, tt, "MM", "45")
		mtiClick(t, tt, "SS", "20")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("点选分钟 / 秒不应写 tm：tm=%v fired=%d", tm.Peek(), fired)
		}
		mtiSel(t, tt, "HH", "10", true)
		mtiSel(t, tt, "MM", "45", true)
		mtiSel(t, tt, "SS", "20", true)

		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		want := time.Date(2026, 11, 27, 10, 45, 20, 123456789, time.Local)
		if !tm.Peek().Equal(want) || fired != 1 {
			t.Errorf("确定后 tm=%v fired=%d，want %v / 1", tm.Peek(), fired, want)
		}
	})

	t.Run("zero-value-ok", func(t *testing.T) {
		today := time.Now()
		tm := ui.NewSignal(time.Time{})
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(),
			ant.TimeInputSteps(5, 15, 10), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "HH", "00", true)
		mtiSel(t, tt, "MM", "00", true)
		mtiSel(t, tt, "SS", "00", true)
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		got := tm.Peek()
		if got.IsZero() || got.Year() != today.Year() || got.Month() != today.Month() || got.Day() != today.Day() {
			t.Fatalf("零值确定应以今天日期承载：got=%v", got)
		}
		if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 || got.Nanosecond() != 0 {
			t.Errorf("零值确定应写 00:00:00 / nsec 0：got=%v nsec=%d", got, got.Nanosecond())
		}
		if got.Location() != time.Local {
			t.Errorf("零值确定 location=%v，want Local", got.Location())
		}
		if fired != 1 {
			t.Errorf("零值确定应回调一次：fired=%d", fired)
		}
	})

	t.Run("now-with-needconfirm-steps-seconds", func(t *testing.T) {
		loc := tixLoc("UTC+0800", 8*3600)
		base := time.Date(2023, 6, 15, 10, 0, 0, 0, loc)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(), ant.TimeInputShowNow(),
			ant.TimeInputSteps(5, 15, 10), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "HH", "15")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatal("此刻前草稿点选不应写值")
		}
		before := time.Now()
		mtiClickButton(t, tt, "此刻")
		after := time.Now()
		got := tm.Peek()
		if fired != 1 {
			t.Errorf("NeedConfirm+Now+Steps 应立即回调一次：fired=%d", fired)
		}
		if got.Location() != loc || got.Year() != base.Year() || got.Month() != base.Month() || got.Day() != base.Day() {
			t.Errorf("Now 应保留原日期与 location：got=%v", got)
		}
		aligned := false
		for _, ref := range []time.Time{before.In(loc), after.In(loc)} {
			want := tixTimeWith(base, mtiFloorStep(ref.Hour(), 5), mtiFloorStep(ref.Minute(), 15), mtiFloorStep(ref.Second(), 10), 0, loc)
			if got.Equal(want) {
				aligned = true
			}
		}
		if !aligned {
			t.Errorf("Now+Steps 写入 %v 不在窗口内按步进对齐的候选（时5/分15/秒10）", got)
		}
		tixWait(tt)
		if mtiExpanded(tt, "开始时间") {
			t.Error("NeedConfirm+Now 应立即关闭")
		}
	})
}

func mtiFloorStep(v, step int) int { return v - v%step }

// ---------- 10. 禁用小时：置灰过滤 / 点击忽略 / 键盘跳过 Home End ----------

// TestTimeInputMoreDisabledHoursAndKeyboard：禁用小时在 Steps 全候选之后置灰
// （仍可见、AccessDisabled），越界 / 负数 / 重复忽略；默认模式下点禁用项不写、
// 不回调；点可用项仍按旧规则（小时保持打开、分钟提交关闭）。键盘 ↑↓ / Home /
// End 跳过禁用项（默认无禁用回调时 Home / End 不改变旧行为）。
func TestTimeInputMoreDisabledHoursAndKeyboard(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
	t.Run("click", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputDisabledHours(func() []int { return []int{0, 1, 5, 13, 24, -1, 5} }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 初始滚动居中在当前小时 14：可见区里 13 禁用（仍可见、置灰），12 / 14 可用。
		mtiDisabled(t, tt, "HH", "13", true)
		mtiDisabled(t, tt, "HH", "12", false)
		mtiDisabled(t, tt, "HH", "14", false)
		if _, ok := tixOpt(tt, tixCol(t, tt, "HH"), "24"); ok {
			t.Error("回调返回的越界值 24 不应生成候选")
		}
		mtiSel(t, tt, "HH", "14", true)

		mtiClick(t, tt, "HH", "13")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("点禁用小时不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		mtiSel(t, tt, "HH", "14", true)

		mtiClick(t, tt, "HH", "12")
		if got := tm.Peek(); got.Hour() != 12 || got.Minute() != 30 || fired != 1 {
			t.Fatalf("点可用小时 12 应写 12:30 / fired 1：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("无秒列点小时应保持打开")
		}
		mtiSel(t, tt, "HH", "12", true)

		mtiClick(t, tt, "MM", "31")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 12 || got.Minute() != 31 || fired != 2 {
			t.Errorf("点分钟仍应提交 12:31 / fired 2：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点分钟应提交关闭")
		}
	})

	t.Run("keyboard-skip", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 4, 30, 0, 0, time.Local))
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputDisabledHours(func() []int { return []int{0, 1, 5, 13, 24, -1, 5, 24, 60} }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "HH", "04", true)

		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 6 || got.Minute() != 30 || fired != 1 {
			t.Fatalf("↓ 应跳过禁用 05 到 06：tm=%v fired=%d", got, fired)
		}
		tixSel(t, tt, "HH", "06", true)

		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 4 || fired != 2 {
			t.Fatalf("↑ 应跳过禁用 05 回 04：tm=%v fired=%d", got, fired)
		}

		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 2 || fired != 3 {
			t.Fatalf("Home 应跳到第一个可用小时 02（跳过 00/01）：tm=%v fired=%d", got, fired)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 23 || fired != 4 {
			t.Fatalf("End 应跳到最后一个可用小时 23：tm=%v fired=%d", got, fired)
		}
		tixSel(t, tt, "HH", "23", true)
	})

	t.Run("home-end-unchanged-without-disabled", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := mtiBuild(t, tm)
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 15 {
			t.Fatalf("旧行为 ↓：hour=%d，want 15", got.Hour())
		}
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 15 {
			t.Errorf("未配置禁用时段时 Home 不应改变旧键盘行为：hour=%d，want 15", got.Hour())
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if got := tm.Peek(); got.Hour() != 15 {
			t.Errorf("未配置禁用时段时 End 不应改变旧键盘行为：hour=%d，want 15", got.Hour())
		}
	})
}

// ---------- 11. 禁用分钟：按小时取值 / 置灰 / 向下对齐 / 键盘跳过 ----------

// TestTimeInputMoreDisabledMinutesAndCascade：disabledMinutes 收到当前小时；禁用
// 分钟置灰且点击无效；点可用分钟仍提交关闭；改小时后当前分钟若对新小时禁用，
// 按 findValidateTime 向下对齐到不大于它的最大可用候选；键盘跳过；Home / End。
func TestTimeInputMoreDisabledMinutesAndCascade(t *testing.T) {
	disabledMin := func(h int) []int {
		switch h {
		case 14:
			return []int{20, 21, 23, 31, 60, -1, 23}
		case 15:
			return []int{29, 30}
		}
		return nil
	}
	t.Run("click-and-cascade", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputDisabledMinutes(disabledMin), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 初始滚动居中 30：可见区里 31 禁用（仍可见、置灰），29 / 30 可用。
		mtiDisabled(t, tt, "MM", "31", true)
		mtiDisabled(t, tt, "MM", "29", false)
		mtiDisabled(t, tt, "MM", "30", false)
		mtiSel(t, tt, "MM", "30", true)

		mtiClick(t, tt, "MM", "31")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("点禁用分钟不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		mtiSel(t, tt, "MM", "30", true)

		mtiClick(t, tt, "MM", "29")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 29 || fired != 1 {
			t.Fatalf("点可用分钟 29 应写 14:29 / fired 1：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点分钟应提交关闭")
		}

		// 重开：14:29；点小时 15，分钟 29 对 15 禁用 → 向下对齐到 28（小时保持打开）。
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "HH", "14", true)
		mtiSel(t, tt, "MM", "29", true)
		mtiClick(t, tt, "HH", "15")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 28 || fired != 2 {
			t.Errorf("点小时 15 应写 15:28 / fired 2：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("点小时应保持打开")
		}
	})

	t.Run("hour-change-cascade-down", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputDisabledMinutes(disabledMin), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "MM", "30", true)
		mtiClick(t, tt, "HH", "15")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 28 || fired != 1 {
			t.Errorf("小时 15 禁用分钟 29/30 时应向下对齐到 28：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("点小时应保持打开")
		}
		mtiSel(t, tt, "HH", "15", true)
		mtiSel(t, tt, "MM", "28", true)
	})

	t.Run("keyboard-skip", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 22, 0, 0, time.Local))
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputDisabledMinutes(disabledMin), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		tt.Key(0, ui.KeyRight) // HH → MM
		tt.Frame()
		tixSel(t, tt, "MM", "22", true)
		mtiDisabled(t, tt, "MM", "23", true)
		mtiDisabled(t, tt, "MM", "24", false)

		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := tm.Peek(); got.Minute() != 24 || fired != 1 {
			t.Fatalf("↓ 应跳过禁用 23 到 24：tm=%v fired=%d", got, fired)
		}
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if got := tm.Peek(); got.Minute() != 22 || fired != 2 {
			t.Fatalf("↑ 应跳过禁用 23 回 22：tm=%v fired=%d", got, fired)
		}
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if got := tm.Peek(); got.Minute() != 0 || fired != 3 {
			t.Errorf("分钟列 Home 应到 00：tm=%v fired=%d", got, fired)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if got := tm.Peek(); got.Minute() != 59 || fired != 4 {
			t.Errorf("分钟列 End 应到 59：tm=%v fired=%d", got, fired)
		}
	})
}

// ---------- 12. 禁用秒：按 (时,分) 取值 / 级联 / 仅开启秒列时生效 / 键盘跳过 ----------

// TestTimeInputMoreDisabledSecondsAndVisibility：disabledSeconds(hour, minute)
// 只对秒列生效。默认模式点秒 / 分钟仍提交关闭；改分钟使当前秒对新分钟禁用时
// 向下对齐；未开秒列时秒回调被忽略（秒与纳秒保持原样）；键盘跳过禁用秒。
func TestTimeInputMoreDisabledSecondsAndVisibility(t *testing.T) {
	t.Run("click-cascade", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputShowSecond(),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if h == 14 && m == 30 {
					return []int{45, 46, 59, -1, 60, 45}
				}
				if h == 14 && m == 31 {
					return []int{44, 45}
				}
				return nil
			}), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		for _, v := range []string{"45", "46"} {
			mtiDisabled(t, tt, "SS", v, true)
		}
		mtiDisabled(t, tt, "SS", "44", false)
		mtiDisabled(t, tt, "SS", "47", false)
		mtiSel(t, tt, "SS", "45", true) // 当前值禁用仍选中显示
		mtiClick(t, tt, "SS", "46")
		mtiClick(t, tt, "SS", "45")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("点禁用秒不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		mtiClick(t, tt, "SS", "47")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 30 || got.Second() != 47 || got.Nanosecond() != 123456789 || fired != 1 {
			t.Fatalf("点可用秒 47 应写 14:30:47 / nsec 保留 / fired 1：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点秒应提交关闭")
		}

		// 重新打开 14:30:47；点分钟 31：秒 45 对 (14,31) 禁用，则 47 可用保持。
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "SS", "47", true)
		mtiClick(t, tt, "MM", "31")
		if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 31 || got.Second() != 47 || fired != 2 {
			t.Errorf("点分钟 31 后应为 14:31:47 / fired 2：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("有秒列时点分钟应保持打开")
		}
	})

	t.Run("minute-change-cascade-down", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 987654321, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputShowSecond(),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if h == 14 && m == 31 {
					return []int{44, 45}
				}
				return nil
			}), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "SS", "45", true)
		mtiClick(t, tt, "MM", "31")
		if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 31 || got.Second() != 43 || got.Nanosecond() != 987654321 || fired != 1 {
			t.Fatalf("改分钟到 31 应把禁用秒 45 向下对齐到 43：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("有秒列时点分钟应保持打开")
		}
		// 禁用秒点击无效；可用秒 46 提交关闭。
		mtiClick(t, tt, "SS", "44")
		if tm.Peek().Second() != 43 || fired != 1 {
			t.Fatal("点禁用秒 44 不应改值")
		}
		mtiClick(t, tt, "SS", "46")
		tixWait(tt)
		if got := tm.Peek(); got.Second() != 46 || fired != 2 {
			t.Errorf("点秒 46 应提交 14:31:46 / fired 2：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点秒应关闭")
		}
	})

	t.Run("ignored-without-show-second", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputDisabledSeconds(func(h, m int) []int { return mtiAllExcept(59) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if _, ok := fxNamedVisible(tt, "SS"); ok {
			t.Fatal("未传 ShowSecond 不应出现 SS 列")
		}
		mtiClick(t, tt, "HH", "13")
		if got := tm.Peek(); got.Hour() != 13 || got.Minute() != 30 || got.Second() != 45 || got.Nanosecond() != 123456789 || fired != 1 {
			t.Fatalf("未开秒列时秒回调应被忽略：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("无秒列点小时应保持打开")
		}
		mtiClick(t, tt, "MM", "31")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 13 || got.Minute() != 31 || got.Second() != 45 || got.Nanosecond() != 123456789 || fired != 2 {
			t.Errorf("点分钟仍应保留原秒 / 纳秒：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
	})

	t.Run("keyboard-skip", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputShowSecond(),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if h == 14 && m == 30 {
					return []int{44, 45, 46}
				}
				return nil
			}), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		tixSel(t, tt, "SS", "45", true)

		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := tm.Peek(); got.Second() != 47 || fired != 1 {
			t.Fatalf("↓ 应跳过禁用 46 到 47：tm=%v fired=%d", got, fired)
		}
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if got := tm.Peek(); got.Second() != 43 || fired != 2 {
			t.Fatalf("↑ 应跳过 46/45/44 到 43：tm=%v fired=%d", got, fired)
		}
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if got := tm.Peek(); got.Second() != 0 || fired != 3 {
			t.Errorf("秒列 Home 应到 00：tm=%v fired=%d", got, fired)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if got := tm.Peek(); got.Second() != 59 || fired != 4 {
			t.Errorf("秒列 End 应到 59：tm=%v fired=%d", got, fired)
		}
	})
}

// ---------- 13. Steps + 禁用叠加 + NeedConfirm ----------

// TestTimeInputMoreDisabledStepsCombined：Steps(5,15,10) 候选之后应用禁用（10 点
// 不是小时候选故无影响，15 点的 30/45 分禁用）；NeedConfirm 下草稿初始选中
// 15:30:40 且 15/30 两列禁用、确定 Disable；点小时 05 后对齐到 05:30:40、确定
// 可用并写回（保留纳秒）；键盘 ↑ 从 15 跳到 05、↓ 回 15 时分钟 30 被禁用对齐到
// 15；Home 到 00。
func TestTimeInputMoreDisabledStepsCombined(t *testing.T) {
	base := time.Date(2026, 11, 27, 16, 32, 45, 123456789, time.Local)
	newOpts := func(fired *int) []ant.ControlOption {
		return []ant.ControlOption{
			ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(), ant.TimeInputSteps(5, 15, 10),
			ant.TimeInputDisabledHours(func() []int { return []int{10, 20, 13} }),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				if h == 15 {
					return []int{30, 45}
				}
				return nil
			}),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if h == 15 && m == 0 {
					return []int{10, 20}
				}
				return nil
			}),
			ant.OnChange(func() { *fired++ }),
		}
	}

	t.Run("candidates-and-ok", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, newOpts(&fired)...)
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 小时候选只含 5 的倍数：13 / 03 等非候选不存在。
		if _, ok := tixOpt(tt, tixCol(t, tt, "HH"), "13"); ok {
			t.Error("Steps(5,..) 下小时 13 不应是候选")
		}
		if _, ok := tixOpt(tt, tixCol(t, tt, "HH"), "03"); ok {
			t.Error("Steps(5,..) 下小时 03 不应是候选")
		}
		mtiDisabled(t, tt, "HH", "10", true)
		mtiDisabled(t, tt, "HH", "20", true)
		mtiDisabled(t, tt, "HH", "15", false)
		// 分钟候选 0/15/30/45：20 不是候选；30 对 15 点禁用。
		if _, ok := tixOpt(tt, tixCol(t, tt, "MM"), "20"); ok {
			t.Error("Steps(...,15,..) 下分钟 20 不应是候选")
		}
		mtiDisabled(t, tt, "MM", "30", true)
		mtiDisabled(t, tt, "MM", "15", false)
		// 秒候选 0,10,…40：25 非候选；40 可用（(15,30) 不匹配禁用回调）。
		if _, ok := tixOpt(tt, tixCol(t, tt, "SS"), "25"); ok {
			t.Error("Steps(...,10) 下秒 25 不应是候选")
		}
		mtiDisabled(t, tt, "SS", "40", false)
		mtiSel(t, tt, "HH", "15", true)
		mtiSel(t, tt, "MM", "30", true)
		mtiSel(t, tt, "SS", "40", true)
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Error("草稿 15:30:40 的分钟 30 对 15 点禁用，「确定」应为 Disabled")
		}
		mtiClickButton(t, tt, "确定")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("「确定」禁用时点击不应写值：tm=%v fired=%d", tm.Peek(), fired)
		}

		mtiClick(t, tt, "HH", "05")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("点小时只改草稿：tm=%v fired=%d", tm.Peek(), fired)
		}
		mtiSel(t, tt, "HH", "05", true)
		mtiSel(t, tt, "MM", "30", true)
		mtiSel(t, tt, "SS", "40", true)
		if b := mtiButton(t, tt, "确定"); b.Disabled {
			t.Fatal("05:30:40 全可用，「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		want := time.Date(2026, 11, 27, 5, 30, 40, 123456789, time.Local)
		if !tm.Peek().Equal(want) || fired != 1 {
			t.Errorf("确定后 tm=%v fired=%d，want %v / 1", tm.Peek(), fired, want)
		}
	})

	t.Run("keyboard-cascade-and-edges", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, newOpts(&fired)...)
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// ↑ 从 15 到 05（跳过候选 10 已禁用）→ 分钟 30 对 05 可用、秒 40 可用。
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		mtiSel(t, tt, "HH", "05", true)
		mtiSel(t, tt, "MM", "30", true)
		mtiSel(t, tt, "SS", "40", true)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatal("草稿键盘移动不应写 tm")
		}
		// ↓ 从 05 到 15：分钟 30 对 15 禁用 → 对齐到 15；秒 40 对 (15,15) 可用。
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		mtiSel(t, tt, "HH", "15", true)
		mtiSel(t, tt, "MM", "15", true)
		mtiSel(t, tt, "SS", "40", true)
		// Home → 00 点：分钟 15 对 00 可用（15 未禁用），秒 40 对 (0,15) 可用。
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		mtiSel(t, tt, "HH", "00", true)
		mtiSel(t, tt, "MM", "15", true)
		mtiSel(t, tt, "SS", "40", true)
		// End → 15 点（20 禁用）：分钟 15 对 15 可用。
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		mtiSel(t, tt, "HH", "15", true)
		mtiSel(t, tt, "MM", "15", true)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatal("键盘移动草稿期间 tm 不应变化")
		}
		if b := mtiButton(t, tt, "确定"); b.Disabled {
			t.Error("15:15:40 全可用，「确定」应可用")
		}
	})
}

// ---------- 14. 此刻 + 禁用 + NeedConfirm：对齐可用候选 / 全禁用不提交 ----------

// TestTimeInputMoreDisabledNowAndNeedConfirmNow：rc-picker 的 onNow 会先经
// getValidTime(now) 对齐再用 triggerSubmitChange 提交，只有提交成功才关面板。
// 本地：Now 在 Steps 对齐后再按禁用规则对齐；仅允许 10:15:20 时，NeedConfirm 下
// 点此刻立即写 10:15:20（保留日期 / location、纳秒 0）、OnChange 一次并关闭；
// 小时全禁用时点此刻不写、不回调、不关闭，随后取消关闭。
func TestTimeInputMoreDisabledNowAndNeedConfirmNow(t *testing.T) {
	t.Run("now-aligns-and-commits-with-needconfirm", func(t *testing.T) {
		base := time.Date(2024, 5, 6, 7, 8, 9, 54321, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(), ant.TimeInputShowNow(),
			ant.TimeInputSteps(5, 15, 10),
			ant.TimeInputDisabledHours(func() []int { return mtiAllExcept(23, 10) }),
			ant.TimeInputDisabledMinutes(func(h int) []int { return mtiAllExcept(59, 15) }),
			ant.TimeInputDisabledSeconds(func(h, m int) []int { return mtiAllExcept(59, 20) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Error("初始草稿 05:00:00 全禁用，「确定」应 Disabled")
		}
		// 点唯一可用小时 10：归一化出 10:15:20 草稿，确定变可用；tm 仍不变。
		mtiClick(t, tt, "HH", "10")
		mtiSel(t, tt, "HH", "10", true)
		mtiSel(t, tt, "MM", "15", true)
		mtiSel(t, tt, "SS", "20", true)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("点小时只改草稿：tm=%v fired=%d", tm.Peek(), fired)
		}
		if b := mtiButton(t, tt, "确定"); b.Disabled {
			t.Error("草稿 10:15:20 可用，「确定」应可用")
		}
		mtiClickButton(t, tt, "此刻")
		tixWait(tt)
		want := time.Date(2024, 5, 6, 10, 15, 20, 0, time.Local)
		if !tm.Peek().Equal(want) || fired != 1 {
			t.Errorf("此刻应写对齐后的 10:15:20 / fired 1：tm=%v fired=%d", tm.Peek(), fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("NeedConfirm 下此刻应立即关闭")
		}
	})

	t.Run("all-hours-disabled-now-noop", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowNow(),
			ant.TimeInputDisabledHours(func() []int { return mtiAllExcept(23) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if b := mtiButton(t, tt, "取消"); b.Disabled {
			t.Error("取消不应禁用")
		}
		mtiClickButton(t, tt, "此刻")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("小时全禁用时此刻不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("此刻对齐不出合法值时应保持面板打开（对齐上游只在提交成功时关闭）")
		}
		mtiClickButton(t, tt, "取消")
		tixWait(tt)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Errorf("取消不应写值：tm=%v fired=%d", tm.Peek(), fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("取消应关闭面板")
		}
	})

	t.Run("legacy-now-aligns-with-disabled", func(t *testing.T) {
		base := time.Date(2024, 5, 6, 7, 8, 9, 54321, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputShowSecond(), ant.TimeInputShowNow(),
			ant.TimeInputSteps(5, 15, 10),
			ant.TimeInputDisabledHours(func() []int { return mtiAllExcept(23, 10) }),
			ant.TimeInputDisabledMinutes(func(h int) []int { return mtiAllExcept(59, 15) }),
			ant.TimeInputDisabledSeconds(func(h, m int) []int { return mtiAllExcept(59, 20) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClickButton(t, tt, "此刻")
		tixWait(tt)
		want := time.Date(2024, 5, 6, 10, 15, 20, 0, time.Local)
		if !tm.Peek().Equal(want) || fired != 1 {
			t.Errorf("默认模式此刻也应先按禁用规则对齐到 10:15:20 / fired 1：tm=%v fired=%d", tm.Peek(), fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("此刻应关闭面板")
		}
	})
}

// ---------- 15. 当前值落在禁用时段：保留显示但不可选，确定禁用 / 无线非法写入 ----------

// TestTimeInputMoreCurrentValueDisabledPolicy：NeedConfirm 下当前 tm 14:30:45
// 三列全禁用时仍选中显示（Selected=true、Disabled=true），确定 Disabled——不得
// 写回禁用原值；点可用小时 15 后草稿归一化 15:30:45、确定可用并写回。默认模式
// 下当前污染值不被静默改写：点禁用分钟无效，点可用项后向下对齐写出合法值。
func TestTimeInputMoreCurrentValueDisabledPolicy(t *testing.T) {
	disabledHours := func() []int { return []int{14} }
	disabledMinutes := func(h int) []int {
		if h == 14 {
			return []int{30}
		}
		return nil
	}
	disabledSeconds := func(h, m int) []int {
		if h == 14 && m == 30 {
			return []int{45}
		}
		return nil
	}
	t.Run("need-confirm-ok-disabled", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledHours(disabledHours), ant.TimeInputDisabledMinutes(disabledMinutes),
			ant.TimeInputDisabledSeconds(disabledSeconds), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		for _, v := range []string{"14"} {
			mtiDisabled(t, tt, "HH", v, true)
		}
		mtiSel(t, tt, "HH", "14", true)
		mtiSel(t, tt, "MM", "30", true)
		mtiSel(t, tt, "SS", "45", true)
		mtiDisabled(t, tt, "MM", "30", true)
		mtiDisabled(t, tt, "SS", "45", true)
		if !mtiOpt(t, tt, "HH", "14").Selected {
			t.Error("当前禁用小时应保留选中显示")
		}
		okBtn := mtiButton(t, tt, "确定")
		if !okBtn.Disabled {
			t.Fatal("草稿落在禁用时段时「确定」应为 Disabled")
		}
		mtiClickButton(t, tt, "确定")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("禁用确定不应写回非法值：tm=%v fired=%d", tm.Peek(), fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("确定禁用时面板应保持打开")
		}

		// 改选可用小时 15：草稿归一化为 15:30:45（分钟 / 秒对新小时可用）。
		mtiClick(t, tt, "HH", "15")
		mtiSel(t, tt, "HH", "15", true)
		mtiSel(t, tt, "MM", "30", true)
		mtiSel(t, tt, "SS", "45", true)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("点可用小时只改草稿：tm=%v fired=%d", tm.Peek(), fired)
		}
		if b := mtiButton(t, tt, "确定"); b.Disabled {
			t.Fatal("草稿 15:30:45 合法，「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		want := time.Date(2026, 11, 27, 15, 30, 45, 0, time.Local)
		if !tm.Peek().Equal(want) || fired != 1 {
			t.Errorf("确定后 tm=%v fired=%d，want %v / 1", tm.Peek(), fired, want)
		}
	})

	t.Run("cancel-keeps-current", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledHours(disabledHours), ant.TimeInputDisabledMinutes(disabledMinutes),
			ant.TimeInputDisabledSeconds(disabledSeconds), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClickButton(t, tt, "取消")
		tixWait(tt)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Errorf("当前值禁用时取消不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("取消应关闭面板")
		}
	})

	t.Run("legacy-mode-aligns-before-write", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputShowSecond(),
			ant.TimeInputDisabledHours(disabledHours), ant.TimeInputDisabledMinutes(disabledMinutes),
			ant.TimeInputDisabledSeconds(disabledSeconds), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "HH", "14", true)
		mtiSel(t, tt, "MM", "30", true)
		mtiSel(t, tt, "SS", "45", true)
		mtiClick(t, tt, "MM", "30") // 禁用分钟点击无效
		mtiClick(t, tt, "HH", "14") // 禁用小时点击无效
		mtiClick(t, tt, "SS", "45") // 禁用秒点击无效
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("默认模式点禁用项不应写值：tm=%v fired=%d", tm.Peek(), fired)
		}
		// 点可用小时 15：对齐分钟 30 / 秒 45 对新小时可用 → 15:30:45；保持打开。
		mtiClick(t, tt, "HH", "15")
		got := tm.Peek()
		if got.Hour() != 15 || got.Minute() != 30 || got.Second() != 45 || fired != 1 {
			t.Fatalf("点可用小时应写对齐后的合法时间 15:30:45 / fired 1：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("有秒列点小时应保持打开")
		}
		// 点可用秒 46：合法，提交关闭。
		mtiClick(t, tt, "SS", "46")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || got.Second() != 46 || fired != 2 {
			t.Errorf("点秒 46 应提交 15:30:46 / fired 2：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点秒应关闭")
		}
	})
}

// ---------- 16. 整列无可选候选：键盘无目标 / 确定禁用 / 点击不写不关 ----------

// TestTimeInputMoreAllDisabledColumns：小时整列禁用时 NeedConfirm 下键盘 ↑↓ /
// Home / End 均无目标、确定 Disabled、点分钟也不改草稿（归一化小时失败）。某
// 小时整列分钟禁用时：NeedConfirm 点该小时保留草稿并让确定 Disable；默认模式
// 点该小时不写、不回调、不关闭，改选可用小时才写。某分钟整列秒禁用时默认模式
// 点该分钟同样不写不关。
func TestTimeInputMoreAllDisabledColumns(t *testing.T) {
	t.Run("all-hours-need-confirm", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(),
			ant.TimeInputDisabledHours(func() []int { return mtiAllExcept(23) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		for _, v := range []string{"13", "14", "15"} {
			mtiDisabled(t, tt, "HH", v, true)
		}
		mtiSel(t, tt, "HH", "14", true)
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Fatal("小时整列禁用时「确定」应 Disabled")
		}
		for _, k := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd} {
			tt.Key(0, k)
			tt.Frame()
			if !tm.Peek().Equal(base) || fired != 0 {
				t.Fatalf("小时全禁用时 %v 不应写值：tm=%v fired=%d", k, tm.Peek(), fired)
			}
			mtiSel(t, tt, "HH", "14", true)
		}
		mtiClick(t, tt, "MM", "31")
		// 小时归一化失败时小时保持 14，但已点选的分钟仍是新草稿值（对齐 rc-picker
		// findValidateTime：小时无可用候选时不改，分钟照常改选）。
		mtiSel(t, tt, "MM", "31", true)
		mtiSel(t, tt, "HH", "14", true)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("小时全禁用时点分钟不应写值：tm=%v fired=%d", tm.Peek(), fired)
		}
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Error("小时全禁用时「确定」应保持 Disabled")
		}
		mtiClickButton(t, tt, "取消")
		tixWait(tt)
		if mtiExpanded(tt, "开始时间") {
			t.Error("取消应关闭")
		}
	})

	t.Run("all-minutes-need-confirm", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				if h == 14 {
					return mtiAllExcept(59)
				}
				return nil
			}), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		for _, v := range []string{"29", "30", "31"} {
			mtiDisabled(t, tt, "MM", v, true)
		}
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Fatal("14 点分钟整列禁用时「确定」应 Disabled")
		}
		mtiClick(t, tt, "MM", "31")
		mtiSel(t, tt, "MM", "30", true)
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatal("禁用分钟点击不应改草稿")
		}
		// 改选可用小时 15（分钟不限）：草稿 15:30 合法，确定可用。
		mtiClick(t, tt, "HH", "15")
		mtiSel(t, tt, "HH", "15", true)
		mtiSel(t, tt, "MM", "30", true)
		if b := mtiButton(t, tt, "确定"); b.Disabled {
			t.Fatal("改选 15 点后「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 1 {
			t.Errorf("确定后应为 15:30 / fired 1：tm=%v fired=%d", got, fired)
		}
	})

	t.Run("all-minutes-legacy-no-write", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputDisabledMinutes(func(h int) []int {
			if h == 15 {
				return mtiAllExcept(59)
			}
			return nil
		}), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "MM", "30", true)
		mtiClick(t, tt, "HH", "15")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("15 点分钟整列禁用时点 15 点不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("对齐不出合法组合时点小时不应关闭")
		}
		mtiSel(t, tt, "HH", "14", true)
		// 改选 13 点（分钟不限）→ 写 13:30，保持打开；点分钟 31 提交关闭。
		mtiClick(t, tt, "HH", "13")
		if got := tm.Peek(); got.Hour() != 13 || got.Minute() != 30 || fired != 1 {
			t.Fatalf("改选可用小时 13 应写 13:30 / fired 1：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("点小时应保持打开")
		}
		mtiClick(t, tt, "MM", "31")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 13 || got.Minute() != 31 || fired != 2 {
			t.Errorf("点分钟应提交 13:31 / fired 2：tm=%v fired=%d", got, fired)
		}
	})

	t.Run("all-seconds-legacy-no-write", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputShowSecond(),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if h == 14 && m == 31 {
					return mtiAllExcept(59)
				}
				return nil
			}), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "MM", "31")
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("(14,31) 秒整列禁用时点分钟 31 不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("对齐不出合法组合时点分钟不应关闭")
		}
		mtiSel(t, tt, "MM", "30", true)
		mtiClick(t, tt, "MM", "32")
		if got := tm.Peek(); got.Minute() != 32 || got.Second() != 45 || fired != 1 {
			t.Fatalf("改点可用分钟 32 应写 14:32:45 / fired 1：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("有秒列点分钟应保持打开")
		}
		mtiClick(t, tt, "SS", "46")
		tixWait(tt)
		if got := tm.Peek(); got.Minute() != 32 || got.Second() != 46 || fired != 2 {
			t.Errorf("点秒 46 应提交 14:32:46 / fired 2：tm=%v fired=%d", got, fired)
		}
	})

	t.Run("all-seconds-need-confirm", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledSeconds(func(h, m int) []int { return mtiAllExcept(59) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiSel(t, tt, "SS", "45", true)
		mtiDisabled(t, tt, "SS", "45", true)
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Fatal("秒整列禁用时「确定」应 Disabled")
		}
		mtiClick(t, tt, "MM", "31")
		mtiSel(t, tt, "MM", "31", true) // 已点选的分钟保留为草稿，但秒仍非法
		mtiSel(t, tt, "SS", "45", true)
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Error("草稿秒仍禁用时「确定」应保持 Disabled")
		}
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Fatalf("草稿期间不应写值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		mtiClickButton(t, tt, "取消")
		tixWait(tt)
		if !tm.Peek().Equal(base) || fired != 0 || mtiExpanded(tt, "开始时间") {
			t.Errorf("取消应丢弃草稿且不写：tm=%v fired=%d expanded=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
	})
}

// ---------- 17. NeedConfirm：滚动 reveal 跟随草稿 / 入场与关闭动画定时器 ----------

// TestTimeInputMoreNeedConfirmRevealAndMotion：打开时 slide 入场动画运行、初始
// 焦点在 HH 的选中项；键盘把草稿小时从 00 绕到 23、分钟从 00 绕到 59 后，选中
// 项都滚到列内可见（Bounds 落在 listbox 内），tm 仍不变；确定后写回 23:59 并
// 关闭，关闭落定后无定时器 / 帧请求残留。
func TestTimeInputMoreNeedConfirmRevealAndMotion(t *testing.T) {
	base := time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local)
	tm := ui.NewSignal(base)
	fired := 0
	tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.OnChange(func() { fired++ }))
	defer tt.Close()

	// 手动打开以便断言入场动画起点。
	clock := mtiButton(t, tt, "开始时间")
	tt.ClickAt(fxCenterOf(clock))
	tt.Frame()
	if !tt.Animating() && !tt.FrameRequested() {
		t.Error("面板打开后应运行 slide 入场动画")
	}
	tixWait(tt)
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("入场动画落定后不应残留定时器 / 帧请求：timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
	}
	tixSel(t, tt, "HH", "00", true)
	tixSel(t, tt, "MM", "00", false)

	tt.Key(0, ui.KeyUp)
	tt.Frame()
	tt.Frame()
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("↑ 绕到 23 只改草稿：tm=%v fired=%d", tm.Peek(), fired)
	}
	sec := mtiSel(t, tt, "HH", "23", true)
	hh := tixCol(t, tt, "HH")
	if sec.Bounds.H <= 0 || sec.Bounds.Y < hh.Bounds.Y-0.5 || sec.Bounds.Y+sec.Bounds.H > hh.Bounds.Y+hh.Bounds.H+0.5 {
		t.Errorf("HH 草稿选中 23 应滚入列可见区：option=%+v col=%+v", sec.Bounds, hh.Bounds)
	}

	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	tt.Frame()
	if !tm.Peek().Equal(base) || fired != 0 {
		t.Fatalf("分钟 ↑ 绕到 59 只改草稿：tm=%v fired=%d", tm.Peek(), fired)
	}
	msec := mtiSel(t, tt, "MM", "59", true)
	mm := tixCol(t, tt, "MM")
	if msec.Bounds.H <= 0 || msec.Bounds.Y < mm.Bounds.Y-0.5 || msec.Bounds.Y+msec.Bounds.H > mm.Bounds.Y+mm.Bounds.H+0.5 {
		t.Errorf("MM 草稿选中 59 应滚入列可见区：option=%+v col=%+v", msec.Bounds, mm.Bounds)
	}
	if b := mtiButton(t, tt, "确定"); b.Disabled {
		t.Error("23:59 草稿合法，「确定」应可用")
	}

	mtiClickButton(t, tt, "确定")
	tixWait(tt)
	want := time.Date(2026, 11, 27, 23, 59, 0, 0, time.Local)
	if !tm.Peek().Equal(want) || fired != 1 {
		t.Errorf("确定后 tm=%v fired=%d，want %v / 1", tm.Peek(), fired, want)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("确定后应关闭")
	}
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("关闭落定后不应残留定时器 / 帧请求：timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
	}
}

// ---------- 18. NeedConfirm 页脚几何（标准 / 紧凑 / 仅确认） ----------

// TestTimeInputMoreFooterGeometry：NeedConfirm 页脚在列下方；ShowNow+NeedConfirm
// 的顺序是 此刻 → 取消 → 确定，标准档两列「确定」右缘仍为 165（右对齐 + 12px
// 内边距），紧凑档按钮都在面板内且不溢出；不传 ShowNow 时只有 取消 → 确定。
func TestTimeInputMoreFooterGeometry(t *testing.T) {
	popupOf := func(t *testing.T, tt *ui.Tester) ui.AccessInfo {
		t.Helper()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RolePopup && a.Bounds.W > 0 {
				return a
			}
		}
		t.Fatal("找不到面板 popup 几何")
		return ui.AccessInfo{}
	}
	t.Run("standard-now-cancel-ok", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowNow())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		nowB, cancelB, okB := mtiButton(t, tt, "此刻"), mtiButton(t, tt, "取消"), mtiButton(t, tt, "确定")
		hh, mm := tixCol(t, tt, "HH"), tixCol(t, tt, "MM")
		pop := popupOf(t, tt)
		if pop.Bounds.W <= 0 || pop.Bounds.H <= 0 {
			t.Fatal("面板 popup 应有几何")
		}
		if nowB.Bounds.Y < hh.Bounds.Y+hh.Bounds.H || nowB.Bounds.Y < mm.Bounds.Y+mm.Bounds.H {
			t.Errorf("页脚应在列表下方：now=%+v HH=%+v MM=%+v", nowB.Bounds, hh.Bounds, mm.Bounds)
		}
		if nowB.Bounds.X+nowB.Bounds.W > cancelB.Bounds.X || cancelB.Bounds.X+cancelB.Bounds.W > okB.Bounds.X {
			t.Errorf("页脚顺序应为 此刻 → 取消 → 确定：now=%+v cancel=%+v ok=%+v", nowB.Bounds, cancelB.Bounds, okB.Bounds)
		}
		if cy := func(a ui.AccessInfo) float32 { return a.Bounds.Y + a.Bounds.H/2 }; mtiAbsF(cy(nowB)-cy(okB)) > 1 || mtiAbsF(cy(cancelB)-cy(okB)) > 1 {
			t.Error("此刻 / 取消 / 确定 应在同一行居中")
		}
		if got, want := okB.Bounds.X+okB.Bounds.W, float32(165); got != want {
			t.Errorf("标准档两列「确定」右缘=%.0f，want %.0f", got, want)
		}
		for name, b := range map[string]ui.AccessInfo{"此刻": nowB, "取消": cancelB, "确定": okB} {
			if b.Bounds.W <= 0 || b.Bounds.H <= 0 {
				t.Errorf("%s 应有可见尺寸：%+v", name, b.Bounds)
			}
			if b.Bounds.X < pop.Bounds.X || b.Bounds.X+b.Bounds.W > pop.Bounds.X+pop.Bounds.W+0.5 || b.Bounds.Y+b.Bounds.H > pop.Bounds.Y+pop.Bounds.H+0.5 {
				t.Errorf("%s 溢出面板：btn=%+v popup=%+v", name, b.Bounds, pop.Bounds)
			}
		}
	})

	t.Run("compact-now-cancel-ok", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputNeedConfirm(), ant.TimeInputShowNow())
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		nowB, cancelB, okB := mtiButton(t, tt, "此刻"), mtiButton(t, tt, "取消"), mtiButton(t, tt, "确定")
		hh := tixCol(t, tt, "HH")
		pop := popupOf(t, tt)
		if nowB.Bounds.X+nowB.Bounds.W > cancelB.Bounds.X || cancelB.Bounds.X+cancelB.Bounds.W > okB.Bounds.X {
			t.Errorf("紧凑档页脚顺序应为 此刻 → 取消 → 确定：now=%+v cancel=%+v ok=%+v", nowB.Bounds, cancelB.Bounds, okB.Bounds)
		}
		for name, b := range map[string]ui.AccessInfo{"此刻": nowB, "取消": cancelB, "确定": okB} {
			if b.Bounds.W <= 0 || b.Bounds.H <= 0 {
				t.Errorf("紧凑档 %s 应有可见尺寸：%+v", name, b.Bounds)
			}
			if b.Bounds.Y < hh.Bounds.Y+hh.Bounds.H {
				t.Errorf("紧凑档 %s 应在列表下方：btn=%+v HH=%+v", name, b.Bounds, hh.Bounds)
			}
			if b.Bounds.X+b.Bounds.W > pop.Bounds.X+pop.Bounds.W+0.5 || b.Bounds.Y+b.Bounds.H > pop.Bounds.Y+pop.Bounds.H+0.5 {
				t.Errorf("紧凑档 %s 溢出面板：btn=%+v popup=%+v", name, b.Bounds, pop.Bounds)
			}
		}
		if okB.Bounds.X+okB.Bounds.W < pop.Bounds.X+pop.Bounds.W-16 {
			t.Errorf("紧凑档「确定」应仍右对齐靠近面板右边：okRight=%.1f popupRight=%.1f", okB.Bounds.X+okB.Bounds.W, pop.Bounds.X+pop.Bounds.W)
		}
	})

	t.Run("need-confirm-without-now", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if _, ok := tt.AccessByRole(ui.RoleButton, "此刻"); ok {
			t.Error("未传 ShowNow 不应出现「此刻」")
		}
		cancelB, okB := mtiButton(t, tt, "取消"), mtiButton(t, tt, "确定")
		hh := tixCol(t, tt, "HH")
		if cancelB.Bounds.X+cancelB.Bounds.W > okB.Bounds.X {
			t.Errorf("取消应在确定左侧：cancel=%+v ok=%+v", cancelB.Bounds, okB.Bounds)
		}
		if cancelB.Bounds.Y < hh.Bounds.Y+hh.Bounds.H {
			t.Error("页脚应在列表下方")
		}
		if got, want := okB.Bounds.X+okB.Bounds.W, float32(165); got != want {
			t.Errorf("仅确认时「确定」右缘=%.0f，want %.0f", got, want)
		}
	})
}

func mtiAbsF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// ---------- 19. Locale：自定义 Ok / Cancel 与空串回退 DefaultLocale ----------

// TestTimeInputMoreLocaleAndFallback：「确定」「取消」分别取 Locale.Ok / Cancel，
// 留空回退 DefaultLocale 的「确定」/「取消」；TimeNow 留空仍回退「此刻」。三键
// 互不影响，可访问名与可见文字一致。
func TestTimeInputMoreLocaleAndFallback(t *testing.T) {
	orig := ant.CurrentLocale()
	defer ant.SetLocale(orig)
	if got := ant.DefaultLocale(); got.Ok != "确定" || got.Cancel != "取消" || got.TimeNow != "此刻" {
		t.Fatalf("DefaultLocale 确认文案=%q/%q/%q，want 确定/取消/此刻", got.Ok, got.Cancel, got.TimeNow)
	}
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)

	t.Run("custom-ok-cancel-empty-now", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.Ok, l.Cancel, l.TimeNow = "OK", "Cancel", ""
		ant.SetLocale(l)
		tm := ui.NewSignal(base)
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowNow())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		for _, name := range []string{"OK", "Cancel", "此刻"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, name); !ok {
				t.Errorf("自定义 Locale 下应出现按钮 %q", name)
			}
		}
		for _, name := range []string{"确定", "取消"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
				t.Errorf("自定义 Locale 下不应再用默认文案 %q", name)
			}
		}
		if !tt.HasExactText("OK") || !tt.HasExactText("Cancel") {
			t.Error("自定义文案 OK / Cancel 应作为可见文字渲染")
		}
	})

	t.Run("empty-ok-cancel-fallback-default", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.Ok, l.Cancel, l.TimeNow = "", "", "Now"
		ant.SetLocale(l)
		tm := ui.NewSignal(base)
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowNow())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		for _, name := range []string{"确定", "取消", "Now"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, name); !ok {
				t.Errorf("空文案回退后应出现按钮 %q", name)
			}
		}
		if !tt.HasExactText("确定") || !tt.HasExactText("取消") || !tt.HasExactText("Now") {
			t.Error("回退文案应可见")
		}
	})
}

// ---------- 20. 外部 tm 变化：草稿跟随重新初始化；Disabled / InputReadOnly 关面板 ----------

// TestTimeInputMoreExternalValueSyncsDraft：NeedConfirm 面板打开期间 tm 被外部
// 改写，草稿跟随新 tm 重新对齐（选中 / 确定可用性同步），不触发 OnChange；外部
// 写入禁用值后确定保持 Disabled。另验 Disabled / InputReadOnly 即使带新选项也
// 不提供时钟按钮 / 面板 / 不写值。
func TestTimeInputMoreExternalValueSyncsDraft(t *testing.T) {
	t.Run("external-change", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := mtiBuild(t, tm, ant.TimeInputNeedConfirm(),
			ant.TimeInputDisabledHours(func() []int { return []int{9} }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "HH", "13")
		mtiSel(t, tt, "HH", "13", true)

		// 外部写入 09:05（禁用小时）：草稿重新初始化并显示选中 09:05（禁用）。
		tm.Set(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
		tt.Frame()
		tt.Frame()
		if !mtiExpanded(tt, "开始时间") {
			t.Fatal("外部改值不应关闭面板")
		}
		if fired != 0 {
			t.Errorf("外部 tm.Set 不应触发 OnChange：fired=%d", fired)
		}
		mtiSel(t, tt, "HH", "09", true)
		mtiSel(t, tt, "MM", "05", true)
		mtiDisabled(t, tt, "HH", "09", true)
		if b := mtiButton(t, tt, "确定"); !b.Disabled {
			t.Error("外部写入禁用值后「确定」应 Disabled")
		}

		// 外部再写入可用值 15:30：草稿跟随，确定变可用；点确定无变化也关闭不回调。
		tm.Set(time.Date(2026, 11, 27, 15, 30, 0, 0, time.Local))
		tt.Frame()
		tt.Frame()
		mtiSel(t, tt, "HH", "15", true)
		mtiSel(t, tt, "MM", "30", true)
		if b := mtiButton(t, tt, "确定"); b.Disabled {
			t.Error("外部写入可用值后「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 0 {
			t.Errorf("确定无变化应不改值 / 不回调：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("无变化确定仍应关闭面板")
		}
	})

	t.Run("disabled", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, ant.AriaLabel("禁用时间"), ant.Disabled(true), ant.TimeInputNeedConfirm(),
					ant.TimeInputShowNow(), ant.TimeInputDisabledHours(func() []int { return []int{9} }),
					ant.OnChange(func() { fired++ }))
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleButton, "禁用时间"); ok {
			t.Error("Disabled 的 TimeInput 不应提供时钟按钮")
		}
		for _, name := range []string{"确定", "取消", "此刻"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
				t.Errorf("Disabled 的 TimeInput 不应渲染 %q", name)
			}
		}
		tt.ClickAt(ui.Point{X: 24 + 224 - 14, Y: 24 + 14})
		tt.Frame()
		tixWait(tt)
		if _, ok := fxNamedVisible(tt, "HH"); ok {
			t.Error("Disabled 的 TimeInput 点击不应打开面板")
		}
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Errorf("Disabled 的 TimeInput 不应改值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		if tt.Timers() != 0 {
			t.Errorf("Disabled 的 TimeInput 不应有定时器：timers=%d", tt.Timers())
		}
	})

	t.Run("input-read-only", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
				ant.TimeInput(tm, ant.AriaLabel("只读时间"), ant.InputReadOnly(), ant.TimeInputNeedConfirm(),
					ant.TimeInputShowNow(), ant.TimeInputDisabledHours(func() []int { return []int{9} }),
					ant.OnChange(func() { fired++ }))
			})
		}, 640, 580)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleButton, "只读时间"); ok {
			t.Error("InputReadOnly 的 TimeInput 不应提供时钟按钮")
		}
		for _, name := range []string{"确定", "取消", "此刻"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
				t.Errorf("InputReadOnly 的 TimeInput 不应渲染 %q", name)
			}
		}
		tt.ClickAt(ui.Point{X: 24 + 224 - 14, Y: 24 + 14})
		tt.Frame()
		tixWait(tt)
		if _, ok := fxNamedVisible(tt, "HH"); ok {
			t.Error("InputReadOnly 的 TimeInput 点击不应打开面板")
		}
		if !tm.Peek().Equal(base) || fired != 0 {
			t.Errorf("InputReadOnly 的 TimeInput 不应改值 / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		if tt.Timers() != 0 {
			t.Errorf("InputReadOnly 的 TimeInput 不应有定时器：timers=%d", tt.Timers())
		}
	})
}
