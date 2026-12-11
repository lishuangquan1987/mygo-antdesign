package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestInputFamilyClearAlwaysVisible 输入类（TextInput / TextArea / NumberInput）
// 的 AllowClear 对齐 antd 6.7.2 的 genAllowClearStyle：有值即显示清除按钮，
// 不依赖悬停。指针不在控件上、控件也没有焦点时同样可见——触屏没有悬停态，
// 键盘 Tab 进来输入时鼠标也不在控件上，按悬停门控会让清除按钮无法用到。
func TestInputFamilyClearAlwaysVisible(t *testing.T) {
	clearText := ant.DefaultLocale().Clear
	name, bio, num := "张三", "多行内容", 42.0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			ant.TextInput(c, &name, ant.AllowClear())
			ant.TextArea(c, &bio, ant.AllowClear())
			ant.NumberInput(c, &num, ant.AllowClear())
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
	tt.Move(2, 2)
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
				tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
			}
		}
	}
	tt.Frame()
	tt.Frame()
	if name != "" {
		t.Errorf("点击清除后 TextInput 值 = %q，want 空", name)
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
	builds := []struct {
		name  string
		clear string
		build func(c *ui.Context) ui.Element
	}{
		{"Select", loc.ClearSelect, func(c *ui.Context) ui.Element {
			city := "北京"
			return ant.Select(c, &city, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"SelectMulti", loc.ClearSelect, func(c *ui.Context) ui.Element {
			tags := []string{"北京"}
			return ant.SelectMulti(c, &tags, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"SelectSearch", loc.Clear, func(c *ui.Context) ui.Element {
			query := "北京"
			return ant.SelectSearch(c, &query, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"Combobox", loc.Clear, func(c *ui.Context) ui.Element {
			query := "北京"
			return ant.Combobox(c, &query, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"Cascader", loc.ClearSelect, func(c *ui.Context) ui.Element {
			region := []string{"zj", "hz"}
			return ant.Cascader(c, &region, nodes, ant.AllowClear())
		}},
		{"TreeSelect", loc.ClearSelect, func(c *ui.Context) ui.Element {
			dept := "hz"
			return ant.TreeSelect(c, &dept, tree, ant.AllowClear())
		}},
	}
	for _, b := range builds {
		t.Run(b.name, func(t *testing.T) {
			view := func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).Children(func() { b.build(c) })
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

// TestSelectFamilyClearNeedsHoverOrFocus 鼠标设备上选择类的清除按钮只在悬停或
// 持有焦点时显示（antd '&:hover, &:focus-within'）：既未悬停也未聚焦时不显示，
// 键盘把焦点移到触发器上后显示——不需要把鼠标移过去。
func TestSelectFamilyClearNeedsHoverOrFocus(t *testing.T) {
	clearText := ant.DefaultLocale().ClearSelect
	city := "北京"
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(20).Children(func() {
			ant.Select(c, &city, []string{"北京", "上海"}, ant.AllowClear())
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find(clearText); ok {
		t.Fatalf("鼠标设备上未悬停、未聚焦时不应显示清除按钮")
	}
	// 键盘把焦点移到触发器上（指针仍在窗口外）。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find(clearText); !ok {
		t.Fatalf("触发器持有键盘焦点时应显示清除按钮")
	}
}
