package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXChoiceCursor：antd 6.7.2 的 Checkbox / Radio / Radio.Button 光标。
//   - checkbox/style/index.js:33 wrapper 与 :52 Checkbox、:95 input 都是
//     cursor:pointer；:180 wrapper-disabled 与 :186 Checkbox-disabled/input 是
//     not-allowed。v1 Checkbox / CheckboxState / CheckboxGroup 主框 / 子框
//     都是 CheckboxBase 或 CheckboxStateBase 的整颗点击行，本轮在各自 root
//     设 pointer/not-allowed（Radio 同）。
//   - radio/style/index.js:120 wrapper、:148 Radio、:180 input 为 pointer；
//     :129 wrapper-disabled、:205-211 Radio-disabled/input、:221 disabled+span
//     为 not-allowed。
//   - radio/style/index.js:281 `.ant-radio-button-wrapper` 为 pointer，:440
//     disabled 为 not-allowed。v1 Toggle / ToggleGroup 是 antd Radio.Button
//     语义，故只在可点击 Button/ToggleBase（ToggleGroup 每个 item）设 cursor，
//     不把 Toggle 的 host Row 或 ToggleGroup 的整组空余区误设为 pointer。
//
// 允许 disabled 但无 loading（ControlOption 的 Loading 对上述控件不生效）；
// 另一共享 helper 的开关语义由 TestUIUXButtonSwitchCursor 覆盖。
func TestUIUXChoiceCursor(t *testing.T) {
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	accessCenter := func(t *testing.T, tt *ui.Tester, name string) ui.Point {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到可访问控件 %q", name)
		}
		return ui.Point{
			X: info.Bounds.X + info.Bounds.W/2,
			Y: info.Bounds.Y + info.Bounds.H/2,
		}
	}
	textCenter := func(t *testing.T, tt *ui.Tester, text string) ui.Point {
		t.Helper()
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("找不到文字 %q", text)
		}
		return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	}
	checkAt := func(t *testing.T, tt *ui.Tester, p ui.Point, want ui.Cursor, where string) {
		t.Helper()
		tt.Move(p.X, p.Y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s hover cursor = %v，want %v", where, got, want)
		}
	}
	checkOutside := func(t *testing.T, tt *ui.Tester, p ui.Point, where string) {
		t.Helper()
		tt.Move(p.X, p.Y)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("%s cursor = %v，want CursorDefault", where, got)
		}
	}

	t.Run("checkbox_and_state", func(t *testing.T) {
		checked := true
		state := ui.CheckMixed
		boxDisabled, stateDisabled := false, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Gap(8).Children(func() {
				ant.Checkbox(c, &checked, "复选", ant.AriaLabel("复选Aria"), ant.Disabled(boxDisabled))
				ant.CheckboxState(c, &state, "三态", ant.AriaLabel("三态Aria"), ant.Disabled(stateDisabled))
			})
		}, 480, 160)
		settle(tt)
		for _, item := range []struct{ aria, text string }{
			{"复选Aria", "复选"},
			{"三态Aria", "三态"},
		} {
			checkAt(t, tt, accessCenter(t, tt, item.aria), ui.CursorPointer, "Checkbox "+item.text+" 整行")
			checkAt(t, tt, textCenter(t, tt, item.text), ui.CursorPointer, "Checkbox "+item.text+" 文字")
		}
		// 勾选状态本身不改 cursor：已选 / 未选 / 半选都 pointer。
		for _, st := range []struct {
			name  string
			state ui.CheckState
		}{
			{"CheckOff", ui.CheckOff},
			{"CheckMixed", ui.CheckMixed},
			{"CheckOn", ui.CheckOn},
		} {
			state = st.state
			tt.Frame()
			checkAt(t, tt, textCenter(t, tt, "三态"), ui.CursorPointer, "CheckboxState "+st.name)
		}
		// 指针停在文字上切 disabled，当帧即 not-allowed；回启用回 pointer。
		checked = false
		checkAt(t, tt, textCenter(t, tt, "复选"), ui.CursorPointer, "Checkbox 未选文字")
		boxDisabled = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Checkbox 文字上启→disabled cursor = %v，want CursorNotAllowed（立即）", got)
		}
		checkAt(t, tt, accessCenter(t, tt, "复选Aria"), ui.CursorNotAllowed, "Checkbox 禁用整行")
		checkAt(t, tt, textCenter(t, tt, "三态"), ui.CursorPointer, "Checkbox 禁用时 CheckboxState 仍 pointer")
		boxDisabled = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Checkbox 禁用→启用 cursor = %v，want CursorPointer", got)
		}
		// 三态框单独禁用，不影响已恢复的 Checkbox。
		stateDisabled = true
		checkAt(t, tt, textCenter(t, tt, "三态"), ui.CursorNotAllowed, "CheckboxState 禁用文字")
		checkAt(t, tt, accessCenter(t, tt, "三态Aria"), ui.CursorNotAllowed, "CheckboxState 禁用整行")
		checkAt(t, tt, accessCenter(t, tt, "复选Aria"), ui.CursorPointer, "CheckboxState 禁用时 Checkbox 仍 pointer")
		stateDisabled = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CheckboxState 禁用→启用 cursor = %v，want CursorPointer", got)
		}
		checkOutside(t, tt, ui.Point{X: 2, Y: 2}, "Checkbox 区域外")
	})

	t.Run("checkbox_group_propagates", func(t *testing.T) {
		mail, sms := false, true
		groupDisabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.CheckboxGroup(c, "通知方式", func() {
					ant.Checkbox(c, &mail, "邮件", ant.AriaLabel("邮件Aria"))
					ant.Checkbox(c, &sms, "短信", ant.AriaLabel("短信Aria"))
				}, ant.AriaLabel("全选通知"), ant.Disabled(groupDisabled))
			})
		}, 480, 200)
		settle(tt)
		rows := []struct{ aria, text string }{
			{"全选通知", "通知方式"},
			{"邮件Aria", "邮件"},
			{"短信Aria", "短信"},
		}
		// 组内行间 Gap 属于外层 wrap 而非任何可点击 root，保持 default；
		// 同时锁住「给 CheckboxGroup 外层 wrap 设 pointer」这种过度覆盖。
		mainInfo, _ := tt.Access("全选通知")
		childInfo, _ := tt.Access("邮件Aria")
		mainBottom := mainInfo.Bounds.Y + mainInfo.Bounds.H
		if childInfo.Bounds.Y <= mainBottom {
			t.Fatalf("CheckboxGroup 主框底部 %.1f 与首个子框顶部 %.1f 应有 Gap", mainBottom, childInfo.Bounds.Y)
		}
		checkOutside(t, tt, ui.Point{
			X: mainInfo.Bounds.X + mainInfo.Bounds.W/2,
			Y: (mainBottom + childInfo.Bounds.Y) / 2,
		}, "CheckboxGroup 行间 Gap")
		// 内层子列自身（Padding bottom + Gap）也不能被设 pointer：锁邮件↔
		// 短信之间、属于子列 Gap 的点仍 default。
		smsInfo, _ := tt.Access("短信Aria")
		childBottom := childInfo.Bounds.Y + childInfo.Bounds.H
		if smsInfo.Bounds.Y <= childBottom {
			t.Fatalf("CheckboxGroup 邮件底部 %.1f 与短信顶部 %.1f 应有子列 Gap", childBottom, smsInfo.Bounds.Y)
		}
		checkOutside(t, tt, ui.Point{
			X: childInfo.Bounds.X + childInfo.Bounds.W/2,
			Y: (childBottom + smsInfo.Bounds.Y) / 2,
		}, "CheckboxGroup 子列行间 Gap")
		for _, row := range rows {
			checkAt(t, tt, accessCenter(t, tt, row.aria), ui.CursorPointer, "CheckboxGroup "+row.text)
			checkAt(t, tt, textCenter(t, tt, row.text), ui.CursorPointer, "CheckboxGroup "+row.text+" 文字")
		}
		// 组 disabled 自动传播到主框和全部子框（Checkbox 中原子计数设置
		// cfg.disabled）；指针当前停在「短信」文字上，立即变 not-allowed。
		groupDisabled = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("CheckboxGroup 文字上启→disabled cursor = %v，want CursorNotAllowed（立即）", got)
		}
		for _, row := range rows {
			checkAt(t, tt, accessCenter(t, tt, row.aria), ui.CursorNotAllowed, "CheckboxGroup 禁用 "+row.text)
		}
		groupDisabled = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CheckboxGroup 禁用→启用 cursor = %v，want CursorPointer", got)
		}
		for _, row := range rows {
			checkAt(t, tt, accessCenter(t, tt, row.aria), ui.CursorPointer, "CheckboxGroup 回启用 "+row.text)
		}
		checkOutside(t, tt, ui.Point{X: 2, Y: 2}, "CheckboxGroup 区域外")
	})

	t.Run("radio_states", func(t *testing.T) {
		size := 1
		disabledSecond := false
		standalone := 1
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Gap(8).Children(func() {
				ant.RadioGroup(c, func() {
					ant.Radio(c, &size, 1, "小号", ant.AriaLabel("单选小号"))
					ant.Radio(c, &size, 2, "中号", ant.AriaLabel("单选中号"), ant.Disabled(disabledSecond))
				})
				ant.Radio(c, &standalone, 1, "禁用选中", ant.AriaLabel("禁用选中单选"), ant.Disabled(true))
				ant.Radio(c, &standalone, 2, "禁用未选", ant.AriaLabel("禁用未选单选"), ant.Disabled(true))
			})
		}, 480, 220)
		settle(tt)
		// RadioGroup 的默认行间距（组容器 Gap）也应保持 default，锁住
		// 「给 RadioGroup 容器设 pointer」的过度覆盖。
		radioA, _ := tt.Access("单选小号")
		radioB, _ := tt.Access("单选中号")
		radioABottom := radioA.Bounds.Y + radioA.Bounds.H
		if radioB.Bounds.Y <= radioABottom {
			t.Fatalf("RadioGroup 小号底部 %.1f 与中号顶部 %.1f 应有组行间 Gap", radioABottom, radioB.Bounds.Y)
		}
		checkOutside(t, tt, ui.Point{
			X: radioA.Bounds.X + radioA.Bounds.W/2,
			Y: (radioABottom + radioB.Bounds.Y) / 2,
		}, "RadioGroup 行间 Gap")
		for _, item := range []struct{ aria, text string }{
			{"单选小号", "小号"},
			{"单选中号", "中号"},
		} {
			checkAt(t, tt, accessCenter(t, tt, item.aria), ui.CursorPointer, "Radio 启用 "+item.text)
			checkAt(t, tt, textCenter(t, tt, item.text), ui.CursorPointer, "Radio 启用文字 "+item.text)
		}
		// 禁用选中和禁用未选都 not-allowed（wrapper 与文字）。
		for _, item := range []struct{ aria, text string }{
			{"禁用选中单选", "禁用选中"},
			{"禁用未选单选", "禁用未选"},
		} {
			checkAt(t, tt, accessCenter(t, tt, item.aria), ui.CursorNotAllowed, "Radio 禁用 "+item.text)
			checkAt(t, tt, textCenter(t, tt, item.text), ui.CursorNotAllowed, "Radio 禁用文字 "+item.text)
		}
		// 未选→禁用、禁用中改选中、回启用：cursor 都由 wrapper disabled 决定。
		checkAt(t, tt, accessCenter(t, tt, "单选中号"), ui.CursorPointer, "Radio 中号启用")
		disabledSecond = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Radio 启→disabled cursor = %v，want CursorNotAllowed（立即）", got)
		}
		size = 2
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Radio disabled 中改选中 cursor = %v，want CursorNotAllowed", got)
		}
		disabledSecond = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Radio disabled→启用 cursor = %v，want CursorPointer", got)
		}
		checkOutside(t, tt, ui.Point{X: 2, Y: 2}, "Radio 区域外")
	})

	t.Run("toggle_states", func(t *testing.T) {
		on := true
		disabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Toggle(c, &on, "加粗", ant.AriaLabel("切换粗体"), ant.Disabled(disabled))
			})
		}, 360, 140)
		settle(tt)
		checkAt(t, tt, accessCenter(t, tt, "切换粗体"), ui.CursorPointer, "Toggle 选中")
		checkAt(t, tt, textCenter(t, tt, "加粗"), ui.CursorPointer, "Toggle 文字")
		on = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Toggle 未选中 cursor = %v，want CursorPointer", got)
		}
		disabled = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Toggle 启→disabled cursor = %v，want CursorNotAllowed（立即）", got)
		}
		checkAt(t, tt, accessCenter(t, tt, "切换粗体"), ui.CursorNotAllowed, "Toggle 禁用")
		disabled = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Toggle 禁用→启用 cursor = %v，want CursorPointer", got)
		}
		// Host Row 的空白（不为 pointer；只有可点的 ToggleBase 本身是 pointer）。
		info, _ := tt.Access("切换粗体")
		checkOutside(t, tt, ui.Point{X: info.Bounds.X + info.Bounds.W + 12, Y: info.Bounds.Y + info.Bounds.H/2}, "Toggle host 空白")
	})

	for _, tc := range []struct {
		name  string
		solid bool
	}{
		{"toggle_group_outline", false},
		{"toggle_group_solid", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := 1
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				opts := []ant.ControlOption{ant.AriaLabel("对齐组"), ant.Disabled(disabled)}
				if tc.solid {
					opts = append(opts, ant.ToggleGroupSolid())
				}
				ui.Column(c).Padding(24).Children(func() {
					ant.ToggleGroup(c, &selected, []string{"左", "中", "右"}, opts...)
				})
			}, 480, 160)
			settle(tt)
			for _, item := range []struct{ aria, text string }{
				{"左", "左"},
				{"中", "中"},
				{"右", "右"},
			} {
				checkAt(t, tt, accessCenter(t, tt, item.aria), ui.CursorPointer, "ToggleGroup "+item.text+" item")
				checkAt(t, tt, textCenter(t, tt, item.text), ui.CursorPointer, "ToggleGroup "+item.text+" 文字")
			}
			// 指针当前在「右」文字上；禁用整组时所有 item（选中/未选）
			// 都 not-allowed，且当帧更新。
			disabled = true
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorNotAllowed {
				t.Fatalf("ToggleGroup 启→disabled cursor = %v，want CursorNotAllowed（立即）", got)
			}
			for _, label := range []string{"左", "中", "右"} {
				checkAt(t, tt, accessCenter(t, tt, label), ui.CursorNotAllowed, "ToggleGroup 禁用 "+label)
			}
			disabled = false
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("ToggleGroup 禁用→启用 cursor = %v，want CursorPointer", got)
			}
			for _, label := range []string{"左", "中", "右"} {
				checkAt(t, tt, textCenter(t, tt, label), ui.CursorPointer, "ToggleGroup 回启用 "+label)
			}
			// 整组 wrapper 自身上没有 cursor；组右侧空白仍是 default。
			info, _ := tt.Access("对齐组")
			checkOutside(t, tt, ui.Point{X: info.Bounds.X + info.Bounds.W + 12, Y: info.Bounds.Y + info.Bounds.H/2}, "ToggleGroup 组外空白")
		})
	}
}
