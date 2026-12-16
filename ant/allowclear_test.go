package ant_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestInputFamilyClearAlwaysVisible 输入类（TextInput / TextArea / NumberInput）
// 的 AllowClear 对齐 antd 6.7.2 的 genAllowClearStyle：有值即显示清除按钮，
// 不依赖悬停。指针不在控件上、控件也没有焦点时同样可见——触屏没有悬停态，
// 键盘 Tab 进来输入时鼠标也不在控件上，按悬停门控会让清除按钮无法用到。
func TestInputFamilyClearAlwaysVisible(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	name, bio, num := ui.NewSignal("张三"), ui.NewSignal("多行内容"), ui.NewSignal(42.0)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			ant.TextInput(name, ant.AllowClear())
			ant.TextArea(bio, ant.AllowClear())
			ant.NumberInput(num, ant.AllowClear())
		})
	}
	tt := ui.NewTester(view, 320, 220)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	count := func() int {
		n := 0
		for _, a := range tt.AccessAll() {
			if a.Name == clearText {
				n++
			}
		}
		return n
	}
	if got := count(); got != 3 {
		t.Fatalf("未悬停时输入类应显示 3 个清除按钮（有值即显示），实际 %d", got)
	}
	// 指针移到控件之外再渲染一帧：仍然显示。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if got := count(); got != 3 {
		t.Fatalf("指针移开后输入类清除按钮应仍然显示，实际 %d", got)
	}
	// 点击其中一个：值清空、按钮随之消失，其余不受影响。
	first := 0
	for _, a := range tt.AccessAll() {
		if a.Name == clearText {
			first++
			if first == 1 {
				tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
			}
		}
	}
	tt.Frame()
	tt.Frame()
	if got := name.Get(); got != "" {
		t.Errorf("点击清除后 TextInput 值 = %q，want 空", got)
	}
	if got := count(); got != 2 {
		t.Errorf("清除一个输入框后应剩 2 个清除按钮，实际 %d", got)
	}
}

// TestSelectFamilyClearOnTouch 选择类的 AllowClear 对齐 antd 6.7.2 Select 样式的
// '@media(hover:none)'：设备不能悬停（手机 / 触屏）时有选中项即显示清除按钮。
// MyGo 在触屏上不产生悬停态，只看悬停会让清除按钮在手机上永远无法点到。
func TestSelectFamilyClearOnTouch(t *testing.T) {
	loc := ant.DefaultLocale()
	nodes := []ant.CascaderNode{{Label: "浙江", Value: "zj", Children: []ant.CascaderNode{{Label: "杭州", Value: "hz"}}}}
	tree := []ant.TreeNode{{Label: "杭州", Key: "hz"}}
	// 信号在视图闭包外创建并由调用方持有（MyGo 1.0 保留模式下跨 Frame 持久）。
	selectCity := ui.NewSignal("北京")
	selectTags := ui.NewSignalFunc([]string{"北京"}, slices.Equal)
	selectQuery := ui.NewSignal("北京")
	comboQuery := ui.NewSignal("北京")
	cascaderRegion := ui.NewSignalFunc([]string{"zj", "hz"}, slices.Equal)
	treeDept := ui.NewSignal("hz")
	builds := []struct {
		name  string
		clear string
		build func() ui.Element
	}{
		{"Select", loc.ClearSelect, func() ui.Element {
			return ant.Select(selectCity, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"SelectMulti", loc.ClearSelect, func() ui.Element {
			return ant.SelectMulti(selectTags, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"SelectSearch", loc.Clear, func() ui.Element {
			return ant.SelectSearch(selectQuery, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"Combobox", loc.Clear, func() ui.Element {
			return ant.Combobox(comboQuery, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"Cascader", loc.ClearSelect, func() ui.Element {
			return ant.Cascader(cascaderRegion, nodes, ant.AllowClear())
		}},
		{"TreeSelect", loc.ClearSelect, func() ui.Element {
			return ant.TreeSelect(treeDept, tree, ant.AllowClear())
		}},
	}
	for _, b := range builds {
		t.Run(b.name, func(t *testing.T) {
			view := func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() { b.build() })
			}
			tt := ui.NewTester(view, 320, 120)
			tt.SetLocale("zh-Hans")
			// 触屏设备：hover: none。
			tt.SetPreferences(ui.Preferences{NoHover: true})
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find(b.clear); !ok {
				t.Fatalf("触屏设备上 %s 有选中项时应显示清除按钮「%s」", b.name, b.clear)
			}
		})
	}
}

// TestSelectFamilyClearAlwaysVisibleOnMouse 选择类的 AllowClear 在 v2 统一为
// 「有选中项即显示」：MyGo 1.0 没有每帧轮询的 Hovered()，控件的子元素也不能用
// 样式按悬停切换显隐（见 ant/control.go selectClearVisible）。鼠标设备上既未悬停
// 也未聚焦时同样显示，键盘 Tab 聚焦后仍保持显示——桌面端比 antd 少一层悬停门控。
func TestSelectFamilyClearAlwaysVisibleOnMouse(t *testing.T) {
	clearText := ant.DefaultLocale().ClearSelect
	city := ui.NewSignal("北京")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20)).Children(func() {
			ant.Select(city, []string{"北京", "上海"}, ant.AllowClear())
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find(clearText); !ok {
		t.Fatalf("鼠标设备上未悬停、未聚焦时选择类有选中项即应显示清除按钮")
	}
	// 键盘把焦点移到触发器上（指针仍在窗口外）。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find(clearText); !ok {
		t.Fatalf("触发器持有键盘焦点时应继续显示清除按钮")
	}
}
