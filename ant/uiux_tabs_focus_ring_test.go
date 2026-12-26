package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTabsFocusRingGeometry：antd 6.7.2 tabs/style/index.js 普通线型
// 焦点规则（:595）应用在 rc-tabs 的 `.ant-tabs-tab-btn` 内容 div（只包
// icon/label，不含外层 tab 的 horizontalItemPadding），用默认
// genFocusOutline(token)（offset 1）；Card 页签则由 genCardStyle（:6-32）
// 在 :29 对整枚外层 tab 用 genFocusOutline(token,-3)（3px ring 沿边框内缩）。
// Round124 曾误把线型整枚含顶部 padding 的 ButtonBase 外环当正确（line-outside）；
// Round127 改为 FocusRing(false)+DrawOver 围顶部 padY 以下内容区。Round128 同样
// 把竖向 Tabs 的整列全宽 ButtonBase 环收窄到居中 tabsLabel 的实际 Bounds；Card 不变。
func TestUIUXTabsFocusRingGeometry(t *testing.T) {
	boundsOfFocusedTab := func(t *testing.T, opts ...ant.TabsOption) (*ui.Tester, ui.Rect) {
		t.Helper()
		tab := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细")}, opts...)
			})
		}, 560, 180)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("概览") {
			tt.Close()
			t.Fatal("Tab 应聚焦「概览」")
		}
		info, ok := tt.AccessByRole(ui.RoleTab, "概览")
		if !ok {
			tt.Close()
			t.Fatal("找不到「概览」tab")
		}
		return tt, info.Bounds
	}

	t.Run("line-content", func(t *testing.T) {
		tt, b := boundsOfFocusedTab(t)
		defer tt.Close()
		if b.W != 28 || b.H < 30 || b.H > 31 {
			t.Fatalf("线型 tab bounds=%+v，want 宽28/高约30.48", b)
		}
		px := func(x, y int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
		// Round124 旧环在顶部 -4..-2；现在这些位置应是白底（不再围顶部 padding）。
		for _, off := range []int{-5, -4, -3, -2, -1} {
			if got := px(cx, int(b.Y)+off); got != 0xffffff {
				t.Errorf("线型 tab 顶部 padding 区 offset %d=%06x，应无焦点环", off, got)
			}
		}
		// 扣去 top pad 后内容区上沿约在 b.Y+12，外扩 -4..-2 = 相对 b.Y +8..+10。
		for _, off := range []int{8, 9, 10} {
			if got := px(cx, int(b.Y)+off); got != 0x91caff {
				t.Errorf("线型 tab 内容区顶部焦点环 offset +%d=%06x，want 91caff", off, got)
			}
		}
		for _, off := range []int{7, 11} {
			if got := px(cx, int(b.Y)+off); got != 0xffffff {
				t.Errorf("线型 tab 内容区顶部环外侧 offset +%d=%06x，want 白底", off, got)
			}
		}
		// 横向 padding 为0，内容区左右沿=tab 左右沿，环仍在外侧 -4..-2。
		for _, off := range []int{-5, -4, -3, -2, -1} {
			want := uint32(0x91caff)
			if off == -5 || off == -1 {
				want = 0xffffff
			}
			if got := px(int(b.X)+off, cy); got != want {
				t.Errorf("线型 tab 左侧焦点环 offset %d=%06x，want %06x", off, got, want)
			}
		}
	})

	t.Run("card-inside", func(t *testing.T) {
		tt, b := boundsOfFocusedTab(t, ant.TabsCard())
		defer tt.Close()
		if b.W != 62 || b.H != 40 {
			t.Fatalf("卡片 tab bounds=%+v，want 62×40", b)
		}
		px := func(x, y int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
		// 旧实现外扩环在 -4..-2；修复后页签外 -4..-1 必须全白（无外环）。
		for _, off := range []int{-4, -3, -2, -1} {
			if got := px(cx, int(b.Y)+off); got != 0xffffff {
				t.Errorf("卡片 tab 环外顶部 offset %d=%06x，应无外扩环", off, got)
			}
			if got := px(int(b.X)+off, cy); got != 0xffffff {
				t.Errorf("卡片 tab 环外左侧 offset %d=%06x，应无外扩环", off, got)
			}
		}
		// antd genFocusOutline(token,-3): 3px ring 沿边框向内。
		for _, off := range []int{0, 1, 2} {
			if got := px(cx, int(b.Y)+off); got != 0x91caff {
				t.Errorf("卡片 tab 顶部内缩环 offset +%d=%06x，want 91caff", off, got)
			}
			if got := px(int(b.X)+off, cy); got != 0x91caff {
				t.Errorf("卡片 tab 左侧内缩环 offset +%d=%06x，want 91caff", off, got)
			}
			if got := px(cx, int(b.Y+b.H)-3+off); got != 0x91caff {
				t.Errorf("卡片 tab 底部内缩环 offset -%d=%06x，want 91caff", 3-off, got)
			}
		}
		if got := px(cx, int(b.Y)+3); got != 0xffffff {
			t.Errorf("卡片 tab 内缩环内侧 offset +3=%06x，want 白底", got)
		}
	})

	t.Run("vertical-content", func(t *testing.T) {
		tt, b := boundsOfFocusedTab(t, ant.TabsVertical())
		defer tt.Close()
		if b.W < 300 || b.H < 34 || b.H > 35 {
			t.Fatalf("竖向 tab bounds=%+v，want 全列宽(>300)/高约34.48", b)
		}
		label, ok := tt.Find("概览")
		if !ok || label.W != 28 || label.H < 18 || label.H > 19 {
			t.Fatalf("竖向 label bounds=%+v ok=%v，want 宽28/高约18.48", label, ok)
		}
		px := func(x, y int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		const ring = uint32(0x91caff)
		lcx, lcy := int(label.X+label.W/2), int(label.Y+label.H/2)
		// 新环围 label 外侧3px（浮点左边导致整数坐标落在数值 -3..-1 等，但
		// 每个方向向外5px 的窄带内应恰有3个纯 #91caff 像素）。
		verticalBand := 0
		for y := int(label.Y) - 5; y < int(label.Y); y++ {
			if px(lcx, y) == ring {
				verticalBand++
			}
		}
		if verticalBand != 3 {
			t.Errorf("竖向 label 上方 focus 像素=%d，want 3px #91caff 环", verticalBand)
		}
		horizontalBand := 0
		for x := int(label.X) - 5; x < int(label.X); x++ {
			if px(x, lcy) == ring {
				horizontalBand++
			}
		}
		if horizontalBand != 3 {
			t.Errorf("竖向 label 左侧 focus 像素=%d，want 3px #91caff 环", horizontalBand)
		}
		rightBand := 0
		for x := int(label.X + label.W); x <= int(label.X+label.W)+5; x++ {
			if px(x, lcy) == ring {
				rightBand++
			}
		}
		if rightBand != 3 {
			t.Errorf("竖向 label 右侧 focus 像素=%d，want 3px #91caff 环", rightBand)
		}
		bottomBand := 0
		for y := int(label.Y + label.H); y <= int(label.Y+label.H)+5; y++ {
			if px(lcx, y) == ring {
				bottomBand++
			}
		}
		if bottomBand != 3 {
			t.Errorf("竖向 label 下方 focus 像素=%d，want 3px #91caff 环", bottomBand)
		}
		// 旧整列外环位置必须不再有环。
		for _, off := range []int{-4, -3, -2} {
			if got := px(int(b.X)+off, lcy); got == ring {
				t.Errorf("竖向 tab 左整列边缘 offset %d 仍有旧整项环", off)
			}
			if got := px(lcx, int(b.Y)+off); got == ring {
				t.Errorf("竖向 tab 顶部整项边缘 offset %d 仍有旧整项环", off)
			}
		}
		for _, off := range []int{1, 2, 3} {
			if got := px(int(b.X+b.W)+off, lcy); got == ring {
				t.Errorf("竖向 tab 右整列边缘 offset %d 仍有旧整项环", off)
			}
		}
	})
}
