package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTabsFocusRingGeometry：antd 6.7.2 tabs/style/index.js 的普通线型
// 页签焦点（:595）用默认 genFocusOutline(token)（offset 1，环在页签外），
// Card 页签由 genCardStyle（:6-32）在 :29 单独用 genFocusOutline(token,-3)
// （3px ring 沿边框内缩）。本地 Card 页签是 ButtonBase，Round123 前沿用
// 主题外扩环；现 tabsCardTab 设 FocusRingOffset(-3) 对齐 antd。普通线型
// Tabs 不设 offset，保持外侧环；两端都固定 3px colorPrimaryBorder #91caff。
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

	t.Run("line-outside", func(t *testing.T) {
		tt, b := boundsOfFocusedTab(t)
		defer tt.Close()
		if b.W != 28 || b.H < 30 || b.H > 31 {
			t.Fatalf("线型 tab bounds=%+v，want 宽28/高约30.48", b)
		}
		px := func(x, y int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
		if got := px(cx, int(b.Y)-5); got != 0xffffff {
			t.Errorf("线型 tab 环外 offset -5=%06x，未改动应保持白底", got)
		}
		for _, off := range []int{-4, -3, -2} {
			if got := px(cx, int(b.Y)+off); got != 0x91caff {
				t.Errorf("线型 tab 顶部外侧环 offset %d=%06x，want 91caff", off, got)
			}
			if got := px(int(b.X)+off, cy); got != 0x91caff {
				t.Errorf("线型 tab 左侧外侧环 offset %d=%06x，want 91caff", off, got)
			}
		}
		for _, off := range []int{-5, -1} {
			if got := px(cx, int(b.Y)+off); got != 0xffffff {
				t.Errorf("线型 tab 顶部外侧 offset %d=%06x，want 白底", off, got)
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
}
