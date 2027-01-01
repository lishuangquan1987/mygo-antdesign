package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionSelectSuffixStaticColor：antd 6.7.2 的 `.ant-select-suffix`
// 启用时恒为 colorTextQuaternary（无 hover/focus 变色）；disabled 时 suffix
// 自身显式仍是 quaternary，根 `--ant-select-color` 只是同值 token（本库
// TextDisabled == TextQuaternary）。v1 的 Select / SelectSearch 曾在 hover
// 把箭头改成 TextTertiary，Cascader / TreeSelect 的共享 triggerBox 默认用
// TextMuted（0.65）；本轮统一为 TextQuaternary。SelectMulti 启用态本已是
// 该色，但禁用态旧实现仍被 MyGo 自动 50% 淡化，故另加 disabled 子测。
// 标准亮色采样外框右端箭头区的最深像素：启用白底 0.25 黑 = 199；disabled
// 灰底 (#f5f5f5) 的箭头最深 = 191。初始、hover、focus 都必须保持不变。
func TestUIUXMotionSelectSuffixStaticColor(t *testing.T) {
	kinds := []string{"select", "search", "multi", "cascader", "treeselect"}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			tt, aria := newSelectSuffixTester(kind, false)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			info, ok := tt.Access(aria)
			if !ok {
				t.Fatalf("%s: 找不到可访问触发器 %q", kind, aria)
			}
			want := func(stage string, got color.RGBA, r, g, b uint8) {
				t.Helper()
				if !uiuxMotionRGB(got, r, g, b) {
					t.Fatalf("%s %s 箭头最深像素 = %v，want %d,%d,%d", kind, stage, got, r, g, b)
				}
			}
			want("initial", suffixArrowDarkest(tt, kind, info.Bounds), 199, 199, 199)
			tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			if !tt.FramePending() {
				t.Fatalf("%s hover 未启动状态过渡（测不到 hover 箭头稳定性）", kind)
			}
			tt.Frame()
			tt.Advance(320 * time.Millisecond)
			tt.Frame()
			want("hover", suffixArrowDarkest(tt, kind, info.Bounds), 199, 199, 199)
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			info, _ = tt.Access(aria)
			if !info.Focused {
				t.Fatalf("%s Tab 后未获得焦点（focus 箭头稳定性未验证）", kind)
			}
			tt.Advance(320 * time.Millisecond)
			tt.Frame()
			want("focus", suffixArrowDarkest(tt, kind, info.Bounds), 199, 199, 199)
			if tt.FramePending() {
				t.Fatalf("%s focus 过渡结束后仍请求帧", kind)
			}
		})
	}

	for _, kind := range kinds {
		t.Run("disabled_"+kind, func(t *testing.T) {
			tt, aria := newSelectSuffixTester(kind, true)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			info, ok := tt.Access(aria)
			if !ok {
				t.Fatalf("%s disabled: 找不到可访问触发器 %q", kind, aria)
			}
			if got := suffixArrowDarkest(tt, kind, info.Bounds); !uiuxMotionRGB(got, 191, 191, 191) {
				t.Fatalf("%s disabled 箭头最深像素 = %v，want TextDisabled 191", kind, got)
			}
			// 禁用底色应是 FillDisabled (#f5f5f5)，不能是白底 + MyGo
			// Disabled 自动 50% 淡化（旧 SelectMulti 的 227 箭头）。
			bg := tt.Image().RGBAAt(int(info.Bounds.X+info.Bounds.W-40), int(info.Bounds.Y)+4)
			if !uiuxMotionRGB(bg, 245, 245, 245) {
				t.Fatalf("%s disabled 箭头区底 = %v，want #f5f5f5", kind, bg)
			}
		})
	}
}

// newSelectSuffixTester 为 suffix 颜色测试建 360×140 的标准亮色视图。
// SelectSearch 的 Access 节点是内部输入框（右缘在箭头区左侧），其余控件
// 的 Access 节点就是外框/触发行；suffixArrowDarkest 按 kind 换算采样区。
func newSelectSuffixTester(kind string, disabled bool) (*ui.Tester, string) {
	aria := "触发器"
	city := "北京"
	tags := []string{"北京"}
	path := []string{}
	selected := ""
	base := []ant.ControlOption{ant.AriaLabel(aria)}
	if disabled {
		base = append(base, ant.Disabled(true))
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			switch kind {
			case "select":
				ant.Select(c, &city, []string{"北京", "上海"}, base...)
			case "search":
				ant.SelectSearch(c, &city, []string{"北京", "上海"}, base...)
			case "multi":
				ant.SelectMulti(c, &tags, []string{"北京", "上海"}, base...)
			case "cascader":
				opts := append([]ant.ControlOption{ant.Placeholder("请选择地区")}, base...)
				ant.Cascader(c, &path, []ant.CascaderNode{
					{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}},
				}, opts...)
			case "treeselect":
				opts := append([]ant.ControlOption{ant.Placeholder("选择部门")}, base...)
				ant.TreeSelect(c, &selected, []ant.TreeNode{{Label: "北京", Key: "bj"}}, opts...)
			}
			ui.Button(c, "后")
		})
	}, 360, 140)
	return tt, aria
}

// suffixArrowDarkest 采样外框右端箭头区最深像素，避开 1px 边框；按 kind
// 区分 SelectSearch 的内部输入框 bounds 与其他控件的外框 bounds。
func suffixArrowDarkest(tt *ui.Tester, kind string, bounds ui.Rect) color.RGBA {
	x0, x1 := int(bounds.X+bounds.W-22), int(bounds.X+bounds.W-4)
	if kind == "search" {
		x0, x1 = int(bounds.X+bounds.W), int(bounds.X+bounds.W+20)
	}
	y0, y1 := int(bounds.Y+4), int(bounds.Y+bounds.H-4)
	best := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			got := tt.Image().RGBAAt(x, y)
			if int(got.R)+int(got.G)+int(got.B) < int(best.R)+int(best.G)+int(best.B) {
				best = got
			}
		}
	}
	return best
}
