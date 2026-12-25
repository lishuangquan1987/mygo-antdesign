package ant_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal/qrcode"
)

func uiuxQRImage(t *testing.T, content string, opts ...ant.QRCodeOption) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.QRCode(content, opts...)
	}, 200, 200)
	tt.Frame()
	tt.Frame()
	img := uiuxCopy(tt.Image())
	tt.Close()
	return img
}

func uiuxQRRunAtTop(img *image.RGBA) int {
	run := 0
	for x := 0; x < img.Bounds().Dx(); x++ {
		r, _, _, _ := img.At(x, 0).RGBA()
		if r>>8 < 128 {
			run++
		} else if run > 0 {
			break
		}
	}
	return run
}

// TestUIUXQRCodeErrorLevel：对齐 antd errorLevel L/M/Q/H（默认 M）：纠错级的
// 实际矩阵大小递增（L7% < M15% < Q25% < H30%），且同一内容/尺寸下先关闭
// quiet zone 计数再计算模块；borderless 时矩阵铺满 160px，顶行左上 finder
// 的黑 run 应≈7 个模块。默认、显式 Medium 与未知值回落等价；级别必须进入
// 位图缓存键，连续渲染不同级别得到不同矩阵而不是复用 M。
func TestUIUXQRCodeErrorLevel(t *testing.T) {
	content := "https://example.com/mygo-antdesign/qr?level=round22&payload=0123456789abcdefghijklmnopqrstuvwxyz"
	baseOpts := []ant.QRCodeOption{ant.QRCodeSizeDIP(160), ant.QRCodeBordered(false)}
	levels := []struct {
		name string
		kind ant.QRCodeErrorLevelKind
		rec  qrcode.RecoveryLevel
		mods int
	}{
		{"L", ant.QRCodeErrorLow, qrcode.Low, 37},
		{"M", ant.QRCodeErrorMedium, qrcode.Medium, 41},
		{"Q", ant.QRCodeErrorQuartile, qrcode.High, 49},
		{"H", ant.QRCodeErrorHigh, qrcode.Highest, 53},
	}
	var shots []*image.RGBA
	for _, tc := range levels {
		q, err := qrcode.New(content, tc.rec)
		if err != nil {
			t.Fatal(err)
		}
		q.DisableBorder = true
		if got := len(q.Bitmap()); got != tc.mods {
			t.Fatalf("%s 实际矩阵模块数=%d，want %d", tc.name, got, tc.mods)
		}
		opts := append(append([]ant.QRCodeOption{}, baseOpts...), ant.QRCodeErrorLevel(tc.kind))
		img := uiuxQRImage(t, content, opts...)
		run := uiuxQRRunAtTop(img)
		want := int(math.Round(7 * 160 / float64(tc.mods)))
		t.Logf("level %s modules=%d first black run=%d want≈%d", tc.name, tc.mods, run, want)
		if int(math.Abs(float64(run-want))) > 1 {
			t.Errorf("level %s top finder run=%d，want≈%d（模块数=%d）", tc.name, run, want, tc.mods)
		}
		for i, prev := range shots {
			if uiuxSameRGBA(prev, img) {
				t.Errorf("level %s 与 %s 画面相同，errorLevel 未生效", tc.name, levels[i].name)
			}
		}
		shots = append(shots, img)
	}

	// 默认与显式 M、未知枚举回落 M 均逐字节一致。
	def := uiuxQRImage(t, content, baseOpts...)
	m := uiuxQRImage(t, content, append(append([]ant.QRCodeOption{}, baseOpts...), ant.QRCodeErrorLevel(ant.QRCodeErrorMedium))...)
	bad := uiuxQRImage(t, content, append(append([]ant.QRCodeOption{}, baseOpts...), ant.QRCodeErrorLevel(ant.QRCodeErrorLevelKind(99)))...)
	if !uiuxSameRGBA(def, m) || !uiuxSameRGBA(def, bad) || !uiuxSameRGBA(def, shots[1]) {
		t.Error("QRCodeErrorLevel 默认 / 显式 M / 未知值回落 / 首次 M 应渲染一致")
	}
}

func uiuxOrangeBounds(img *image.RGBA) (image.Rectangle, int) {
	var box image.Rectangle
	n, found := 0, false
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
			if r8 > 230 && g8 > 100 && g8 < 170 && b8 < 40 {
				n++
				if !found {
					box = image.Rect(x, y, x+1, y+1)
					found = true
				} else {
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
	}
	return box, n
}

// TestUIUXQRCodeIcon：antd icon 的 rc-qrcode 语义：默认40px、居中；按
// getImageSettings 的模块坐标 floor/ceil excavation 清掉被图标盖住的码点（含
// 外扩白边），未被挖空的模块不变。图标由 *ui.Bitmap 提供；nil/未传无效果，
// QRCodeIconSizeDIP 可调正方形尺寸。
func TestUIUXQRCodeIcon(t *testing.T) {
	content := "https://example.com/qr"
	baseOpts := []ant.QRCodeOption{ant.QRCodeSizeDIP(160), ant.QRCodeBordered(false)}
	iconRGBA := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			iconRGBA.SetRGBA(x, y, color.RGBA{R: 255, G: 136, B: 0, A: 255})
		}
	}
	icon := ui.NewBitmap(iconRGBA)
	base := uiuxQRImage(t, content, baseOpts...)
	withIcon := uiuxQRImage(t, content, append(append([]ant.QRCodeOption{}, baseOpts...), ant.QRCodeIcon(icon))...)
	box, orangeN := uiuxOrangeBounds(withIcon)
	t.Logf("default40 icon orange box=%v pixels=%d", box, orangeN)
	if orangeN == 0 {
		t.Fatal("QRCodeIcon 未绘制图标")
	}
	if math.Abs(float64(box.Dx()-40)) > 2 || math.Abs(float64(box.Dy()-40)) > 2 {
		t.Errorf("默认图标应为40×40px，实际 %v（%d×%d）", box, box.Dx(), box.Dy())
	}
	if math.Abs(float64(box.Dx())/2+float64(box.Min.X)-80) > 1 || math.Abs(float64(box.Dy())/2+float64(box.Min.Y)-80) > 1 {
		t.Errorf("默认图标应居中于 (80,80)，实际 box=%v", box)
	}

	// 图标实际几何：n=25（borderless），mod=6.4px，icon=40px→6.25 modules，
	// x=y=9.375；excavation floor(9)=9、ceil(9.375+6.25-9)=7 modules →
	// 像素矩形约 (57.6,57.6)-(102.4,102.4)。
	q, _ := qrcode.New(content, qrcode.Medium)
	q.DisableBorder = true
	n := len(q.Bitmap())
	mod := float32(160) / float32(n)
	iconMods := float32(40) * float32(n) / 160
	x, y := float32(n)/2-iconMods/2, float32(n)/2-iconMods/2
	fx, fy := int(math.Floor(float64(x))), int(math.Floor(float64(y)))
	cw := int(math.Ceil(float64(iconMods + x - float32(fx))))
	ch := int(math.Ceil(float64(iconMods + y - float32(fy))))
	t.Logf("n=%d mod=%.2f iconMods=%.3f x=%.3f excavation=%d,%d %d×%d", n, mod, iconMods, x, fx, fy, cw, ch)
	if n != 25 || fx != 9 || fy != 9 || cw != 7 || ch != 7 {
		t.Fatalf("图标几何前置不匹配: n=%d fx=%d fy=%d cw=%d ch=%d", n, fx, fy, cw, ch)
	}
	// 图标外的 excavation 环带（含半模块宽的白边）在渲染图中应为底色白；
	// 同一位置在无 icon 的原码图中至少存在被清掉的暗像素。环带只有约2px
	// 宽，模块中心可能落在图标内，所以逐像素扫描整个挖空矩形而非采模块中心。
	cleared := 0
	clearX0 := int(math.Ceil(float64(float32(fx) * mod)))
	clearX1 := int(math.Floor(float64(float32(fx+cw) * mod)))
	clearY0 := int(math.Ceil(float64(float32(fy) * mod)))
	clearY1 := int(math.Floor(float64(float32(fy+ch) * mod)))
	for py := clearY0; py < clearY1; py++ {
		for px := clearX0; px < clearX1; px++ {
			if box.Min.X <= px && px < box.Max.X && box.Min.Y <= py && py < box.Max.Y {
				continue
			}
			r, g, b, _ := base.At(px, py).RGBA()
			if r>>8 < 80 && g>>8 < 80 && b>>8 < 80 {
				cleared++
				ir, ig, ib, _ := withIcon.At(px, py).RGBA()
				if ir>>8 < 245 || ig>>8 < 245 || ib>>8 < 245 {
					t.Errorf("excavation 环带像素 (%d,%d) 未被底色清掉: #%02x%02x%02x", px, py, ir>>8, ig>>8, ib>>8)
				}
			}
		}
	}
	if cleared == 0 {
		t.Fatal("excavation 范围内没有原始暗模块，挖空回归无效")
	}
	// 远处 finder 中心模块保持为暗码点。
	fxPx, fyPx := int(3.5*mod), int(3.5*mod)
	for _, img := range []*image.RGBA{base, withIcon} {
		r, g, b, _ := img.At(fxPx, fyPx).RGBA()
		if r>>8 > 80 || g>>8 > 80 || b>>8 > 80 {
			t.Errorf("未挖空的 finder 模块 (%d,%d) 不应改变", fxPx, fyPx)
		}
	}

	// 图标尺寸改成64px：橙色块变成64×64，仍居中。
	large := uiuxQRImage(t, content, append(append([]ant.QRCodeOption{}, baseOpts...), ant.QRCodeIcon(icon), ant.QRCodeIconSizeDIP(64))...)
	largeBox, _ := uiuxOrangeBounds(large)
	t.Logf("size64 icon orange box=%v", largeBox)
	if math.Abs(float64(largeBox.Dx()-64)) > 2 || math.Abs(float64(largeBox.Dy()-64)) > 2 {
		t.Errorf("QRCodeIconSizeDIP(64) 图标应为64×64，实际 box=%v", largeBox)
	}
	if math.Abs(float64(largeBox.Dx())/2+float64(largeBox.Min.X)-80) > 1 {
		t.Errorf("64px 图标应仍居中: box=%v", largeBox)
	}

	// nil icon / 单独 iconSize 不改变原码图。
	nilIcon := uiuxQRImage(t, content, append(append([]ant.QRCodeOption{}, baseOpts...), ant.QRCodeIcon(nil))...)
	sizeOnly := uiuxQRImage(t, content, append(append([]ant.QRCodeOption{}, baseOpts...), ant.QRCodeIconSizeDIP(64))...)
	if !uiuxSameRGBA(base, nilIcon) || !uiuxSameRGBA(base, sizeOnly) {
		t.Error("nil icon 或仅传 iconSize 不应改变无图标画面")
	}
}
