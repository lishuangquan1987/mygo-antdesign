package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

type selectClearFixture struct {
	aria     string
	city     string
	tags     []string
	path     []string
	dept     string
	disabled bool
	changed  int
}

func newSelectClearFixture() *selectClearFixture {
	return &selectClearFixture{
		aria: "触发器", city: "北京", tags: []string{"北京", "上海"},
		path: []string{"zj", "hz"}, dept: "hz",
	}
}

func newSelectClearTester(kind string, f *selectClearFixture) *ui.Tester {
	nodes := []ant.CascaderNode{{
		Label: "浙江", Value: "zj",
		Children: []ant.CascaderNode{{Label: "杭州", Value: "hz"}},
	}}
	tree := []ant.TreeNode{{
		Label: "浙江", Key: "zj",
		Children: []ant.TreeNode{{Label: "杭州", Key: "hz"}},
	}}
	return ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			opts := []ant.ControlOption{
				ant.AriaLabel(f.aria), ant.AllowClear(), ant.OnChange(func() { f.changed++ }),
			}
			if f.disabled {
				opts = append(opts, ant.Disabled(true))
			}
			switch kind {
			case "select":
				ant.Select(c, &f.city, []string{"北京", "上海"}, opts...)
			case "multi":
				ant.SelectMulti(c, &f.tags, []string{"北京", "上海"}, opts...)
			case "search":
				ant.SelectSearch(c, &f.city, []string{"北京", "上海"}, opts...)
			case "combobox":
				ant.Combobox(c, &f.city, []string{"北京", "上海"}, opts...)
			case "autocomplete":
				ant.Autocomplete(c, &f.city, []string{"北京", "上海"}, opts...)
			case "cascader":
				ant.Cascader(c, &f.path, nodes, opts...)
			case "treeselect":
				ant.TreeSelect(c, &f.dept, tree, opts...)
			}
			ui.Button(c, "后")
		})
	}, 360, 140)
}

func selectClearLabel(kind string) string {
	if kind == "select" || kind == "multi" || kind == "cascader" || kind == "treeselect" {
		return ant.DefaultLocale().ClearSelect
	}
	return ant.DefaultLocale().Clear
}

func (f *selectClearFixture) hasValue(kind string) bool {
	switch kind {
	case "multi":
		return len(f.tags) > 0
	case "cascader":
		return len(f.path) > 0
	case "treeselect":
		return f.dept != ""
	default:
		return f.city != ""
	}
}

func selectClearDarkest(tt *ui.Tester, r ui.Rect) color.RGBA {
	best := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			got := tt.Image().RGBAAt(x, y)
			if int(got.R)+int(got.G)+int(got.B) < int(best.R)+int(best.G)+int(best.B) {
				best = got
			}
		}
	}
	return best
}

// TestUIUXMotionSelectFamilyClearIcon：antd 6.7.2 useAllowClear 的默认
// clear 图标是 CloseCircleFilled（12px）；select/style/index.js 的
// `.ant-select-clear` 给它的颜色是 colorTextQuaternary，hover 或
// :focus-visible 为 colorIcon（alias.colorIcon = colorTextTertiary），且
// 没有 background；clear 可见时 `suffix:not(:last-child)` opacity 0。
// v1 Select / SelectMulti / SelectSearch / Combobox / Autocomplete /
// Cascader / TreeSelect 共用这一视觉：Select 的 clear 显示时 return 隐藏
// suffix；hover/focus-visible 用同一 iconColor，无背景；disabled 时不显示
// 且不能清值。标准亮色逐像素：16×16 按钮内 12px 实心圆叉最深像素为
// 191（colorTextQuaternary 满覆盖）、hover/focus-visible 为 140
// （colorIcon/TextTertiary 满覆盖），内角保持白底（不得有 SurfaceHover
// 背景）。
// 另断点击 clear 清值、OnChange 恰一次、clear 消失；Select 在 clear 右侧
// 除 1px 边框 + 抗锯齿外没有暗像素（旧实现仍把 Down 箭头画在旁边）。
func TestUIUXMotionSelectFamilyClearIcon(t *testing.T) {
	kinds := []string{"select", "multi", "search", "combobox", "autocomplete", "cascader", "treeselect"}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			f := newSelectClearFixture()
			tt := newSelectClearTester(kind, f)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()

			clearLabel := selectClearLabel(kind)
			if _, ok := tt.Find(clearLabel); ok {
				t.Fatalf("%s 指针移开且未聚焦时不应显示 clear", kind)
			}
			info, ok := tt.Access(f.aria)
			if !ok {
				t.Fatalf("%s 找不到触发器 %q", kind, f.aria)
			}
			// 悬停触发器触发 clear 显示，但指针还不在 clear 上。
			tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			r, ok := tt.Find(clearLabel)
			if !ok {
				t.Fatalf("%s 悬停触发器后应显示 clear %q", kind, clearLabel)
			}
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 191, 191, 191) {
				t.Fatalf("%s clear 静态最深像素 = %v，want 191（CloseCircleFilled / colorTextQuaternary）", kind, got)
			}
			if got := tt.Image().RGBAAt(int(r.X)+2, int(r.Y)+2); !uiuxMotionRGB(got, 255, 255, 255) {
				t.Fatalf("%s clear 静态内角 = %v，want 容器白底（无背景）", kind, got)
			}
			if kind == "select" {
				b := info.Bounds
				darkRight := 0
				for y := int(b.Y + 4); y < int(b.Y+b.H-4); y++ {
					for x := int(r.X + r.W); x < int(b.X+b.W)-2; x++ {
						got := tt.Image().RGBAAt(x, y)
						if int(got.R)+int(got.G)+int(got.B) < 3*250 {
							darkRight++
						}
					}
				}
				if darkRight != 0 {
					t.Fatalf("Select clear 可见时右侧仍有 %d 个箭头深像素（应同槽互斥）", darkRight)
				}
			}
			// 指针移入 clear：悬停色应为 colorIcon（TextTertiary），仍无背景。
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			r, ok = tt.Find(clearLabel)
			if !ok {
				t.Fatalf("%s 悬停 clear 后按钮不应消失", kind)
			}
			if got := selectClearDarkest(tt, r); !uiuxMotionRGB(got, 140, 140, 140) {
				t.Fatalf("%s clear hover 最深像素 = %v，want 140（colorIcon/TextTertiary 实心圆叉）", kind, got)
			}
			if got := tt.Image().RGBAAt(int(r.X)+2, int(r.Y)+2); !uiuxMotionRGB(got, 255, 255, 255) {
				t.Fatalf("%s clear hover 内角 = %v，want 白底（旧 triggerBox 的 SurfaceHover 已去掉）", kind, got)
			}
			// 点击 clear：值清空、OnChange 恰一次、clear 消失；确认换样式
			// 没有丢掉清值回调。
			if f.changed != 0 {
				t.Fatalf("%s 初始/悬停阶段不应触发 OnChange，实际 %d 次", kind, f.changed)
			}
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			tt.Frame()
			if f.hasValue(kind) {
				t.Fatalf("%s 点击 clear 后值未清空（city=%q tags=%v path=%v dept=%q）", kind, f.city, f.tags, f.path, f.dept)
			}
			if f.changed != 1 {
				t.Fatalf("%s 点击 clear 后 OnChange = %d 次，want 1", kind, f.changed)
			}
			if _, ok := tt.Find(clearLabel); ok {
				t.Fatalf("%s 点击 clear 清值后按钮应消失", kind)
			}
		})
	}

	for _, kind := range kinds {
		t.Run("disabled_"+kind, func(t *testing.T) {
			for _, mode := range []struct {
				name    string
				noHover bool
			}{{"hover", false}, {"no_hover", true}} {
				t.Run(mode.name, func(t *testing.T) {
					f := newSelectClearFixture()
					f.disabled = true
					tt := newSelectClearTester(kind, f)
					if mode.noHover {
						tt.SetPreferences(ui.Preferences{NoHover: true})
					}
					tt.Frame()
					tt.Move(2, 2)
					tt.Frame()
					tt.Advance(time.Second)
					tt.Frame()
					info, ok := tt.Access(f.aria)
					if !ok {
						t.Fatalf("%s disabled 找不到触发器 %q", kind, f.aria)
					}
					tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
					tt.Frame()
					tt.Advance(400 * time.Millisecond)
					tt.Frame()
					if _, ok := tt.Find(selectClearLabel(kind)); ok {
						t.Fatalf("%s Disabled + AllowClear 且 mode=%s 显示 clear（antd/v2 disabled 隐藏）", kind, mode.name)
					}
					if !f.hasValue(kind) || f.changed != 0 {
						t.Fatalf("%s disabled 初始值/OnChange 被改：值在=%v changed=%d", kind, f.hasValue(kind), f.changed)
					}
				})
			}
		})
	}

	// 选中项/输入区的 clear 可经键盘 Tab 到；focus-visible 时图标应同样用
	// colorIcon（TextTertiary）。triggerBox 的 clear 已 TabStop(false)，
	// 不在 Tab 顺序，因此只测其余 5 个控件。
	for _, kind := range []string{"select", "multi", "search", "combobox", "autocomplete"} {
		t.Run("focus_"+kind, func(t *testing.T) {
			f := newSelectClearFixture()
			tt := newSelectClearTester(kind, f)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			clearLabel := selectClearLabel(kind)
			found := false
			for i := 0; i < 10; i++ {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				if _, ok := tt.Find(clearLabel); !ok { // 触发器还没焦点时 clear 尚未出现
					continue
				}
				// clear 的 color 200ms CSS ease 过渡：焦点刚落到 clear 的
				// 当前帧仍是常态 191，等 200ms 后再看 focus-visible 的140。
				tt.Advance(200 * time.Millisecond)
				tt.Frame()
				r, ok := tt.Find(clearLabel)
				if !ok {
					continue
				}
				// SelectBase 的 trigger 是可聚焦容器，clear 不在 AccessAll
				// 中（Access 找不到），Tester.Focused(label) 也会把 trigger
				// 容器焦点算 true；因此以“指针停在 (2,2) 时 clear 像素变成
				// focus-visible 的 140”确认焦点真正到了 clear。SelectMulti
				// 还有两个标签删除按钮先占 Tab，故逐次 Tab 最多 10 次。
				if uiuxMotionRGB(selectClearDarkest(tt, r), 140, 140, 140) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s 连续 Tab 后 clear %q 未获得键盘焦点", kind, clearLabel)
			}
			r, ok := tt.Find(clearLabel)
			if !ok {
				t.Fatalf("%s focus-visible 时找不到 clear %q", kind, clearLabel)
			}
			best := selectClearDarkest(tt, r)
			if !uiuxMotionRGB(best, 140, 140, 140) {
				t.Fatalf("%s clear focus-visible 最深像素 = %v，want 140（colorIcon）", kind, best)
			}
			if got := tt.Image().RGBAAt(int(r.X)+2, int(r.Y)+2); !uiuxMotionRGB(got, 255, 255, 255) {
				t.Fatalf("%s clear focus-visible 内角 = %v，want 白底（无背景）", kind, got)
			}
			if f.changed != 0 {
				t.Fatalf("%s 仅 Tab 聚焦 clear 不应触发 OnChange，实际 %d 次", kind, f.changed)
			}
		})
	}
}
