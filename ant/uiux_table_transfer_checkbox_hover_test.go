package ant_test

import (
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

type ttcbFaceBox struct{ minX, cy0, cy1 int }

func ttcbScanFace(img *image.RGBA, x0, x1, y0, y1 int) ttcbFaceBox {
	b := ttcbFaceBox{minX: 10000, cy0: 1000, cy1: -1}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if int(p.B) > int(p.R)+60 {
				if x < b.minX {
					b.minX = x
				}
				if y < b.cy0 {
					b.cy0 = y
				}
				if y > b.cy1 {
					b.cy1 = y
				}
			}
		}
	}
	return b
}

func ttcbPixels(img *image.RGBA, b ttcbFaceBox) (border, fill color.RGBA) {
	cy := (b.cy0 + b.cy1) / 2
	return img.RGBAAt(b.minX+2, b.cy0), img.RGBAAt(b.minX+3, cy)
}

// TestUIUXTableTransferCheckboxCheckedHover：Table 的 tableCheckboxFace、
// Transfer 的 transferSelectAllBox/transferCheckbox 是独立于 checkboxFace 的
// 视觉复选框，但都用 antd Checkbox 的同一规则：选中态 hover bg
// colorPrimaryHover + borderColor transparent（checkbox/style/index.js:
// 121-124,142-145），方块基础 transition: all 300ms（:66）。旧实现：
// Table checked 只 Background(Accent)，GroupHover 未设；Transfer 全选
// checked hover border 仍是 HoverColor；Transfer 行框 checked 无 hover 分支；
// 三处也无 300ms Colors（只有 checkboxFace 有）。
// 旧探针（Table 420×280 一行、Transfer 600×380）：Table 全选 hover 22/44→仍
// 22/44，行框 22/37→22/37；Transfer 全选 64/82（border 错），行框 22/37→仍
// 22/37。新终态四路径 fill=64,150,255；border R=121/102/123/102；96ms fill
// R=52（progress .714 对 EaseCSS(128/300)=.719），首帧/96ms 都请求帧。
func TestUIUXTableTransferCheckboxCheckedHover(t *testing.T) {
	const primaryR, primaryG, primaryB = 22, 119, 255
	const hoverR, hoverG, hoverB = 64, 150, 255
	wantMid := float64(internal.EaseCSS(128.0 / 300.0))
	checkHover := func(tag string, border, fill color.RGBA) {
		t.Helper()
		if fill.R != hoverR || fill.G != hoverG || fill.B != hoverB {
			t.Errorf("%s hover 填充=%v，want colorPrimaryHover %d,%d,%d", tag, fill, hoverR, hoverG, hoverB)
		}
		// 透明边框的抗锯齿像素明显浅于填充（新 R 102–123，旧 37–82）。
		if border.R < 90 || int(border.R)-int(fill.R) < 25 {
			t.Errorf("%s hover 顶边=%v 与填充=%v 太接近；borderColor 应为 transparent", tag, border, fill)
		}
	}
	midProgress := func(tag string, mid, initial color.RGBA) {
		t.Helper()
		got := (float64(mid.R) - float64(initial.R)) / float64(hoverR-primaryR)
		if inputMotionAbs(got-wantMid) > 0.04 {
			t.Errorf("%s 96ms fill R=%d progress=%.3f，want EaseCSS(128/300)=%.3f", tag, mid.R, got, wantMid)
		}
	}
	t.Run("Table", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ant.Table([]ant.TableColumn{{Title: "名称"}}, [][]string{{"甲"}}, ant.TableSelection(sel))
		}, 420, 280)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		rowText, ok := tt.Find("甲")
		if !ok {
			t.Fatal("找不到 Table 行 甲")
		}
		tt.ClickAt(rowText.Center())
		tt.Frame()
		tt.Frame()
		tt.MoveTo(ui.Point{X: 2, Y: 270})
		tt.Advance(320 * time.Millisecond)
		for _, label := range []string{ant.DefaultLocale().SelectAll, "选择第 1 行"} {
			t.Run(label, func(t *testing.T) {
				info, ok := tt.AccessByRole(ui.RoleCheckBox, label)
				if !ok {
					t.Fatalf("找不到 checkbox %q", label)
				}
				bi := info.Bounds
				box := ttcbScanFace(tt.Image(), int(bi.X), int(bi.X)+32, int(bi.Y)-2, int(bi.Y+bi.H)+2)
				if box.minX == 10000 || box.cy1 < box.cy0 {
					t.Fatalf("%q 未找到 accent 面", label)
				}
				_, initialFill := ttcbPixels(tt.Image(), box)
				if initialFill.R != primaryR || initialFill.G != primaryG || initialFill.B != primaryB {
					t.Fatalf("%q 初始 checked 填充=%v，want %d,%d,%d", label, initialFill, primaryR, primaryG, primaryB)
				}
				cy := float32((box.cy0 + box.cy1) / 2)
				hover := func(tag string, pt ui.Point) {
					tt.MoveTo(pt)
					if !tt.FrameRequested() {
						t.Fatalf("%s %s 应启动 300ms Colors 过渡", label, tag)
					}
					tt.Advance(96 * time.Millisecond)
					_, midF := ttcbPixels(tt.Image(), box)
					if !tt.FrameRequested() {
						t.Fatalf("%s %s 96ms 时应仍在过渡中", label, tag)
					}
					midProgress(label+" "+tag, midF, initialFill)
					tt.Advance(204 * time.Millisecond)
					if tt.FrameRequested() {
						t.Fatalf("%s %s 300ms 后应停帧", label, tag)
					}
					border, fill := ttcbPixels(tt.Image(), box)
					checkHover(label+" "+tag, border, fill)
					// 移出并回初始 checked 色，准备下一条 hover 路径。
					tt.MoveTo(ui.Point{X: 2, Y: 270})
					tt.Advance(96 * time.Millisecond)
					tt.Advance(204 * time.Millisecond)
					if _, reset := ttcbPixels(tt.Image(), box); reset.R != primaryR || reset.G != primaryG || reset.B != primaryB {
						t.Errorf("%s %s 移出后填充=%v，应回初始 %d,%d,%d", label, tag, reset, primaryR, primaryG, primaryB)
					}
				}
				// wrapper hover：指针在 32px 按钮内、16px 方块外（GroupHover）。
				hover("wrapper", ui.Point{X: bi.X + 1, Y: cy})
				// 方块自身 Hover（同时 GroupHover）；Hover 后写覆盖可捕获漏改 Hover。
				hover("face", ui.Point{X: float32(box.minX) + 8, Y: cy})
			})
		}
	})
	t.Run("Transfer", func(t *testing.T) {
		right := ui.NewSignalFunc([]string(nil), slices.Equal)
		items := []ant.TransferItem{{Key: "a", Label: "候选 A"}, {Key: "b", Label: "候选 B"}}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(12)).Children(func() { ant.Transfer(right, items) })
		}, 600, 380)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		for _, label := range []string{"候选 A", "候选 B"} {
			if err := tt.Click(label); err != nil {
				t.Fatalf("点击 Transfer 行 %s 失败：%v", label, err)
			}
			tt.Frame()
		}
		tt.MoveTo(ui.Point{X: 2, Y: 370})
		tt.Advance(320 * time.Millisecond)
		checkInitial := func(tag string, fill color.RGBA) {
			t.Helper()
			if fill.R != primaryR || fill.G != primaryG || fill.B != primaryB {
				t.Fatalf("%s 初始 checked 填充=%v，want %d,%d,%d", tag, fill, primaryR, primaryG, primaryB)
			}
		}
		checkTransition := func(tag string, box ttcbFaceBox, initialFill color.RGBA) {
			t.Helper()
			if !tt.FrameRequested() {
				t.Fatalf("%s 应启动 300ms Colors 过渡", tag)
			}
			tt.Advance(96 * time.Millisecond)
			_, midF := ttcbPixels(tt.Image(), box)
			if !tt.FrameRequested() {
				t.Fatalf("%s 96ms 时应仍在过渡中", tag)
			}
			midProgress(tag, midF, initialFill)
			tt.Advance(204 * time.Millisecond)
			if tt.FrameRequested() {
				t.Fatalf("%s 300ms 后应停帧", tag)
			}
			brd, fil := ttcbPixels(tt.Image(), box)
			checkHover(tag, brd, fil)
			tt.MoveTo(ui.Point{X: 2, Y: 370})
			tt.Advance(96 * time.Millisecond)
			tt.Advance(204 * time.Millisecond)
			if _, reset := ttcbPixels(tt.Image(), box); reset.R != primaryR || reset.G != primaryG || reset.B != primaryB {
				t.Errorf("%s 移出后填充=%v，应回初始 %d,%d,%d", tag, reset, primaryR, primaryG, primaryB)
			}
		}
		// Transfer 全选按钮（左列：全选 未选）。
		if info, ok := tt.AccessByRole(ui.RoleCheckBox, "全选 未选"); !ok {
			t.Fatal("找不到 Transfer 全选 未选")
		} else {
			bi := info.Bounds
			box := ttcbScanFace(tt.Image(), int(bi.X)-2, int(bi.X+bi.W)+2, int(bi.Y)-2, int(bi.Y+bi.H)+2)
			if box.minX == 10000 {
				t.Fatal("Transfer 全选未找到 accent 面")
			}
			_, initialFill := ttcbPixels(tt.Image(), box)
			checkInitial("Transfer 全选", initialFill)
			tt.MoveTo(ui.Point{X: bi.X + bi.W/2, Y: bi.Y + bi.H/2})
			checkTransition("Transfer 全选", box, initialFill)
		}
		// Transfer 行内复选框（左列 候选 A）。
		row, ok := tt.AccessByRole(ui.RoleButton, "候选 A")
		if !ok {
			t.Fatal("找不到 Transfer 行 候选 A")
		}
		bi := row.Bounds
		box := ttcbScanFace(tt.Image(), int(bi.X), int(bi.X)+36, int(bi.Y), int(bi.Y+bi.H))
		if box.minX == 10000 {
			t.Fatal("Transfer 行 候选 A 未找到 accent 面")
		}
		_, initialFill := ttcbPixels(tt.Image(), box)
		checkInitial("Transfer 行", initialFill)
		cy := float32((box.cy0 + box.cy1) / 2)
		// 行标签 hover → GroupHover；方块中心 hover → Hover（同时 GroupHover）。
		if err := tt.Hover("候选 A"); err != nil {
			t.Fatalf("hover 候选 A 失败：%v", err)
		}
		checkTransition("Transfer 行 label", box, initialFill)
		tt.MoveTo(ui.Point{X: float32(box.minX) + 8, Y: cy})
		checkTransition("Transfer 行 face", box, initialFill)
	})
}
