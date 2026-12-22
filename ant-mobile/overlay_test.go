package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// WaterMark 构建（水印文字与平铺视觉走截图基线）。
func TestWaterMark(t *testing.T) {
	view := func() {
		WaterMark(func() {
			List([]ListItem{{Title: "内容行"}})
		}, "机密文件")
	}
	ui.NewTester(view, 390, 200).Frame()
}

// ImageViewer 打开、页码定位、关闭回调。
func TestImageViewer(t *testing.T) {
	open := ui.NewSignal(true)
	page := ui.NewSignal(0)
	closed := false
	view := func() {
		ImageViewer(open, page, 3, func(i int) {
			ui.Textf("图片 %d", i+1)
		}, ImageViewerOnClose(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if !tt.HasText("1/3") {
		t.Fatalf("初始页码应为 1/3：%q", tt.Texts())
	}
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("关闭按钮应可定位（读屏名 关闭）: %v", err)
	}
	if !closed {
		t.Error("点击关闭按钮应触发 onClose")
	}
	if open.Get() {
		t.Error("点击关闭按钮后 open 应被组件置为 false")
	}
	// 重新打开，验证翻页后页码同步（关闭手势会自己清 open）。
	open.Set(true)
	tt.Frame()
	page.Set(1)
	tt.Frame()
	if !tt.HasText("2/3") {
		t.Errorf("切页后页码应更新为 2/3：%q", tt.Texts())
	}
}

func TestImageViewerNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		ImageViewer(nil, nil, 1, func(int) {})
	}
	ui.NewTester(view, 200, 100).Frame()
}

// IndexBar 索引点击。
func TestIndexBarSelect(t *testing.T) {
	cur := ui.NewSignal(0)
	picked := -1
	view := func() {
		IndexBar(cur, []string{"A", "B", "C"}, IndexBarOnSelect(func(i int) { picked = i }))
	}
	tt := ui.NewTester(view, 100, 200)
	tt.Frame()
	if err := tt.Click("B"); err != nil {
		t.Fatalf("点击索引失败: %v", err)
	}
	if cur.Get() != 1 || picked != 1 {
		t.Errorf("selected = %d picked = %d, want 1/1", cur.Get(), picked)
	}
}

func TestIndexBarNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		IndexBar(nil, nil)
	}
	ui.NewTester(view, 100, 100).Frame()
}
