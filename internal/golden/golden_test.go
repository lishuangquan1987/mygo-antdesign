package golden_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal/golden"
)

func pngBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// solid 生成纯色图；patch 把以 (x,y) 为左上角、w×h 的矩形涂成 c。
func solid(w, h int, bg color.NRGBA, patch *rect) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, bg)
		}
	}
	if patch != nil {
		for y := patch.y; y < patch.y+patch.h; y++ {
			for x := patch.x; x < patch.x+patch.w; x++ {
				img.SetNRGBA(x, y, patch.c)
			}
		}
	}
	return img
}

type rect struct {
	x, y, w, h int
	c          color.NRGBA
}

var (
	white = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	gray  = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
	black = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
)

func TestCompareExact(t *testing.T) {
	a := pngBytes(t, solid(20, 10, white, nil))
	b := pngBytes(t, solid(20, 10, white, nil))
	rep, err := golden.Compare(a, b, golden.Exact)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK || rep.Different != 0 {
		t.Errorf("相同图片应通过：%s", rep)
	}
}

func TestCompareReportsDiffArea(t *testing.T) {
	a := pngBytes(t, solid(100, 50, white, nil))
	b := pngBytes(t, solid(100, 50, white, &rect{10, 5, 20, 10, black}))
	rep, err := golden.Compare(a, b, golden.Exact)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK {
		t.Fatal("存在差异像素时 Exact 不应通过")
	}
	if rep.Different != 200 || rep.Total != 5000 {
		t.Errorf("差异像素 %d/%d, want 200/5000", rep.Different, rep.Total)
	}
	if want := image.Rect(10, 5, 30, 15); rep.Bounds != want {
		t.Errorf("差异区域 = %v, want %v", rep.Bounds, want)
	}
}

// 小于单通道容差的抗锯齿级差异在跨平台模式下被忽略。
func TestCompareToleratesSmallDelta(t *testing.T) {
	a := pngBytes(t, solid(40, 40, white, nil))
	near := color.NRGBA{R: 255 - 8, G: 255 - 8, B: 255 - 8, A: 255}
	b := pngBytes(t, solid(40, 40, white, &rect{0, 0, 40, 40, near}))
	rep, err := golden.Compare(a, b, golden.CrossPlatform)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK || rep.Different != 0 {
		t.Errorf("差值 8 < 容差 32 应忽略：%s", rep)
	}
	if rep, _ := golden.Compare(a, b, golden.Exact); rep.OK {
		t.Error("Exact 模式不应忽略任何差异")
	}
}

// 大块缺失（例如控件没渲染出来）必须被容差比对拦住。
func TestCompareCatchesGrossRegression(t *testing.T) {
	a := pngBytes(t, solid(100, 100, white, &rect{0, 0, 100, 60, gray}))
	b := pngBytes(t, solid(100, 100, white, nil)) // 整块控件消失
	rep, err := golden.Compare(a, b, golden.CrossPlatform)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK {
		t.Fatalf("整块区域消失应判失败：%s", rep)
	}
	if rep.Ratio < 0.5 {
		t.Errorf("差异占比 %.2f 应约等于 0.6", rep.Ratio)
	}
}

func TestCompareSizeMismatch(t *testing.T) {
	a := pngBytes(t, solid(10, 10, white, nil))
	b := pngBytes(t, solid(10, 11, white, nil))
	rep, err := golden.Compare(a, b, golden.CrossPlatform)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK || !strings.Contains(rep.Reason, "尺寸不同") {
		t.Errorf("尺寸不同应直接失败：%+v", rep)
	}
}

// 自适应高度画布在跨平台下允许小幅高度差：多出的背景行不计差异。
func TestCompareAutoHeightToleratesBackgroundExtension(t *testing.T) {
	a := pngBytes(t, solid(40, 40, white, &rect{5, 5, 20, 10, gray}))
	b := pngBytes(t, solid(40, 48, white, &rect{5, 5, 20, 10, gray}))
	rep, err := golden.Compare(a, b, golden.CrossPlatformAutoHeight)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK || rep.Different != 0 {
		t.Errorf("仅背景高度不同应通过：%s", rep)
	}
	if rep, _ := golden.Compare(a, b, golden.CrossPlatform); rep.OK {
		t.Error("未开启高度差容差时尺寸不同仍应失败")
	}
}

// 高度差超上限、宽度不同或补齐区域有内容差异时仍要拦住。
func TestCompareAutoHeightGuards(t *testing.T) {
	base := pngBytes(t, solid(40, 40, white, nil))
	tall := pngBytes(t, solid(40, 200, white, nil))
	if rep, _ := golden.Compare(base, tall, golden.CrossPlatformAutoHeight); rep.OK || !strings.Contains(rep.Reason, "尺寸不同") {
		t.Errorf("高度差超上限应判尺寸不匹配：%+v", rep)
	}
	wide := pngBytes(t, solid(48, 40, white, nil))
	if rep, _ := golden.Compare(base, wide, golden.CrossPlatformAutoHeight); rep.OK || !strings.Contains(rep.Reason, "尺寸不同") {
		t.Errorf("宽度不同应判尺寸不匹配：%+v", rep)
	}
	// 内容差异必须计入：基线在下部多出的 30 行有灰块，当前图是纯白且更矮。
	a := pngBytes(t, solid(40, 70, white, &rect{0, 40, 40, 30, gray}))
	b := pngBytes(t, solid(40, 40, white, nil))
	if rep, _ := golden.Compare(a, b, golden.CrossPlatformAutoHeight); rep.OK {
		t.Errorf("多出区域的内容差异应判失败：%s", rep)
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("GOLDEN_DIFF_DELTA", "48")
	t.Setenv("GOLDEN_DIFF_RATIO", "0.4")
	opt := golden.FromEnv()
	if opt.ChannelDelta != 48 || opt.MaxRatio != 0.4 {
		t.Errorf("FromEnv = %+v", opt)
	}
	t.Setenv("GOLDEN_DIFF_RATIO", "2") // 越界值忽略，保留默认
	if got := golden.FromEnv().MaxRatio; got != golden.CrossPlatform.MaxRatio {
		t.Errorf("越界 ratio 应回退默认，实际 %v", got)
	}
}
