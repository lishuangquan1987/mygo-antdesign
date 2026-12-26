package ant_test

import (
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// stepsDarkestPixel returns the darkest (most opaque glyph) pixel in r, used
// as a stable place to read a title's text color.
func stepsDarkestPixel(img *image.RGBA, r ui.Rect) ui.Point {
	best := 1 << 30
	var p ui.Point
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			c := img.RGBAAt(x, y)
			sum := int(c.R) + int(c.G) + int(c.B)
			if sum < best {
				best = sum
				p = ui.Point{X: float32(x), Y: float32(y)}
			}
		}
	}
	return p
}

// TestUIUXStepsHoverColorTransition：antd steps/style/index.js:82-85 给
// title/subtitle/content/rail 声明 transition: all 300ms；icon.js:32 给图标
// 声明 background-color/border/color/... 300ms。未写 timing-function 时缺省
// 是 CSS ease。本库可点击步骤的 GroupHover 之前直接硬切图标底色、编号
// 与标题/描述文字。现在挂 300ms EaseCSS Colors：悬停时图标底与文字颜色逐帧
// 插值到 PrimaryHover，移开后平滑恢复。
func TestUIUXStepsHoverColorTransition(t *testing.T) {
	cur := ui.NewSignal(0)
	items := []ant.StepItem{
		{Title: "第一步", Content: "这是描述信息。"},
		{Title: "第二步", Content: "这是描述信息。"},
		{Title: "第三步", Content: "这是描述信息。"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(680)).Children(func() {
			ant.Steps(cur, items, ant.StepsClickable())
		})
	}, 720, 220)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	titleRect, ok := tt.Find("第二步")
	if !ok {
		t.Fatal("找不到第二步标题")
	}
	var itemBounds ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && strings.Contains(a.Name, "第二步") {
			itemBounds = ui.Rect{X: float32(a.Bounds.X), Y: float32(a.Bounds.Y), W: float32(a.Bounds.W), H: float32(a.Bounds.H)}
			break
		}
	}
	if itemBounds.W == 0 {
		t.Fatal("找不到第二步可点击整项的 bounds")
	}
	// 图标在标题左侧：第二步 item 的 x+9、y+16 位于 32px 圆形图标底的内部。
	iconPt := ui.Point{X: itemBounds.X + 9, Y: itemBounds.Y + 16}
	titlePt := stepsDarkestPixel(tt.Image(), titleRect)
	pix := func(p ui.Point) uint32 { return uiuxPx(tt.Image(), p.X, p.Y) }
	beforeTitle, beforeIcon := pix(titlePt), pix(iconPt)
	if tt.FrameRequested() {
		t.Fatal("Steps 静止时不应请求帧")
	}

	if err := tt.Hover("第二步"); err != nil {
		t.Fatalf("悬停第二步失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Steps 悬停应启动 300ms 颜色过渡并请求帧")
	}
	hover0 := pix(titlePt)
	if hover0 == beforeTitle {
		t.Errorf("Steps 悬停首帧标题应开始离开等待灰：before=%06x got=%06x", beforeTitle, hover0)
	}
	if pix(iconPt) == beforeIcon {
		t.Errorf("Steps 悬停首帧图标底应开始离开等待色：before=%06x got=%06x", beforeIcon, pix(iconPt))
	}

	var titleSamples, iconSamples []uint32
	for _, d := range []time.Duration{16 * time.Millisecond, 32 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond} {
		tt.Advance(d)
		titleSamples = append(titleSamples, pix(titlePt))
		iconSamples = append(iconSamples, pix(iconPt))
	}
	endTitle, endIcon := titleSamples[len(titleSamples)-1], iconSamples[len(iconSamples)-1]
	t.Logf("title colors: before=%06x hover0=%06x frames=%06x end=%06x", beforeTitle, hover0, titleSamples, endTitle)
	t.Logf("icon colors: before=%06x frames=%06x end=%06x", beforeIcon, iconSamples, endIcon)
	if endTitle == beforeTitle || endIcon == beforeIcon {
		t.Errorf("Steps 悬停结束后颜色应到达 PrimaryHover：title=%06x (%06x) icon=%06x (%06x)", endTitle, beforeTitle, endIcon, beforeIcon)
	}
	// Advance(16)+Advance(32) 后的样本仍在起止之间且不同于首帧/终态。
	midTitle := titleSamples[1]
	if midTitle == beforeTitle || midTitle == endTitle || midTitle == titleSamples[0] {
		t.Errorf("Steps 标题颜色应在 300ms 内持续插值：before=%06x hover0=%06x mid1=%06x mid2=%06x end=%06x", beforeTitle, hover0, titleSamples[0], midTitle, endTitle)
	}
	midIcon := iconSamples[1]
	if midIcon == beforeIcon || midIcon == endIcon || midIcon == iconSamples[0] {
		t.Errorf("Steps 图标底应在 300ms 内持续插值：before=%06x img0=%06x mid1=%06x mid2=%06x end=%06x", beforeIcon, iconSamples[0], midIcon, iconSamples[1], endIcon)
	}
	if tt.FrameRequested() {
		t.Error("Steps 悬停颜色过渡结束后仍请求帧")
	}

	// 移开指针：标题与图标颜色平滑回到等待色，最终与初始值一致。
	tt.MoveTo(ui.Point{X: 714, Y: 210})
	if !tt.FrameRequested() {
		t.Fatal("指针移开 Steps 应启动回等待色的过渡")
	}
	off0 := pix(titlePt)
	tt.Advance(16 * time.Millisecond)
	offMid := pix(titlePt)
	if offMid == off0 || offMid == endTitle {
		t.Errorf("移开 16ms 后标题颜色应在 hover 与等待色之间：off0=%06x mid=%06x hover=%06x", off0, offMid, endTitle)
	}
	tt.Advance(300 * time.Millisecond)
	if got := pix(titlePt); got != beforeTitle {
		t.Errorf("移开过渡结束后标题应恢复等待灰：got=%06x want=%06x", got, beforeTitle)
	}
	if got := pix(iconPt); got != beforeIcon {
		t.Errorf("移开过渡结束后图标底应恢复等待色：got=%06x want=%06x", got, beforeIcon)
	}
	if tt.FrameRequested() {
		t.Error("Steps 移开颜色过渡结束后仍请求帧")
	}
}
