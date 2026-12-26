package ant_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXSelectMultiTagRemoveColorTargets：antd 6.7.2
// select/style/select-input-multiple.js:89-104 的 `.selection-item-remove`：
// colorIcon（TextTertiary）、hover colorIconHover（Palette.Text），无背景，
// 自身无 color transition（父 selection-item 的 transition 只列 height/
// line-height/padding，且不继承）。本库旧实现子图标恒定 TextQuaternary +
// hover 背景 `Text.Alpha(.08)` 无 icon 色变化：旧探针 rect {73,33,14,14}，
// 初始 bg f0f0f0/min594；MoveTo 后立即 bg #dfdfdf/min552、图标不变。
func TestUIUXSelectMultiTagRemoveColorTargets(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() {
			ant.SelectMulti(tags, []string{"北京", "上海", "广州"})
		})
	}, 420, 140)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	label := fmt.Sprintf(ant.DefaultLocale().RemoveTagFormat, "北京")
	b, ok := tt.Find(label)
	if !ok {
		t.Fatal("找不到 SelectMulti 标签移除按钮")
	}
	if b.W < 13.9 || b.W > 14.11 || b.H < 13.9 || b.H > 14.11 {
		t.Fatalf("SelectMulti 移除按钮 bounds=%+v，want 14×14 命中框不变", b)
	}
	if b.X < 70 || b.X > 76 || b.Y < 30 || b.Y > 36 {
		t.Fatalf("SelectMulti 移除按钮 bounds=%+v 超出约定位置（旧探针 {73,33,14,14}）", b)
	}
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	bgPoint := ui.Point{X: b.X + 2, Y: b.Y + b.H/2}
	bg := func() uint32 { return uiuxPx(tt.Image(), bgPoint.X, bgPoint.Y) }
	minSum := func() int { return uploadMinRGBSum(tt.Image(), b) }
	beforeBg, beforeMin := bg(), minSum()
	if beforeBg != 0xf0f0f0 {
		t.Fatalf("移除按钮初始背景=%06x，want 标签底 f0f0f0", beforeBg)
	}
	if beforeMin < 480 || beforeMin > 505 {
		t.Fatalf("移除按钮初始最深色 minSum=%d，want colorIcon/TextTertiary 约 492（旧 TextQuaternary 594）", beforeMin)
	}
	tt.MoveTo(center)
	earlyBg, earlyMin := bg(), minSum()
	// antd remove 的 color 没有 transition：hover 应立即到 colorIconHover，
	// 背景也不应再叠黑（旧实现立刻变成 #dfdfdf）。
	if earlyBg != 0xf0f0f0 {
		t.Errorf("移除按钮 hover 背景=%06x，want 保持标签底 f0f0f0（旧黑8%%叠加 #dfdfdf）", earlyBg)
	}
	if earlyMin < 260 || earlyMin > 290 {
		t.Errorf("移除按钮 hover 首帧 minSum=%d，want 立即到 colorIconHover 约 276（旧 552）", earlyMin)
	}
	tt.Advance(350 * time.Millisecond)
	settledMin := minSum()
	if settledMin != earlyMin {
		t.Errorf("移除按钮 hover 350ms 后 minSum=%d，应保持立即到达的 %d（remove 无颜色 transition）", settledMin, earlyMin)
	}
	if tt.FrameRequested() {
		t.Error("hover 350ms 后应停帧")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 130})
	tt.Advance(350 * time.Millisecond)
	if got := minSum(); got < beforeMin-2 || got > beforeMin+2 {
		t.Errorf("移除按钮移出后 minSum=%d，应回初始约 %d", got, beforeMin)
	}
	if got := bg(); got != beforeBg {
		t.Errorf("移除按钮移出后背景=%06x，应回标签底 %06x", got, beforeBg)
	}
	if tt.FrameRequested() {
		t.Error("移出 350ms 后应停帧")
	}
}
