package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// DatePickerView 内嵌年月日滚轮：构建、值信号联动、nil 契约。
func TestDatePickerView(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local))
	view := func() {
		DatePickerView(day)
	}
	tt := ui.NewTester(view, 390, 240)
	tt.Frame()
	// 年份列滚轮应显示信号对应年份（滚轮文案由 datePickerWheels 生成）。
	if err := tt.Click("2026"); err != nil {
		t.Errorf("年份 2026 应可定位: %v", err)
	}
}

func TestDatePickerViewNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		DatePickerView(nil)
	}
	ui.NewTester(view, 390, 240).Frame()
}

// DatePickerView 值信号变更应联动滚轮（ui.Watch 路径）。
func TestDatePickerViewValueFollow(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local))
	view := func() {
		DatePickerView(day)
	}
	tt := ui.NewTester(view, 390, 240)
	tt.Frame()
	day.Set(time.Date(2025, 8, 20, 0, 0, 0, 0, time.Local))
	tt.Frame()
	if err := tt.Click("2025"); err != nil {
		t.Errorf("切值后 2025 应可定位: %v", err)
	}
}

// Button 的 loading / loadingText / block 组合构建与点击拦截（补 button.go
// 的选项矩阵盲区：complete_test 已覆盖颜色，这里覆盖状态组合）。
func TestButtonStateMatrix(t *testing.T) {
	clicked := false
	view := func() {
		Button("加载阻断", ButtonLoading(true), ButtonLoadingText("提交中"),
			ButtonOnClick(func() { clicked = true }))
		Button("圆角块级", ButtonShape(antmobileShapeRounded()), ButtonBlock())
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if err := tt.Click("提交中"); err != nil {
		_ = tt.Click("加载阻断")
	}
	if clicked {
		t.Error("loading 中点击不应触发回调")
	}
	if err := tt.Click("圆角块级"); err != nil {
		t.Errorf("圆角块级按钮应可定位: %v", err)
	}
}

// antmobileShapeRounded 占位：ShapeKind 常量已在 control.go 定义，这里直接用。
func antmobileShapeRounded() ShapeKind { return ShapeRounded }

// Mask 的 opacity 覆盖：MaskOpacity(0.2) 时遮罩亮度应高于默认 0.55（视觉
// 断言走基线，这里验证构建与回调路由）。
func TestMaskOpacityRoute(t *testing.T) {
	clicked := false
	view := func() {
		ui.Overlay(func() {
			Mask(MaskOpacity(0.2), MaskOnClick(func() { clicked = true }))
		})
	}
	tt := ui.NewTester(view, 200, 200)
	tt.Frame()
	tt.Press(ui.Point{X: 50, Y: 50}, 0)
	tt.ReleaseButton(ui.Point{X: 50, Y: 50}, 0)
	tt.Frame()
	if !clicked {
		t.Error("遮罩点击应触发回调")
	}
}

// NavBar 的 SafeAreaTop 与左右内容闭包。
func TestNavBarContent(t *testing.T) {
	view := func() {
		NavBar("标题", NavBarSafeAreaTop(true),
			NavBarLeft(func() { ui.Text("左") }),
			NavBarRight(func() { ui.Text("右") }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("左"); err != nil {
		t.Errorf("左区内容应可定位: %v", err)
	}
	if err := tt.Click("右"); err != nil {
		t.Errorf("右区内容应可定位: %v", err)
	}
}

// Toast 命令式路径（真窗口 ToastViewport）：显示后 ToastClear 立即关闭。
// Toast / ToastClear 走 ui.Current()，需在视图构建期或事件回调内调用。
func TestToastShowAndClear(t *testing.T) {
	view := func() {
		Toast("保存成功", ToastIcon(ToastSuccess), ToastDuration(500*time.Millisecond))
		ToastClear()
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	// ToastClear 立即关闭：文案不应出现在帧里。
	if err := tt.Click("保存成功"); err == nil {
		t.Error("ToastClear 后文案不应残留")
	}
}

// Toast 位置选项：top / bottom 的 Type 编码经 toastTypeDecode 解析。
func TestToastTypeRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		pos  ToastPosition
		kind ToastKind
	}{
		{ToastPositionTop, ToastSuccess},
		{ToastPositionBottom, ToastLoading},
		{ToastPositionCenter, ToastNone},
	} {
		pos, kind := toastTypeDecode(toastTypeEncode(tc.pos, tc.kind))
		if pos != tc.pos || kind != tc.kind {
			t.Errorf("round trip (%s,%s) = (%s,%s)", tc.pos, tc.kind, pos, kind)
		}
		// 无分隔符的旧格式兼容。
		pos2, kind2 := toastTypeDecode(string(tc.kind))
		if kind2 != tc.kind || pos2 != ToastPositionCenter {
			t.Errorf("旧格式 (%s) = (%s,%s), want (center,%s)", tc.kind, pos2, kind2, tc.kind)
		}
	}
}

// DotLoading / SpinLoading 是同一实现的两名（清单登记两名）：构建冒烟。
func TestLoadingAlias(t *testing.T) {
	view := func() {
		DotLoading(LoadingColor(tokenPrimary()), LoadingSizeDIP(24))
		SpinLoading(LoadingColor(tokenDanger()), LoadingSizeDIP(24))
	}
	ui.NewTester(view, 100, 80).Frame()
}

// CascaderView 与 Cascader 共用 cascadeState：CascaderView 构建 + 滚轮手势
// 冒烟。可见元素为滚轮行（首层信号 0 = 浙江 → 子列 杭州/宁波）；顶层列含
// 浙江/江苏，切到江苏后子列联动为南京（未选层被 ui.Watch 重置）。
func TestCascaderViewStandalone(t *testing.T) {
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "江苏", Children: []CascaderOptionData{{Label: "南京"}}},
	}
	view := func() {
		CascaderView(top, data)
	}
	tt := ui.NewTester(view, 390, 240)
	tt.Frame()
	// 子列默认渲染浙江的杭州/宁波。
	if err := tt.Click("杭州"); err != nil {
		t.Errorf("初始子列应含杭州: %v", err)
	}
	// 信号驱动联动：顶层切到江苏（索引 1），ui.Watch 把未选子层重置，
	// cascadeNodes 联动出南京；滚轮行文本随信号重建。
	top.Set(1)
	tt.Frame()
	if err := tt.Click("南京"); err != nil {
		t.Errorf("顶层切江苏后子列应联动出南京: %v", err)
	}
}

// ConfigProvider 机制映射：Apply + Sub 的亮暗并排预览（inventory 登记）。
func TestConfigProviderSub(t *testing.T) {
	view := func() {
		Sub(Light()).Children(func() { Button("亮色") })
		Sub(Dark()).Children(func() { Button("暗色") })
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if err := tt.Click("亮色"); err != nil {
		t.Errorf("Sub(Light) 子树按钮应可定位: %v", err)
	}
	if err := tt.Click("暗色"); err != nil {
		t.Errorf("Sub(Dark) 子树按钮应可定位: %v", err)
	}
}
