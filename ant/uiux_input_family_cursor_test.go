package ant_test

import (
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXInputFamilyCursor：antd 6.7.2 文本输入类 cursor 端点。
//   - input/style/index.js:307-322 clear-icon pointer；
//     :411-431 password-icon 启用 pointer / disabled 根与眼睛 not-allowed；
//     Search 按钮是 antd Button（input/Search.js:134-146）沿用 Button cursor。
//   - input-number/style/index.js:133-137 disabled input not-allowed，
//     :145-165 action 启用 pointer、到上下限（*-action-*-disabled）not-allowed。
//   - input/style/variants.js:7-16、159-162 disabled 根与内部 input/textarea
//     均 not-allowed（TextInput 的 Round29 修复、TextArea/NumberInput
//     本轮补内层与 TextArea/NumberInput 外框）。
//
// v1 探针此前：TextArea/NumberInput disabled 内层 CursorText(2)、外框
// default(0)；Password 眼睛启用/禁用 0、Search 按钮启用/禁用 0；三类
// clearControl 中心 0；NumberInput hover 后的上下 steps 0 且未设 limit
// not-allowed。未改 token/Transition/颜色/几何/API/v2。
// 边界：NumberInput 的 steps 仍没有 antd StepHandler 的 aria-label/
// aria-disabled（既有 a11y 缺口，本轮仅 cursor）；普通已启用外框 padding
// 仍 default（not-allowed 仅 disabled 根与内部输入已覆盖）等见 §3。
func TestUIUXInputFamilyCursor(t *testing.T) {
	loc := ant.DefaultLocale()
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	checkBounds := func(t *testing.T, tt *ui.Tester, label string, b ui.Rect, want ui.Cursor) {
		t.Helper()
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s bounds 不可见 =%+v", label, b)
		}
		for _, x := range []float32{b.X + b.W/2, b.X + 1} {
			tt.Move(x, b.Y+b.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != want {
				t.Fatalf("%s x=%.1f cursor = %v，want %v", label, x, got, want)
			}
		}
	}
	checkAccess := func(t *testing.T, tt *ui.Tester, name string, want ui.Cursor, wantDisabled bool) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到可访问节点 %q", name)
		}
		if info.Disabled != wantDisabled {
			t.Fatalf("%q Disabled=%v，want %v", name, info.Disabled, wantDisabled)
		}
		checkBounds(t, tt, fmt.Sprintf("%q", name), info.Bounds, want)
		return info.Bounds
	}

	t.Run("textarea_disabled", func(t *testing.T) {
		for _, disabled := range []bool{false, true} {
			name := "enabled"
			if disabled {
				name = "disabled"
			}
			t.Run(name, func(t *testing.T) {
				bio := "多行内容"
				countLabel := fmt.Sprintf("%d", len([]rune(bio)))
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).Children(func() {
						ant.TextArea(c, &bio, ant.AriaLabel("文本域"), ant.AllowClear(),
							ant.TextAreaShowCount(), ant.Disabled(disabled))
					})
				}, 420, 160)
				settle(tt)
				if !disabled {
					checkAccess(t, tt, "文本域", ui.CursorText, false)
					checkAccess(t, tt, loc.Clear, ui.CursorPointer, false)
					cnt, ok := tt.Access(countLabel)
					if !ok {
						t.Fatalf("TextArea enabled showCount 找不到 %q", countLabel)
					}
					checkBounds(t, tt, "TextArea enabled showCount", cnt.Bounds, ui.CursorDefault)
					return
				}
				b := checkAccess(t, tt, "文本域", ui.CursorNotAllowed, true)
				for _, p := range []ui.Point{{X: b.X - 1, Y: b.Y + b.H/2}, {X: b.X + b.W + 1, Y: b.Y + b.H/2}} {
					tt.Move(p.X, p.Y)
					tt.Frame()
					if got := tt.Cursor(); got != ui.CursorNotAllowed {
						t.Fatalf("TextArea disabled 外框点(%.1f,%.1f) cursor = %v，want CursorNotAllowed", p.X, p.Y, got)
					}
				}
				if _, ok := tt.Access(loc.Clear); ok {
					t.Fatal("TextArea disabled 仍显示清除按钮")
				}
				cnt, ok := tt.Access(countLabel)
				if !ok {
					t.Fatalf("TextArea disabled showCount 找不到 %q", countLabel)
				}
				checkBounds(t, tt, "TextArea disabled showCount", cnt.Bounds, ui.CursorNotAllowed)

				// 无 ShowCount 时没有 col cursor 掩蔽，必须有 el.Cursor
				// 才覆盖 TextArea 外框两翼（showCount 的 col 会一并覆盖）。
				bion := "多行内容"
				ttn := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).Children(func() {
						ant.TextArea(c, &bion, ant.AriaLabel("文本域"), ant.Disabled(true))
					})
				}, 420, 140)
				settle(ttn)
				bn := checkAccess(t, ttn, "文本域", ui.CursorNotAllowed, true)
				for _, p := range []ui.Point{{X: bn.X - 1, Y: bn.Y + bn.H/2}, {X: bn.X + bn.W + 1, Y: bn.Y + bn.H/2}} {
					ttn.Move(p.X, p.Y)
					ttn.Frame()
					if got := ttn.Cursor(); got != ui.CursorNotAllowed {
						t.Fatalf("TextArea disabled(no ShowCount) 外框点(%.1f,%.1f) cursor = %v，want CursorNotAllowed", p.X, p.Y, got)
					}
				}
			})
		}
	})

	t.Run("password_eye", func(t *testing.T) {
		pwd := "secret"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.PasswordInput(c, &pwd, ant.AriaLabel("密码"))
			})
		}, 420, 100)
		settle(tt)
		info, ok := tt.Access(loc.PasswordShow)
		if !ok {
			t.Fatal("找不到密码显示眼睛")
		}
		checkBounds(t, tt, "显示密码", info.Bounds, ui.CursorPointer)
		tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		checkAccess(t, tt, loc.PasswordHide, ui.CursorPointer, false)

		ttd := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.PasswordInput(c, &pwd, ant.AriaLabel("密码"), ant.Disabled(true))
			})
		}, 420, 100)
		settle(ttd)
		checkAccess(t, ttd, loc.PasswordShow, ui.CursorNotAllowed, true)
	})

	t.Run("disabled_addons", func(t *testing.T) {
		value := "abc"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.TextInput(c, &value, ant.AriaLabel("地址"), ant.Disabled(true),
					ant.InputAddonBefore("https://"), ant.InputAddonAfter(".com"))
			})
		}, 520, 100)
		settle(tt)
		checkAccess(t, tt, "地址", ui.CursorNotAllowed, true)
		for _, label := range []string{"https://", ".com"} {
			info, ok := tt.Access(label)
			if !ok {
				t.Fatalf("TextInput disabled 找不到 addon %q", label)
			}
			if !info.Disabled {
				t.Fatalf("TextInput disabled addon %q Disabled=false，want true", label)
			}
			checkBounds(t, tt, "TextInput addon "+label, info.Bounds, ui.CursorNotAllowed)
		}

		pwd := "secret"
		ptt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.PasswordInput(c, &pwd, ant.AriaLabel("密码"), ant.Disabled(true),
					ant.InputAddonBefore("前置"), ant.InputAddonAfter("后置"))
			})
		}, 520, 100)
		settle(ptt)
		checkAccess(t, ptt, loc.PasswordShow, ui.CursorNotAllowed, true)
		for _, label := range []string{"前置", "后置"} {
			info, ok := ptt.Access(label)
			if !ok {
				t.Fatalf("PasswordInput disabled 找不到 addon %q", label)
			}
			if !info.Disabled {
				t.Fatalf("PasswordInput disabled addon %q Disabled=false，want true", label)
			}
			checkBounds(t, ptt, "PasswordInput addon "+label, info.Bounds, ui.CursorNotAllowed)
		}
	})

	t.Run("search_button", func(t *testing.T) {
		for _, disabled := range []bool{false, true} {
			q := "abc"
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).Children(func() {
					ant.SearchInput(c, &q, ant.AriaLabel("搜索框"), ant.Disabled(disabled))
				})
			}, 420, 100)
			settle(tt)
			want, input := ui.CursorPointer, ui.CursorText
			if disabled {
				want, input = ui.CursorNotAllowed, ui.CursorNotAllowed
			}
			checkAccess(t, tt, loc.Search, want, disabled)
			checkAccess(t, tt, "搜索框", input, disabled)
		}
	})

	t.Run("clear_buttons", func(t *testing.T) {
		for _, component := range []string{"TextInput", "TextArea", "NumberInput"} {
			var tt *ui.Tester
			switch component {
			case "TextInput":
				name := "张三"
				tt = ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).Children(func() {
						ant.TextInput(c, &name, ant.AriaLabel("输入"), ant.AllowClear())
					})
				}, 420, 120)
			case "TextArea":
				bio := "多行内容"
				tt = ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).Children(func() {
						ant.TextArea(c, &bio, ant.AriaLabel("文本域"), ant.AllowClear())
					})
				}, 420, 140)
			case "NumberInput":
				num := 42.0
				tt = ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).Children(func() {
						ant.NumberInput(c, &num, ant.AriaLabel("数字"), ant.AllowClear())
					})
				}, 420, 120)
			}
			settle(tt)
			if component == "NumberInput" {
				// steps 列仅 hover 时出现，并会挤压输入区与 clear 的位置；
				// 先稳定到 handlers 可见态，再取真正的 clear 节点。
				inp, ok := tt.Access("数字")
				if !ok {
					t.Fatal("找不到 NumberInput 输入区")
				}
				tt.Move(inp.Bounds.X+inp.Bounds.W/2, inp.Bounds.Y+inp.Bounds.H/2)
				tt.Frame()
			}
			info, ok := tt.Access(loc.Clear)
			if !ok {
				t.Fatalf("%s 找不到清除按钮", component)
			}
			if info.Disabled {
				t.Fatalf("%s clear Disabled=true，want false", component)
			}
			checkBounds(t, tt, component+" clear", info.Bounds, ui.CursorPointer)
		}
	})

	t.Run("number_disabled", func(t *testing.T) {
		n := 5.0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.NumberInput(c, &n, ant.AriaLabel("数字"), ant.NumberRange(0, 10), ant.Disabled(true))
			})
		}, 420, 100)
		settle(tt)
		b := checkAccess(t, tt, "数字", ui.CursorNotAllowed, true)
		for _, p := range []ui.Point{{X: b.X - 1, Y: b.Y + b.H/2}, {X: b.X + b.W + 1, Y: b.Y + b.H/2}} {
			tt.Move(p.X, p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorNotAllowed {
				t.Fatalf("NumberInput disabled 外框点(%.1f,%.1f) cursor = %v，want CursorNotAllowed", p.X, p.Y, got)
			}
		}
		// 禁用时 hover 也不应出现 steps / clear。
		tt.Move(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton {
				t.Fatalf("NumberInput disabled 仍出现按钮 %+v", a)
			}
		}
	})

	t.Run("number_steps", func(t *testing.T) {
		n := 5.0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.NumberInput(c, &n, ant.AriaLabel("数字"), ant.NumberRange(0, 10))
			})
		}, 420, 100)
		settle(tt)
		info, ok := tt.Access("数字")
		if !ok {
			t.Fatal("找不到 NumberInput 输入区")
		}
		tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		steps := func() (ui.Rect, ui.Rect) {
			t.Helper()
			var bs []ui.Rect
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleButton && a.Name == "" {
					bs = append(bs, a.Bounds)
				}
			}
			if len(bs) != 2 {
				t.Fatalf("NumberInput steps 应有 2 个，实际 %d: %+v", len(bs), bs)
			}
			sort.Slice(bs, func(i, j int) bool { return bs[i].Y < bs[j].Y })
			return bs[0], bs[1]
		}
		up, down := steps()
		checkBounds(t, tt, "steps up@5", up, ui.CursorPointer)
		checkBounds(t, tt, "steps down@5", down, ui.CursorPointer)
		n = 0
		tt.Frame()
		up, down = steps()
		checkBounds(t, tt, "steps up@0", up, ui.CursorPointer)
		checkBounds(t, tt, "steps down@0", down, ui.CursorNotAllowed)
		n = 10
		tt.Frame()
		up, down = steps()
		checkBounds(t, tt, "steps up@10", up, ui.CursorNotAllowed)
		checkBounds(t, tt, "steps down@10", down, ui.CursorPointer)
	})
}
