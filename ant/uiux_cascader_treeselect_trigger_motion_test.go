package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionCascaderTriggerTransition：Cascader / TreeSelect 共用 v1
// triggerBox。antd 6.7.2 `.ant-select` 根的 `transition: all 300ms`（CSS
// ease）和 Select 一样覆盖它们：hover 走 hoverBorderColor，Focused/open
// 为主色描边 + 2px 10% 光环。本轮补 v2 triggerBox 的 Focused/open、Tab
// 聚焦、Enter/Space 开合，并把 hover/状态取色统一到 controlStatus。
func TestUIUXMotionCascaderTriggerTransition(t *testing.T) {
	t.Run("hover_focus_blur_open", func(t *testing.T) {
		runCascaderTreeTriggerDefaults(t, "cascader", "浙江")
	})
	t.Run("keyboard_toggle", func(t *testing.T) {
		runCascaderTreeTriggerKeyboard(t, "cascader", "浙江")
	})
	t.Run("status_colors_and_disabled", func(t *testing.T) {
		runCascaderTreeTriggerStatuses(t, "cascader")
	})
	t.Run("accessibility_state_and_clear", func(t *testing.T) {
		runCascaderTreeTriggerAccessibility(t, "cascader")
	})
}

// TestUIUXMotionTreeSelectTriggerTransition：TreeSelect 覆盖同一共享
// triggerBox 的像素时序、键盘开合与状态色（浮层换为 Tree，行为不变）。
func TestUIUXMotionTreeSelectTriggerTransition(t *testing.T) {
	t.Run("hover_focus_blur_open", func(t *testing.T) {
		runCascaderTreeTriggerDefaults(t, "treeselect", "北京")
	})
	t.Run("keyboard_toggle", func(t *testing.T) {
		runCascaderTreeTriggerKeyboard(t, "treeselect", "北京")
	})
	t.Run("status_colors_and_disabled", func(t *testing.T) {
		runCascaderTreeTriggerStatuses(t, "treeselect")
	})
	t.Run("accessibility_state_and_clear", func(t *testing.T) {
		runCascaderTreeTriggerAccessibility(t, "treeselect")
	})
}

// newCascaderTreeMotionTester 建一个新视图并返回触发器描边/光环取样函数。
// kind 为 cascader / treeselect；inForm 时把触发器放进带错误文案的 FormItem，
// 验证 controlStatus 纳入 FormItem error。可选 opts 在占位与 AriaLabel 之后。
func newCascaderTreeMotionTester(t *testing.T, kind string, inForm bool, opts ...ant.ControlOption) (*ui.Tester, string, func() color.RGBA, func() color.RGBA) {
	t.Helper()
	aria, placeholder, ariaRole := "地区触发器", "请选择地区", ui.RolePopUpButton
	if kind == "treeselect" {
		aria, placeholder = "部门触发器", "选择部门"
	}
	opts = append([]ant.ControlOption{ant.Placeholder(placeholder), ant.AriaLabel(aria)}, opts...)
	path := []string{}
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		// triggerBox 自己 FocusRing(false)，这里用默认主题确认不会叠出
		// MyGo 自动焦点环，只剩 antd 的 1px 状态描边 + 2px 10% 光环。
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			build := func() {
				if kind == "cascader" {
					ant.Cascader(c, &path, []ant.CascaderNode{
						{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}},
					}, opts...)
				} else {
					ant.TreeSelect(c, &selected, []ant.TreeNode{{Label: "北京", Key: "bj"}}, opts...)
				}
			}
			if inForm {
				ant.FormItem(c, "字段", build, ant.FormItemErrorText("校验失败"))
			} else {
				build()
			}
			ui.Button(c, "后")
		})
	}, 420, 260)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.AccessByRole(ariaRole, aria)
	if !ok {
		// 旧实现没有 Role，只按名兜底点名，让 hover/focus 断言能真正走到；
		// PopUpButton Role 本身由 accessibility_state_and_clear 子测硬断言。
		info, ok = tt.Access(aria)
	}
	if !ok {
		t.Fatalf("%s: 找不到触发器可访问名 %q", kind, aria)
	}
	top := int(info.Bounds.Y)
	cx := int(info.Bounds.X + info.Bounds.W/2)
	if top <= 0 {
		t.Fatalf("%s: 触发器 top=%d 无效", kind, top)
	}
	pxBorder := func() color.RGBA { return tt.Image().RGBAAt(cx, top) }
	pxShadow := func() color.RGBA { return tt.Image().RGBAAt(cx, top-1) }
	return tt, aria, pxBorder, pxShadow
}

func runCascaderTreeTriggerDefaults(t *testing.T, kind, openText string) {
	t.Helper()
	tt, aria, pxBorder, pxShadow := newCascaderTreeMotionTester(t, kind, false)
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("%s 初始描边/阴影 = %v/%v，want #d9d9d9/白", kind, pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("静止触发器不应请求帧")
	}
	info, ok := tt.Access(aria)
	if !ok || info.Focused {
		t.Fatalf("%s 初始 Focused=%v ok=%v，want false", kind, info.Focused, ok)
	}
	cxOutside := int(info.Bounds.X + info.Bounds.W/2)
	topOutside := int(info.Bounds.Y) - 3

	// hover：hoverBorderColor #4096ff，首帧基色 → 80ms 中间色 → 320ms 终点。
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("%s hover 首帧已跳：%v/%v", kind, pxBorder(), pxShadow())
	}
	if !tt.FramePending() {
		t.Fatal("触发器 hover 应启动 300ms 过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 149, 187, 234) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("%s hover 80ms 描边/阴影 = %v/%v，want CSS ease 中间态", kind, pxBorder(), pxShadow())
	}
	if !tt.FramePending() {
		t.Fatal("触发器 hover 80ms 过渡应仍在进行")
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 64, 150, 255) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("%s hover 320ms 描边/阴影 = %v/%v，want #4096ff/白", kind, pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("触发器 hover 过渡结束后仍请求帧")
	}
	tt.Move(2, 2)
	if !uiuxMotionRGB(pxBorder(), 64, 150, 255) {
		t.Fatalf("%s 移出首帧描边已跳：%v", kind, pxBorder())
	}
	if !tt.FramePending() {
		t.Fatal("触发器移出应启动 300ms 过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 132, 180, 238) {
		t.Fatalf("%s 移出 80ms 描边 = %v，want CSS ease 中间色", kind, pxBorder())
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("%s 移出 320ms 描边/阴影 = %v/%v，want 基色/白", kind, pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("触发器移出过渡结束后仍请求帧")
	}

	// Tab 聚焦：activeBorderColor #1677ff + 2px 10% 光环，300ms CSS ease。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access(aria)
	if !info.Focused {
		t.Fatalf("Tab 后 %s 触发器未获得焦点", kind)
	}
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("%s focus 首帧已跳：%v/%v", kind, pxBorder(), pxShadow())
	}
	if !tt.FramePending() {
		t.Fatal("触发器 focus 应启动 300ms 过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 130, 173, 234) || !uiuxMotionNearRGB(pxShadow(), 244, 249, 255, 1) {
		t.Fatalf("%s focus 80ms 描边/阴影 = %v/%v，want CSS ease 中间态", kind, pxBorder(), pxShadow())
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatalf("%s focus 300ms 描边/阴影 = %v/%v，want #1677ff/10%%光环", kind, pxBorder(), pxShadow())
	}
	// antd 的 spread=2 环只到 top-2/top-1；top-2 应是 10% 主色环，top-3
	// 必须是背景白。若 triggerBox 的 FocusRing(false) 被去掉，v0.11.1 的
	// 3px 自动环会画到 top-3（145,202,255 等），这两条断言都会失败。
	if got := tt.Image().RGBAAt(cxOutside, topOutside+1); !uiuxMotionRGB(got, 231, 241, 255) {
		t.Fatalf("%s focus 300ms top-2 = %v，want antd 10%% 主色环", kind, got)
	}
	if got := tt.Image().RGBAAt(cxOutside, topOutside); !uiuxMotionRGB(got, 255, 255, 255) {
		t.Fatalf("%s focus 300ms top-3 = %v，出现额外 MyGo 自动 FocusRing（应只有 antd 描边+2px 光环）", kind, got)
	}
	if tt.FramePending() {
		t.Fatal("触发器 focus 过渡结束后仍请求帧")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access(aria)
	if info.Focused {
		t.Fatalf("Tab 离开 %s 触发器后仍 focused", kind)
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatalf("%s blur 首帧未保持 focus 终态", kind)
	}
	if !tt.FramePending() {
		t.Fatal("触发器 blur 应启动 300ms 收回")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 109, 163, 238) || !uiuxMotionNearRGB(pxShadow(), 242, 248, 255, 1) {
		t.Fatalf("%s blur 80ms 描边/阴影 = %v/%v，want CSS ease 中间态", kind, pxBorder(), pxShadow())
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("%s blur 300ms 描边/阴影 = %v/%v，want 基色/白", kind, pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("触发器 blur 过渡结束后仍请求帧")
	}

	// 点击打开：焦点 + open 均为主色环；Tab 把焦点移进浮层后 open 仍保持。
	if err := tt.Click(aria); err != nil {
		t.Fatalf("%s 点击触发器失败：%v", kind, err)
	}
	tt.Frame()
	info, _ = tt.Access(aria)
	if !info.Focused || !tt.HasText(openText) || !tt.FramePending() {
		t.Fatalf("%s 点击后 focused=%v open=%v pending=%v", kind, info.Focused, tt.HasText(openText), tt.FramePending())
	}
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	info, _ = tt.Access(aria)
	if !info.Expanded || info.HasPopup != ui.PopupListBox {
		t.Fatalf("%s open 320ms Expanded=%v HasPopup=%v，want true/PopupListBox", kind, info.Expanded, info.HasPopup)
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatalf("%s open 320ms 描边/阴影 = %v/%v，want focus 主色/光环", kind, pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("触发器 open 过渡结束后仍请求帧")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access(aria)
	if info.Focused || !tt.HasText(openText) {
		t.Fatalf("%s open 后 Tab：focused=%v open=%v，want false/true", kind, info.Focused, tt.HasText(openText))
	}
	focusedOption := ""
	for _, a := range tt.AccessAll() {
		if a.Focused {
			focusedOption = a.Name
		}
	}
	if focusedOption != openText {
		t.Fatalf("%s open 后 Tab 应把焦点移入浮层选项 %q，实际 focused=%q", kind, openText, focusedOption)
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) || tt.FramePending() {
		t.Fatalf("%s 失焦但 open 时描边/阴影 = %v/%v pending=%v，want 主色/光环且停帧", kind, pxBorder(), pxShadow(), tt.FramePending())
	}

	// Esc 走既有浮层关闭路径并归还焦点；仍聚焦所以主色环保留、浮层收起。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, _ = tt.Access(aria)
	if tt.HasText(openText) || !info.Focused || info.Expanded {
		t.Fatalf("%s Esc 后 open=%v focused=%v expanded=%v，want false/true/false", kind, tt.HasText(openText), info.Focused, info.Expanded)
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) || tt.FramePending() {
		t.Fatalf("%s Esc 归还焦点后描边/阴影 = %v/%v pending=%v", kind, pxBorder(), pxShadow(), tt.FramePending())
	}
}

func runCascaderTreeTriggerKeyboard(t *testing.T, kind, openText string) {
	t.Helper()
	tt, aria, pxBorder, pxShadow := newCascaderTreeMotionTester(t, kind, false)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ := tt.Access(aria)
	if !info.Focused || !tt.FramePending() {
		t.Fatalf("%s Tab 后 focused=%v pending=%v", kind, info.Focused, tt.FramePending())
	}
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) || tt.FramePending() {
		t.Fatalf("%s 键盘聚焦 320ms 后描边/阴影 = %v/%v pending=%v", kind, pxBorder(), pxShadow(), tt.FramePending())
	}

	// Enter / Space：MyGo 对 focusable+clickable 元素合成 Clicked，调用方
	// 已有的 toggle 把它接到 open；不是触发器自己另写一套开关状态。
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
		if !tt.HasText(openText) {
			t.Fatalf("%s 按 %v 后未打开浮层", kind, key)
		}
		info, _ = tt.Access(aria)
		if !info.Focused {
			t.Fatalf("%s 按 %v 打开后焦点离开触发器", kind, key)
		}
		tt.Key(0, key)
		tt.Frame()
		if tt.HasText(openText) {
			t.Fatalf("%s 再按 %v 未收起浮层", kind, key)
		}
	}
}

type cascaderTreeStatusFocusCase struct {
	name       string
	inForm     bool
	opts       []ant.ControlOption
	wantBorder [3]uint8
	wantShadow [3]uint8
}

func runCascaderTreeTriggerStatuses(t *testing.T, kind string) {
	t.Helper()
	aria := "地区触发器"
	if kind == "treeselect" {
		aria = "部门触发器"
	}
	focusCases := []cascaderTreeStatusFocusCase{
		{"invalid", false, []ant.ControlOption{ant.Invalid(true)}, [3]uint8{255, 77, 79}, [3]uint8{255, 237, 237}},
		{"warning", false, []ant.ControlOption{ant.Warning()}, [3]uint8{250, 173, 20}, [3]uint8{254, 247, 231}},
		{"formitem_error", true, nil, [3]uint8{255, 77, 79}, [3]uint8{255, 237, 237}},
		{"warning_overridden_by_formitem_error", true, []ant.ControlOption{ant.Warning()}, [3]uint8{255, 77, 79}, [3]uint8{255, 237, 237}},
	}
	for _, tc := range focusCases {
		t.Run(tc.name, func(t *testing.T) {
			tt, _, pxBorder, pxShadow := newCascaderTreeMotionTester(t, kind, tc.inForm, tc.opts...)
			if !uiuxMotionRGB(pxBorder(), tc.wantBorder[0], tc.wantBorder[1], tc.wantBorder[2]) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
				t.Fatalf("%s %s 静止描边/阴影 = %v/%v，want %v/白", kind, tc.name, pxBorder(), pxShadow(), tc.wantBorder)
			}
			if tt.FramePending() {
				t.Fatal("静止状态不应请求帧")
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			info, _ := tt.Access(aria)
			if !info.Focused {
				t.Fatalf("%s %s Tab 后未获焦点", kind, tc.name)
			}
			if !tt.FramePending() {
				t.Fatal("focus 焦点环应启动 300ms 过渡")
			}
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			if !uiuxMotionRGB(pxBorder(), tc.wantBorder[0], tc.wantBorder[1], tc.wantBorder[2]) || !uiuxMotionRGB(pxShadow(), tc.wantShadow[0], tc.wantShadow[1], tc.wantShadow[2]) {
				t.Fatalf("%s %s focus 300ms 描边/阴影 = %v/%v，want %v/%v", kind, tc.name, pxBorder(), pxShadow(), tc.wantBorder, tc.wantShadow)
			}
			if tt.FramePending() {
				t.Fatal("focus 焦点环过渡结束后仍请求帧")
			}
		})
	}

	t.Run("formitem_error_hover", func(t *testing.T) {
		tt, _, pxBorder, pxShadow := newCascaderTreeMotionTester(t, kind, true)
		info, _ := tt.Access(aria)
		tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxMotionRGB(pxBorder(), 255, 120, 117) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
			t.Fatalf("%s FormItem error hover 300ms 描边/阴影 = %v/%v，want 错误 hover 色/白", kind, pxBorder(), pxShadow())
		}
		if tt.FramePending() {
			t.Fatal("FormItem error hover 过渡结束后仍请求帧")
		}
	})

	t.Run("disabled", func(t *testing.T) {
		tt, _, pxBorder, pxShadow := newCascaderTreeMotionTester(t, kind, false, ant.Disabled(true))
		if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
			t.Fatalf("%s disabled 初始描边/阴影 = %v/%v，want #d9d9d9/白", kind, pxBorder(), pxShadow())
		}
		info, _ := tt.Access(aria)
		tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) || tt.FramePending() {
			t.Fatalf("%s disabled hover 描边/阴影 = %v/%v pending=%v，want 不变", kind, pxBorder(), pxShadow(), tt.FramePending())
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		info, _ = tt.Access(aria)
		if info.Focused {
			t.Fatalf("%s disabled 不应获得焦点", kind)
		}
	})
}

// runCascaderTreeTriggerAccessibility 验证 RolePopUpButton 修复后选中值
// 仍可朗读（Value），展开态/弹层类型随 open 更新；无自定义 AriaLabel 时
// Name 为当前显示值（不把 clear 标签拼进名字）。clear 像 MyGo combobox
// 一样不在 Tab 顺序中（Tab 直接到后置按钮），但鼠标点击仍能清值且 UI
// 状态/Value 回到 placeholder。
func runCascaderTreeTriggerAccessibility(t *testing.T, kind string) {
	t.Helper()
	aria, placeholder, openText := "地区触发器", "请选择地区", "广东"
	value, cleared := "浙江 / 杭州", ""
	if kind == "treeselect" {
		aria, placeholder, openText = "部门触发器", "选择部门", "上海"
		value, cleared = "北京", ""
	}
	path := []string{"浙江", "杭州"}
	selected := "bj"
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}},
		{Label: "广东"},
	}
	tree := []ant.TreeNode{{Label: "北京", Key: "bj"}, {Label: "上海", Key: "sh"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			if kind == "cascader" {
				ant.Cascader(c, &path, nodes, ant.Placeholder(placeholder), ant.AllowClear(), ant.AriaLabel(aria))
			} else {
				ant.TreeSelect(c, &selected, tree, ant.Placeholder(placeholder), ant.AllowClear(), ant.AriaLabel(aria))
			}
			ui.Button(c, "后")
		})
	}, 420, 260)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.Access(aria)
	if !ok || info.Role != ui.RolePopUpButton {
		t.Fatalf("%s 找不到 RolePopUpButton %q", kind, aria)
	}
	if info.Name != aria || info.Value != value || info.HasPopup != ui.PopupListBox || info.Expanded || !info.Focusable || info.Focused {
		t.Fatalf("%s 初始无障碍=%+v，want Name=%q Value=%q HasPopup=ListBox Expanded=false Focusable true", kind, info, aria, value)
	}
	clearText := ant.DefaultLocale().ClearSelect
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access(aria)
	if !info.Focused {
		t.Fatalf("%s Tab 后触发器未聚焦", kind)
	}
	_, hasClear := tt.Find(clearText)
	if !hasClear {
		t.Fatalf("%s 聚焦后应显示 clear", kind)
	}
	foundClearInAccess := false
	for _, a := range tt.AccessAll() {
		if a.Name == clearText {
			foundClearInAccess = true
		}
	}
	if foundClearInAccess {
		t.Fatalf("%s clear 是 leaf RolePopUpButton 的子节点，不应单独在 AccessAll 中", kind)
	}
	// Tab 跳过不可见的 clear 子节点，直接到后置按钮。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	post, postOK := tt.Access("后")
	if !postOK || !post.Focused {
		t.Fatalf("%s Tab 应跳到后置按钮，实际 post=%+v", kind, post)
	}
	// Shift+Tab 回触发器，Enter 打开后 Expanded/Value 更新；Esc 关闭。
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	info, _ = tt.Access(aria)
	if !info.Expanded || info.HasPopup != ui.PopupListBox || info.Value != value || !tt.HasText(openText) {
		t.Fatalf("%s Enter 打开后 accessible=%+v openText=%v，want Expanded/HasValue | 列表选项", kind, info, tt.HasText(openText))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, _ = tt.Access(aria)
	if info.Expanded || !info.Focused || info.Value != value {
		t.Fatalf("%s Esc 后 accessible=%+v，want Expanded=false Focused=true Value=%q", kind, info, value)
	}

	// 指针点击 clear 仍可清值；Value 随后更新为 placeholder。
	rect, hasClear := tt.Find(clearText)
	if !hasClear {
		t.Fatalf("%s Esc 后触发器聚焦应仍显示 clear", kind)
	}
	tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	tt.Frame()
	info, _ = tt.Access(aria)
	if info.Value != placeholder || info.Expanded {
		t.Fatalf("%s 点击 clear 后 Value=%q Expanded=%v，want %q/false", kind, info.Value, info.Expanded, placeholder)
	}
	if kind == "cascader" {
		if len(path) != 0 {
			t.Fatalf("Cascader clear 后 path=%v，want 空", path)
		}
	} else if selected != cleared {
		t.Fatalf("TreeSelect clear 后 selected=%q，want 空", selected)
	}

	// 无 AriaLabel 时 Name 用当前显示值（v2 的动态 Label 同款）；聚焦后
	// clear 显示也不要把「清空选择」拼进 Name。
	path2 := []string{"浙江", "杭州"}
	selected2 := "bj"
	tt2 := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			if kind == "cascader" {
				ant.Cascader(c, &path2, nodes, ant.AllowClear())
			} else {
				ant.TreeSelect(c, &selected2, tree, ant.AllowClear())
			}
			ui.Button(c, "后")
		})
	}, 420, 220)
	tt2.Frame()
	tt2.Move(2, 2)
	tt2.Frame()
	tt2.Advance(time.Second)
	tt2.Frame()
	info, ok = tt2.AccessByRole(ui.RolePopUpButton, value)
	if !ok || info.Name != value || info.Value != value {
		t.Fatalf("%s 无 AriaLabel 时 Name/Value=%q/%q，want %q", kind, info.Name, info.Value, value)
	}
	tt2.Key(0, ui.KeyTab)
	tt2.Frame()
	info, ok = tt2.AccessByRole(ui.RolePopUpButton, value)
	if !ok || info.Name != value || !info.Focused {
		t.Fatalf("%s 无 AriaLabel 聚焦后 Name=%q focused=%v，want Name=%q", kind, info.Name, info.Focused, value)
	}
}
