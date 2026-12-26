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
// （token.js:12；本地 internal.FillAlter(t)）；action 基础 colorIcon、
// hover 只转 handleHoverColor=colorPrimary（无背景）、disabled
// colorTextDisabled。旧测试的 SurfaceHover hover 灰色底是 Round27 的发现性
// 简化，本轮撤销为 antd 目标；press/cancel 背景仍是 fafafa↔ffffff。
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
	img := uiuxCopy(tt.Image())
	ix, iy, minSum := int(b.X), int(b.Y), 10000
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			p := img.RGBAAt(x, y)
			if sum := int(p.R) + int(p.G) + int(p.B); sum < minSum {
				ix, iy, minSum = x, y, sum
			}
		}
	}
	inkAt := func() (r, g, b uint8) {
		v := uiuxPx(tt.Image(), float32(ix), float32(iy))
		return uint8(v >> 16), uint8(v >> 8), uint8(v)
	}
	// hover 后按钮增高、arrow 随之位移，不能再用固定像素判断 hover 色；
	// 改在每次读取的当前 bounds 内量 max(B-R) 是否达到主色（Round108）。
	blueMax := func(r ui.Rect) int {
		m := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				p := tt.Image().RGBAAt(x, y)
				if d := int(p.B) - int(p.R); d > m {
					m = d
				}
			}
		}
		return m
	}
	baseR, baseG, baseB := inkAt()
	if baseR != baseG || baseG != baseB || baseR < 172 || baseR > 182 {
		t.Fatalf("初始 icon 最暗像素=%d,%d,%d，应为 colorIcon/TextTertiary 灰（约177）", baseR, baseG, baseB)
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
	if got := bg(); got != 0xffffff {
		t.Fatalf("antd hover 只改文字色，背景应保持 ffffff，实际 %06x", got)
	}
	incNow, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().NumberIncrease)
	if !ok {
		t.Fatal("hover 后找不到「增加数值」步进按钮")
	}
	if hoverBlue := blueMax(incNow.Bounds); hoverBlue < 100 {
		t.Errorf("NumberInput 步进按钮 hover 的 max(B-R)=%d，应为 colorPrimary 蓝（约159）", hoverBlue)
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
		if got != 0xffffff && got != 0xfafafa {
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
		t.Fatal("NumberInput 步进按钮取消按下应启动回到 hover 白底的过渡")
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
	if got := release[len(release)-1]; got != 0xffffff {
		t.Errorf("NumberInput 步进按钮取消按下后背景=%06x，want 回 hover ffffff", got)
	}
	foundMid = false
	for _, got := range release {
		if got != 0xfafafa && got != 0xffffff {
			foundMid = true
		}
	}
	if !foundMid {
		t.Fatalf("NumberInput 步进按钮取消按下应经过中间背景色：%06x", release)
	}
	if v.Peek() != 12 {
		t.Fatalf("取消按下不应改值：%v", v.Peek())
	}
	incNow, ok = tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().NumberIncrease)
	if !ok {
		t.Fatal("取消按下后找不到「增加数值」步进按钮")
	}
	if cancelBlue := blueMax(incNow.Bounds); cancelBlue < 100 {
		t.Errorf("取消按下后仍应保持 hover colorPrimary，max(B-R)=%d", cancelBlue)
	}

	// 移出：hover 文字色回 colorIcon/TextTertiary，背景保持白。
	tt.MoveTo(ui.Point{X: 2, Y: 170})
	tt.Advance(16 * time.Millisecond)
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮移出过渡超过预期帧仍未停稳")
	}
	if got := bg(); got != 0xffffff {
		t.Errorf("NumberInput 步进按钮移出后背景=%06x，want ffffff", got)
	}
	leftR, leftG, leftB := inkAt()
	if leftR != baseR || leftG != baseG || leftB != baseB {
		t.Errorf("移出后 icon=%d,%d,%d，应回初始 TextTertiary %d,%d,%d", leftR, leftG, leftB, baseR, baseG, baseB)
	}

	// 耗尽（disabled）：antd action disabled 色 colorTextDisabled（本地
	// TextDisabled=TextQuaternary）；旧实现 disabled 共用 TextMuted 不会变浅。
	v.Set(99)
	tt.Frame()
	tt.Frame()
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮耗尽禁用过渡超过预期帧仍未停稳")
	}
	if got := bg(); got != 0xffffff {
		t.Errorf("耗尽的步进按钮背景=%06x，want ffffff", got)
	}
	disR, disG, disB := inkAt()
	if disR != disG || disG != disB {
		t.Errorf("耗尽 disabled icon=%d,%d,%d，应为灰色 TextDisabled", disR, disG, disB)
	}
	if disR <= baseR {
		t.Errorf("耗尽 disabled icon 最暗像素=%d，应比初始 TextTertiary %d 更浅（colorTextDisabled）", disR, baseR)
	}
	if disR < 205 || disR > 215 {
		t.Errorf("耗尽 disabled icon 最暗像素=%d，want colorTextDisabled 约 211", disR)
	}
}
