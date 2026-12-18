package antmobile

import (
	"testing"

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

// FloatingPanel 档位切换。
func TestFloatingPanelAnchors(t *testing.T) {
	anchor := ui.NewSignal(0)
	view := func() {
		FloatingPanel(anchor, func() {
			ui.Text("面板内容")
		}, FloatingPanelAnchers([]float32{0.3, 0.6}))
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
