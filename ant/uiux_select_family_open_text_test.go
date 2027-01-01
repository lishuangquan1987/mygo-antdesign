package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionSelectOpenText：antd 6.7.2 select-input.js 的 single
// 选择器打开时，已选文案 opacity .25（v2 select.go / triggerBox 同规则）。
// v1 的 Select 与共享 triggerBox 此前无此分支，打开仍有值的文字保持
// 31 深色。现在打开时必须变 199（t.Text 0.25），Esc 关闭恢复 31；
// 实现上占位/禁用分支仍优先；本测试只覆盖有值场景，placeholder/disabled
// 未单独断言。
func TestUIUXMotionSelectOpenText(t *testing.T) {
	for _, kind := range []string{"select", "cascader", "treeselect"} {
		t.Run(kind, func(t *testing.T) {
			aria := "触发器"
			city := "北京"
			path := []string{"zj", "hz"}
			dept := "hz"
			nodes := []ant.CascaderNode{{
				Label: "浙江", Value: "zj",
				Children: []ant.CascaderNode{{Label: "杭州", Value: "hz"}},
			}}
			tree := []ant.TreeNode{{
				Label: "浙江", Key: "zj",
				Children: []ant.TreeNode{{Label: "杭州", Key: "hz"}},
			}}
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(24).Children(func() {
					switch kind {
					case "select":
						ant.Select(c, &city, []string{"北京", "上海"}, ant.AriaLabel(aria))
					case "cascader":
						ant.Cascader(c, &path, nodes, ant.AriaLabel(aria))
					default:
						ant.TreeSelect(c, &dept, tree, ant.AriaLabel(aria))
					}
					ui.Button(c, "后")
				})
			}, 420, 260)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			info, ok := tt.Access(aria)
			if !ok {
				t.Fatalf("%s: 找不到触发器 %q", kind, aria)
			}
			darkestText := func() color.RGBA {
				best := color.RGBA{R: 255, G: 255, B: 255, A: 255}
				// 左半区只含已选文字（无 clear/箭头），避让边框。
				for y := int(info.Bounds.Y + 4); y < int(info.Bounds.Y+info.Bounds.H-4); y++ {
					for x := int(info.Bounds.X + 8); x < int(info.Bounds.X+info.Bounds.W/2); x++ {
						got := tt.Image().RGBAAt(x, y)
						if int(got.R)+int(got.G)+int(got.B) < int(best.R)+int(best.G)+int(best.B) {
							best = got
						}
					}
				}
				return best
			}
			if info.Expanded || !uiuxMotionRGB(darkestText(), 31, 31, 31) {
				t.Fatalf("%s 初始 Expanded=%v 文字最深=%v，want false/31", kind, info.Expanded, darkestText())
			}
			tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			tt.Frame()
			info, _ = tt.Access(aria)
			if !info.Expanded {
				t.Fatalf("%s 点击后 Expanded=%v，want true", kind, info.Expanded)
			}
			if got := darkestText(); !uiuxMotionRGB(got, 199, 199, 199) {
				t.Fatalf("%s 打开时已选文字最深=%v，want 199（opacity .25）", kind, got)
			}
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s 打开 300ms 后仍请求帧", kind)
			}
			if got := darkestText(); !uiuxMotionRGB(got, 199, 199, 199) {
				t.Fatalf("%s 打开 300ms 后文字最深=%v，want 保持 199", kind, got)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			info, _ = tt.Access(aria)
			if info.Expanded {
				t.Fatalf("%s Esc 后仍 Expanded", kind)
			}
			if got := darkestText(); !uiuxMotionRGB(got, 31, 31, 31) {
				t.Fatalf("%s Esc 关闭后文字最深=%v，want 恢复 31", kind, got)
			}
			tt.Advance(320 * time.Millisecond)
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s 关闭 320ms 后仍请求帧", kind)
			}
		})
	}
}
