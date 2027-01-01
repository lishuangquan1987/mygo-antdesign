package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXStepsCursor：antd 6.7.2 steps/style/index.js:90-94 只给
// `.ant-steps-item[role='button']:not(.ant-steps-item-active):hover` 设
// cursor:pointer。@rc-component/steps 的 Step 只在有 onClick/onItemClick
// 且 !disabled 时赋 role=button/tabIndex=0；antd Steps 的 Wave disabled
// 也是 item.disabled || !onChange。因而可点击的非当前步骤为 pointer，
// 当前步骤（active 被排除）、StepItem.Disabled（无 role）与不可点击 Steps
// 都是 default（Steps 无 disabled not-allowed 规则）。v1 Steps 的可点击
// item 根通过 Clicked() 轮询，改前所有项 cursor 全 default(0)；本轮在
// stepsClickable 对非当前可点击项设 pointer，保留对 active 的 Clicked()
// 调用以免改变点击消费/hit。未改点击、StepItem.Disabled 视觉/操作语义、
// 颜色、几何、动画、API/token/golden/v2。
// 边界：antd steps/style/inline.js:46 的 inline 变体 wrapper 始终 pointer，
// v1 Steps 无 inline type/API；antd 可点击项 role=button/tabIndex=0 以及
// Enter/Space 键盘激活，v1 当前 stepsClickable 尚未提供（仅 Clicked()），
// 均不在本轮 cursor 切片内。
func TestUIUXStepsCursor(t *testing.T) {
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	findText := func(t *testing.T, tt *ui.Tester, text string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("找不到文字 %q", text)
		}
		if r.W <= 0 || r.H <= 0 {
			t.Fatalf("文字 %q bounds 不可见 =%+v", text, r)
		}
		return r
	}
	checkText := func(t *testing.T, tt *ui.Tester, text string, want ui.Cursor, what string) ui.Rect {
		t.Helper()
		r := findText(t, tt, text)
		checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, want, what)
		return r
	}
	// checkBeyond 在标题文字右侧 +8 再采样：antd 的 pointer 在 role=button
	// 的步骤项根（含图标/标题/副标题/内容/rail），不是标题 Text 子节点。
	// 固定 600/720 宽、20 padding、最多 4 项时该点仍在同一项根内。
	checkBeyond := func(t *testing.T, tt *ui.Tester, r ui.Rect, want ui.Cursor, what string) {
		t.Helper()
		checkPoint(t, tt, r.X+r.W+8, r.Y+r.H/2, want, what+" 标题外 item 内")
	}
	// 横向布局的 head 含 rail 并撑满项宽，标题右侧 +8 仍可能在 head 行内；
	// 另采 content 行上沿 1px 的间隙（y=53），antd pointer 在整项根，不允许
	// 只覆盖 head 行 + content 文本。
	checkAboveContent := func(t *testing.T, tt *ui.Tester, desc ui.Rect, want ui.Cursor, what string) {
		t.Helper()
		checkPoint(t, tt, desc.X+desc.W/2, desc.Y-1, want, what+" 内容上沿间隙")
	}

	t.Run("horizontal_states_and_click", func(t *testing.T) {
		cur, fired := 1, 0
		items := []ant.StepItem{
			{Title: "甲", SubTitle: "副标题一", Content: "描述一"},
			{Title: "乙", SubTitle: "副标题二", Content: "描述二"},
			{Title: "丙", Content: "描述三", Disabled: true},
			{Title: "丁", Content: "描述四"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Steps(c, &cur, items, ant.StepsOnChange(func(int) { fired++ }))
			})
		}, 720, 300)
		tt.Frame()
		click := func(t *testing.T, tt *ui.Tester, text string, wantCur, wantFired int) {
			t.Helper()
			r := findText(t, tt, text)
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorDefault {
				t.Fatalf("点击 %s 后立即 cursor = %v，want CursorDefault", text, got)
			}
			if cur != wantCur || fired != wantFired {
				t.Fatalf("点击 %s 后 current=%d fired=%d，want %d/%d", text, cur, fired, wantCur, wantFired)
			}
		}

		checkPoint(t, tt, 8, 30, ui.CursorDefault, "Steps 左内边距外")
		r0 := checkText(t, tt, "甲", ui.CursorPointer, "可点击非当前 甲 标题")
		checkBeyond(t, tt, r0, ui.CursorPointer, "可点击非当前 甲")
		checkText(t, tt, "副标题一", ui.CursorPointer, "可点击非当前 甲 副标题")
		d0 := checkText(t, tt, "描述一", ui.CursorPointer, "可点击非当前 甲 描述")
		checkAboveContent(t, tt, d0, ui.CursorPointer, "可点击非当前 甲")
		r1 := checkText(t, tt, "乙", ui.CursorDefault, "当前 乙 标题")
		checkBeyond(t, tt, r1, ui.CursorDefault, "当前 乙")
		checkText(t, tt, "副标题二", ui.CursorDefault, "当前 乙 副标题")
		d1 := checkText(t, tt, "描述二", ui.CursorDefault, "当前 乙 描述")
		checkAboveContent(t, tt, d1, ui.CursorDefault, "当前 乙")
		r2 := checkText(t, tt, "丙", ui.CursorDefault, "Disabled 丙 标题")
		checkBeyond(t, tt, r2, ui.CursorDefault, "Disabled 丙")
		d2 := checkText(t, tt, "描述三", ui.CursorDefault, "Disabled 丙 描述")
		checkAboveContent(t, tt, d2, ui.CursorDefault, "Disabled 丙")
		r3 := checkText(t, tt, "丁", ui.CursorPointer, "可点击非当前 丁 标题")
		checkBeyond(t, tt, r3, ui.CursorPointer, "可点击非当前 丁")
		d3 := checkText(t, tt, "描述四", ui.CursorPointer, "可点击非当前 丁 描述")
		checkAboveContent(t, tt, d3, ui.CursorPointer, "可点击非当前 丁")

		click(t, tt, "乙", 1, 0)
		checkText(t, tt, "乙", ui.CursorDefault, "点击自身后 乙")
		click(t, tt, "丙", 1, 0)
		checkText(t, tt, "丙", ui.CursorDefault, "点击 Disabled 丙 后")
		checkText(t, tt, "丁", ui.CursorPointer, "点击 Disabled 丙 后 丁")

		click(t, tt, "甲", 0, 1)
		r0 = checkText(t, tt, "甲", ui.CursorDefault, "切到甲后 甲 标题")
		checkBeyond(t, tt, r0, ui.CursorDefault, "切到甲后 甲")
		checkText(t, tt, "副标题一", ui.CursorDefault, "切到甲后 甲 副标题")
		checkText(t, tt, "描述一", ui.CursorDefault, "切到甲后 甲 描述")
		r1 = checkText(t, tt, "乙", ui.CursorPointer, "切到甲后 乙 标题")
		checkBeyond(t, tt, r1, ui.CursorPointer, "切到甲后 乙")
		checkText(t, tt, "副标题二", ui.CursorPointer, "切到甲后 乙 副标题")
		checkText(t, tt, "描述二", ui.CursorPointer, "切到甲后 乙 描述")
		checkText(t, tt, "丙", ui.CursorDefault, "切到甲后 Disabled 丙")
		checkText(t, tt, "丁", ui.CursorPointer, "切到甲后 丁")

		click(t, tt, "丁", 3, 2)
		checkText(t, tt, "甲", ui.CursorPointer, "切到丁后 甲")
		checkText(t, tt, "乙", ui.CursorPointer, "切到丁后 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "切到丁后 丙")
		r3 = checkText(t, tt, "丁", ui.CursorDefault, "切到丁后 丁 标题")
		checkBeyond(t, tt, r3, ui.CursorDefault, "切到丁后 丁")
		checkText(t, tt, "描述四", ui.CursorDefault, "切到丁后 丁 描述")

		click(t, tt, "乙", 1, 3)
		checkText(t, tt, "甲", ui.CursorPointer, "返回乙后 甲")
		checkText(t, tt, "乙", ui.CursorDefault, "返回乙后 乙")
		checkText(t, tt, "丁", ui.CursorPointer, "返回乙后 丁")
		checkPoint(t, tt, 8, 30, ui.CursorDefault, "States 结束后 Steps 外")
	})

	t.Run("clickable_option", func(t *testing.T) {
		cur := 0
		items := []ant.StepItem{
			{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}, {Title: "丁"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Steps(c, &cur, items, ant.StepsClickable())
			})
		}, 600, 200)
		tt.Frame()
		checkText(t, tt, "甲", ui.CursorDefault, "StepsClickable 当前 甲")
		r := checkText(t, tt, "乙", ui.CursorPointer, "StepsClickable 非当前 乙")
		checkBeyond(t, tt, r, ui.CursorPointer, "StepsClickable 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "StepsClickable Disabled 丙")
		checkText(t, tt, "丁", ui.CursorPointer, "StepsClickable 非当前 丁")

		r = findText(t, tt, "乙")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if cur != 1 {
			t.Fatalf("StepsClickable 点击乙后 current=%d，want 1", cur)
		}
		checkText(t, tt, "甲", ui.CursorPointer, "StepsClickable 点击后 甲")
		checkText(t, tt, "乙", ui.CursorDefault, "StepsClickable 点击后 乙")
		checkText(t, tt, "丁", ui.CursorPointer, "StepsClickable 点击后 丁")

		r = findText(t, tt, "丁")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		checkText(t, tt, "乙", ui.CursorPointer, "StepsClickable 点丁后 乙")
		checkText(t, tt, "丁", ui.CursorDefault, "StepsClickable 点丁后 丁")
		r = findText(t, tt, "丙")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if cur != 3 {
			t.Fatalf("StepsClickable 点击 Disabled 丙 后 current=%d，want 3", cur)
		}
	})

	t.Run("no_clickable_defaults", func(t *testing.T) {
		cases := []struct {
			name string
			opts []ant.StepsOption
		}{
			{"no_options", nil},
			{"nil_onchange", []ant.StepsOption{ant.StepsOnChange(nil)}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				cur := 1
				items := []ant.StepItem{{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}, {Title: "丁"}}
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Steps(c, &cur, items, tc.opts...)
					})
				}, 600, 200)
				tt.Frame()
				for _, text := range []string{"甲", "乙", "丙", "丁"} {
					r := checkText(t, tt, text, ui.CursorDefault, tc.name+" 不可点击 "+text)
					checkBeyond(t, tt, r, ui.CursorDefault, tc.name+" 不可点击 "+text)
				}
				r := findText(t, tt, "甲")
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				if cur != 1 {
					t.Fatalf("%s 点击甲后 current=%d，want 1（不可点击）", tc.name, cur)
				}
				r = findText(t, tt, "丁")
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				if cur != 1 {
					t.Fatalf("%s 点击丁后 current=%d，want 1（不可点击）", tc.name, cur)
				}
			})
		}
	})

	t.Run("title_below", func(t *testing.T) {
		cur, fired := 1, 0
		items := []ant.StepItem{{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Steps(c, &cur, items, ant.StepsTitleVertical(),
					ant.StepsOnChange(func(int) { fired++ }))
			})
		}, 600, 240)
		tt.Frame()
		r := checkText(t, tt, "甲", ui.CursorPointer, "titleBelow 非当前 甲")
		checkBeyond(t, tt, r, ui.CursorPointer, "titleBelow 甲")
		r = checkText(t, tt, "乙", ui.CursorDefault, "titleBelow 当前 乙")
		checkBeyond(t, tt, r, ui.CursorDefault, "titleBelow 乙")
		r = checkText(t, tt, "丙", ui.CursorDefault, "titleBelow Disabled 丙")
		checkBeyond(t, tt, r, ui.CursorDefault, "titleBelow 丙")
		r = findText(t, tt, "甲")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if cur != 0 || fired != 1 {
			t.Fatalf("titleBelow 点击甲后 current=%d fired=%d，want 0/1", cur, fired)
		}
		checkText(t, tt, "甲", ui.CursorDefault, "titleBelow 点击后 甲")
		checkText(t, tt, "乙", ui.CursorPointer, "titleBelow 点击后 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "titleBelow 点击后 丙")
	})

	t.Run("dot", func(t *testing.T) {
		cur, fired := 0, 0
		items := []ant.StepItem{{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Steps(c, &cur, items, ant.StepsDot(),
					ant.StepsOnChange(func(int) { fired++ }))
			})
		}, 600, 240)
		tt.Frame()
		checkText(t, tt, "甲", ui.CursorDefault, "dot 当前 甲")
		r := checkText(t, tt, "乙", ui.CursorPointer, "dot 非当前 乙")
		checkBeyond(t, tt, r, ui.CursorPointer, "dot 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "dot Disabled 丙")
		r = findText(t, tt, "乙")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if cur != 1 || fired != 1 {
			t.Fatalf("dot 点击乙后 current=%d fired=%d，want 1/1", cur, fired)
		}
		checkText(t, tt, "甲", ui.CursorPointer, "dot 点击后 甲")
		checkText(t, tt, "乙", ui.CursorDefault, "dot 点击后 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "dot 点击后 丙")
	})

	t.Run("vertical", func(t *testing.T) {
		cur, fired := 0, 0
		items := []ant.StepItem{
			{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}, {Title: "丁"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Steps(c, &cur, items, ant.StepsVertical(),
					ant.StepsOnChange(func(int) { fired++ }))
			})
		}, 600, 360)
		tt.Frame()
		r0 := checkText(t, tt, "甲", ui.CursorDefault, "vertical 当前 甲")
		r1 := checkText(t, tt, "乙", ui.CursorPointer, "vertical 非当前 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "vertical Disabled 丙")
		r3 := checkText(t, tt, "丁", ui.CursorPointer, "vertical 非当前 丁")
		frameRight := float32(600 - 20 - 8)
		checkPoint(t, tt, frameRight, r0.Y+r0.H/2, ui.CursorDefault, "vertical 当前行右端")
		checkPoint(t, tt, frameRight, r1.Y+r1.H/2, ui.CursorPointer, "vertical 非当前行右端")
		checkPoint(t, tt, frameRight, r3.Y+r3.H/2, ui.CursorPointer, "vertical 末行右端")
		r3 = findText(t, tt, "丁")
		tt.ClickAt(r3.X+r3.W/2, r3.Y+r3.H/2)
		tt.Frame()
		if cur != 3 || fired != 1 {
			t.Fatalf("vertical 点击丁后 current=%d fired=%d，want 3/1", cur, fired)
		}
		checkText(t, tt, "甲", ui.CursorPointer, "vertical 点击后 甲")
		checkText(t, tt, "乙", ui.CursorPointer, "vertical 点击后 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "vertical 点击后 丙")
		r3 = checkText(t, tt, "丁", ui.CursorDefault, "vertical 点击后 丁")
		checkPoint(t, tt, frameRight, r3.Y+r3.H/2, ui.CursorDefault, "vertical 点击后末行右端")
	})

	t.Run("size_variant_matrix", func(t *testing.T) {
		variants := []struct {
			name string
			opts []ant.StepsOption
		}{
			{"middle", nil},
			{"small", []ant.StepsOption{ant.StepsSize(ant.Small)}},
			{"large", []ant.StepsOption{ant.StepsSize(ant.Large)}},
			{"outlined", []ant.StepsOption{ant.StepsOutlined()}},
			{"small_outlined", []ant.StepsOption{ant.StepsSize(ant.Small), ant.StepsOutlined()}},
		}
		for _, tc := range variants {
			t.Run(tc.name, func(t *testing.T) {
				cur, fired := 0, 0
				items := []ant.StepItem{
					{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}, {Title: "丁"},
				}
				opts := append(append([]ant.StepsOption{}, tc.opts...),
					ant.StepsOnChange(func(int) { fired++ }))
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Steps(c, &cur, items, opts...)
					})
				}, 600, 240)
				tt.Frame()
				checkText(t, tt, "甲", ui.CursorDefault, tc.name+" 当前 甲")
				r := checkText(t, tt, "乙", ui.CursorPointer, tc.name+" 非当前 乙")
				checkBeyond(t, tt, r, ui.CursorPointer, tc.name+" 乙")
				checkText(t, tt, "丙", ui.CursorDefault, tc.name+" Disabled 丙")
				checkText(t, tt, "丁", ui.CursorPointer, tc.name+" 非当前 丁")
				r = findText(t, tt, "乙")
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				if cur != 1 || fired != 1 {
					t.Fatalf("%s 点击乙后 current=%d fired=%d，want 1/1", tc.name, cur, fired)
				}
				checkText(t, tt, "甲", ui.CursorPointer, tc.name+" 点击后 甲")
				checkText(t, tt, "乙", ui.CursorDefault, tc.name+" 点击后 乙")
			})
		}
	})

	t.Run("explicit_status", func(t *testing.T) {
		cur, fired := 0, 0
		items := []ant.StepItem{
			{Title: "甲"},
			{Title: "乙", Status: ant.StepError},
			{Title: "丙", Status: ant.StepProcess},
			{Title: "丁", Status: ant.StepFinish},
			{Title: "戊", Status: ant.StepWait},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Steps(c, &cur, items, ant.StepsStatus(ant.StepError),
					ant.StepsOnChange(func(int) { fired++ }))
			})
		}, 720, 240)
		tt.Frame()
		r := checkText(t, tt, "甲", ui.CursorDefault, "显式状态 当前 甲（StepsStatus Error）")
		checkBeyond(t, tt, r, ui.CursorDefault, "显式状态 当前 甲")
		for _, title := range []string{"乙", "丙", "丁", "戊"} {
			r = checkText(t, tt, title, ui.CursorPointer, "显式非当前 "+title)
			checkBeyond(t, tt, r, ui.CursorPointer, "显式非当前 "+title)
		}
		r = findText(t, tt, "丙")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("显式状态 点击丙后立即 cursor = %v，want CursorDefault", got)
		}
		if cur != 2 || fired != 1 {
			t.Fatalf("显式状态 点击丙后 current=%d fired=%d，want 2/1", cur, fired)
		}
		checkText(t, tt, "甲", ui.CursorPointer, "显式状态 点击后 甲")
		checkText(t, tt, "乙", ui.CursorPointer, "显式状态 点击后 乙")
		checkText(t, tt, "丙", ui.CursorDefault, "显式状态 点击后 丙")
		checkText(t, tt, "丁", ui.CursorPointer, "显式状态 点击后 丁")
		checkText(t, tt, "戊", ui.CursorPointer, "显式状态 点击后 戊")
	})

	t.Run("option_order", func(t *testing.T) {
		items := []ant.StepItem{
			{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}, {Title: "丁"},
		}
		t.Run("clickable_then_nil_onchange", func(t *testing.T) {
			cur := 1
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Steps(c, &cur, items, ant.StepsClickable(), ant.StepsOnChange(nil))
				})
			}, 600, 200)
			tt.Frame()
			for _, title := range []string{"甲", "乙", "丙", "丁"} {
				r := checkText(t, tt, title, ui.CursorDefault, "StepsClickable→nil "+title)
				checkBeyond(t, tt, r, ui.CursorDefault, "StepsClickable→nil "+title)
			}
			for _, title := range []string{"甲", "丁"} {
				r := findText(t, tt, title)
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
			}
			if cur != 1 {
				t.Fatalf("StepsClickable 后再传 StepsOnChange(nil)，点击后 current=%d，want 1（不可点击）", cur)
			}
		})
		t.Run("nil_onchange_then_clickable", func(t *testing.T) {
			cur := 1
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Steps(c, &cur, items, ant.StepsOnChange(nil), ant.StepsClickable())
				})
			}, 600, 200)
			tt.Frame()
			checkText(t, tt, "甲", ui.CursorPointer, "nil→StepsClickable 非当前 甲")
			checkText(t, tt, "乙", ui.CursorDefault, "nil→StepsClickable 当前 乙")
			checkText(t, tt, "丙", ui.CursorDefault, "nil→StepsClickable Disabled 丙")
			checkText(t, tt, "丁", ui.CursorPointer, "nil→StepsClickable 非当前 丁")
			r := findText(t, tt, "甲")
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if cur != 0 {
				t.Fatalf("StepsOnChange(nil) 后再传 StepsClickable，点击甲后 current=%d，want 0", cur)
			}
			checkText(t, tt, "甲", ui.CursorDefault, "nil→StepsClickable 点击后 甲")
			checkText(t, tt, "乙", ui.CursorPointer, "nil→StepsClickable 点击后 乙")
		})
	})

	t.Run("active_click_consumption", func(t *testing.T) {
		cur, fired, builds := 1, 0, 0
		items := []ant.StepItem{
			{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}, {Title: "丁"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Steps(c, &cur, items, ant.StepsOnChange(func(int) { fired++ }))
			})
		}, 600, 200)
		tt.Frame()
		r := findText(t, tt, "乙")
		before := builds
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		activeDelta := builds - before
		if cur != 1 || fired != 0 {
			t.Fatalf("点击当前乙后 current=%d fired=%d，want 1/0", cur, fired)
		}
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("点击当前乙后立即 cursor = %v，want CursorDefault", got)
		}
		r = findText(t, tt, "丙")
		before = builds
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		disabledDelta := builds - before
		if cur != 1 || fired != 0 {
			t.Fatalf("点击 Disabled 丙后 current=%d fired=%d，want 1/0", cur, fired)
		}
		if activeDelta <= disabledDelta {
			t.Fatalf("当前项点击 build delta=%d，Disabled=%d；当前项仍须经 el.Clicked() 消费，delta 应更大", activeDelta, disabledDelta)
		}
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		themes := []struct {
			name  string
			apply func(*ui.Context)
		}{
			{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
			{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
			{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
			{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
		}
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				cur, fired := 0, 0
				items := []ant.StepItem{
					{Title: "甲"}, {Title: "乙"}, {Title: "丙", Disabled: true}, {Title: "丁"},
				}
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Steps(c, &cur, items, ant.StepsOnChange(func(int) { fired++ }))
					})
				}, 600, 240)
				tt.Frame()
				r := checkText(t, tt, "甲", ui.CursorDefault, tc.name+" 当前 甲")
				checkBeyond(t, tt, r, ui.CursorDefault, tc.name+" 甲")
				r = checkText(t, tt, "乙", ui.CursorPointer, tc.name+" 非当前 乙")
				checkBeyond(t, tt, r, ui.CursorPointer, tc.name+" 乙")
				checkText(t, tt, "丙", ui.CursorDefault, tc.name+" Disabled 丙")
				r = checkText(t, tt, "丁", ui.CursorPointer, tc.name+" 非当前 丁")
				checkBeyond(t, tt, r, ui.CursorPointer, tc.name+" 丁")
				r = findText(t, tt, "乙")
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				if cur != 1 || fired != 1 {
					t.Fatalf("%s 点击乙后 current=%d fired=%d，want 1/1", tc.name, cur, fired)
				}
				checkText(t, tt, "甲", ui.CursorPointer, tc.name+" 点击后 甲")
				checkText(t, tt, "乙", ui.CursorDefault, tc.name+" 点击后 乙")
			})
		}
	})
}
