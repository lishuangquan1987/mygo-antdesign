package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTimeInputCellColorTransitions：antd date-picker/style/panel.js:478-497
// 的 time-panel-cell-inner 声明 background-color 200ms（缺省 CSS ease），hover
// 取 cellHoverBg=controlItemBgHover=colorFillTertiary #f5f5f5，selected 取
// controlItemBgActive=SelectionBg #e6f4ff。本库 TimeInput 的 HH/MM 选项用
// s.Dynamic 在两者间硬切，且 hover 误用 FillSecondary #f0f0f0。本轮挂
// 200ms EaseCSS Colors 并把 hover 更正为 t.SurfaceHover（#f5f5f5）。
func TestUIUXTimeInputCellColorTransitions(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"))
		})
	}, 640, 580)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "开始时间")
	if !ok {
		t.Fatal("找不到 TimeInput 时钟按钮")
	}
	tt.ClickAt(fxCenterOf(btn))
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	o14, ok := fxVisibleOption(tt, "14", 0)
	if !ok {
		t.Fatal("面板打开后找不到当前小时 14")
	}
	// 选项宽 60、高 32；右侧 x+W-10 是纯背景（探针扫描右边 30px 无字形）。
	cx := int(o14.Bounds.X+o14.Bounds.W) - 10
	pt := func(name string) ui.Point {
		o, ok := fxVisibleOption(tt, name, 0)
		if !ok {
			t.Fatalf("找不到可见小时 %s", name)
		}
		return ui.Point{X: float32(cx), Y: o.Bounds.Y + o.Bounds.H/2}
	}
	pix := func(p ui.Point) uint32 { return uiuxPx(tt.Image(), p.X, p.Y) }
	p14 := pt("14")
	beforeOld := pix(p14)
	if beforeOld != 0xe6f4ff {
		t.Fatalf("初始小时 14 选中底=%06x，want SelectionBg #e6f4ff", beforeOld)
	}
	// 1) 键盘 ↓ 小时 14→15：列表 reveal 滚动 32px，两个同像素宽的小时选项
	// 同时淡出/淡入。必须先按滚动后的 bounds 重新取点。
	tt.Key(0, ui.KeyDown)
	if tm.Peek().Hour() != 15 {
		t.Fatalf("↓ 后 hour=%d，want 15", tm.Peek().Hour())
	}
	if !tt.FrameRequested() {
		t.Fatal("TimeInput 小时选中切换应启动 200ms 背景过渡并请求帧")
	}
	p14 = pt("14") // 滚动后 14 上移到 y97；新 15 落在旧 14 的位置 y129
	p15 := pt("15")
	old0, new0 := pix(p14), pix(p15)
	if old0 == 0xe6f4ff || old0 == 0xffffff {
		t.Errorf("切换首帧旧选中 14 应在 SelectionBg→白之间：got=%06x", old0)
	}
	if new0 == 0xffffff || new0 == 0xe6f4ff {
		t.Errorf("切换首帧新选中 15 应在白→SelectionBg 之间：got=%06x", new0)
	}
	var olds, news []uint32
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		olds = append(olds, pix(p14))
		news = append(news, pix(p15))
	}
	if tt.FrameRequested() {
		t.Fatal("TimeInput 小时选中过渡超过预期帧仍未停稳")
	}
	if got := olds[len(olds)-1]; got != 0xffffff {
		t.Errorf("旧选中 14 应淡出到白：got=%06x want=#ffffff", got)
	}
	if got := news[len(news)-1]; got != 0xe6f4ff {
		t.Errorf("新选中 15 应淡入到 SelectionBg：got=%06x want=#e6f4ff", got)
	}
	if !containsOtherThan(olds, 0xe6f4ff, 0xffffff) {
		t.Errorf("旧选中 14 淡出应经过中间色：samples=%06x", olds)
	}
	if !containsOtherThan(news, 0xffffff, 0xe6f4ff) {
		t.Errorf("新选中 15 淡入应经过中间色：samples=%06x", news)
	}
	o15s, _ := fxVisibleOption(tt, "15", 0)
	if !o15s.Selected {
		t.Error("过渡结束后 AccessSelected 应在小时 15")
	}

	// 2) 未选小时 16 hover：白 → controlItemBgHover / SurfaceHover #f5f5f5。
	p16 := pt("16")
	if got := pix(p16); got != 0xffffff {
		t.Fatalf("hover 前未选小时 16 应为白：got=%06x", got)
	}
	tt.MoveTo(p16)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("TimeInput 未选小时 hover 应启动 200ms 背景过渡并请求帧")
	}
	hover0 := pix(p16)
	if hover0 == 0xffffff || hover0 == 0xf5f5f5 {
		t.Errorf("hover 首帧应在白→SurfaceHover 之间：got=%06x", hover0)
	}
	var hoverSamples []uint32
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverSamples = append(hoverSamples, pix(p16))
	}
	if tt.FrameRequested() {
		t.Fatal("TimeInput 小时 hover 过渡超过预期帧仍未停稳")
	}
	if got := hoverSamples[len(hoverSamples)-1]; got != 0xf5f5f5 {
		t.Errorf("未选小时 hover 终态=%06x，want controlItemBgHover #f5f5f5", got)
	}
	if !containsOtherThan(hoverSamples, 0xffffff, 0xf5f5f5) {
		t.Errorf("TimeInput 小时 hover 应经过中间色：samples=%06x", hoverSamples)
	}
	tt.MoveTo(ui.Point{X: 4, Y: 570})
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if got := pix(p16); got != 0xffffff {
		t.Errorf("移出后小时 16 应回白：got=%06x want=#ffffff", got)
	}
	if tt.FrameRequested() {
		t.Error("TimeInput 小时 hover 移出过渡后仍请求帧")
	}
}
