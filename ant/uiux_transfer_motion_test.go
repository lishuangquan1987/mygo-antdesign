package ant_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTransferListItemColorTransitions：antd transfer/style/index.js:170-175
// 给 list-content-item 声明 transition: all 300ms（缺省 CSS ease）；:198-207
// 规定 hover=controlItemBgHover、checked=controlItemBgActive、checked:hover=
// controlItemBgActiveHover。本库 Transfer 行之前 Hover/When 都是硬切，且已选行
// hover 仍错误保持 controlItemBgActive。本轮给行挂 300ms EaseCSS Colors，同时把
// 已选 hover 终态改为 BgHoverColor(t, t.Accent)（与 Table 选中 hover 同源）。
func TestUIUXTransferListItemColorTransitions(t *testing.T) {
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
	items := []ant.TransferItem{
		{Key: "a", Label: "候选 A"},
		{Key: "b", Label: "候选 B"},
		{Key: "c", Label: "候选 C"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items)
	}, 560, 340)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	row, ok := uiuxSelAccessItem(tt, ui.RoleButton, "候选 B")
	if !ok {
		t.Fatal("找不到 Transfer 行 候选 B（RoleButton）")
	}
	// 行宽 178，右端留 16px 是纯行底（探针扫描 x=103..163 均为白）。
	x := int(row.Bounds.X+row.Bounds.W) - 16
	y := int(row.Bounds.Y + row.Bounds.H/2)
	pix := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	before := pix()
	if before == 0xf5f5f5 || before == 0xe6f4ff {
		t.Fatalf("Transfer 行初始底色不应已是 hover/selected 色：%06x", before)
	}
	if tt.FrameRequested() {
		t.Fatal("Transfer 静止时不应请求帧")
	}

	// 1) 未选行 hover：白 → SurfaceHover #f5f5f5，300ms。
	tt.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Transfer 行 hover 应启动 300ms 背景过渡并请求帧")
	}
	hover0 := pix()
	if hover0 == before || hover0 == 0xf5f5f5 {
		t.Errorf("Transfer 行 hover 首帧应处于白→SurfaceHover 之间：before=%06x got=%06x", before, hover0)
	}
	var hoverSamples []uint32
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverSamples = append(hoverSamples, pix())
	}
	if tt.FrameRequested() {
		t.Fatal("Transfer 行 hover 过渡超过预期帧仍未停稳")
	}
	if got := hoverSamples[len(hoverSamples)-1]; got != 0xf5f5f5 {
		t.Errorf("Transfer 行 hover 终态=%06x，want SurfaceHover #f5f5f5", got)
	}
	if !containsOtherThan(hoverSamples, before, 0xf5f5f5) {
		t.Errorf("Transfer 行 hover 应经过中间色：before=%06x samples=%06x", before, hoverSamples)
	}
	tt.MoveTo(ui.Point{X: 4, Y: 330})
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if got := pix(); got != before {
		t.Errorf("Transfer 行 hover 移出后应回白：got=%06x want=%06x", got, before)
	}
	if tt.FrameRequested() {
		t.Error("Transfer 行 hover 移出过渡后仍请求帧")
	}

	// 2) 用键盘 Space 勾选（指针不在行上，避免 hover 叠加）：白→SelectionBg。
	if err := tt.Focus("候选 B"); err != nil {
		t.Fatalf("聚焦候选 B 失败：%v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Transfer 行勾选应启动 300ms 背景过渡并请求帧")
	}
	select0 := pix()
	if select0 == before || select0 == 0xe6f4ff {
		t.Errorf("Transfer 行勾选首帧应处于白→SelectionBg 之间：before=%06x got=%06x", before, select0)
	}
	selSamples := collectTransferColorFrames(tt, pix)
	if tt.FrameRequested() {
		t.Fatal("Transfer 行勾选过渡超过预期帧仍未停稳")
	}
	if got := selSamples[len(selSamples)-1]; got != 0xe6f4ff {
		t.Errorf("Transfer 行勾选终态=%06x，want SelectionBg #e6f4ff", got)
	}
	if !containsOtherThan(selSamples, before, 0xe6f4ff) {
		t.Errorf("Transfer 行勾选应经过中间色：before=%06x samples=%06x", before, selSamples)
	}

	// 3) 再按 Space 取消勾选：SelectionBg → 白，300ms 回程。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Transfer 行取消勾选应启动 300ms 背景过渡并请求帧")
	}
	deselect0 := pix()
	if deselect0 == 0xe6f4ff || deselect0 == before {
		t.Errorf("Transfer 行取消勾选首帧应处于 SelectionBg→白之间：got=%06x", deselect0)
	}
	deselSamples := collectTransferColorFrames(tt, pix)
	if tt.FrameRequested() {
		t.Fatal("Transfer 行取消勾选过渡超过预期帧仍未停稳")
	}
	if got := deselSamples[len(deselSamples)-1]; got != before {
		t.Errorf("Transfer 行取消勾选终态=%06x，want 白 #%06x", got, before)
	}
	if !containsOtherThan(deselSamples, 0xe6f4ff, before) {
		t.Errorf("Transfer 行取消勾选应经过中间色：samples=%06x", deselSamples)
	}

	// 4) 重新勾选后，已选行 hover 取 controlItemBgActiveHover（#bae0ff）。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if got := pix(); got != 0xe6f4ff {
		t.Fatalf("重新勾选后应停在 SelectionBg #e6f4ff：got=%06x", got)
	}
	tt.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Transfer 已选行 hover 应启动 300ms 背景过渡并请求帧")
	}
	checked0 := pix()
	if checked0 == 0xe6f4ff || checked0 == 0xbae0ff {
		t.Errorf("Transfer 已选行 hover 首帧应处于 SelectionBg→ActiveHover 之间：got=%06x", checked0)
	}
	checkedSamples := collectTransferColorFrames(tt, pix)
	if tt.FrameRequested() {
		t.Fatal("Transfer 已选行 hover 过渡超过预期帧仍未停稳")
	}
	if got := checkedSamples[len(checkedSamples)-1]; got != 0xbae0ff {
		t.Errorf("Transfer 已选行 hover 终态=%06x，want controlItemBgActiveHover #bae0ff", got)
	}
	if !containsOtherThan(checkedSamples, 0xe6f4ff, 0xbae0ff) {
		t.Errorf("Transfer 已选行 hover 应经过中间色：samples=%06x", checkedSamples)
	}

	// 指针离开已选行：只回到 SelectionBg 基色，仍保持勾选。
	tt.MoveTo(ui.Point{X: 4, Y: 330})
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if got := pix(); got != 0xe6f4ff {
		t.Errorf("指针离开已选行应回到 SelectionBg：got=%06x want=#e6f4ff", got)
	}
	if tt.FrameRequested() {
		t.Error("Transfer 已选行 hover 移出过渡后仍请求帧")
	}
}

func collectTransferColorFrames(tt *ui.Tester, pix func() uint32) []uint32 {
	var samples []uint32
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		samples = append(samples, pix())
	}
	return samples
}

func containsOtherThan(samples []uint32, a, b uint32) bool {
	for _, c := range samples {
		if c != a && c != b {
			return true
		}
	}
	return false
}
