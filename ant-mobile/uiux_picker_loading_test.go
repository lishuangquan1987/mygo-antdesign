package antmobile

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func pickerLoadingSpinner(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleProgress {
			return a
		}
	}
	t.Fatalf("找不到加载中的 RoleProgress（SpinLoading）；无障碍节点=%v", tt.AccessAll())
	return ui.AccessInfo{}
}

// TestPickerViewLoadingState：antd-mobile v5.43 PickerView 的 loading=true
// 不渲染任何 Wheel，loadingContent 默认是居中的 SpinLoading。options 必须
// 从树中消失，SpinLoading 保持32×32并位于240高滚轮区中心，原 selected 信号
// 不被改写。见 es/components/picker-view/picker-view.js:32-43、CSS
// .adm-picker-view-loading-content（width/height100%，flex居中）与
// spin-loading.css（32×32）。
func TestPickerViewLoadingState(t *testing.T) {
	val := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		PickerView(val, []string{"周一", "周二", "周三"}, PickerAriaLabel("日期"), PickerLoading(true))
	}, 390, 260)
	defer tt.Close()
	tt.Frame()
	spinner := pickerLoadingSpinner(t, tt)
	t.Logf("loading spinner bounds=%+v", spinner.Bounds)
	if spinner.Bounds.W != 32 || spinner.Bounds.H != 32 {
		t.Errorf("PickerView loading SpinLoading 尺寸=%v×%v，want 32×32", spinner.Bounds.W, spinner.Bounds.H)
	}
	if math.Abs(float64(spinner.Bounds.X+spinner.Bounds.W/2-195)) > 1.5 {
		t.Errorf("PickerView loading SpinLoading 水平中心=%.1f，want 195（390宽居中）", spinner.Bounds.X+spinner.Bounds.W/2)
	}
	if math.Abs(float64(spinner.Bounds.Y+spinner.Bounds.H/2-120)) > 2 {
		t.Errorf("PickerView loading SpinLoading 垂直中心=%.1f，want 120（240高居中）", spinner.Bounds.Y+spinner.Bounds.H/2)
	}
	for _, s := range []string{"周一", "周二", "周三"} {
		if tt.HasText(s) {
			t.Errorf("PickerView loading=true 时不应渲染滚轮选项 %q", s)
		}
	}
	if val.Peek() != 1 {
		t.Errorf("loading 时 selected 被改写为 %d，want 1", val.Peek())
	}
}

// TestPickerLoadingState：antd-mobile Picker loading=true 时头部仍保留
// cancel/title/confirm；confirm 加 -disabled（opacity .4、cursor not-allowed、
// aria-disabled），JS onClick 在 loading 时提前 return，因此既不写回 selected
// 也不触发 onSelect/onClose；cancel 仍能关闭并回调。body 只显示默认居中的
// SpinLoading（不渲染滚轮）。
func TestPickerLoadingState(t *testing.T) {
	val := ui.NewSignal(0)
	onSelect := 0
	onClose := 0
	tt := ui.NewTester(func() {
		Picker(val, []string{"甲", "乙", "丙"}, PickerTitle("选择"),
			PickerLoading(true),
			PickerOnSelect(func(values []int) { onSelect++ }),
			PickerOnClose(func() { onClose++ }))
	}, 390, 600)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("选择") {
		t.Error("Picker loading 时标题应保留")
	}
	for _, s := range []string{"甲", "乙", "丙"} {
		if tt.HasText(s) {
			t.Errorf("Picker loading=true 时不应渲染滚轮选项 %q", s)
		}
	}
	spinner := pickerLoadingSpinner(t, tt)
	t.Logf("Picker loading spinner bounds=%+v", spinner.Bounds)
	if spinner.Bounds.W != 32 || spinner.Bounds.H != 32 {
		t.Errorf("Picker loading SpinLoading 尺寸=%v×%v，want 32×32", spinner.Bounds.W, spinner.Bounds.H)
	}
	if math.Abs(float64(spinner.Bounds.X+spinner.Bounds.W/2-195)) > 1.5 {
		t.Errorf("Picker loading SpinLoading 水平中心=%.1f，want 195", spinner.Bounds.X+spinner.Bounds.W/2)
	}
	confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker)
	if !ok || !confirm.Disabled {
		t.Errorf("Picker loading 时确定按钮应 aria-disabled：ok=%v disabled=%v", ok, confirm.Disabled)
	}
	if cancel, ok := tt.AccessByRole(ui.RoleButton, loc().Cancel); !ok || cancel.Disabled {
		t.Errorf("Picker loading 时取消按钮应仍可用：ok=%v disabled=%v", ok, cancel.Disabled)
	}
	if titleRect, ok := tt.Find(loc().ConfirmPicker); ok {
		tt.ClickAt(titleRect.Center())
		tt.Frame()
	}
	if val.Peek() != 0 || onSelect != 0 || onClose != 0 {
		t.Errorf("loading 时点确定不应写回/关闭：val=%d onSelect=%d onClose=%d，want 0/0/0", val.Peek(), onSelect, onClose)
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("loading 时点击取消失败：%v", err)
	}
	tt.Frame()
	if onClose != 1 {
		t.Errorf("loading 时取消仍应触发 onClose=%d，want 1", onClose)
	}
}

// TestPickerLoadingFalseKeepsWheels：PickerLoading(false) 与未传完全一致
// （原有默认路径）；Wheel 可交互、确定可写回。
func TestPickerLoadingFalseKeepsWheels(t *testing.T) {
	val := ui.NewSignal(0)
	confirmed := 0
	tt := ui.NewTester(func() {
		Picker(val, []string{"甲", "乙", "丙"}, PickerTitle("选择"),
			PickerLoading(false),
			PickerOnSelect(func(values []int) { confirmed++ }))
	}, 390, 600)
	defer tt.Close()
	tt.Frame()
	for _, s := range []string{"甲", "乙", "丙"} {
		if !tt.HasText(s) {
			t.Errorf("PickerLoading(false) 应显示滚轮选项 %q", s)
		}
	}
	if _, ok := tt.Find("乙"); !ok {
		t.Fatal("PickerLoading(false) 时找不到滚轮项乙")
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("PickerLoading(false) 确定失败：%v", err)
	}
	tt.Frame()
	if confirmed != 1 {
		t.Errorf("PickerLoading(false) 确定回调=%d，want 1", confirmed)
	}
}
