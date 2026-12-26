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

// TestUIUXSelectFamilyClearVisibilityOpacityMotion：antd 6.7.2
// select/style/index.js:48-88 的 `.ant-select-clear` 与
// select/style/select-input.js:159-165 的 `.ant-select-suffix` 都声明
// `opacity`（以及 color）200ms ease；antd 的 opacity 由 `:hover, :focus-within`
// 门控并令 suffix opacity 0，且值清空时 clear 节点直接卸载。本库六个 Select
// 家族（Select / SelectMulti / SelectSearch / Combobox·Autocomplete /
// Cascader·TreeSelect 的 triggerBox）沿用 v2「有值即显 clear、否则 arrow」
// 取舍，本轮把同一 200ms ease 用到值驱动的分支显隐（v2 适配扩展，不是 antd
// hover 门控原样复刻）。此前 ui.Show(clear, arrow) 硬切：旧探针 Select 在
// 清空后首帧立即变 arrow min597、FrameRequested=false；重新赋值 clear 立即
// min609、无请求帧。
//
// MyGo ui.Show 移除旧分支时保留退场 ghost 并播 Exit；新分支从 Enter 起播。
// 因此 clear/arrow 均挂 Enter/Exit Opacity(0) 与 Colors+Opacity 过渡，
// settled 静态不变，只有显隐拨动变成 200ms 淡入淡出。
func TestUIUXSelectFamilyClearVisibilityOpacityMotion(t *testing.T) {
	loc := ant.DefaultLocale()
	nodes := []ant.CascaderNode{{Label: "浙江", Value: "zj", Children: []ant.CascaderNode{{Label: "杭州", Value: "hz"}}}}
	tree := []ant.TreeNode{{Label: "杭州", Key: "hz"}}
	type clearCase struct {
		name       string
		clear      string
		emptyFinal int // 清空后该栏位的 settled minSum：arrow 597 / 无 arrow 765
		make       func() (func() ui.Element, func(on bool))
	}
	cases := []clearCase{
		{"Select", loc.ClearSelect, 597, func() (func() ui.Element, func(bool)) {
			v := ui.NewSignal("北京")
			return func() ui.Element { return ant.Select(v, []string{"北京", "上海"}, ant.AllowClear()) },
				func(on bool) {
					if on {
						v.Set("北京")
					} else {
						v.Set("")
					}
				}
		}},
		{"SelectMulti", loc.ClearSelect, 597, func() (func() ui.Element, func(bool)) {
			v := ui.NewSignalFunc([]string{"北京"}, slices.Equal)
			return func() ui.Element { return ant.SelectMulti(v, []string{"北京", "上海"}, ant.AllowClear()) },
				func(on bool) {
					if on {
						v.Set([]string{"北京"})
					} else {
						v.Set(nil)
					}
				}
		}},
		{"SelectSearch", loc.Clear, 597, func() (func() ui.Element, func(bool)) {
			v := ui.NewSignal("北京")
			return func() ui.Element { return ant.SelectSearch(v, []string{"北京", "上海"}, ant.AllowClear()) },
				func(on bool) {
					if on {
						v.Set("北京")
					} else {
						v.Set("")
					}
				}
		}},
		{"Combobox", loc.Clear, 765, func() (func() ui.Element, func(bool)) {
			v := ui.NewSignal("北京")
			return func() ui.Element { return ant.Combobox(v, []string{"北京", "上海"}, ant.AllowClear()) },
				func(on bool) {
					if on {
						v.Set("北京")
					} else {
						v.Set("")
					}
				}
		}},
		{"Autocomplete", loc.Clear, 765, func() (func() ui.Element, func(bool)) {
			v := ui.NewSignal("北京")
			return func() ui.Element { return ant.Autocomplete(v, []string{"北京", "上海"}, ant.AllowClear()) },
				func(on bool) {
					if on {
						v.Set("北京")
					} else {
						v.Set("")
					}
				}
		}},
		{"Cascader", loc.ClearSelect, 597, func() (func() ui.Element, func(bool)) {
			v := ui.NewSignalFunc([]string{"zj", "hz"}, slices.Equal)
			return func() ui.Element { return ant.Cascader(v, nodes, ant.AllowClear()) },
				func(on bool) {
					if on {
						v.Set([]string{"zj", "hz"})
					} else {
						v.Set(nil)
					}
				}
		}},
		{"TreeSelect", loc.ClearSelect, 597, func() (func() ui.Element, func(bool)) {
			v := ui.NewSignal("hz")
			return func() ui.Element { return ant.TreeSelect(v, tree, ant.AllowClear()) },
				func(on bool) {
					if on {
						v.Set("hz")
					} else {
						v.Set("")
					}
				}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			build, set := c.make()
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() { build() })
			}, 360, 150)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatal("初始稳定后不应请求帧")
			}
			rect, ok := tt.Find(c.clear)
			if !ok {
				t.Fatalf("找不到 %s 的清除按钮", c.name)
			}
			minSum := func() int { return uploadMinRGBSum(tt.Image(), rect) }
			clearSettled := minSum()

			// 清空：clear 退场 ghost 淡出，arrow 从 Opacity(0) 淡入。
			set(false)
			tt.Frame()
			if _, ok := tt.Find(c.clear); ok {
				t.Errorf("%s 清空后 clear 逻辑上不应该还在", c.name)
			}
			if !tt.FrameRequested() {
				t.Fatalf("%s 清空后应播 clear/arrow 的 200ms opacity 过渡（旧硬切不请求帧）", c.name)
			}
			exit0 := minSum()
			tt.Advance(96 * time.Millisecond)
			if !tt.FrameRequested() {
				t.Fatalf("%s 清空 96ms 后应在 200ms opacity 过渡中", c.name)
			}
			exitMid := minSum()
			tt.Advance(104 * time.Millisecond)
			if tt.FrameRequested() {
				t.Fatalf("%s 清空 200ms 后 opacity 过渡应结束", c.name)
			}
			exitFinal := minSum()
			if exitFinal != c.emptyFinal {
				t.Errorf("%s 清空终态 minSum=%d，want %d（有 arrow 为 597，无 arrow 空白 765）", c.name, exitFinal, c.emptyFinal)
			}
			if exit0 == exitFinal {
				t.Errorf("%s 清空后首帧 minSum=%d 已等于终态（旧硬切）", c.name, exit0)
			}
			if exitMid == exitFinal {
				t.Errorf("%s 清空 96ms 中间帧 minSum=%d 已等于终态", c.name, exitMid)
			}
			tt.Advance(16 * time.Millisecond)
			if tt.FrameRequested() || minSum() != exitFinal {
				t.Errorf("%s 清空 216ms 后应停帧并保持终态", c.name)
			}

			// 重新赋值：arrow 退场 ghost 淡出，clear 从 Opacity(0) 淡入。
			set(true)
			tt.Frame()
			newRect, ok := tt.Find(c.clear)
			if !ok {
				t.Fatalf("%s 重新赋值后应再次出现 clear", c.name)
			}
			if newRect != rect {
				t.Errorf("%s clear 重新出现 bounds=%+v，应保持 %+v", c.name, newRect, rect)
			}
			if !tt.FrameRequested() {
				t.Fatalf("%s 重新赋值后应播 arrow/clear 的 200ms opacity 过渡（旧硬切不请求帧）", c.name)
			}
			enter0 := minSum()
			tt.Advance(96 * time.Millisecond)
			if !tt.FrameRequested() {
				t.Fatalf("%s 重新赋值 96ms 后应在 200ms opacity 过渡中", c.name)
			}
			enterMid := minSum()
			tt.Advance(104 * time.Millisecond)
			if tt.FrameRequested() {
				t.Fatalf("%s 重新赋值 200ms 后 opacity 过渡应结束", c.name)
			}
			enterFinal := minSum()
			if enterFinal != clearSettled {
				t.Errorf("%s clear 重现终态 minSum=%d，应与初始 settled %d 相同", c.name, enterFinal, clearSettled)
			}
			if enter0 == enterFinal {
				t.Errorf("%s clear 重现首帧 minSum=%d 已等于终态（旧硬切）", c.name, enter0)
			}
			if enterMid == enterFinal {
				t.Errorf("%s clear 重现 96ms 中间帧 minSum=%d 已等于终态", c.name, enterMid)
			}
			if c.emptyFinal == 765 {
				// Combobox / Autocomplete 没有 arrow，清空后的该栏位是纯白，
				// 所以 minSum 增量可无混叠地换算为 clear 的 opacity 进度。
				want := float64(internal.EaseCSS(0.64))
				gotExit := (float64(exitMid) - float64(clearSettled)) / (float64(exitFinal) - float64(clearSettled))
				gotEnter := (float64(exitFinal) - float64(enterMid)) / (float64(exitFinal) - float64(enterFinal))
				if inputMotionAbs(gotExit-want) > 0.04 {
					t.Errorf("%s clear 退场 96ms opacity 进度=%.3f，want EaseCSS(.64)=%.3f", c.name, gotExit, want)
				}
				if inputMotionAbs(gotEnter-want) > 0.04 {
					t.Errorf("%s clear 淡入 96ms opacity 进度=%.3f，want EaseCSS(.64)=%.3f", c.name, gotEnter, want)
				}
				t.Logf("%s opacity 进度: exit=%.3f enter=%.3f want=%.3f", c.name, gotExit, gotEnter, want)
			}
			tt.Advance(16 * time.Millisecond)
			if tt.FrameRequested() || minSum() != clearSettled {
				t.Errorf("%s clear 重现 216ms 后应停帧并保持初始 settled", c.name)
			}
			t.Logf("%s clear minSum: clear=%d exit 0/96/200=%d/%d/%d enter 0/96/200=%d/%d/%d",
				c.name, clearSettled, exit0, exitMid, exitFinal, enter0, enterMid, enterFinal)
		})
	}
}
