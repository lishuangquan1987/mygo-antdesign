package antmobile

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CascadePickerView 联动构建（滚轮手势走真机；信号驱动重建验证）。
func TestCascadePickerView(t *testing.T) {
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "江苏", Children: []CascaderOptionData{{Label: "南京"}}},
	}
	view := func() {
		CascadePickerView(top, data)
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if err := tt.Click("浙江"); err != nil {
		t.Fatalf("顶层选项应可定位: %v", err)
	}
}

// Cascader 弹层确定回调。
func TestCascaderConfirm(t *testing.T) {
	open := ui.NewSignal(true)
	closed := false
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}}},
	}
	view := func() {
		Cascader(open, data, CascadeTitle("选择地区"), CascadeOnClose(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if !closed {
		t.Error("确定应触发 onClose")
	}
}

func TestCascaderNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Cascader(nil, nil)
	}
	ui.NewTester(view, 200, 100).Frame()
}

// CascaderView 的页签头必须排在列表之上；曾因 header 在 root.Children 外
// 创建被挂到 root 的父级，渲染成「列表在上、页签在下」。
func TestCascaderViewHeaderAboveList(t *testing.T) {
	sel := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "江苏", Children: []CascaderOptionData{{Label: "南京"}}},
	}
	view := func() { CascaderView(sel, data) }
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	header, ok1 := tt.Find("浙江")
	item, ok2 := tt.Find("杭州")
	if !ok1 || !ok2 {
		t.Fatalf("页签或列表项未渲染: 浙江=%v 杭州=%v", ok1, ok2)
	}
	if header.Y >= item.Y {
		t.Errorf("页签头应在列表之上: 浙江 Y=%v，杭州 Y=%v", header.Y, item.Y)
	}
}

// CascadePicker 头部的取消 / 确定都要真正关闭弹层，且回调只发一次；此前只
// 调回调不 Set(false)，用户点取消 / 确定后弹层仍留在屏幕上。
func TestCascadePickerConfirmCancelClose(t *testing.T) {
	open := ui.NewSignal(true)
	top := ui.NewSignal(0)
	cancels, closes, picks := 0, 0, 0
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
	}
	view := func() {
		CascadePicker(open, top, data,
			CascadeTitle("选择地区"),
			CascadeOnCancel(func() { cancels++ }),
			CascadeOnClose(func() { closes++ }),
			CascadeOnSelect(func([]string) { picks++ }),
		)
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if open.Get() {
		t.Error("CascadePicker 点取消后弹层应关闭")
	}
	if cancels != 1 || closes != 1 || picks != 0 {
		t.Errorf("取消后 cancels=%d closes=%d picks=%d, want 1/1/0", cancels, closes, picks)
	}
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	tt.Frame()
	if open.Get() {
		t.Error("CascadePicker 点确定后弹层应关闭")
	}
	if picks != 1 || closes != 2 || cancels != 1 {
		t.Errorf("确定后 cancels=%d closes=%d picks=%d, want 1/2/1", cancels, closes, picks)
	}
}

// FloatingPanel 档位切换。
func TestFloatingPanelAnchors(t *testing.T) {
	anchor := ui.NewSignal(0)
	view := func() {
		FloatingPanel(anchor, func() {
			ui.Text("面板内容")
		}, FloatingPanelAnchors([]float32{150, 300}))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	if err := tt.Click("面板内容"); err != nil {
		t.Fatalf("面板内容应可定位: %v", err)
	}
	anchor.Set(1)
	tt.Frame()
	if err := tt.Click("面板内容"); err != nil {
		t.Errorf("换档后内容仍应可定位: %v", err)
	}
}

func TestFloatingPanelNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		FloatingPanel(nil, func() {})
	}
	ui.NewTester(view, 200, 100).Frame()
}

// FloatingPanelAnchors 以裸 DIP 高度表达（对齐 antd-mobile anchors:number[]），
// 不再按宿主高度比例：传 150/300 时面板实际高 150/300px。
func TestFloatingPanelAnchorsInDIP(t *testing.T) {
	anchor := ui.NewSignal(0)
	view := func() {
		ui.Box().Style(s.Height(500), s.AlignSelf(s.Stretch)).Children(func() {
			FloatingPanel(anchor, func() { ui.Text("面板") },
				FloatingPanelAnchors([]float32{200, 400}))
		})
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	// 宿主高 500：初始 200 DIP 时内容在 500-200+28(把手)≈328 处；若被当作
	// 20000% 比例则会被夹到全高 500、内容顶在 ≈28。
	r, ok := tt.Find("面板")
	if !ok {
		t.Fatal("面板文字应可定位")
	}
	if r.Y < 320 || r.Y > 336 {
		t.Fatalf("初始 200 DIP 档位内容 Y=%.1f, want ≈328", r.Y)
	}
	anchor.Set(1)
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	r, ok = tt.Find("面板")
	if !ok {
		t.Fatal("切档后面板文字应可定位")
	}
	if r.Y < 120 || r.Y > 136 {
		t.Errorf("切到 400 DIP 档位后内容 Y=%.1f, want ≈128", r.Y)
	}
}
