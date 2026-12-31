package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionSelectMultiTriggerTransition：antd 6.7.2 `.ant-select` 根
// `transition: all 300ms`（CSS ease）也覆盖多选 Select。v1 SelectMulti 原先
// 只有 hover 描边、无 focus/open 光环；本轮补 v2 的
// `Focused() || open` 主色描边 + 2px 10% 光环，hover 用 hoverBorderColor，
// 并挂 300ms Colors+Shadows Transition。测试关 MyGo 自动 FocusRing 以隔离
// antd 阴影：hover、focus、blur、点开（即使 Tab 把焦点移走，open 仍保持
// 主色/光环）分别走 80ms 中间→300ms 终点且停帧。
func TestUIUXMotionSelectMultiTriggerTransition(t *testing.T) {
	tags := []string{"后端"}
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light(ant.WithoutFocusRing()))
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			ant.SelectMulti(c, &tags, []string{"前端", "后端", "设计"}, ant.AriaLabel("多选触发器"))
			ui.Button(c, "后")
		})
	}, 360, 220)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.Access("多选触发器")
	if !ok {
		t.Fatal("找不到 SelectMulti 触发器")
	}
	top := int(info.Bounds.Y)
	cx := int(info.Bounds.X + info.Bounds.W/2)
	pxBorder := func() color.RGBA { return tt.Image().RGBAAt(cx, top) }
	pxShadow := func() color.RGBA { return tt.Image().RGBAAt(cx, top-1) }
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("初始 SelectMulti 描边/阴影 = %v/%v，want #d9d9d9/白", pxBorder(), pxShadow())
	}
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("SelectMulti hover 首帧已跳：%v/%v", pxBorder(), pxShadow())
	}
	if !tt.FramePending() {
		t.Fatal("SelectMulti hover 应启动 300ms 过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 149, 187, 234) {
		t.Fatalf("SelectMulti hover 80ms 描边 = %v，want CSS ease 中间色", pxBorder())
	}
	if !tt.FramePending() {
		t.Fatal("SelectMulti hover 80ms 应仍在过渡")
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 64, 150, 255) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("SelectMulti hover 320ms 描边/阴影 = %v/%v，want #4096ff/白", pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("SelectMulti hover 过渡结束后仍请求帧")
	}
	tt.Move(2, 2)
	if !uiuxMotionRGB(pxBorder(), 64, 150, 255) {
		t.Fatal("SelectMulti 移出首帧描边已跳回")
	}
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 132, 180, 238) {
		t.Fatalf("SelectMulti 移出 80ms 描边 = %v，want CSS ease 中间色", pxBorder())
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("SelectMulti 移出 320ms 描边/阴影 = %v/%v，want 基色/白", pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("SelectMulti 移出过渡结束后仍请求帧")
	}

	// Tab 聚焦：activeBorderColor #1677ff + 2px 10% 光环，300ms CSS ease。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access("多选触发器")
	if !info.Focused {
		t.Fatal("Tab 后 SelectMulti 触发器未获得焦点")
	}
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("SelectMulti focus 首帧已跳：%v/%v", pxBorder(), pxShadow())
	}
	if !tt.FramePending() {
		t.Fatal("SelectMulti focus 应启动 300ms 过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 130, 173, 234) || !uiuxMotionNearRGB(pxShadow(), 244, 249, 255, 1) {
		t.Fatalf("SelectMulti focus 80ms 描边/阴影 = %v/%v，want CSS ease 中间态", pxBorder(), pxShadow())
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatalf("SelectMulti focus 300ms 描边/阴影 = %v/%v，want #1677ff/10%%光环", pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("SelectMulti focus 过渡结束后仍请求帧")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access("多选触发器")
	if info.Focused {
		t.Fatal("Tab 离开 SelectMulti 后仍 focused")
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatal("SelectMulti blur 首帧未保持 focus 终态")
	}
	if !tt.FramePending() {
		t.Fatal("SelectMulti blur 应启动 300ms 收回")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 109, 163, 238) || !uiuxMotionNearRGB(pxShadow(), 242, 248, 255, 1) {
		t.Fatalf("SelectMulti blur 80ms 描边/阴影 = %v/%v，want CSS ease 中间态", pxBorder(), pxShadow())
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("SelectMulti blur 300ms 描边/阴影 = %v/%v，want 基色/白", pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("SelectMulti blur 过渡结束后仍请求帧")
	}

	// 点击打开：焦点环应为主色；Tab 移走焦点后 open 仍为 true，主色/光环仍保持。
	tt.Move(2, 2)
	tt.Frame()
	if err := tt.Click("多选触发器"); err != nil {
		t.Fatalf("打开 SelectMulti 失败：%v", err)
	}
	tt.Frame()
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("前端") {
		t.Fatal("SelectMulti 点击后未打开选项面板")
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatalf("SelectMulti open 320ms 描边/阴影 = %v/%v，want focus 主色/光环", pxBorder(), pxShadow())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access("多选触发器")
	if info.Focused {
		t.Fatal("Tab 后 SelectMulti 触发器仍 focused")
	}
	if !tt.HasText("前端") {
		t.Fatal("Tab 后 SelectMulti 面板不应消失")
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatalf("SelectMulti 失焦但 open 时描边/阴影 = %v/%v，want 仍为主色/光环", pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("SelectMulti open 状态应保持稳定停帧")
	}

	t.Run("status_colors_and_disabled", func(t *testing.T) {
		testSelectFamilyStatusSubtests(t, false, "多选触发器")
	})
}

// TestUIUXMotionSelectSearchTriggerTransition：SelectSearch 复用 Select 外框
// 的 hover/focus 状态色与焦点阴影（300ms Colors+Shadows Transition）。其
// 可访问 node 是内部输入框，外框 top 需从内框 bounds 上方扫描基线色定位。
// 测试关 MyGo 自动 FocusRing：hover/focus/blur 与核心 Select 一样是 300ms
// CSS ease，且中途不丢帧、到位停帧。
func TestUIUXMotionSelectSearchTriggerTransition(t *testing.T) {
	city := "北京"
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light(ant.WithoutFocusRing()))
		ui.Column(c).Padding(24).Children(func() {
			ant.SelectSearch(c, &city, []string{"北京", "上海"}, ant.AriaLabel("搜索触发器"))
			ui.Button(c, "后")
		})
	}, 360, 220)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.Access("搜索触发器")
	if !ok {
		t.Fatal("找不到 SelectSearch 内部输入框")
	}
	cx := int(info.Bounds.X + info.Bounds.W/2)
	top := -1
	for y := 0; y < int(info.Bounds.Y); y++ {
		if got := tt.Image().RGBAAt(cx, y); got.R == 217 && got.G == 217 && got.B == 217 {
			top = y
		}
	}
	if top < 0 {
		t.Fatal("找不到 SelectSearch 外框描边")
	}
	pxBorder := func() color.RGBA { return tt.Image().RGBAAt(cx, top) }
	pxShadow := func() color.RGBA { return tt.Image().RGBAAt(cx, top-1) }
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("初始 SelectSearch 描边/阴影 = %v/%v，want #d9d9d9/白", pxBorder(), pxShadow())
	}
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) {
		t.Fatal("SelectSearch hover 首帧描边已跳")
	}
	if !tt.FramePending() {
		t.Fatal("SelectSearch hover 应启动 300ms 过渡")
	}
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 149, 187, 234) {
		t.Fatalf("SelectSearch hover 80ms 描边 = %v，want CSS ease 中间色", pxBorder())
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 64, 150, 255) {
		t.Fatalf("SelectSearch hover 320ms 描边 = %v，want #4096ff", pxBorder())
	}
	if tt.FramePending() {
		t.Fatal("SelectSearch hover 过渡结束后仍请求帧")
	}
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 132, 180, 238) {
		t.Fatalf("SelectSearch 移出 80ms 描边 = %v，want CSS ease 中间色", pxBorder())
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) {
		t.Fatalf("SelectSearch 移出 320ms 描边 = %v，want #d9d9d9", pxBorder())
	}
	if tt.FramePending() {
		t.Fatal("SelectSearch 移出过渡结束后仍请求帧")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access("搜索触发器")
	if !info.Focused {
		t.Fatal("Tab 后 SelectSearch 输入框未获得焦点")
	}
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("SelectSearch focus 首帧已跳：%v/%v", pxBorder(), pxShadow())
	}
	if !tt.FramePending() {
		t.Fatal("SelectSearch focus 应启动 300ms 过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 130, 173, 234) || !uiuxMotionNearRGB(pxShadow(), 244, 249, 255, 1) {
		t.Fatalf("SelectSearch focus 80ms 描边/阴影 = %v/%v，want CSS ease 中间态", pxBorder(), pxShadow())
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatalf("SelectSearch focus 300ms 描边/阴影 = %v/%v，want #1677ff/10%%光环", pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("SelectSearch focus 过渡结束后仍请求帧")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.Access("搜索触发器")
	if info.Focused {
		t.Fatal("Tab 离开 SelectSearch 后仍 focused")
	}
	if !uiuxMotionRGB(pxBorder(), 22, 119, 255) || !uiuxMotionNearRGB(pxShadow(), 231, 241, 255, 2) {
		t.Fatal("SelectSearch blur 首帧未保持 focus 终态")
	}
	if !tt.FramePending() {
		t.Fatal("SelectSearch blur 应启动 300ms 收回")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 109, 163, 238) || !uiuxMotionNearRGB(pxShadow(), 242, 248, 255, 1) {
		t.Fatalf("SelectSearch blur 80ms 描边/阴影 = %v/%v，want CSS ease 中间态", pxBorder(), pxShadow())
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("SelectSearch blur 300ms 描边/阴影 = %v/%v，want 基色/白", pxBorder(), pxShadow())
	}
	if tt.FramePending() {
		t.Fatal("SelectSearch blur 过渡结束后仍请求帧")
	}

	t.Run("status_colors_and_disabled", func(t *testing.T) {
		testSelectFamilyStatusSubtests(t, true, "搜索触发器")
	})
}

// selectFamilyStatusTester 为状态子测建一个带 FormItem 校验（可选）的新视图，
// 并返回外框描边/焦点阴影取样函数。SelectSearch 的可访问节点是内部输入框，
// 因此从它的上方逐行向上找外框描边；FormItem error 的描边不是 #d9d9d9，
// 不能只扫描固定基色。禁用 Search 的填充底 #f5f5f5 也要跳过。
func selectFamilyStatusTester(t *testing.T, aria string, search, inForm bool, opts ...ant.ControlOption) (*ui.Tester, func() color.RGBA, func() color.RGBA) {
	t.Helper()
	tags := []string{"后端"}
	city := "北京"
	opts = append(append([]ant.ControlOption{}, opts...), ant.AriaLabel(aria))
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light(ant.WithoutFocusRing()))
		ui.Column(c).Padding(24).Gap(8).Children(func() {
			build := func() {
				if search {
					ant.SelectSearch(c, &city, []string{"北京", "上海"}, opts...)
				} else {
					ant.SelectMulti(c, &tags, []string{"前端", "后端", "设计"}, opts...)
				}
			}
			if inForm {
				ant.FormItem(c, "状态", build, ant.FormItemErrorText("校验失败"))
			} else {
				build()
			}
			ui.Button(c, "后")
		})
	}, 360, 260)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.Access(aria)
	if !ok {
		t.Fatalf("找不到 %s", aria)
	}
	cx := int(info.Bounds.X + info.Bounds.W/2)
	top := int(info.Bounds.Y)
	if search {
		top = -1
		for y := int(info.Bounds.Y) - 1; y >= 0; y-- {
			got := tt.Image().RGBAAt(cx, y)
			white := got.R == 255 && got.G == 255 && got.B == 255
			disabledFill := got.R == 245 && got.G == 245 && got.B == 245
			if !white && !disabledFill {
				top = y
				break
			}
		}
		if top < 0 {
			t.Fatalf("找不到 %s 外框描边", aria)
		}
	}
	pxBorder := func() color.RGBA { return tt.Image().RGBAAt(cx, top) }
	pxShadow := func() color.RGBA { return tt.Image().RGBAAt(cx, top-1) }
	return tt, pxBorder, pxShadow
}

// testSelectFamilyStatusSubtests 覆盖本轮新增的 controlStatus 语义：Invalid、
// Warning、FormItem error（含 Warning 被 FormItem error 升级为 Error）的
// focus 主色/焦点环；FormItem error 的 hover 色；disabled 不响应 hover/Tab；
// SelectSearch 右箭头区域 hover 也走外框 hover 色。前四个焦点用例还校验
// 静止时已有状态描边、focus 过渡需 300ms 后停帧。
func testSelectFamilyStatusSubtests(t *testing.T, search bool, aria string) {
	t.Helper()
	focusCases := []struct {
		name       string
		inForm     bool
		opts       []ant.ControlOption
		wantBorder [3]uint8
		wantShadow [3]uint8
	}{
		{"invalid", false, []ant.ControlOption{ant.Invalid(true)}, [3]uint8{255, 77, 79}, [3]uint8{255, 237, 237}},
		{"warning", false, []ant.ControlOption{ant.Warning()}, [3]uint8{250, 173, 20}, [3]uint8{254, 247, 231}},
		{"formitem_error", true, nil, [3]uint8{255, 77, 79}, [3]uint8{255, 237, 237}},
		{"warning_overridden_by_formitem_error", true, []ant.ControlOption{ant.Warning()}, [3]uint8{255, 77, 79}, [3]uint8{255, 237, 237}},
	}
	for _, tc := range focusCases {
		t.Run(tc.name, func(t *testing.T) {
			tt, pxBorder, pxShadow := selectFamilyStatusTester(t, aria, search, tc.inForm, tc.opts...)
			if !uiuxMotionRGB(pxBorder(), tc.wantBorder[0], tc.wantBorder[1], tc.wantBorder[2]) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
				t.Fatalf("%s 静止描边/阴影 = %v/%v，want %v/白", aria, pxBorder(), pxShadow(), tc.wantBorder)
			}
			if tt.FramePending() {
				t.Fatal("静止状态不应请求帧")
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			info, _ := tt.Access(aria)
			if !info.Focused {
				t.Fatalf("Tab 后 %s 未获得焦点", aria)
			}
			if !tt.FramePending() {
				t.Fatal("focus 焦点环应启动 300ms 过渡")
			}
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			if !uiuxMotionRGB(pxBorder(), tc.wantBorder[0], tc.wantBorder[1], tc.wantBorder[2]) || !uiuxMotionRGB(pxShadow(), tc.wantShadow[0], tc.wantShadow[1], tc.wantShadow[2]) {
				t.Fatalf("%s focus 300ms 描边/阴影 = %v/%v，want %v/%v", aria, pxBorder(), pxShadow(), tc.wantBorder, tc.wantShadow)
			}
			if tt.FramePending() {
				t.Fatal("focus 焦点环过渡结束后仍请求帧")
			}
		})
	}

	t.Run("formitem_error_hover", func(t *testing.T) {
		tt, pxBorder, pxShadow := selectFamilyStatusTester(t, aria, search, true)
		info, _ := tt.Access(aria)
		tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxMotionRGB(pxBorder(), 255, 120, 117) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
			t.Fatalf("%s FormItem error hover 300ms 描边/阴影 = %v/%v，want 错误 hover 色/白", aria, pxBorder(), pxShadow())
		}
		if tt.FramePending() {
			t.Fatal("FormItem error hover 过渡结束后仍请求帧")
		}
	})

	t.Run("disabled", func(t *testing.T) {
		tt, pxBorder, pxShadow := selectFamilyStatusTester(t, aria, search, false, ant.Disabled(true))
		// SelectMulti 的 ButtonBase 禁用描边是 #ececec；SelectSearch 外框沿用
		// controlBorder 的 #d9d9d9，禁用仅换填充底和文字色。
		wantBorder := uint8(236)
		if search {
			wantBorder = 217
		}
		if !uiuxMotionRGB(pxBorder(), wantBorder, wantBorder, wantBorder) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
			t.Fatalf("%s disabled 初始描边/阴影 = %v/%v，want %d/白", aria, pxBorder(), pxShadow(), wantBorder)
		}
		info, _ := tt.Access(aria)
		tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		if !uiuxMotionRGB(pxBorder(), wantBorder, wantBorder, wantBorder) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) || tt.FramePending() {
			t.Fatalf("%s disabled hover 描边/阴影 = %v/%v pending=%v，want 不变", aria, pxBorder(), pxShadow(), tt.FramePending())
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		info, _ = tt.Access(aria)
		if info.Focused {
			t.Fatalf("%s disabled 不应获得焦点", aria)
		}
	})

	if !search {
		return
	}
	t.Run("arrow_hover", func(t *testing.T) {
		tt, pxBorder, _ := selectFamilyStatusTester(t, aria, true, false)
		info, _ := tt.Access(aria)
		// 外框右端内约 12px 是下拉箭头区（可访问节点只到内部输入框右缘）。
		tt.Move(info.Bounds.X+info.Bounds.W+12, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("SelectSearch 箭头区 hover 应启动 300ms 过渡")
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxMotionRGB(pxBorder(), 64, 150, 255) || tt.FramePending() {
			t.Fatalf("SelectSearch 箭头区 hover 300ms 描边 = %v pending=%v，want #4096ff", pxBorder(), tt.FramePending())
		}
	})
}
