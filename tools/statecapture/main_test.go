package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestStateCaptureSettlesTransitions 守住截图状态必须是过渡终点：Tester 时钟
// 默认静止，若 capture 不调用 Advance，主按钮 hover 会停在默认蓝与 #4096ff
// 之间的第一帧，pressed 也到不了 #0958d9，审图时会误判状态色没有生效。
func TestStateCaptureSettlesTransitions(t *testing.T) {
	dir := t.TempDir()
	label := "保存"
	n := capture(spec{
		file:  "primary",
		label: label,
		view:  func() { ant.Button(label, ant.Primary()) },
	}, ant.Light(), dir)
	if n < 4 {
		t.Fatalf("capture returned %d images, want default + hover + pressed + focus = 4", n)
	}
	// antd 6.7.2 亮色 blue 色板：hover = blue-5 #4096ff，active = blue-7 #0958d9。
	if !imageHasRGB(t, filepath.Join(dir, "primary-hover.png"), 0x40, 0x96, 0xff) {
		t.Errorf("hover.png did not settle at antd hover color #4096ff")
	}
	if !imageHasRGB(t, filepath.Join(dir, "primary-pressed.png"), 0x09, 0x58, 0xd9) {
		t.Errorf("pressed.png did not settle at antd active color #0958d9")
	}
}

func imageHasRGB(t *testing.T, path string, r, g, b uint8) bool {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			if uint8(cr>>8) == r && uint8(cg>>8) == g && uint8(cb>>8) == b {
				return true
			}
		}
	}
	return false
}
