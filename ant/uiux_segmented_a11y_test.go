package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXSegmentedClickOnChangeAndThumbTransition：点击换项走的是
// RadioBase 的输入路径（不再是旧的手写 Clicked）；它必须真的写入
// selected、只回调一次 OnChange，并从旧 thumb 位置开始 300ms 滑动，而不是
// 因为改造丢掉 Round 5 的动画。
func TestUIUXSegmentedClickOnChangeAndThumbTransition(t *testing.T) {
	selected, calls := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Segmented(c, &selected, []string{"一", "二零", "三百三"},
				ant.OnChange(func() { calls++ }))
		})
	}, 420, 180)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	r1, ok1 := tt.Find("一")
	r3, ok3 := tt.Find("三百三")
	if !ok1 || !ok3 {
		t.Fatal("找不到分段文字")
	}
	cy := r1.Y + r1.H/2
	oldPt := ui.Point{X: r1.X - 6, Y: cy}
	newPt := ui.Point{X: r3.X + r3.W + 5, Y: cy}
	nearWhite := func(p ui.Point) bool {
		return uiuxMotionNearRGB(tt.Image().RGBAAt(int(p.X), int(p.Y)), 255, 255, 255, 2)
	}
	if !nearWhite(oldPt) || nearWhite(newPt) {
		t.Fatal("点击前选中 thumb 不在「一」")
	}
	if tt.FramePending() {
		t.Fatal("点击前 Segmented 仍在请求帧")
	}
	if err := tt.Click("三百三"); err != nil {
		t.Fatalf("点击「三百三」失败：%v", err)
	}
	if selected != 2 || calls != 1 {
		t.Fatalf("点击「三百三」：selected=%d calls=%d，want 2/1", selected, calls)
	}
	if !tt.FramePending() {
		t.Fatal("点击换项未启动 thumb 的 300ms 过渡")
	}
	if !nearWhite(oldPt) || nearWhite(newPt) {
		t.Fatal("点击后 t=0 thumb 已直接跳到新段（应仍在旧段）")
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if nearWhite(oldPt) || nearWhite(newPt) {
		t.Fatal("点击后 150ms thumb 不在新旧段之间")
	}
	if !tt.FramePending() {
		t.Fatal("点击后 150ms thumb 过渡应仍在进行")
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if nearWhite(oldPt) || !nearWhite(newPt) {
		t.Fatal("点击后 300ms thumb 未落到「三百三」")
	}
	if tt.FramePending() {
		t.Fatal("点击后 thumb 过渡结束后仍请求帧")
	}
}

// TestUIUXSegmentedKeyboardAndAria：ant.Segmented 用 v0.11.1 的
// SegmentedBase（与 v2 同源）：整组是一个 radiogroup，子项是 radio，
// 只有一个 Tab 停留点且停在选中项；方向键循环、Home/End 跳端点并让焦点
// 跟随。OnChange 只在真正换值时触发（重复点击当前项不触发），仍保留旧
// v1 的“越界 selected → 无选中项、不改写调用方、不回调”语义。
func TestUIUXSegmentedKeyboardAndAria(t *testing.T) {
	selected, calls := 0, 0
	labels := []string{"左", "中", "右"}
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			ui.Button(c, "前")
			ant.Segmented(c, &selected, labels,
				ant.AriaLabel("视图"), ant.OnChange(func() { calls++ }))
			ui.Button(c, "后")
		})
	}, 420, 180)

	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "视图")
	if !ok || group.Name != "视图" {
		t.Fatalf("找不到可访问名「视图」的 radiogroup：%+v ok=%v", group, ok)
	}
	for _, lb := range labels {
		info, ok := tt.AccessByRole(ui.RoleRadio, lb)
		if !ok {
			t.Fatalf("找不到 radio %q", lb)
		}
		if want := lb == "左"; info.Checked != want {
			t.Fatalf("初始 radio %q Checked=%v，want %v", lb, info.Checked, want)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "左"); ok {
		t.Fatal("Segmented 项不应再暴露为普通 button")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "左"); ok {
		t.Fatal("Segmented 项不应暴露为 togglebutton")
	}

	// 单一 Tab 停留点：前 → 当前选中「左」→ 后 → 前；Shift+Tab 回到选中项。
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("第 1 个 Tab 未到前一个按钮")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("左") {
		t.Fatal("第 2 个 Tab 未直接进入 Segmented 的选中项「左」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("Segmented 之后的 Tab 未离开到「后」：组内仍有多个 Tab 停留点")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("左") {
		t.Fatal("Shift+Tab 回到 Segmented 未落在选中项「左」")
	}

	steps := []struct {
		key  ui.Key
		want int
	}{
		{ui.KeyRight, 1}, {ui.KeyRight, 2}, {ui.KeyRight, 0},
		{ui.KeyLeft, 2}, {ui.KeyHome, 0}, {ui.KeyEnd, 2},
	}
	for i, st := range steps {
		tt.Key(0, st.key)
		if selected != st.want {
			t.Fatalf("第 %d 个键 %v 后 selected=%d，want %d", i+1, st.key, selected, st.want)
		}
		if calls != i+1 {
			t.Fatalf("第 %d 个键后 OnChange=%d，want %d", i+1, calls, i+1)
		}
		if !tt.Focused(labels[st.want]) {
			t.Fatalf("keyboard 改选 %q 后焦点未跟随", labels[st.want])
		}
	}
	for i, lb := range labels {
		info, ok := tt.AccessByRole(ui.RoleRadio, lb)
		if !ok {
			t.Fatalf("找不到 radio %q", lb)
		}
		if want := i == 2; info.Checked != want {
			t.Fatalf("End 后 radio %q Checked=%v，want %v", lb, info.Checked, want)
		}
	}

	// 选中值不变；focus 从 roving 项出去又回来也仍记在选中项。
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("End 后 Tab 未离开 Segmented")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("右") {
		t.Fatal("Shift+Tab 回到 Segmented 未落在当前选中项「右」")
	}

	// 重复点击已选中项不触发 OnChange；点击其他项才换值一次。
	before := calls
	if err := tt.Click("右"); err != nil {
		t.Fatalf("点击已选中项失败：%v", err)
	}
	if selected != 2 || calls != before {
		t.Fatalf("点击已选中「右」：selected=%d calls=%d，want 2/%d", selected, calls, before)
	}
	if err := tt.Click("中"); err != nil {
		t.Fatalf("点击未选中项失败：%v", err)
	}
	if selected != 1 || calls != before+1 {
		t.Fatalf("点击「中」：selected=%d calls=%d，want 1/%d", selected, calls, before+1)
	}
	info, ok := tt.AccessByRole(ui.RoleRadio, "中")
	if !ok || !info.Checked {
		t.Fatalf("点击「中」后 ARIA Checked 未更新：%+v ok=%v", info, ok)
	}
	if info, _ := tt.AccessByRole(ui.RoleRadio, "右"); info.Checked {
		t.Fatal("点击「中」后旧项「右」仍在 ARIA 中 Checked")
	}

	// 启用组同样保留旧 v1 越界语义（不夹取、无选中项、不回调）；之后点击
	// 任一项可恢复为合法选中并回调一次。
	before = calls
	selected = -1
	tt.Frame()
	if selected != -1 || calls != before {
		t.Fatalf("启用组 selected=-1：selected=%d calls=%d，want -1/%d", selected, calls, before)
	}
	for _, lb := range labels {
		if info, _ := tt.AccessByRole(ui.RoleRadio, lb); info.Checked {
			t.Fatalf("启用组 selected=-1 后 radio %q 不应 Checked", lb)
		}
	}
	if err := tt.Click("右"); err != nil {
		t.Fatalf("越界后点击「右」失败：%v", err)
	}
	if selected != 2 || calls != before+1 {
		t.Fatalf("越界后点击「右」：selected=%d calls=%d，want 2/%d", selected, calls, before+1)
	}

	// 启用组 selected=99 同样保持原值、全部未选、不回调（连续两帧稳定）。
	before = calls
	selected = 99
	for i := 0; i < 2; i++ {
		tt.Frame()
		if selected != 99 || calls != before {
			t.Fatalf("启用组 selected=99 第 %d 帧：selected=%d calls=%d，want 99/%d",
				i+1, selected, calls, before)
		}
		for _, lb := range labels {
			if info, _ := tt.AccessByRole(ui.RoleRadio, lb); info.Checked {
				t.Fatalf("启用组 selected=99 第 %d 帧 radio %q 不应 Checked", i+1, lb)
			}
		}
	}

	// 初始越界时第二个 Tab 落在首个 radio；Enter 可激活该未选项并回调一次，
	// 之后的 Right/Left 各回调一次，Enter 对已选项不重复回调。
	invalid, invalidCalls := -1, 0
	tt2 := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			ui.Button(c, "前")
			ant.Segmented(c, &invalid, labels,
				ant.AriaLabel("失效视图"), ant.OnChange(func() { invalidCalls++ }))
			ui.Button(c, "后")
		})
	}, 420, 180)
	if invalid != -1 {
		t.Fatalf("初始越界 selected 被改写为 %d，want -1", invalid)
	}
	tt2.Key(0, ui.KeyTab)
	tt2.Key(0, ui.KeyTab)
	if !tt2.Focused("左") {
		t.Fatal("初始越界时第 2 个 Tab 未落在首个 radio「左」")
	}
	tt2.Key(0, ui.KeyEnter)
	if invalid != 0 || invalidCalls != 1 {
		t.Fatalf("Enter 激活「左」：selected=%d calls=%d，want 0/1", invalid, invalidCalls)
	}
	if info, _ := tt2.AccessByRole(ui.RoleRadio, "左"); !info.Checked {
		t.Fatal("Enter 激活「左」后 ARIA Checked 未更新")
	}
	tt2.Key(0, ui.KeyRight)
	if invalid != 1 || invalidCalls != 2 || !tt2.Focused("中") {
		t.Fatalf("Right 后 selected=%d calls=%d focus中=%v，want 1/2/true",
			invalid, invalidCalls, tt2.Focused("中"))
	}
	tt2.Key(0, ui.KeyEnter)
	if invalid != 1 || invalidCalls != 2 {
		t.Fatalf("Enter 对已选中项重复回调：selected=%d calls=%d", invalid, invalidCalls)
	}
	tt2.Key(0, ui.KeyLeft)
	if invalid != 0 || invalidCalls != 3 {
		t.Fatalf("Left 后 selected=%d calls=%d，want 0/3", invalid, invalidCalls)
	}

	// 再把选中置回越界，焦点仍在「左」；Space 同样能激活该未选项并回调。
	invalid = -1
	tt2.Frame()
	if invalid != -1 || !tt2.Focused("左") {
		t.Fatalf("重置越界后 selected=%d focus左=%v，want -1/true", invalid, tt2.Focused("左"))
	}
	tt2.Key(0, ui.KeySpace)
	if invalid != 0 || invalidCalls != 4 {
		t.Fatalf("Space 激活「左」：selected=%d calls=%d，want 0/4", invalid, invalidCalls)
	}
	if info, _ := tt2.AccessByRole(ui.RoleRadio, "左"); !info.Checked {
		t.Fatal("Space 激活「左」后 ARIA Checked 未更新")
	}
}

// TestUIUXSegmentedDisabledAndOutOfRange：禁用组仍暴露 radiogroup 与
// Disabled radio，Tab 整组跳过、点击不改值也不回调；v0.11.1 SegmentedBase
// 会夹取越界 selected，但 Segmented 恢复原值以保留旧 v1“无选中项”语义
// （v2 main 也不夹），不静默改写调用方，不触发 OnChange。
func TestUIUXSegmentedDisabledAndOutOfRange(t *testing.T) {
	selected, calls := 0, 0
	labels := []string{"左", "中", "右"}
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			ui.Button(c, "前")
			ant.Segmented(c, &selected, labels,
				ant.Disabled(true), ant.AriaLabel("禁用视图"), ant.OnChange(func() { calls++ }))
			ui.Button(c, "后")
		})
	}, 420, 180)
	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "禁用视图")
	if !ok || !group.Disabled {
		t.Fatalf("禁用 Segmented 的 radiogroup 缺失或未标 Disabled：%+v ok=%v", group, ok)
	}
	for _, lb := range labels {
		info, ok := tt.AccessByRole(ui.RoleRadio, lb)
		if !ok || !info.Disabled {
			t.Fatalf("禁用组 radio %q 缺失或未标 Disabled：%+v ok=%v", lb, info, ok)
		}
		if want := lb == "左"; info.Checked != want {
			t.Fatalf("禁用组 radio %q Checked=%v，want %v", lb, info.Checked, want)
		}
	}
	// Tab 从前按钮直接到后按钮（整组跳过），再回到前。
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("禁用组 Tab 1 未到前按钮")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("禁用 Segmented 仍进入 Tab 停留点")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("禁用组后 Tab 未绕回前按钮")
	}
	if err := tt.Click("中"); err != nil {
		t.Fatalf("点击禁用组失败：%v", err)
	}
	if selected != 0 || calls != 0 {
		t.Fatalf("点击禁用组改变了值/回调：selected=%d calls=%d", selected, calls)
	}
	selected = -1
	tt.Frame()
	if selected != -1 {
		t.Fatalf("selected=-1 被静默夹到 %d，want 保持 -1（无选中项）", selected)
	}
	selected = 99
	tt.Frame()
	if selected != 99 {
		t.Fatalf("selected=99 被静默夹到 %d，want 保持 99（无选中项）", selected)
	}
	if calls != 0 {
		t.Fatalf("越界 selected 的恢复不应触发 OnChange：calls=%d", calls)
	}
	for _, lb := range labels {
		if info, _ := tt.AccessByRole(ui.RoleRadio, lb); info.Checked {
			t.Fatalf("selected 越界时 radio %q 不应 Checked", lb)
		}
	}
}
