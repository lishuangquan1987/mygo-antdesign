package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXColorPickerTriggerColorTransitions：antd color-picker/style/index.js:203-213
// 的 trigger 声明 transition: all 200ms（未写 timing-function → CSS 默认 ease）。
// 本库 ColorPicker 的 trigger 此前 hover 描边与 open 的描边/2px 10% 光环硬切。
// 本轮挂 200ms EaseCSS Colors+Shadow：hover border → colorPrimaryHover，展开时
// 光环淡入，移出 hover（面板保持打开）描边 → colorPrimary。
func TestUIUXColorPickerTriggerColorTransitions(t *testing.T) {
	color := ui.NewSignal(s.Hex("#1677ff"))
	dl := ant.DefaultLocale()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
			ant.ColorPicker(color)
		})
	}, 480, 320)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, dl.ColorPickerLabel)
	if !ok {
		t.Fatal("找不到 ColorPicker trigger")
	}
	if btn.Bounds.W != 32 || btn.Bounds.H != 32 {
		t.Fatalf("ColorPicker trigger bounds=%+v，want 32×32", btn.Bounds)
	}
	// trigger 顶边 y=24 的 1px 描边：扫描取最深像素（初始 colorBorder）。
	topY := int(btn.Bounds.Y)
	bx, start := uploadDarkestTopPixel(tt.Image(),
		int(btn.Bounds.X)+1, int(btn.Bounds.X+btn.Bounds.W)-1, topY)
	if start != 0xd9d9d9 {
		t.Fatalf("ColorPicker trigger 初始边框=%06x，want colorBorder #d9d9d9", start)
	}
	borderPx := func() uint32 { return uiuxPx(tt.Image(), float32(bx), float32(topY)) }
	// 光环采样：顶边外 2px 的中线（shadow spread 2px 处）。
	hc := int(btn.Bounds.X + btn.Bounds.W/2)
	hy := topY - 2
	haloPx := func() uint32 { return uiuxPx(tt.Image(), float32(hc), float32(hy)) }
	if got := haloPx(); got != 0xffffff {
		t.Fatalf("未展开时 halo 应白：got=%06x", got)
	}
	if tt.FrameRequested() {
		t.Fatal("ColorPicker 静止时不应请求帧")
	}

	// 1) hover：边框 colorBorder → colorPrimaryHover，200ms。
	if err := tt.Hover(dl.ColorPickerLabel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("ColorPicker hover 应启动 200ms 描边过渡并请求帧")
	}
	first := borderPx()
	if first == start || first == 0x4096ff {
		t.Errorf("ColorPicker hover 首帧应在 colorBorder→colorPrimaryHover 之间：got=%06x", first)
	}
	samples := append([]uint32{first}, uploadColorLoop(tt, borderPx)...)
	if tt.FrameRequested() {
		t.Fatal("ColorPicker hover 过渡超过预期帧仍未停稳")
	}
	if got := samples[len(samples)-1]; got != 0x4096ff {
		t.Errorf("ColorPicker hover 终态=%06x，want colorPrimaryHover #4096ff", got)
	}
	if !containsOtherThan(samples, start, 0x4096ff) {
		t.Errorf("ColorPicker hover 应经过中间色：samples=%06x", samples)
	}
	if got := haloPx(); got != 0xffffff {
		t.Errorf("hover 不应出现 open 光环：halo=%06x", got)
	}

	// 2) 点击展开：指针仍在 trigger 上（hover 色保持），但 2px 10% 光环须
	//    Shadow 200ms 淡入。记录 immediate 及逐帧 halo。
	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("ColorPicker 展开应启动 200ms 光环/展开过渡并请求帧")
	}
	halo0 := haloPx()
	var halos []uint32
	var openBorders []uint32
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		halos = append(halos, haloPx())
		openBorders = append(openBorders, borderPx())
	}
	if tt.FrameRequested() {
		t.Fatal("ColorPicker 展开过渡超过预期帧仍未停稳")
	}
	haloEnd := halos[len(halos)-1]
	if haloEnd == 0xffffff {
		t.Errorf("展开后 open 光环未出现：haloEnd=%06x", haloEnd)
	}
	if halo0 != 0xffffff && halo0 != haloEnd && !containsOtherThan(halos, 0xffffff, haloEnd) {
		t.Errorf("ColorPicker 展开光环应经中间帧且从白开始：immediate=%06x samples=%06x", halo0, halos)
	}
	if !containsOtherThan(halos, 0xffffff, haloEnd) {
		t.Errorf("ColorPicker 展开光环应经过中间色：samples=%06x end=%06x", halos, haloEnd)
	}
	// 指针仍悬停：border 仍是 hover 色，未被 open active 色覆盖。
	for _, c := range openBorders {
		if c != 0x4096ff {
			t.Errorf("指针仍在 trigger 上时 border 应保持 colorPrimaryHover：got=%06x", c)
			break
		}
	}

	// 3) 移出 trigger（面板保持打开）：开放态描边 → colorPrimary #1677ff。
	tt.MoveTo(ui.Point{X: 4, Y: 310})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("ColorPicker 展开态移出 hover 应启动 200ms 描边过渡并请求帧")
	}
	first = borderPx()
	if first == 0x4096ff || first == 0x1677ff {
		t.Errorf("展开态移出 hover 首帧应在 PrimaryHover→Primary 之间：got=%06x", first)
	}
	samples = append([]uint32{first}, uploadColorLoop(tt, borderPx)...)
	if tt.FrameRequested() {
		t.Fatal("ColorPicker 展开态移出 hover 过渡超过预期帧仍未停稳")
	}
	if got := samples[len(samples)-1]; got != 0x1677ff {
		t.Errorf("展开态移出 hover 终态=%06x，want colorPrimary #1677ff", got)
	}
	if !containsOtherThan(samples, 0x4096ff, 0x1677ff) {
		t.Errorf("ColorPicker 展开态移出 hover 应经过中间色：samples=%06x", samples)
	}
}
