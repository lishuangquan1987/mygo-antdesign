package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// slideRedBounds 返回探针内容盒（纯红 255,0,0）经缩放/全程后的像素边界。
// 红色只用作测试探针；纯色盒没有文字抗锯齿，边界不受透明度中间值干扰。
func slideRedBounds(img *image.RGBA) (minX, minY, maxX, maxY int) {
	minX, minY = img.Bounds().Dx(), img.Bounds().Dy()
	maxX, maxY = -1, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			rr, gg, bb := int(r>>8), int(g>>8), int(b>>8)
			if rr > gg+40 && rr > bb+40 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	return
}

// TestUIUXMotionSlideFollowsAttachedPlacement：Select / Dropdown 的 slide-up /
// slide-down 以实际贴在锚点哪一侧的原点展开（antd style/motion/slide.js：
// slideUpIn origin 0% 0%，slideDownIn origin 100% 100%）。本库 11 处调用都
// 请求默认的下方，窗口底部空间不足时 MyGo 会把面板翻到锚点上方；这时必须
// 贴锚点的底边不动、顶边向锚点收拢，而不是仍从固定顶边缩放。
//
// PopupPanelSlide 不写死 OriginX/Y，由 MyGo AttachedPlacement 的自动锚点
// 决定原点；本测试同时固定「下方→顶边固定」与「翻到上方→底边固定」。
func TestUIUXMotionSlideFollowsAttachedPlacement(t *testing.T) {
	for _, tc := range []struct {
		name       string
		spacer     float32
		wantSide   ui.Side
		wantBottom bool // true: 内容盒底边固定（翻到锚点上方）
	}{
		{"below-anchor", 0, ui.SideBottom, false},
		{"flipped-above-anchor", 170, ui.SideTop, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var panel ui.Element
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				theme := ui.Untrack(ui.Current().Theme)
				ui.Column().Style(s.Padding(24), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					if tc.spacer > 0 {
						ui.Box().Style(s.Width(10), s.Height(tc.spacer))
					}
					anchor := ant.Button("触发面板")
					ui.PopoverBase(anchor, open, func(p ui.Element) {
						p.Style(s.Width(theme.Space(30)), s.Height(theme.Space(30)))
						internal.PopupPanelSlide(theme, p)
						p.Children(func() {
							ui.Text("面板内容").Style(s.Padding(theme.Space(2)))
							ui.Box().Style(s.Width(s.Fill), s.Height(theme.Space(24)), s.Background(s.RGB(255, 0, 0)))
						})
						panel = p
					})
				})
			}, 420, 300)
			tt.Frame()
			tt.Frame()
			closed := uiuxCopy(tt.Image())

			open.Set(true)
			tt.Frame()
			enter0 := uiuxCopy(tt.Image())
			if !tt.Animating() {
				t.Fatal("slide 入场 t=0 未动画")
			}
			side := panel.AttachedPlacement().Side
			if side != tc.wantSide {
				t.Fatalf("AttachedPlacement.Side=%v，want %v", side, tc.wantSide)
			}
			x0, y0, x1, y1 := slideRedBounds(enter0)
			tt.Advance(80 * time.Millisecond)
			tt.Frame()
			mid := uiuxCopy(tt.Image())
			if uiuxDiff(enter0, mid) == 0 {
				t.Error("slide 入场 t=0 与 80ms 帧相同（无中间帧）")
			}
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			final := uiuxCopy(tt.Image())
			fx0, fy0, fx1, fy1 := slideRedBounds(final)
			t.Logf("side=%v enter0 red=(%d,%d)-(%d,%d) final red=(%d,%d)-(%d,%d)", side, x0, y0, x1, y1, fx0, fy0, fx1, fy1)
			if uiuxDiff(mid, final) == 0 {
				t.Error("slide 入场 80ms 已到终态（未持续到 200ms）")
			}
			if y1-y0 >= fy1-fy0 {
				t.Errorf("入场初始内容高度=%d 未小于终态=%d（未从 scaleY .8 展开）", y1-y0, fy1-fy0)
			}
			if x1-x0+1 != fx1-fx0+1 {
				t.Errorf("slide 应仅纵向缩放：初始内容宽=%d 终态=%d", x1-x0+1, fx1-fx0+1)
			}
			if tc.wantBottom {
				if absInt(y1-fy1) > 1 {
					t.Errorf("翻到锚点上方应从底边展开：enter0 底边=%d 终态底边=%d", y1, fy1)
				}
				if y0 <= fy0+4 {
					t.Errorf("翻到锚点上方时顶边不应固定：enter0 顶边=%d 终态顶边=%d", y0, fy0)
				}
			} else {
				if absInt(y0-fy0) > 1 {
					t.Errorf("在锚点下方应从顶边展开：enter0 顶边=%d 终态顶边=%d", y0, fy0)
				}
				if y1 >= fy1-4 {
					t.Errorf("在锚点下方时底边不应固定：enter0 底边=%d 终态底边=%d", y1, fy1)
				}
			}
			if tt.Animating() {
				t.Error("slide 入场 380ms 后仍在动画（应 200ms 完成）")
			}
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
			if tt.Animating() {
				t.Error("slide 入场 580ms 后仍请求动画帧")
			}
			if uiuxDiff(tt.Image(), closed) == 0 {
				t.Error("面板打开后与关闭前画面相同")
			}
			tt.Close()
		})
	}
}
