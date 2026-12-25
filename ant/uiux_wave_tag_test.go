package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXClickWaveTag：antd 6.7.2 Tag 只有 onClick（或 <a> 子节点）时才包
// Wave（es/tag/index.js:159,187）。补齐 TagOnClick 后点击 Tag 本体要触发回调
// 与外扩扩散环，结束后不残留像素或动画帧；纯展示标签不启用 Wave。
func TestUIUXClickWaveTag(t *testing.T) {
	clicks := 0
	var tag ui.Element
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			tag = ant.Tag("可点标签", ant.TagOnClick(func() { clicks++ }))
		})
	}, 280, 110)
	tt.Frame()
	tt.Frame()
	b := tag.Bounds()
	baseline := uiuxCopy(tt.Image())
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if clicks != 1 {
		t.Fatalf("TagOnClick 回调=%d，want 1", clicks)
	}
	if n := waveRingDiff(uiuxCopy(tt.Image()), baseline, b, 8); n != 0 {
		t.Errorf("点击第一帧（未推进时间）就出现 %d 个环像素", n)
	}
	tt.Advance(96 * time.Millisecond)
	early := uiuxCopy(tt.Image())
	extent := waveExtentLeft(early, baseline, b)
	t.Logf("Tag(%.0fx%.0f) wave early extent=%d ringPixels=%d", b.W, b.H, extent, waveRingDiff(early, baseline, b, 8))
	if extent <= 0 {
		t.Fatal("点击可点 Tag 后外围没有 Wave 扩散环")
	}
	if !tt.FrameRequested() {
		t.Fatal("Tag Wave 在 96ms 已静止（应继续扩散/淡出）")
	}
	tt.Advance(300 * time.Millisecond)
	spread := uiuxCopy(tt.Image())
	if got := waveExtentLeft(spread, baseline, b); got != 6 {
		t.Errorf("400ms 时 Tag Wave 外扩=%dpx，want 6px", got)
	}
	tt.Advance(1800 * time.Millisecond)
	done := uiuxCopy(tt.Image())
	if n := waveRingDiff(done, baseline, b, 8); n != 0 {
		t.Errorf("2.2s 后 Tag Wave 仍残留 %d 个像素", n)
	}
	if tt.FrameRequested() {
		t.Error("Tag Wave 2.2s 后仍请求动画帧")
	}
	if d := uiuxDiff(done, baseline); d != 0 {
		t.Errorf("Tag Wave 结束后与点击前有 %d 像素差", d)
	}
	tt.Close()
}

// TestTagOnClickCloseDoesNotBubble：antd Tag close icon 会 stopPropagation；
// 点 × 只走 TagOnClose，不触发标签本体的 TagOnClick；点标签文字才走本体。
func TestTagOnClickCloseDoesNotBubble(t *testing.T) {
	clicked, closed := 0, 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Tag("可关闭标签", ant.TagOnClick(func() { clicked++ }),
				ant.TagClosable(), ant.TagOnClose(func() { closed++ }))
		})
	}, 300, 110)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("可关闭标签"); err != nil {
		t.Fatalf("点击标签文字失败: %v", err)
	}
	if clicked != 1 || closed != 0 {
		t.Fatalf("点击标签本体后 clicked=%d closed=%d，want 1/0", clicked, closed)
	}
	info, ok := tt.AccessByRole(ui.RoleButton, ant.CurrentLocale().Close)
	if !ok {
		t.Fatalf("找不到 Tag 关闭按钮（%q）", ant.CurrentLocale().Close)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	if clicked != 1 || closed != 1 {
		t.Errorf("点击 × 后 clicked=%d closed=%d，want 1/1（关闭不应冒泡触发 TagOnClick）", clicked, closed)
	}
	tt.Close()
}
