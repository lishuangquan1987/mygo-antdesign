package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXToggleGroupKeyboardAndAria：ToggleGroup 用 MyGo SegmentedBase 的
// radio group 语义（v2 同源）：整组一个 Tab 停留且只停在选中项，Right/Left
// 循环、Home/End 跳端点；ARIA 是 radiogroup + radio，Checked 跟 selected；
// OnChange 只在真正换值时触发（重复点击当前项不触发）。
func TestUIUXToggleGroupKeyboardAndAria(t *testing.T) {
	selected, calls := 0, 0
	labels := []string{"左", "中", "右"}
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			ui.Button(c, "前")
			ant.ToggleGroup(c, &selected, labels,
				ant.AriaLabel("对齐"), ant.OnChange(func() { calls++ }))
			ui.Button(c, "后")
		})
	}, 420, 180)

	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "对齐")
	if !ok || group.Name != "对齐" {
		t.Fatalf("找不到可访问名「对齐」的 radiogroup：%+v ok=%v", group, ok)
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
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "左"); ok {
		t.Fatal("ToggleGroup 项不应再暴露为 togglebutton")
	}

	// 单一 Tab 停留点：前 → 当前选中「左」→ 后 → 前；Shift+Tab 回到选中项。
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("第 1 个 Tab 未到前一个按钮")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("左") {
		t.Fatal("第 2 个 Tab 未直接进入 ToggleGroup 的选中项「左」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("ToggleGroup 之后的 Tab 未离开到「后」：组内仍有多个 Tab 停留点")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("左") {
		t.Fatal("Shift+Tab 回到 ToggleGroup 未落在选中项「左」")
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
		t.Fatal("End 后 Tab 未离开 ToggleGroup")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("右") {
		t.Fatal("Shift+Tab 回到 ToggleGroup 未落在当前选中项「右」")
	}

	// 重复点击已选中项不再触发 OnChange；点击其他项才换值一次。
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
}

// TestUIUXToggleGroupDisabledAndOutOfRange：禁用组仍暴露 radio group，子
// radio Disabled，Tab 整组跳过、点击不改值也不回调；v0.11.1 SegmentedBase
// 会夹取越界 selected，但 ToggleGroup 恢复原值以保留旧 v1 的“无选中项”
// 语义（v2 也不夹），不静默改写调用方状态、不触发 OnChange。
func TestUIUXToggleGroupDisabledAndOutOfRange(t *testing.T) {
	selected, calls := 0, 0
	labels := []string{"左", "中", "右"}
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			ui.Button(c, "前")
			ant.ToggleGroup(c, &selected, labels,
				ant.Disabled(true), ant.AriaLabel("禁用对齐"), ant.OnChange(func() { calls++ }))
			ui.Button(c, "后")
		})
	}, 420, 180)
	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "禁用对齐")
	if !ok || !group.Disabled {
		t.Fatalf("禁用 ToggleGroup 的 radiogroup 缺失或未标 Disabled：%+v ok=%v", group, ok)
	}
	left, ok := tt.AccessByRole(ui.RoleRadio, "左")
	if !ok || !left.Disabled || !left.Checked {
		t.Fatalf("禁用组选中 radio 状态不对：%+v ok=%v", left, ok)
	}
	// Tab 从前按钮直接到后按钮（整组跳过），再回到前。
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("禁用组 Tab 1 未到前按钮")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("禁用 ToggleGroup 仍进入 Tab 停留点")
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
