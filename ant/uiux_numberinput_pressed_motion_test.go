package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXNumberInputStepPressedBackgroundTransition：antd 6.7.2
// input-number/style/index.js:146-166 的 step action 声明
// `transition: all ${motionDurationMid} linear`（200ms linear），
// `:active:not(disabled)` 背景 handleActiveBg = colorFillAlter
// （token.js:12；本地 internal.FillAlter(t)）。本库步进按钮已有 200ms
// linear 的 Colors（用于 hover / 边界禁用），但 Style 没有 Pressed 背景；
// 本轮补 `Pressed(Background(FillAlter))`。既有发现性简化（常显、hover 用
// SurfaceHover 背景 + Text）与高度几何不变。
func TestUIUXNumberInputStepPressedBackgroundTransition(t *testing.T) {
	v := ui.NewSignal(12.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"))
		})
	}, 360, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	inc, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().NumberIncrease)
	if !ok {
		t.Fatal("找不到「增加数值」步进按钮")
	}
	b := inc.Bounds
	px, py := int(b.X)+4, int(b.Y+b.H/2) // 按钮左侧空背景，避开箭头
	bg := func() uint32 { return uiuxPx(tt.Image(), float32(px), float32(py)) }
	if got := bg(); got != 0xffffff {
		t.Fatalf("NumberInput 步进按钮初始背景=%06x，want ffffff", got)
	}
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.MoveTo(center)
	tt.Frame()
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮 hover 超过预期帧仍未停稳")
	}
	if got := bg(); got != 0xf5f5f5 {
		t.Fatalf("NumberInput 步进按钮 hover 背景=%06x，want f5f5f5", got)
	}
	tt.Press(center, 0)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮按下应启动 colorFillAlter 背景过渡")
	}
	press := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		press = append(press, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮按下过渡超过预期帧仍未停稳")
	}
	if got := press[len(press)-1]; got != 0xfafafa {
		t.Errorf("NumberInput 步进按钮按下背景=%06x，want handleActiveBg / colorFillAlter fafafa", got)
	}
	foundMid := false
	for _, got := range press {
		if got != 0xf5f5f5 && got != 0xfafafa {
			foundMid = true
		}
	}
	if !foundMid {
		t.Fatalf("NumberInput 步进按钮按下应经过中间背景色：%06x", press)
	}
	if v.Peek() != 12 {
		t.Fatalf("按下尚未释放时不应改值：%v", v.Peek())
	}
	tt.CancelPress()
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮取消按下应启动回到 hover 背景的过渡")
	}
	release := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		release = append(release, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮取消按下过渡超过预期帧仍未停稳")
	}
	if got := release[len(release)-1]; got != 0xf5f5f5 {
		t.Errorf("NumberInput 步进按钮取消按下后背景=%06x，want 回 hover f5f5f5", got)
	}
	foundMid = false
	for _, got := range release {
		if got != 0xfafafa && got != 0xf5f5f5 {
			foundMid = true
		}
	}
	if !foundMid {
		t.Fatalf("NumberInput 步进按钮取消按下应经过中间背景色：%06x", release)
	}
	if v.Peek() != 12 {
		t.Fatalf("取消按下不应改值：%v", v.Peek())
	}
}
