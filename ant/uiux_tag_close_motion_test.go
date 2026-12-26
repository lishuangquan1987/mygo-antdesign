package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXTagCloseHoverColorCSSEase：antd 6.7.2 tag/style/index.js:32,42-50
// 的 `.ant-tag` 与 `.ant-tag-close-icon` 都声明 `transition: all 200ms`
// （motionDurationMid，未写 timing-function → CSS 默认 ease）；此前本库 Tag
// 本体与关闭图标用 internal.MotionMid()（200ms antd motionEaseInOut），96ms
// 采样偏慢。改为 tagColorMotion（200ms internal.EaseCSS），用最暗像素的
// 红色通道按进度核对；同样法下原 easeInOut 约 .814，CSS ease 约 .910。
func TestUIUXTagCloseHoverColorCSSEase(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(24)).Children(func() {
			ant.Tag("可关闭", ant.TagClosable())
		})
	}, 360, 120)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Close)
	if !ok {
		t.Fatal("找不到 Tag 关闭按钮")
	}
	b := btn.Bounds
	pt := stepsDarkestPixel(tt.Image(), b)
	redAt := func() uint8 { return tt.Image().RGBAAt(int(pt.X), int(pt.Y)).R }
	before := redAt()
	if before < 148 || before > 164 {
		t.Fatalf("Tag 关闭图标初始红通道=%d，want colorIcon≈156", before)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Tag 不应请求帧")
	}
	if err := tt.Hover(ant.DefaultLocale().Close); err != nil {
		t.Fatalf("悬停 Tag 关闭按钮失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Tag 关闭按钮 hover 应启动 200ms 颜色过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := redAt()
	if !tt.FrameRequested() {
		t.Fatal("Tag 关闭按钮 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := redAt()
	if tt.FrameRequested() {
		t.Fatal("Tag 关闭按钮 hover 300ms 后仍请求帧")
	}
	if final >= before || mid == before || mid == final {
		t.Fatalf("Tag 关闭图标应走中间色：before=%d mid=%d final=%d", before, mid, final)
	}
	got := inputMotionProgress(before, mid, final)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Tag close 96ms R: base=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		before, mid, final, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Tag 关闭图标 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .814）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Tag 关闭图标 hover 结束后不应再请求帧")
	}
}
