package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

type uiuxSelectTriggerCase struct {
	name  string
	build func() ui.Element
}

func uiuxSelectTriggerCases() []uiuxSelectTriggerCase {
	nodes := []ant.CascaderNode{{Label: "浙江", Value: "zj", Children: []ant.CascaderNode{{Label: "杭州", Value: "hz"}}}}
	tree := []ant.TreeNode{{Label: "杭州", Key: "hz"}}
	return []uiuxSelectTriggerCase{
		{"Select", func() ui.Element { return ant.Select(ui.NewSignal("北京"), []string{"北京", "上海"}) }},
		{"SelectMulti", func() ui.Element {
			return ant.SelectMulti(ui.NewSignalFunc([]string{"北京"}, slices.Equal), []string{"北京", "上海"})
		}},
		{"SelectSearch", func() ui.Element { return ant.SelectSearch(ui.NewSignal("北京"), []string{"北京", "上海"}) }},
		{"Combobox", func() ui.Element { return ant.Combobox(ui.NewSignal("北京"), []string{"北京", "上海"}) }},
		{"Autocomplete", func() ui.Element { return ant.Autocomplete(ui.NewSignal("北京"), []string{"北京", "上海"}) }},
		{"Cascader", func() ui.Element {
			return ant.Cascader(ui.NewSignalFunc([]string{"zj", "hz"}, slices.Equal), nodes)
		}},
		{"TreeSelect", func() ui.Element { return ant.TreeSelect(ui.NewSignal("hz"), tree) }},
	}
}

func uiuxSelectTriggerTester(build func() ui.Element) *ui.Tester {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() { build() })
	}, 420, 140)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

func uiuxSelectTriggerBounds(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RolePopUpButton && a.Bounds.W > 100 {
			return a
		}
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleComboBox && a.Bounds.W > 100 {
			return a
		}
	}
	t.Fatal("找不到 Select 家族触发器")
	return ui.AccessInfo{}
}

func uiuxSelectPixel(tt *ui.Tester, x, y int) [3]uint8 {
	p := tt.Image().RGBAAt(x, y)
	return [3]uint8{p.R, p.G, p.B}
}

// TestUIUXSelectTriggerHoverColorCSSEase：antd 6.7.2 的 `.ant-select` 基类
// 声明 `transition: all 300ms`（select/style/select-input.js:104，CSS 默认
// ease），hoverBorderColor=colorPrimaryHover。Select / SelectMulti / SelectSearch /
// Combobox / Autocomplete 与 Cascader/TreeSelect（triggerBox）七个触发器共用。
// 修复前：Select/SelectSearch/Combobox/Autocomplete 为 200ms；SelectMulti 与
// triggerBox hover 边框立即跳到终态（req=false）。
func TestUIUXSelectTriggerHoverColorCSSEase(t *testing.T) {
	for _, b := range uiuxSelectTriggerCases() {
		t.Run(b.name, func(t *testing.T) {
			tt := uiuxSelectTriggerTester(b.build)
			defer tt.Close()
			info := uiuxSelectTriggerBounds(t, tt)
			cx := int(info.Bounds.X + info.Bounds.W/2)
			cy := int(info.Bounds.Y + info.Bounds.H/2)
			// 外框左边框中点（Column padding24/Width360，y=24..56 的中点）。
			border := func() [3]uint8 { return uiuxSelectPixel(tt, 24, 40) }
			base := border()
			if base[0] < 200 || base[0] > 230 || base[1] != base[0] || base[2] != base[0] {
				t.Fatalf("%s 初始边框=%v，want colorBorder 约 217,217,217", b.name, base)
			}
			if tt.FrameRequested() {
				t.Fatal("静止 Select 家族触发器不应请求帧")
			}
			tt.MoveTo(ui.Point{X: float32(cx), Y: float32(cy)})
			if !tt.FrameRequested() {
				t.Fatal("hover 应启动 300ms Colors 过渡")
			}
			early := border()
			if early[0] >= base[0] || early[0] < 180 {
				t.Errorf("%s hover 首帧=%v，应仅略离开初始灰而非硬切", b.name, early)
			}
			tt.Advance(96 * time.Millisecond)
			mid := border()
			if !tt.FrameRequested() {
				t.Fatal("hover 96ms 时应仍在 300ms 过渡中")
			}
			tt.Advance(104 * time.Millisecond)
			late := border()
			if !tt.FrameRequested() {
				t.Fatal("hover 约 200ms 时仍应未到 300ms 终点")
			}
			tt.Advance(104 * time.Millisecond)
			final := border()
			if tt.FrameRequested() {
				t.Fatal("hover 300ms 后应停帧")
			}
			want := float64(internal.EaseCSS(128.0 / 300.0))
			got := (float64(base[0]) - float64(mid[0])) / (float64(base[0]) - float64(final[0]))
			t.Logf("%s trigger hover border: base=%v early=%v mid=%v late=%v final=%v progress(t128)=%.3f want EaseCSS(.4267)=%.3f",
				b.name, base, early, mid, late, final, got, want)
			if mid[0] <= final[0] || mid[0] >= base[0] {
				t.Errorf("%s hover 96ms 边框=%v 不在中间态（应介于 base=%v 与 final=%v）", b.name, mid, base, final)
			}
			if inputMotionAbs(got-want) > 0.04 {
				t.Errorf("%s hover 96ms 进度=%.3f，want CSS ease %.3f", b.name, got, want)
			}
			if late[0] >= mid[0] || late[0] <= final[0] {
				t.Errorf("%s hover 200ms 边框=%v 应比 mid=%v 更接近 final=%v 且仍未到终点", b.name, late, mid, final)
			}
			if final[0] < 60 || final[0] > 68 || final[1] < 146 || final[1] > 154 || final[2] < 248 {
				t.Errorf("%s hover 终点=%v，want colorPrimaryHover 约 64,150,255", b.name, final)
			}
			// 移出后原路 300ms 淡回 colorBorder。
			tt.MoveTo(ui.Point{X: 2, Y: 130})
			tt.Advance(320 * time.Millisecond)
			if back := border(); back[0] < base[0]-4 || back[0] > base[0]+4 {
				t.Errorf("%s 移出后边框=%v，应回到基线约 %v", b.name, back, base)
			}
			if tt.FrameRequested() {
				t.Error("移出 320ms 后应停帧")
			}
		})
	}
}

// TestUIUXSelectTriggerFocusRingCSSEase：antd Select token
// activeBorderColor=colorPrimary（select/style/token.js:60），带 2px 10% 光环；
// `.ant-select` 的 all 300ms 使聚焦边框与光环一起渐变。修复前 Select core /
// triggerBox 把 focus 也设成 primaryHover、Select core/输入框家族 200ms；
// SelectMulti 聚焦后边框仍为灰色且无目标焦点态。
func TestUIUXSelectTriggerFocusRingCSSEase(t *testing.T) {
	for _, b := range uiuxSelectTriggerCases() {
		t.Run(b.name, func(t *testing.T) {
			tt := uiuxSelectTriggerTester(b.build)
			defer tt.Close()
			info := uiuxSelectTriggerBounds(t, tt)
			cx := int(info.Bounds.X + info.Bounds.W/2)
			border := func() [3]uint8 { return uiuxSelectPixel(tt, 24, 40) }
			// 外框顶边（y=24）上方 1px 是 2px 光环带；光标在中心。
			ring := func() [3]uint8 { return uiuxSelectPixel(tt, cx, 23) }
			base := border()
			if base[0] < 200 || base[0] > 230 || base[1] != base[0] || base[2] != base[0] {
				t.Fatalf("%s 初始边框=%v，want colorBorder 约 217,217,217", b.name, base)
			}
			if r := ring(); r[0] != 255 || r[1] != 255 || r[2] != 255 {
				t.Fatalf("%s 初始焦环像素=%v，want 白底", b.name, r)
			}
			tt.Key(0, ui.KeyTab)
			if !tt.FrameRequested() {
				t.Fatal("Tab 聚焦应启动 300ms 边框/光环过渡")
			}
			early := border()
			if early[0] >= base[0] {
				t.Errorf("%s 聚焦首帧边框=%v，应仅略离开初始灰而非硬切", b.name, early)
			}
			tt.Advance(96 * time.Millisecond)
			mid, midRing := border(), ring()
			if !tt.FrameRequested() {
				t.Fatal("聚焦 96ms 时应仍在 300ms 过渡中")
			}
			tt.Advance(104 * time.Millisecond)
			late, lateRing := border(), ring()
			if !tt.FrameRequested() {
				t.Fatal("聚焦约 200ms 时仍应未到 300ms 终点")
			}
			tt.Advance(104 * time.Millisecond)
			final, finalRing := border(), ring()
			if tt.FrameRequested() {
				t.Fatal("聚焦 300ms 后应停帧")
			}
			want := float64(internal.EaseCSS(128.0 / 300.0))
			got := (float64(base[0]) - float64(mid[0])) / (float64(base[0]) - float64(final[0]))
			t.Logf("%s trigger focus border: base=%v early=%v mid=%v late=%v final=%v progress(t128)=%.3f want EaseCSS(.4267)=%.3f ring mid=%v late=%v final=%v",
				b.name, base, early, mid, late, final, got, want, midRing, lateRing, finalRing)
			if mid[0] <= final[0] || mid[0] >= base[0] {
				t.Errorf("%s 聚焦 96ms 边框=%v 不在中间态", b.name, mid)
			}
			if inputMotionAbs(got-want) > 0.04 {
				t.Errorf("%s 聚焦 96ms 进度=%.3f，want CSS ease %.3f", b.name, got, want)
			}
			if late[0] >= mid[0] || late[0] <= final[0] {
				t.Errorf("%s 聚焦 200ms 边框=%v 应比 mid=%v 更接近 final=%v 且仍未到终点", b.name, late, mid, final)
			}
			// activeBorderColor = colorPrimary（亮主题 22,119,255），不是 primaryHover。
			if final[0] < 18 || final[0] > 28 || final[1] < 114 || final[1] > 124 || final[2] < 248 {
				t.Errorf("%s focus 终点边框=%v，want colorPrimary 约 22,119,255", b.name, final)
			}
			if midRing[0] == 255 || midRing[0] <= finalRing[0] {
				t.Errorf("%s 聚焦 96ms 光环=%v 应为中间态（白 255 与终态约 231 之间）", b.name, midRing)
			}
			if finalRing[0] < 220 || finalRing[0] > 245 {
				t.Errorf("%s 聚焦终态光环=%v，应约 231,241,255", b.name, finalRing)
			}
			if lateRing[0] >= midRing[0] {
				t.Errorf("%s 聚焦 200ms 光环=%v 应比 mid=%v 更接近终态", b.name, lateRing, midRing)
			}
		})
	}
}
