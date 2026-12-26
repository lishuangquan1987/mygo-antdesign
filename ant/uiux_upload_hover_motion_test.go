package ant_test

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uploadDarkestTopPixel 在矩形顶边的 1px 虚线里找最难认的像素（虚线两端
// 半透明像素会偏浅，取最深的一颗作稳定采样点，避开形状变化）。
func uploadDarkestTopPixel(img *image.RGBA, x0, x1, y int) (int, uint32) {
	bestX, best := x0, uint32(0xffffff)
	bestSum := 1 << 30
	for x := x0; x < x1; x++ {
		c := img.RGBAAt(x, y)
		sum := int(c.R) + int(c.G) + int(c.B)
		if sum < bestSum {
			bestSum, bestX, best = sum, x, uiuxPx(img, float32(x), float32(y))
		}
	}
	return bestX, best
}

func uploadColorLoop(tt *ui.Tester, sample func() uint32) []uint32 {
	var out []uint32
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		out = append(out, sample())
	}
	return out
}

// uploadMinRGBSum 返回矩形内最深像素的 RGB 和，用作透明度渐显（0 → 1）的
// 单一数值指标：白底 765，全显 Danger 红约 411。
func uploadMinRGBSum(img *image.RGBA, r ui.Rect) int {
	best := 765
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			if sum := int(c.R) + int(c.G) + int(c.B); sum < best {
				best = sum
			}
		}
	}
	return best
}

// TestUIUXUploadHoverColorTransitions：antd upload/style/dragger.js:18 与
// picture.js:103 的 dashed 上传区 border-color 300ms（缺省 CSS ease），
// list.js:27 的 list-item background-color 300ms（controlItemBgHover
// #f5f5f5）。本库 dragger / picture 上传格此前 hover 边框硬切，列表行也不过渡。
// 本轮把 300ms EaseCSS Colors 挂到三处；Dragger hover 色同时按 antd 的
// colorPrimaryHover（#4096ff）更正，picture-card 上传格为 colorPrimary
// （#1677ff）不变。
func TestUIUXUploadHoverColorTransitions(t *testing.T) {
	dl := ant.DefaultLocale()
	empty := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
	const white = uint32(0xffffff)

	t.Run("dragger border", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(700)).Children(func() {
				ant.Upload(empty)
			})
		}, 800, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		zone, ok := tt.AccessByRole(ui.RoleButton, dl.UploadHint)
		if !ok {
			t.Fatal("找不到 Upload 拖放区")
		}
		// 虚线边框在 zone 顶边（bounds.Y）上；取最深的虚线像素。
		topY := int(zone.Bounds.Y)
		bx, start := uploadDarkestTopPixel(tt.Image(),
			int(zone.Bounds.X)+1, int(zone.Bounds.X+zone.Bounds.W)-1, topY)
		if start != 0xd9d9d9 {
			t.Fatalf("Dragger 初始边框像素=%06x，want colorBorder #d9d9d9", start)
		}
		if tt.FrameRequested() {
			t.Fatal("Upload 静止时不应请求帧")
		}
		px := func() uint32 { return uiuxPx(tt.Image(), float32(bx), float32(topY)) }
		if err := tt.Hover(dl.UploadHint); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("Dragger 悬停应启动 300ms border-color 过渡并请求帧")
		}
		first := px()
		if first == start || first == 0x4096ff {
			t.Errorf("Dragger hover 首帧应在 colorBorder→colorPrimaryHover 之间：got=%06x", first)
		}
		samples := append([]uint32{first}, uploadColorLoop(tt, px)...)
		if tt.FrameRequested() {
			t.Fatal("Dragger 悬停过渡超过预期帧仍未停稳")
		}
		if got := samples[len(samples)-1]; got != 0x4096ff {
			t.Errorf("Dragger hover 终态=%06x，want colorPrimaryHover #4096ff", got)
		}
		if !containsOtherThan(samples, start, 0x4096ff) {
			t.Errorf("Dragger hover 应经过中间色：samples=%06x", samples)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 400})
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if got := px(); got != start {
			t.Errorf("Dragger 移出应回初始 border：got=%06x want=%06x", got, start)
		}
		if tt.FrameRequested() {
			t.Error("Dragger hover 移出过渡后仍请求帧")
		}
	})

	t.Run("list row", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "完成.pdf", Path: "/tmp/done.pdf"}}, slices.Equal)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(700)).Children(func() {
				ant.Upload(files)
			})
		}, 800, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		text, ok := tt.Find("完成.pdf")
		if !ok {
			t.Fatal("找不到文件行 完成.pdf")
		}
		// 文字 Access bounds 宽 584（Grow 占满余宽）；取右侧纯行底（x=540），
		// 避开文件名/图标与行尾移除按钮。
		x := int(text.X+text.W) - 100
		y := int(text.Y + text.H/2)
		pix := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		start := pix()
		if start != white {
			t.Fatalf("Upload 列表行初始底色=%06x，want #ffffff", start)
		}
		if err := tt.Hover("完成.pdf"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("Upload 列表行悬停应启动 300ms background-color 过渡并请求帧")
		}
		first := pix()
		if first == start || first == 0xf5f5f5 {
			t.Errorf("Upload 列表行 hover 首帧应处于白→controlItemBgHover 之间：got=%06x", first)
		}
		samples := append([]uint32{first}, uploadColorLoop(tt, pix)...)
		if tt.FrameRequested() {
			t.Fatal("Upload 列表行 hover 过渡超过预期帧仍未停稳")
		}
		if got := samples[len(samples)-1]; got != 0xf5f5f5 {
			t.Errorf("Upload 列表行 hover 终态=%06x，want controlItemBgHover #f5f5f5", got)
		}
		if !containsOtherThan(samples, start, 0xf5f5f5) {
			t.Errorf("Upload 列表行 hover 应经过中间色：samples=%06x", samples)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 400})
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if got := pix(); got != start {
			t.Errorf("Upload 列表行移出应回白：got=%06x want=%06x", got, start)
		}
	})

	t.Run("picture add border", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(700)).Children(func() {
				ant.Upload(empty, ant.UploadPictureCard())
			})
		}, 800, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		add, ok := tt.AccessByRole(ui.RoleButton, dl.UploadClick)
		if !ok {
			t.Fatal("找不到 picture-card 上传格")
		}
		topY := int(add.Bounds.Y)
		bx, start := uploadDarkestTopPixel(tt.Image(),
			int(add.Bounds.X)+1, int(add.Bounds.X+add.Bounds.W)-1, topY)
		if start != 0xd9d9d9 {
			t.Fatalf("picture-card 上传格初始边框=%06x，want colorBorder #d9d9d9", start)
		}
		pix := func() uint32 { return uiuxPx(tt.Image(), float32(bx), float32(topY)) }
		if err := tt.Hover(dl.UploadClick); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("picture-card 上传格悬停应启动 300ms border-color 过渡并请求帧")
		}
		first := pix()
		if first == start || first == 0x1677ff {
			t.Errorf("picture-card 上传格 hover 首帧应处于 border→colorPrimary 之间：got=%06x", first)
		}
		samples := append([]uint32{first}, uploadColorLoop(tt, pix)...)
		if tt.FrameRequested() {
			t.Fatal("picture-card 上传格 hover 过渡超过预期帧仍未停稳")
		}
		if got := samples[len(samples)-1]; got != 0x1677ff {
			t.Errorf("picture-card 上传格 hover 终态=%06x，want colorPrimary #1677ff", got)
		}
		if !containsOtherThan(samples, start, 0x1677ff) {
			t.Errorf("picture-card 上传格 hover 应经过中间色：samples=%06x", samples)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 400})
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if got := pix(); got != start {
			t.Errorf("picture-card 上传格移出应回初始 border：got=%06x want=%06x", got, start)
		}
	})

	// 已选 picture-card 文件格：cell 自己的单槽 Transition 已被 300ms
	// EaseInOutCirc Enter/Exit 占用，故改由独立绝对覆盖层承担边框 Colors
	// 300ms（antd picture.js:103）；hover 时描边→colorPrimary #1677ff。
	t.Run("picture file border", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "封面.png", Path: "/c.png"}}, slices.Equal)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(700)).Children(func() {
				ant.Upload(files, ant.UploadPictureCard())
			})
		}, 800, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		cell, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf(dl.UploadRemoveFormat, "封面.png"))
		if !ok {
			t.Fatal("找不到已选 picture-card 文件格")
		}
		if cell.Bounds.W != 104 || cell.Bounds.H != 104 {
			t.Fatalf("已选 picture-card bounds=%+v，want 104×104", cell.Bounds)
		}
		topY := int(cell.Bounds.Y)
		bx, start := uploadDarkestTopPixel(tt.Image(),
			int(cell.Bounds.X)+1, int(cell.Bounds.X+cell.Bounds.W)-1, topY)
		if start != 0xd9d9d9 {
			t.Fatalf("已选 picture-card 初始边框=%06x，want colorBorder #d9d9d9", start)
		}
		pix := func() uint32 { return uiuxPx(tt.Image(), float32(bx), float32(topY)) }
		if err := tt.Hover("封面.png"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("已选 picture-card 文件格悬停应启动 300ms border-color 过渡并请求帧")
		}
		first := pix()
		if first == start || first == 0x1677ff {
			t.Errorf("已选 picture-card 文件格 hover 首帧应在 border→colorPrimary 之间：got=%06x", first)
		}
		samples := append([]uint32{first}, uploadColorLoop(tt, pix)...)
		if tt.FrameRequested() {
			t.Fatal("已选 picture-card 文件格 hover 过渡超过预期帧仍未停稳")
		}
		if got := samples[len(samples)-1]; got != 0x1677ff {
			t.Errorf("已选 picture-card 文件格 hover 终态=%06x，want colorPrimary #1677ff", got)
		}
		if !containsOtherThan(samples, start, 0x1677ff) {
			t.Errorf("已选 picture-card 文件格 hover 应经过中间色：samples=%06x", samples)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 400})
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if got := pix(); got != start {
			t.Errorf("已选 picture-card 文件格移出应回初始 border：got=%06x want=%06x", got, start)
		}
	})

	// 已选 picture-card 的「移除」提示占用固定行高，hover 时通过透明度显示。
	// antd picture.js:162-170 的 actions 容器 transition: all 300ms，opacity
	// 0→1；此前本库只有 s.Opacity 硬切，现挂 uploadHoverColorMotion Opacity。
	t.Run("picture file remove text fade", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "封面.png", Path: "/c.png"}}, slices.Equal)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(700)).Children(func() {
				ant.Upload(files, ant.UploadPictureCard())
			})
		}, 800, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		text, ok := tt.Find(dl.UploadRemove)
		if !ok {
			t.Fatalf("找不到 picture-card 悬停提示 %q", dl.UploadRemove)
		}
		metric := func() int { return uploadMinRGBSum(tt.Image(), text) }
		start := metric()
		if start != 765 {
			t.Fatalf("初始化 %q 应为全透明（白底 RGB 和=765），got=%d", dl.UploadRemove, start)
		}
		if tt.FrameRequested() {
			t.Fatal("Upload 静止时不应请求帧")
		}
		if err := tt.Hover("封面.png"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("picture-card 文件格悬停应启动 300ms 移除文字淡入并请求帧")
		}
		first := metric()
		var fadeIn []int
		for i := 0; i < 24 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			fadeIn = append(fadeIn, metric())
		}
		if tt.FrameRequested() {
			t.Fatal("picture-card 移除文字淡入超过预期帧仍未停稳")
		}
		const shown = 411 // Danger #ff4d4f 全显时最深的 RGB 和
		if got := fadeIn[len(fadeIn)-1]; got != shown {
			t.Errorf("picture-card 移除文字 hover 终态 metric=%d，want %d（全显 Danger）", got, shown)
		}
		sawMid := first != start && first != shown
		for _, v := range fadeIn {
			if v != start && v != shown {
				sawMid = true
			}
		}
		if !sawMid {
			t.Errorf("picture-card 移除文字淡入未经过中间透明度：first=%d samples=%v", first, fadeIn)
		}
		// 移出：300ms 淡出回全透明。
		tt.MoveTo(ui.Point{X: 4, Y: 400})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("picture-card 文件格移出应启动 300ms 移除文字淡出并请求帧")
		}
		var fadeOut []int
		for i := 0; i < 24 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			fadeOut = append(fadeOut, metric())
		}
		if tt.FrameRequested() {
			t.Fatal("picture-card 移除文字淡出超过预期帧仍未停稳")
		}
		if got := fadeOut[len(fadeOut)-1]; got != start {
			t.Errorf("picture-card 移除文字移出终态 metric=%d，want 白底 %d", got, start)
		}
		sawOutMid := false
		for _, v := range fadeOut {
			if v != start && v != shown {
				sawOutMid = true
			}
		}
		if !sawOutMid {
			t.Errorf("picture-card 移除文字淡出未经过中间透明度：samples=%v", fadeOut)
		}
	})
}
