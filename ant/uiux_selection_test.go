package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// Round 1 selection-control fixes: hover / pressed feedback, focus ring on the
// 16px face, horizontal RadioGroup, SwitchWithLabel naming, compact Switch
// track text inset, disabled Segmented, size metrics and loading icon colour.
//
// The pixel assertions use the settled state: Tester's clock does not advance
// on Frame, so a hover / press is followed by Advance to finish the 200ms
// colour transition (otherwise the sampled pixel is mid-animation).

func uiuxCopy(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	copy(out.Pix, img.Pix)
	return out
}

func uiuxDiff(a, b *image.RGBA) int {
	n := 0
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb {
				n++
			}
		}
	}
	return n
}

func uiuxRGB(img *image.RGBA, x, y int) (int, int, int) {
	c := img.RGBAAt(x, y)
	return int(c.R), int(c.G), int(c.B)
}

func uiuxSettled(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
}

func uiuxBluish(img *image.RGBA, x, y float32) bool {
	r, _, b := uiuxRGB(img, int(x), int(y))
	return b > r+40 && b > 180
}

func uiuxNearWhite(img *image.RGBA, x, y float32) bool {
	r, g, b := uiuxRGB(img, int(x), int(y))
	return r >= 248 && g >= 248 && b >= 248
}

// TestUIUXSelectionSegmentedHoverAndPressed: unselected items get
// colorFillSecondary on hover and colorFill while pressed (antd
// segmented/style :hover::after / :active::after itemHoverBg / itemActiveBg);
// a selected item keeps its selected thumb on hover (antd excludes selected).
func TestUIUXSelectionSegmentedHoverAndPressed(t *testing.T) {
	seg := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Segmented(seg, []string{"一", "二", "三"})
		})
	}, 420, 180)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	base := uiuxCopy(tt.Image())

	r, ok := tt.Find("一")
	if !ok {
		t.Fatal("未找到未选中分段「一」")
	}
	probe := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
	br, bg, bb := uiuxRGB(base, int(probe.X), int(probe.Y))
	if br != bg || bg != bb {
		t.Fatalf("默认分段轨道色应为中性灰，得到 %d,%d,%d", br, bg, bb)
	}

	if err := tt.Hover("一"); err != nil {
		t.Fatalf("悬停未选中分段失败: %v", err)
	}
	uiuxSettled(tt)
	hover := uiuxCopy(tt.Image())
	if uiuxDiff(base, hover) == 0 {
		t.Fatal("Segmented 未选中项悬停后无任何视觉变化（antd 应有 colorFillSecondary 底）")
	}
	hr, hg, hb := uiuxRGB(hover, int(probe.X), int(probe.Y))
	if hr >= br || hr != hg || hg != hb {
		t.Errorf("Segmented 悬停底应为更深的 fill：默认 %d,%d,%d → 悬停 %d,%d,%d", br, bg, bb, hr, hg, hb)
	}

	tt.Press(probe, 0)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	pressed := uiuxCopy(tt.Image())
	if uiuxDiff(hover, pressed) == 0 {
		t.Fatal("Segmented 未选中项按下后与悬停相同（antd 按下应为 colorFill）")
	}
	pr, pg, pb := uiuxRGB(pressed, int(probe.X), int(probe.Y))
	if pr >= hr || pr != pg || pg != pb {
		t.Errorf("Segmented 按下底应比悬停更深：悬停 %d → 按下 %d", hr, pr)
	}
	tt.CancelPress()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 400, Y: 160})
	uiuxSettled(tt)

	if d := uiuxDiff(base, tt.Image()); d != 0 {
		t.Fatalf("取消按下并移出指针后未回到默认态：%d 像素不同", d)
	}
	if err := tt.Hover("二"); err != nil {
		t.Fatalf("悬停选中分段失败: %v", err)
	}
	uiuxSettled(tt)
	if d := uiuxDiff(base, tt.Image()); d != 0 {
		t.Errorf("Segmented 选中项悬停时不应跟着变灰（antd 选中项不参与 hover 底）：%d 像素不同", d)
	}
	tt.Close()
}

// TestUIUXSelectionToggleGroupHoverAndPressed: antd Radio.Button (outline):
// unselected hover turns its text colorPrimary; selected hover /
// pressed change text and border to colorPrimaryHover / colorPrimaryActive.
func TestUIUXSelectionToggleGroupHoverAndPressed(t *testing.T) {
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.ToggleGroup(sel, []string{"左", "中", "右"})
		})
	}, 420, 140)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	base := uiuxCopy(tt.Image())

	if err := tt.Hover("中"); err != nil {
		t.Fatalf("悬停未选中按钮失败: %v", err)
	}
	uiuxSettled(tt)
	if d := uiuxDiff(base, tt.Image()); d == 0 {
		t.Fatal("ToggleGroup 未选中项悬停后无任何视觉变化（antd Radio.Button 悬停文字应变主色）")
	}

	// pressed shouldn't change the selection (cancel the press).
	r, _ := tt.Find("中")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.CancelPress()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if sel.Peek() != 0 {
		t.Fatalf("取消按下不应改变 ToggleGroup 选中项，got %d", sel.Peek())
	}
	tt.MoveTo(ui.Point{X: 400, Y: 130})
	uiuxSettled(tt)

	if err := tt.Hover("左"); err != nil {
		t.Fatalf("悬停选中按钮失败: %v", err)
	}
	uiuxSettled(tt)
	hoverSel := uiuxCopy(tt.Image())
	if d := uiuxDiff(base, hoverSel); d == 0 {
		t.Fatal("ToggleGroup 选中项悬停后无任何视觉变化（antd 应变为 colorPrimaryHover 文字 / 描边）")
	}

	r2, _ := tt.Find("左")
	tt.Press(ui.Point{X: r2.X + r2.W/2, Y: r2.Y + r2.H/2}, 0)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	pressedSel := uiuxCopy(tt.Image())
	if d := uiuxDiff(hoverSel, pressedSel); d == 0 {
		t.Error("ToggleGroup 选中项按下后与悬停相同（antd 应为 colorPrimaryActive 文字 / 描边）")
	}
	tt.CancelPress()
	tt.Frame()
	tt.Close()
}

// TestUIUXSelectionFocusRingOnlyOnFace: antd's focus outline is on the 16px
// checkbox / radio itself (`&:has(input:focus-visible)` on .ant-checkbox /
// .ant-radio), not around the label row. After Tab the ring must sit at the
// face's left edge only and the row's far right edge must stay background.
func TestUIUXSelectionFocusRingOnlyOnFace(t *testing.T) {
	t.Run("checkbox", func(t *testing.T) {
		agree := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Checkbox(agree, "同意协议")
			})
		}, 400, 100)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议")
		if !ok {
			t.Fatal("未找到 Checkbox 可访问节点")
		}
		cy := info.Bounds.Y + info.Bounds.H/2
		if uiuxBluish(tt.Image(), info.Bounds.X-2, cy) {
			t.Fatal("未聚焦时不应有焦点环")
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("同意协议") {
			t.Fatal("Tab 后 Checkbox 未获得焦点")
		}
		img := tt.Image()
		if !uiuxBluish(img, info.Bounds.X-2, cy) {
			t.Fatalf("Checkbox 焦点环未画在 16px 方块上（期望 x=%.0f 处有 3px colorPrimaryBorder 环）", info.Bounds.X-2)
		}
		if !uiuxNearWhite(img, info.Bounds.X+info.Bounds.W+1, cy) {
			t.Errorf("Checkbox 焦点环仍包住整行（行右缘外 x=%.0f 仍是焦点色）", info.Bounds.X+info.Bounds.W+1)
		}
		tt.Close()
	})

	t.Run("radio", func(t *testing.T) {
		val := ui.NewSignal("b")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.RadioGroup(func() {
					ant.Radio(val, "a", "甲")
					ant.Radio(val, "b", "乙")
					ant.Radio(val, "c", "丙")
				})
			})
		}, 360, 140)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleRadio, "乙")
		if !ok {
			t.Fatal("未找到 Radio 可访问节点")
		}
		cy := info.Bounds.Y + info.Bounds.H/2
		if uiuxBluish(tt.Image(), info.Bounds.X-2, cy) {
			t.Fatal("未聚焦时不应有焦点环")
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		img := tt.Image()
		if !uiuxBluish(img, info.Bounds.X-2, cy) {
			t.Fatalf("Radio 焦点环未画在 16px 圆环上（期望 x=%.0f 处有环）", info.Bounds.X-2)
		}
		if !uiuxNearWhite(img, info.Bounds.X+info.Bounds.W+1, cy) {
			t.Errorf("Radio 焦点环仍包住整行（行右缘外 x=%.0f 仍是焦点色）", info.Bounds.X+info.Bounds.W+1)
		}
		tt.Close()
	})

	t.Run("checkboxgroup", func(t *testing.T) {
		a, b := ui.NewSignal(true), ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.CheckboxGroup("通知方式", func() {
					ant.Checkbox(a, "邮件")
					ant.Checkbox(b, "短信")
				})
			})
		}, 400, 160)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleCheckBox, "通知方式")
		if !ok {
			t.Fatal("未找到 CheckboxGroup 主框可访问节点")
		}
		cy := info.Bounds.Y + info.Bounds.H/2
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("通知方式") {
			t.Fatal("Tab 后 CheckboxGroup 主框未获得焦点")
		}
		img := tt.Image()
		if !uiuxBluish(img, info.Bounds.X-2, cy) {
			t.Fatal("CheckboxGroup 主框焦点环未画在 16px 方块上")
		}
		if !uiuxNearWhite(img, info.Bounds.X+info.Bounds.W+1, cy) {
			t.Error("CheckboxGroup 主框焦点环仍包住整行")
		}
		tt.Close()
	})
}

// TestUIUXSelectionRadioGroupHorizontal: antd Radio.Group is an inline row
// (radio-wrapper inline-flex + marginInlineEnd 8); MyGo's ui.RadioGroup is a
// column, so ant.RadioGroup must lay its items out horizontally by default.
func TestUIUXSelectionRadioGroupHorizontal(t *testing.T) {
	val := ui.NewSignal("a")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.RadioGroup(func() {
				ant.Radio(val, "a", "甲")
				ant.Radio(val, "b", "乙")
				ant.Radio(val, "c", "丙")
			})
		})
	}, 420, 120)
	tt.Frame()
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleRadio, "甲")
	if !ok {
		t.Fatal("未找到 Radio 甲")
	}
	b, ok := tt.AccessByRole(ui.RoleRadio, "乙")
	if !ok {
		t.Fatal("未找到 Radio 乙")
	}
	c, ok := tt.AccessByRole(ui.RoleRadio, "丙")
	if !ok {
		t.Fatal("未找到 Radio 丙")
	}
	if d := a.Bounds.Y - b.Bounds.Y; d > 1.5 || d < -1.5 {
		t.Fatalf("RadioGroup 默认不是横向行：甲.y=%.1f 乙.y=%.1f", a.Bounds.Y, b.Bounds.Y)
	}
	if d := b.Bounds.Y - c.Bounds.Y; d > 1.5 || d < -1.5 {
		t.Errorf("RadioGroup 默认不是横向行：乙.y=%.1f 丙.y=%.1f", b.Bounds.Y, c.Bounds.Y)
	}
	if !(b.Bounds.X >= a.Bounds.X+a.Bounds.W-1 && c.Bounds.X >= b.Bounds.X+b.Bounds.W-1) {
		t.Errorf("Radio 项未按横向依次排列：甲=%+v 乙=%+v 丙=%+v", a.Bounds, b.Bounds, c.Bounds)
	}
	for _, it := range []struct {
		name string
		r    ui.Rect
	}{{"甲", a.Bounds}, {"乙", b.Bounds}, {"丙", c.Bounds}} {
		if it.r.W > 120 {
			t.Errorf("Radio %s 被拉成整列宽（%.0f）——行布局未收缩", it.name, it.r.W)
		}
	}
	tt.Close()
}

// TestUIUXSelectionSwitchWithLabelAccessibleName: the visible text of
// SwitchWithLabel is the switch's accessible name; an explicit AriaLabel wins.
func TestUIUXSelectionSwitchWithLabelAccessibleName(t *testing.T) {
	on, off := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ant.SwitchWithLabel(on, "自动保存")
			ant.SwitchWithLabel(off, "静音", ant.AriaLabel("静音开关"))
		})
	}, 360, 120)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "自动保存"); !ok {
		t.Fatal("SwitchWithLabel 的可见文案「自动保存」未成为 Switch 的可访问名（仍是默认「开关」）")
	}
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "静音开关"); !ok {
		t.Error("AriaLabel 未覆盖可见文案作为 Switch 的可访问名")
	}
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "开关"); ok {
		t.Error("已带可见标签的 Switch 仍暴露通用默认名「开关」")
	}
	tt.Close()
}

// TestUIUXSelectionSwitchTrackTextInset: antd switch-inner insets the track
// text by innerMinMargin = handleSize/2 and innerMaxMargin = handleSize+3*2;
// with 44×22 default that is 9/24 on the outer sides. The previous fixed
// padding 2 + gap 8 put text ~4px from the rounded edge at default and clipped
// it at compact density (16.5 high, 33 min width). Assert the text keeps a
// measurable inset in both densities (compact ON left gap 6.75, OFF right gap
// 6.75 after the fix).
func TestUIUXSelectionSwitchTrackTextInset(t *testing.T) {
	cases := []struct {
		name   string
		token  *ant.AntToken
		minGap float32
	}{
		{"default", ant.Light(), 8},
		{"compact", ant.Light(ant.WithDensity(ant.Compact)), 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			on, off := ui.NewSignal(true), ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ant.Apply(tc.token)
				ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
					ant.Switch(on, ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"), ant.AriaLabel("on-track"))
					ant.Switch(off, ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"), ant.AriaLabel("off-track"))
				})
			}, 260, 130)
			tt.Frame()
			tt.Frame()
			onInfo, ok := tt.AccessByRole(ui.RoleSwitch, "on-track")
			if !ok {
				t.Fatal("未找到打开态轨道")
			}
			offInfo, ok := tt.AccessByRole(ui.RoleSwitch, "off-track")
			if !ok {
				t.Fatal("未找到关闭态轨道")
			}
			rk, ok := tt.Find("开")
			if !ok {
				t.Fatal("未找到打开态轨道文字「开」")
			}
			rg, ok := tt.Find("关")
			if !ok {
				t.Fatal("未找到关闭态轨道文字「关」")
			}
			onLeft := rk.X - onInfo.Bounds.X
			onRight := onInfo.Bounds.X + onInfo.Bounds.W - (rk.X + rk.W)
			offLeft := rg.X - offInfo.Bounds.X
			offRight := offInfo.Bounds.X + offInfo.Bounds.W - (rg.X + rg.W)
			if onLeft < tc.minGap {
				t.Errorf("打开态文字距轨道左缘仅 %.2f（应 ≥ %.1f；antd innerMinMargin 约束，紧凑档旧值 1.5 会裁切）", onLeft, tc.minGap)
			}
			if onRight < 2 {
				t.Errorf("打开态文字距轨道右缘仅 %.2f（被裁切）", onRight)
			}
			if offRight < tc.minGap {
				t.Errorf("关闭态文字距轨道右缘仅 %.2f（应 ≥ %.1f）", offRight, tc.minGap)
			}
			if offLeft < 2 {
				t.Errorf("关闭态文字距轨道左缘仅 %.2f（被裁切）", offLeft)
			}
			tt.Close()
		})
	}
}

// TestUIUXSelectionSegmentedDisabled: antd disabled segmented items all use
// colorTextDisabled (including the selected one) and the selected thumb has
// no border. The previous disabled branch added a 1px colorBorder and used
// 0.45 text for the selected item.
func TestUIUXSelectionSegmentedDisabled(t *testing.T) {
	seg := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Segmented(seg, []string{"全部", "进行中", "已完成"}, ant.Disabled(true))
		})
	}, 420, 160)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	img := uiuxCopy(tt.Image())
	r, ok := tt.Find("进行中")
	if !ok {
		t.Fatal("未找到禁用选中的分段文字")
	}
	// Item box: 11px horizontal padding, 28px high -> top = text centre - 14.
	itemLeft := r.X - 11
	itemTop := r.Y + r.H/2 - 14
	for _, dx := range []int{4, 8, 12, 20} {
		if !uiuxNearWhite(img, itemLeft+float32(dx), itemTop) {
			rr, gg, bb := uiuxRGB(img, int(itemLeft)+dx, int(itemTop))
			t.Errorf("禁用选中分段顶部仍有描边（x=%d 得到 %d,%d,%d；antd 选中 thumb 无 border）", int(itemLeft)+dx, rr, gg, bb)
		}
	}
	// Both selected and unselected disabled text should be colorTextDisabled
	// (0.25): their darkest ink must be close. Previously the selected text used
	// alpha 0.45 and was visibly darker.
	un, _ := tt.Find("全部")
	darkest := func(rc ui.Rect) int {
		m := 255 * 3
		for y := int(rc.Y); y <= int(rc.Y+rc.H); y++ {
			for x := int(rc.X); x <= int(rc.X+rc.W); x++ {
				rr, gg, bb := uiuxRGB(img, x, y)
				v := rr + gg + bb
				if v < m {
					m = v
				}
			}
		}
		return m
	}
	ds, du := darkest(r), darkest(un)
	if ds-du > 40 || du-ds > 40 {
		t.Errorf("禁用分段选中 / 未选文字灰度差异过大：选中 %d vs 未选 %d（antd 统一 colorTextDisabled）", ds, du)
	}
	tt.Close()
}

// TestUIUXSelectionToggleSizeMetrics: Toggle / ToggleGroup map to antd
// Radio.Button sizes: small height 24, fontSize 12, paddingInline 7, radius 4;
// large height 40, fontSizeLG 16, paddingInline 15, radius 8. Previously the
// size option only changed the height (font stayed 14, radius 6, padding 16/12).
func TestUIUXSelectionToggleSizeMetrics(t *testing.T) {
	toggleAt := func(t *testing.T, sz ant.SizeKind) (ui.AccessInfo, ui.Rect) {
		t.Helper()
		on := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Toggle(on, "B", ant.Size(sz))
			})
		}, 200, 100)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleToggleButton, "B")
		if !ok {
			t.Fatal("未找到 Toggle 可访问节点")
		}
		tr, ok := tt.Find("B")
		if !ok {
			t.Fatal("未找到 Toggle 文字")
		}
		tt.Close()
		return info, tr
	}
	smallInfo, smallText := toggleAt(t, ant.Small)
	largeInfo, largeText := toggleAt(t, ant.Large)
	if smallInfo.Bounds.H != 24 || largeInfo.Bounds.H != 40 {
		t.Errorf("Toggle 高度档 = %.0f / %.0f, want 24 / 40", smallInfo.Bounds.H, largeInfo.Bounds.H)
	}
	if !(largeText.H > smallText.H+1.5) {
		t.Errorf("Toggle 字号未随尺寸档缩放：small 文字高 %.2f、large %.2f（antd Radio.Button small 12 / large 16）", smallText.H, largeText.H)
	}
	if !(largeInfo.Bounds.W > smallInfo.Bounds.W+8) {
		t.Errorf("Toggle 水平内边距未随尺寸档缩放：small 宽 %.0f、large 宽 %.0f（small paddingInline 7 / large 15）", smallInfo.Bounds.W, largeInfo.Bounds.W)
	}

	groupAt := func(t *testing.T, sz ant.SizeKind) (ui.AccessInfo, ui.Rect) {
		t.Helper()
		sel := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.ToggleGroup(sel, []string{"左", "中", "右"}, ant.Size(sz))
			})
		}, 260, 120)
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleRadio, "左")
		if !ok {
			t.Fatal("未找到 ToggleGroup 项可访问节点")
		}
		tr, ok := tt.Find("左")
		if !ok {
			t.Fatal("未找到 ToggleGroup 项文字")
		}
		tt.Close()
		return info, tr
	}
	gsInfo, gsText := groupAt(t, ant.Small)
	glInfo, glText := groupAt(t, ant.Large)
	if gsInfo.Bounds.H != 24 || glInfo.Bounds.H != 40 {
		t.Errorf("ToggleGroup 高度档 = %.0f / %.0f, want 24 / 40", gsInfo.Bounds.H, glInfo.Bounds.H)
	}
	if !(glText.H > gsText.H+1.5) {
		t.Errorf("ToggleGroup 字号未随尺寸档缩放：small 文字高 %.2f、large %.2f", gsText.H, glText.H)
	}
	if !(glInfo.Bounds.W > gsInfo.Bounds.W+8) {
		t.Errorf("ToggleGroup 水平内边距未随尺寸档缩放：small 宽 %.0f、large 宽 %.0f", gsInfo.Bounds.W, glInfo.Bounds.W)
	}
}

// TestUIUXSelectionSegmentedItemRadius: antd segmented item radius is
// borderRadiusSM (4) default, borderRadiusXS (2) small and borderRadius (6)
// large -- previously every size used 0.67*Radius (4). A larger radius rounds
// more of the corner: at pixel centre (1.5,1.5) inside the thumb's top-left,
// radius 4 still covers it (distance to corner centre 3.54 < 4 → white) while
// radius 6 does not (distance 6.36 > 6 → track grey). So the large thumb's
// 1px-inset corner pixel must be track grey after the fix; the small thumb's
// same pixel stays white (radius 2 covers it: 0.71 < 2).
func TestUIUXSelectionSegmentedItemRadius(t *testing.T) {
	corner := func(t *testing.T, sz ant.SizeKind, padX float32) (float32, float32, *image.RGBA) {
		t.Helper()
		seg := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Segmented(seg, []string{"全部", "进行中"}, ant.Size(sz))
			})
		}, 360, 160)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		img := uiuxCopy(tt.Image())
		r, ok := tt.Find("全部")
		if !ok {
			t.Fatal("未找到分段文字")
		}
		left := r.X - padX
		// Track top is 24; item is inset by 2 on top/bottom. small 20 high,
		// middle 28, large 36.
		itemH := float32(28)
		switch sz {
		case ant.Small:
			itemH = 20
		case ant.Large:
			itemH = 36
		}
		top := r.Y + r.H/2 - itemH/2
		tt.Close()
		return left, top, img
	}
	ll, lt, limg := corner(t, ant.Large, 11)
	// Pixel centre (1.5,1.5) inside the top-left corner: white under radius 4
	// (distance to (4,4) = 3.54 < 4) but cut away under radius 6
	// (distance to (6,6) = 6.36 > 6 → track grey). Old fixed 0.67*Radius=4
	// left this pixel white for every size.
	if uiuxNearWhite(limg, ll+1, lt+1) {
		t.Errorf("大号选中分段 1px 内角仍为白底（圆角仍为 4；antd large 项圆角应为 6）")
	}
	// Sanity: deeper inside the 6px corner it is white.
	if !uiuxNearWhite(limg, ll+4, lt+3) {
		t.Errorf("大号选中分段圆角内 4.5,3.5 处应为选中白底（圆角 6 应覆盖该点）")
	}
	sl, st, simg := corner(t, ant.Small, 7)
	if !uiuxNearWhite(simg, sl+1, st+1) {
		t.Errorf("小号选中分段 1px 内角应为白底（antd small 项圆角 2）")
	}
}

// TestUIUXSelectionSwitchLoadingIconColor: antd unchecked loading switch
// draws its loading icon in rgba(0,0,0,0.65) (switchLoadingIconColor), checked
// in switchColor. Off knob must contain no bluish spinner pixels; on knob does.
func TestUIUXSelectionSwitchLoadingIconColor(t *testing.T) {
	off, on := ui.NewSignal(false), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
			ant.Switch(off, ant.Loading(true), ant.AriaLabel("off-loading"))
			ant.Switch(on, ant.Loading(true), ant.AriaLabel("on-loading"))
		})
	}, 260, 130)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	a, ok := tt.AccessByRole(ui.RoleSwitch, "off-loading")
	if !ok {
		t.Fatal("未找到关闭态加载开关")
	}
	b, ok := tt.AccessByRole(ui.RoleSwitch, "on-loading")
	if !ok {
		t.Fatal("未找到打开态加载开关")
	}
	countBlue := func(r ui.Rect) int {
		n := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				rr, _, bb := uiuxRGB(img, x, y)
				if bb > rr+25 && bb > 140 {
					n++
				}
			}
		}
		return n
	}
	offKnob := ui.Rect{X: a.Bounds.X + 2, Y: a.Bounds.Y + 2, W: 18, H: 18}
	onKnob := ui.Rect{X: b.Bounds.X + b.Bounds.W - 2 - 18, Y: b.Bounds.Y + 2, W: 18, H: 18}
	if n := countBlue(offKnob); n != 0 {
		t.Errorf("关闭态加载开关的滑块内仍有 %d 个偏蓝 Spinner 像素（antd 关态图标为 rgba(0,0,0,0.65)）", n)
	}
	if n := countBlue(onKnob); n == 0 {
		t.Error("打开态加载开关的滑块内没有主色 Spinner 像素（antd 开态 loading 图标取 switchColor）")
	}
	tt.Close()
}

func uiuxPx(img *image.RGBA, x, y float32) uint32 {
	r, g, b := uiuxRGB(img, int(x), int(y))
	return uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

func uiuxColorRGB(c s.Color) uint32 { return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B) }

// TestUIUXSelectionHoverColorsUsePrimaryHover: HoverColor / ActiveColor must
// get the concrete theme colour (t.Accent), not the resolved-at-paint token
// s.Palette.Accent — HoverColor treats a token as unknown and falls back to
// Mix(white, 0.2), turning selected Radio / on Switch / Toggle hovers #333333
// instead of colorPrimaryHover (#4096ff). Covers the R3 fix and guards the
// three call sites in checkbox.go / switch.go / segmented.go.
func TestUIUXSelectionHoverColorsUsePrimaryHover(t *testing.T) {
	t.Run("radio", func(t *testing.T) {
		val := ui.NewSignal("b")
		var th *ui.Theme
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			th = ui.Current().Theme()
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.RadioGroup(func() {
					ant.Radio(val, "a", "甲")
					ant.Radio(val, "b", "乙")
				})
			})
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		r, ok := tt.Find("乙")
		if !ok {
			t.Fatal("未找到选中 Radio 文字")
		}
		circLeft := r.X - 8 - 16
		// ring pixel (avoid the 6px white inner dot at the centre)
		pt := ui.Point{X: circLeft + 4, Y: r.Y + r.H/2}
		base := uiuxCopy(tt.Image())
		if got := uiuxPx(base, pt.X, pt.Y); got != uiuxColorRGB(th.Accent) {
			t.Fatalf("Radio 选中底 = %v, want %v", got, uiuxColorRGB(th.Accent))
		}
		if err := tt.Hover("乙"); err != nil {
			t.Fatalf("悬停失败: %v", err)
		}
		uiuxSettled(tt)
		want := uiuxColorRGB(ant.HoverColor(th, th.Accent))
		if got := uiuxPx(tt.Image(), pt.X, pt.Y); got != want {
			t.Errorf("Radio 选中悬停底 = %v, want colorPrimaryHover %v（旧实现落到 #333333）", got, want)
		}
		tt.Close()
	})

	t.Run("switch", func(t *testing.T) {
		on := ui.NewSignal(true)
		var th *ui.Theme
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			th = ui.Current().Theme()
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Switch(on, ant.AriaLabel("sw"))
			})
		}, 240, 100)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleSwitch, "sw")
		if !ok {
			t.Fatal("未找到 Switch")
		}
		pt := ui.Point{X: info.Bounds.X + 5, Y: info.Bounds.Y + info.Bounds.H/2}
		base := uiuxCopy(tt.Image())
		if got := uiuxPx(base, pt.X, pt.Y); got != uiuxColorRGB(th.Accent) {
			t.Fatalf("Switch 开启轨道 = %v, want %v", got, uiuxColorRGB(th.Accent))
		}
		if err := tt.Hover("sw"); err != nil {
			t.Fatalf("悬停失败: %v", err)
		}
		uiuxSettled(tt)
		want := uiuxColorRGB(ant.HoverColor(th, th.Accent))
		if got := uiuxPx(tt.Image(), pt.X, pt.Y); got != want {
			t.Errorf("Switch 开启悬停轨道 = %v, want colorPrimaryHover %v（旧实现落到 #333333）", got, want)
		}
		tt.Close()
	})

	t.Run("toggle", func(t *testing.T) {
		on := ui.NewSignal(true)
		var th *ui.Theme
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			th = ui.Current().Theme()
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Toggle(on, "B")
			})
		}, 240, 120)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		r, ok := tt.Find("B")
		if !ok {
			t.Fatal("未找到 Toggle 文字")
		}
		pt := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
		base := uiuxCopy(tt.Image())
		if got := uiuxPx(base, pt.X, pt.Y); got != uiuxColorRGB(th.Accent) {
			t.Fatalf("Toggle 选中底 = %v, want %v", got, uiuxColorRGB(th.Accent))
		}
		if err := tt.Hover("B"); err != nil {
			t.Fatalf("悬停失败: %v", err)
		}
		uiuxSettled(tt)
		if got, want := uiuxPx(tt.Image(), pt.X, pt.Y), uiuxColorRGB(ant.HoverColor(th, th.Accent)); got != want {
			t.Errorf("Toggle 选中悬停底 = %v, want colorPrimaryHover %v", got, want)
		}
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		if got, want := uiuxPx(tt.Image(), pt.X, pt.Y), uiuxColorRGB(ant.ActiveColor(th, th.Accent)); got != want {
			t.Errorf("Toggle 选中按下底 = %v, want colorPrimaryActive %v", got, want)
		}
		tt.CancelPress()
		tt.Frame()
		tt.Close()
	})
}

// TestUIUXSelectionToggleGroupSolid: ToggleGroupSolid maps to antd
// Radio.Group buttonStyle="solid": selected background is the accent colour,
// hover uses colorPrimaryHover and pressed colorPrimaryActive, with inverted
// text; the default (outline) group keeps its white selected background on
// hover.
func TestUIUXSelectionToggleGroupSolid(t *testing.T) {
	sel := ui.NewSignal(0)
	var th *ui.Theme
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		th = ui.Current().Theme()
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.ToggleGroup(sel, []string{"左", "中", "右"}, ant.ToggleGroupSolid())
		})
	}, 420, 140)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("左")
	if !ok {
		t.Fatal("未找到选中按钮文字")
	}
	pt := ui.Point{X: r.X - 8, Y: r.Y + r.H/2}
	base := uiuxCopy(tt.Image())
	if got, want := uiuxPx(base, pt.X, pt.Y), uiuxColorRGB(th.Accent); got != want {
		t.Fatalf("ToggleGroupSolid 选中底 = %v, want %v", got, want)
	}
	if err := tt.Hover("左"); err != nil {
		t.Fatalf("悬停失败: %v", err)
	}
	uiuxSettled(tt)
	if got, want := uiuxPx(tt.Image(), pt.X, pt.Y), uiuxColorRGB(ant.HoverColor(th, th.Accent)); got != want {
		t.Errorf("ToggleGroupSolid 选中悬停底 = %v, want colorPrimaryHover %v", got, want)
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if got, want := uiuxPx(tt.Image(), pt.X, pt.Y), uiuxColorRGB(ant.ActiveColor(th, th.Accent)); got != want {
		t.Errorf("ToggleGroupSolid 选中按下底 = %v, want colorPrimaryActive %v", got, want)
	}
	tt.CancelPress()
	tt.Frame()
	tt.Close()

	// default outline: selected stays white while hovered.
	sel2 := ui.NewSignal(0)
	ot := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.ToggleGroup(sel2, []string{"左", "中", "右"})
		})
	}, 420, 140)
	ot.Frame()
	ot.Frame()
	ot.Frame()
	orr, _ := ot.Find("左")
	opt := ui.Point{X: orr.X - 8, Y: orr.Y + orr.H/2}
	if err := ot.Hover("左"); err != nil {
		t.Fatalf("悬停 outline 组失败: %v", err)
	}
	uiuxSettled(ot)
	if !uiuxNearWhite(ot.Image(), opt.X, opt.Y) {
		t.Error("outline ToggleGroup 选中项悬停时底不应变为主色（antd 默认白底）")
	}
	ot.Close()
}

// TestUIUXSelectionSegmentedThumbSlides: selected thumb moves over 300ms
// (antd segmented thumb-motion transform/width 300ms motionEaseInOut), not
// jumping immediately. At t=0 the old item still holds the white thumb and the
// new item's right side is still track; 150ms later the right side has not
// arrived yet; after 300ms it is white.
func TestUIUXSelectionSegmentedThumbSlides(t *testing.T) {
	seg := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Segmented(seg, []string{"一", "二", "三"})
		})
	}, 420, 180)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	_, ok1 := tt.Find("一")
	r2, ok2 := tt.Find("二")
	r3, ok3 := tt.Find("三")
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("未找到三个分段文字")
	}
	cy := r2.Y + r2.H/2
	oldPt := ui.Point{X: r2.X - 6, Y: cy}         // initial selected item 2
	edgePt := ui.Point{X: r3.X + r3.W + 5, Y: cy} // near the right edge of item 3
	if !uiuxNearWhite(tt.Image(), oldPt.X, oldPt.Y) {
		t.Fatal("初始选中 thumb 不在「二」")
	}
	seg.Set(2)
	tt.Frame()
	if !uiuxNearWhite(tt.Image(), oldPt.X, oldPt.Y) {
		t.Error("切换后 thumb 立即离开了旧段（应 300ms 滑动，t=0 仍在旧段）")
	}
	if uiuxNearWhite(tt.Image(), edgePt.X, edgePt.Y) {
		t.Error("t=0 时 thumb 已到达新段（无动画）")
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if uiuxNearWhite(tt.Image(), edgePt.X, edgePt.Y) {
		t.Error("150ms 时 thumb 已到新段右缘（应 300ms 才到；动画过短或瞬移）")
	}
	if uiuxNearWhite(tt.Image(), oldPt.X, oldPt.Y) {
		t.Error("150ms 时 thumb 仍完全留在旧段（应已开始移动）")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !uiuxNearWhite(tt.Image(), edgePt.X, edgePt.Y) {
		t.Error("300ms 后 thumb 未落到新段")
	}
	if uiuxNearWhite(tt.Image(), oldPt.X, oldPt.Y) {
		t.Error("300ms 后旧段仍留着 thumb")
	}
	tt.Close()
}
