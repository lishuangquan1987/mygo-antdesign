package ant_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXPickerHoverFocusRingMotion：antd 6.7.2 date-picker/style/index.js:94
// 的 root 走 outlined Input 变体（input/style/variants.js:25-39）：
// border / box-shadow / background-color 200ms CSS ease；hover 只换
// hoverBorderColor 并保持容器白底；:focus-within 为 1px activeBorderColor =
// colorPrimary + 2px colorPrimary 10% 光环。MyGo Hover 状态晚于 FocusWithin
// 合并（style/attr.go:190-193），所以鼠标悬停中聚焦时状态边色会让 hover
// 盖住 focus；本轮用 inputFocusRing 的互斥 When 层修正，并让 DateInput /
// DateRangeInput 不再用原生偏深即时环 + 灰 hover 底。TimeInput 的分段自带
// 原生焦点 pill/ring，故只接边框 hover/focus 过渡，不叠加外框 2px 光环。
func TestUIUXPickerHoverFocusRingMotion(t *testing.T) {
	now := time.Date(2026, 12, 26, 14, 30, 0, 0, time.UTC)
	cases := []struct {
		name  string
		label string
		halo  bool
		make  func() ui.Element
	}{
		{"TextInput", "文本", true, func() ui.Element {
			return ant.TextInput(ui.NewSignal("hello"), ant.AriaLabel("文本"))
		}},
		{"DateInput", "日期输入", true, func() ui.Element {
			return ant.DateInput(ui.NewSignal(now), ant.AriaLabel("日期输入"))
		}},
		{"DateRangeInput", "订单日期", true, func() ui.Element {
			r := ui.NewSignal(ui.DateRange{Start: now, End: now.AddDate(0, 0, 3)})
			return ant.DateRangeInput(r, ant.AriaLabel("订单日期"))
		}},
		{"TimeInput", "开始时间", false, func() ui.Element {
			return ant.TimeInput(ui.NewSignal(now), ant.AriaLabel("开始时间"))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24)).Children(func() { tc.make() })
			}, 420, 180)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			r, ok := tt.Find(tc.label)
			if !ok {
				t.Fatalf("tt.Find 找不到 %q", tc.label)
			}
			// Column padding 24；所有控件高32。TextInput 的 tt.Find 返回
			// 内层 TextField（Y≈30.76），外框上边仍统一在 y=24。
			const topY = 24
			midX := int(r.X + r.W/2)
			hoverPt := ui.Point{X: r.X + r.W - 65, Y: r.Y + r.H/2}
			px := func(x, y int) (uint8, uint8, uint8) {
				p := tt.Image().RGBAAt(x, y)
				return p.R, p.G, p.B
			}
			border := func() (uint8, uint8, uint8) { return px(midX, topY) }
			shadow := func() (uint8, uint8, uint8) { return px(midX, topY-2) }
			bg := func() (uint8, uint8, uint8) { return px(int(r.X+r.W-50), int(r.Y+r.H/2)) }
			settle := func() {
				for i := 0; i < 40 && tt.FrameRequested(); i++ {
					tt.Advance(16 * time.Millisecond)
					tt.Frame()
				}
			}
			r0, g0, b0 := border()
			sr0, sg0, sb0 := shadow()
			br0, bg0, bb0 := bg()
			if r0 != 217 || g0 != 217 || b0 != 217 {
				t.Fatalf("初始边=%d,%d,%d，want 217,217,217", r0, g0, b0)
			}
			if sr0 != 255 || sg0 != 255 || sb0 != 255 {
				t.Fatalf("初始光环带=%d,%d,%d，want 白", sr0, sg0, sb0)
			}
			if br0 != 255 || bg0 != 255 || bb0 != 255 {
				t.Fatalf("初始背景=%d,%d,%d，want 白", br0, bg0, bb0)
			}

			tt.MoveTo(hoverPt)
			if !tt.Animating() {
				t.Fatal("悬停未启动 200ms 边框色过渡")
			}
			tt.Advance(96 * time.Millisecond)
			mr, mg, mb := border()
			if mr == 217 || (mr == 64 && mg == 150 && mb == 255) {
				t.Fatalf("hover 96ms 边框=%d,%d,%d，应为中间态", mr, mg, mb)
			}
			settle()
			hr, hg, hb := border()
			if hr != 64 || hg != 150 || hb != 255 {
				t.Fatalf("hover 终态边框=%d,%d,%d，want 64,150,255（primaryHover）", hr, hg, hb)
			}
			sr1, sg1, sb1 := shadow()
			if sr1 != 255 || sg1 != 255 || sb1 != 255 {
				t.Errorf("hover 不应出现光环：%d,%d,%d", sr1, sg1, sb1)
			}
			br1, bg1, bb1 := bg()
			if br1 != 255 || bg1 != 255 || bb1 != 255 {
				t.Errorf("antd picker hover 背景应保持白，实际 %d,%d,%d（MyGo buttonStyle 旧灰底）", br1, bg1, bb1)
			}

			// 指针仍悬停时聚焦（tt.Focus 模拟悬停后聚焦；TimeInput 直接点小时段）。
			if tc.name == "TimeInput" {
				clicked := false
				for _, ai := range tt.AccessAll() {
					if ai.Role == ui.RoleStepper && strings.Contains(ai.Name, "hours") {
						tt.ClickAt(fxCenterOf(ai))
						tt.Frame()
						clicked = true
						break
					}
				}
				if !clicked {
					t.Fatal("未找到 TimeInput 小时分段")
				}
			} else if err := tt.Focus(tc.label); err != nil {
				t.Fatalf("Focus %q: %v", tc.label, err)
			}
			if !tt.Animating() || !tt.FrameRequested() {
				t.Fatal("聚焦未启动 200ms 边框/光环过渡")
			}
			tt.Advance(96 * time.Millisecond)
			fr, fg, fb := border()
			if (fr == 64 && fg == 150 && fb == 255) || (fr == 22 && fg == 119 && fb == 255) {
				t.Fatalf("聚焦 96ms 边框=%d,%d,%d，应为 hover→primary 的中间态（Hover 状态曾压过 focus）", fr, fg, fb)
			}
			sr2, sg2, sb2 := shadow()
			if tc.halo {
				if sr2 == 255 && sg2 == 255 && sb2 == 255 {
					t.Fatal("聚焦 96ms 光环仍为白，未开始过渡")
				}
			} else if sr2 != 255 || sg2 != 255 || sb2 != 255 {
				t.Fatalf("TimeInput 不叠加外框光环：%d,%d,%d", sr2, sg2, sb2)
			}
			settle()
			frr, fgg, fbb := border()
			if frr != 22 || fgg != 119 || fbb != 255 {
				t.Errorf("聚焦终态边框=%d,%d,%d，want colorPrimary 22,119,255（聚焦应覆盖 hover）", frr, fgg, fbb)
			}
			ssr, ssg, ssb := shadow()
			if tc.halo {
				if ssr != 231 || ssg != 241 || ssb != 255 {
					t.Errorf("聚焦终态 2px 10%% 光环=%d,%d,%d，want 231,241,255", ssr, ssg, ssb)
				}
			} else if ssr != 255 || ssg != 255 || ssb != 255 {
				t.Errorf("TimeInput 聚焦不应有外框光环：%d,%d,%d", ssr, ssg, ssb)
			}
			if br2, bg2, bb2 := bg(); br2 != 255 || bg2 != 255 || bb2 != 255 {
				t.Errorf("聚焦背景应保持白，实际 %d,%d,%d", br2, bg2, bb2)
			}

			// 指针移出但焦点仍在：保持 focus 色/光环。再点击空白失焦：200ms 回落。
			tt.MoveTo(ui.Point{X: 2, Y: 170})
			tt.Frame()
			settle()
			mr2, mg2, mb2 := border()
			if mr2 != 22 || mg2 != 119 || mb2 != 255 {
				t.Errorf("指针移出后焦点仍在，边框=%d,%d,%d，want 22,119,255", mr2, mg2, mb2)
			}
			msr, msg, msb := shadow()
			if tc.halo {
				if msr != 231 || msg != 241 || msb != 255 {
					t.Errorf("指针移出后焦点光环=%d,%d,%d，want 231,241,255", msr, msg, msb)
				}
			} else if msr != 255 || msg != 255 || msb != 255 {
				t.Errorf("TimeInput 指针移出后焦点仍不应有外框光环：%d,%d,%d", msr, msg, msb)
			}
			tt.ClickAt(ui.Point{X: 2, Y: 170})
			if !tt.Animating() {
				t.Fatal("失焦未启动边框/光环回落过渡")
			}
			settle()
			or, og, ob := border()
			if or != 217 || og != 217 || ob != 217 {
				t.Errorf("失焦终态边框=%d,%d,%d，want 回 217,217,217", or, og, ob)
			}
			osr, osg, osb := shadow()
			if osr != 255 || osg != 255 || osb != 255 {
				t.Errorf("失焦终态光环=%d,%d,%d，want 白", osr, osg, osb)
			}
		})
	}
}

// TestUIUXTimeInputKeyboardFocusRing：键盘 Tab 到小时段时，原生分段仍保留
// 自己的焦点 pill/环（MyGo TimeInput 的内部控制，wrapper 的 FocusRing(false)
// 只影响外层，不能关闭子节点）；本库只补外框边的 200ms active 色过渡、不叠
// 外框 halo，避免复核指出的“外环 + 分段原生环”双环。鼠标点击时原生分段
// pill 仍可见，hover 中聚焦的边框同样由互斥 When 层恢复到 primary。
func TestUIUXTimeInputKeyboardFocusRing(t *testing.T) {
	now := time.Date(2026, 12, 26, 14, 30, 0, 0, time.UTC)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.TimeInput(ui.NewSignal(now), ant.AriaLabel("开始时间"))
		})
	}, 420, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("键盘 Tab 聚焦未启动边框色过渡")
	}
	tt.Advance(96 * time.Millisecond)
	tt.Frame()
	tt.Advance(4 * 16 * time.Millisecond)
	tt.Frame()
	tt.Advance(4 * 16 * time.Millisecond)
	tt.Frame()
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if p := tt.Image().RGBAAt(136, 24); p.R != 22 || p.G != 119 || p.B != 255 {
		t.Fatalf("键盘聚焦终态外框边=%d,%d,%d，want 22,119,255", p.R, p.G, p.B)
	}
	if p := tt.Image().RGBAAt(136, 22); p.R != 255 || p.G != 255 || p.B != 255 {
		t.Fatalf("TimeInput 不应叠加外框 halo：%d,%d,%d，want 白", p.R, p.G, p.B)
	}
	hours, ok := tt.AccessByRole(ui.RoleStepper, "开始时间 hours")
	if !ok {
		t.Fatal("未找到 TimeInput 小时分段")
	}
	// 分段处于键盘焦点时保留原生 3px 焦点环（Light 下 145,202,255）。
	y := int(hours.Bounds.Y + hours.Bounds.H/2)
	nativeRing := false
	for x := int(hours.Bounds.X) - 6; x < int(hours.Bounds.X+hours.Bounds.W)+6; x++ {
		if p := tt.Image().RGBAAt(x, y); p.R == 145 && p.G == 202 && p.B == 255 {
			nativeRing = true
			break
		}
	}
	if !nativeRing {
		t.Error("键盘 Tab 聚焦后应保留 TimeInput 分段原生焦点环")
	}
}
