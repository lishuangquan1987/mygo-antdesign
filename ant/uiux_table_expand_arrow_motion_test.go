package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTableExpandArrowRotation：antd 6.7.2 table/style/expand.js:47-90
// 的展开图标 `&::before, &::after` 声明 `transition: transform 300ms ease-out`
// （CSS ease-out），展开时两段线旋转成 −，收起时为 +。本库用同一枚 Right
// chevron 近似（展开 90° 朝下、折叠 0° 朝右）；tbody 随 expandSet 在
// ui.Dynamic 中重建，故在 Dynamic 外为每个分支行预建持久 ui.AnimateTo，
// 新建箭头只读 style.Rotate(angle.Get())，于是重建不丢补间。扫按钮内
// 16×16 区块的箭头 ink bbox：Right 高>宽，旋转 90° 后宽>高。
func TestUIUXTableExpandArrowRotation(t *testing.T) {
	children := func(row int) []int {
		if row == 0 {
			return []int{1, 2}
		}
		return nil
	}
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "大小", Width: 90}}
	rows := [][]string{{"父级", ""}, {"子A", "1"}, {"子B", "2"}}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ant.Table(cols, rows, ant.TableExpandable(children, nil))
		})
	}, 600, 320)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().TableExpand)
	if !ok {
		t.Fatal("找不到「展开行」箭头按钮")
	}
	b := btn.Bounds
	// 按钮内的箭头区（避开按钮 32×32 的边缘、focus ring 与 hover 底）。
	arrowBox := func() (int, int) {
		img := tt.Image()
		minX, minY, maxX, maxY := 9999, 9999, -1, -1
		for y := int(b.Y) + 8; y < int(b.Y+b.H)-8; y++ {
			for x := int(b.X) + 8; x < int(b.X+b.W)-8; x++ {
				c := img.RGBAAt(x, y)
				if int(c.R) < 190 && int(c.G) < 190 && int(c.B) < 190 {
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
		if maxX < 0 {
			return 0, 0
		}
		return maxX - minX + 1, maxY - minY + 1
	}
	idleW, idleH := arrowBox()
	if idleH <= idleW {
		t.Fatalf("折叠 Right 箭头应高>宽：%dx%d", idleW, idleH)
	}
	if err := tt.Click(ant.DefaultLocale().TableExpand); err != nil {
		t.Fatalf("点击「展开行」失败：%v", err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("展开箭头应启动 300ms 旋转过渡")
	}
	w0, h0 := arrowBox()
	expand := [][2]int{{w0, h0}}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		w, h := arrowBox()
		expand = append(expand, [2]int{w, h})
	}
	if tt.FrameRequested() {
		t.Fatal("Table 展开箭头旋转超过预期帧仍未停稳")
	}
	openW, openH := arrowBox()
	if openW <= openH {
		t.Fatalf("展开后箭头应旋转为宽>高：%dx%d", openW, openH)
	}
	foundMid := false
	for _, s := range expand {
		if s[0] != idleW && s[1] != idleH && s[0] != openW && s[1] != openH {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatalf("Table 展开箭头应经过中间角度：初始 %dx%d，终态 %dx%d，samples=%v", idleW, idleH, openW, openH, expand)
	}
	if !tt.HasExactText("子A") || !tt.HasExactText("子B") {
		t.Fatal("展开后应显示子行（展开语义不变）")
	}
	if !tt.HasText(ant.DefaultLocale().TableCollapse) {
		t.Fatal("展开后按钮应改读屏名「收起行」")
	}
	if err := tt.Click(ant.DefaultLocale().TableCollapse); err != nil {
		t.Fatalf("点击「收起行」失败：%v", err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("收起箭头应启动 300ms 回程旋转")
	}
	cw0, ch0 := arrowBox()
	collapse := [][2]int{{cw0, ch0}}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		w, h := arrowBox()
		collapse = append(collapse, [2]int{w, h})
	}
	if tt.FrameRequested() {
		t.Fatal("Table 收起箭头旋转超过预期帧仍未停稳")
	}
	backW, backH := arrowBox()
	if backH <= backW {
		t.Fatalf("收起后箭头应回到 Right 高>宽：%dx%d", backW, backH)
	}
	foundMid = false
	for _, s := range collapse {
		if s[0] != openW && s[1] != openH && s[0] != backW && s[1] != backH {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatalf("Table 收起箭头应经过中间角度：展开 %dx%d，收起 %dx%d，samples=%v", openW, openH, backW, backH, collapse)
	}
	if tt.HasExactText("子A") || tt.HasExactText("子B") {
		t.Fatal("收起后子行应隐藏（展开语义不变）")
	}
}
