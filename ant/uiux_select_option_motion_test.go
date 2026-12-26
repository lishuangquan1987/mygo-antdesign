package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// selectOptionAccess 找下拉 option 的整行 Access（宽 >100：排除文字子节点、
// 选择触发器/标签）。Select 的 option 与触发器可能同名；触发器的宽度
// (192) 比 option (182) 更宽，故在候选里取最小宽度的一行。
func selectOptionAccess(tt *ui.Tester, name string) (ui.AccessInfo, bool) {
	var best ui.AccessInfo
	found := false
	for _, a := range tt.AccessAll() {
		if a.Name == name && a.Bounds.W > 100 && a.Bounds.H >= 28 {
			if !found || a.Bounds.W < best.Bounds.W {
				best, found = a, true
			}
		}
	}
	return best, found
}

// assertSelectOptionHoverFades 对一个当前未激活的下拉 option 做 hover：白底
// → 300ms EaseCSS → optionActiveBg/controlItemBgHover #f5f5f5；过程中有中间
// 色并停帧。采样点取 option 右侧 x+W-12、行中心（纯背景）。
func assertSelectOptionHoverFades(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	o, ok := selectOptionAccess(tt, name)
	if !ok {
		t.Fatalf("找不到下拉 option %q", name)
	}
	x := int(o.Bounds.X+o.Bounds.W) - 12
	y := int(o.Bounds.Y + o.Bounds.H/2)
	pix := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	before := pix()
	if before != 0xffffff {
		t.Fatalf("%s hover 前底色=%06x，want 白", name, before)
	}
	if tt.FrameRequested() {
		t.Fatalf("%s 所在面板静止时不应请求帧", name)
	}
	tt.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatalf("%s 选项 hover 应启动 300ms 背景过渡并请求帧", name)
	}
	first := pix()
	if first == 0xffffff || first == 0xf5f5f5 {
		t.Errorf("%s hover 首帧应在白→controlItemBgHover 之间：got=%06x", name, first)
	}
	var samples []uint32
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		samples = append(samples, pix())
	}
	if tt.FrameRequested() {
		t.Fatalf("%s 选项 hover 过渡超过预期帧仍未停稳", name)
	}
	if got := samples[len(samples)-1]; got != 0xf5f5f5 {
		t.Errorf("%s hover 终态=%06x，want optionActiveBg/controlItemBgHover #f5f5f5", name, got)
	}
	if !containsOtherThan(append([]uint32{first}, samples...), 0xffffff, 0xf5f5f5) {
		t.Errorf("%s option hover 应经过中间色：first=%06x samples=%06x", name, first, samples)
	}
}

// TestUIUXSelectOptionColorTransitions：antd select/style/dropdown.js:87 给
// option 声明 background-color 300ms ease；option 平时无底，active/hover
// optionActiveBg（#f5f5f5），selected optionSelectedBg（#e6f4ff）。本库 Select
// 家族四控件此前选项的背景都在 Focused/Checked/Dynamic 间硬切。
func TestUIUXSelectOptionColorTransitions(t *testing.T) {
	t.Run("select hover", func(t *testing.T) {
		city := ui.NewSignal("上海")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
				ant.Select(city, []string{"北京", "上海", "广州"})
			})
		}, 360, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("上海"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		assertSelectOptionHoverFades(t, tt, "北京")
	})

	t.Run("select selected change", func(t *testing.T) {
		city := ui.NewSignal("上海")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
				ant.Select(city, []string{"北京", "上海", "广州"})
			})
		}, 360, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("上海"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		// 打开时 active 仍在旧选中 上海；先 hover 北京把 active 移走，改选后
		// 旧选中才是淡出到白（否则它沿 active 变色为 optionActiveBg）。
		assertSelectOptionHoverFades(t, tt, "北京")
		oldOpt, _ := selectOptionAccess(tt, "上海")
		newOpt, _ := selectOptionAccess(tt, "广州")
		x := int(oldOpt.Bounds.X+oldOpt.Bounds.W) - 12
		oy := int(oldOpt.Bounds.Y + oldOpt.Bounds.H/2)
		ny := int(newOpt.Bounds.Y + newOpt.Bounds.H/2)
		oldPx := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(oy)) }
		newPx := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(ny)) }
		if oldPx() != 0xe6f4ff || newPx() != 0xffffff {
			t.Fatalf("改选前旧/新 option=%06x/%06x，want e6f4ff/ffffff", oldPx(), newPx())
		}
		city.Set("广州")
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("Select 改 selected 应启动 300ms 选项背景过渡并请求帧")
		}
		o0, n0 := oldPx(), newPx()
		if o0 == 0xe6f4ff || o0 == 0xffffff || n0 == 0xffffff || n0 == 0xe6f4ff {
			t.Errorf("改选首帧旧/新 option 应在切换中：old=%06x new=%06x", o0, n0)
		}
		var olds, news []uint32
		for i := 0; i < 24 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			olds = append(olds, oldPx())
			news = append(news, newPx())
		}
		if tt.FrameRequested() {
			t.Fatal("Select 改 selected 选项背景过渡超过预期帧仍未停稳")
		}
		if got := olds[len(olds)-1]; got != 0xffffff {
			t.Errorf("旧选中 option 应淡出到白：got=%06x", got)
		}
		if got := news[len(news)-1]; got != 0xe6f4ff {
			t.Errorf("新选中 option 应淡入 SelectionBg：got=%06x", got)
		}
		if !containsOtherThan(olds, 0xe6f4ff, 0xffffff) || !containsOtherThan(news, 0xffffff, 0xe6f4ff) {
			t.Errorf("Select 选中切换应经中间色：olds=%06x news=%06x", olds, news)
		}
	})

	t.Run("selectmulti hover and selected change", func(t *testing.T) {
		tags := ui.NewSignalFunc([]string{"后端"}, slices.Equal)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
				ant.SelectMulti(tags, []string{"前端", "后端", "设计"})
			})
		}, 360, 330)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("多选下拉"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		assertSelectOptionHoverFades(t, tt, "前端")
		oldOpt, _ := selectOptionAccess(tt, "后端")
		newOpt, _ := selectOptionAccess(tt, "设计")
		x := int(oldOpt.Bounds.X+oldOpt.Bounds.W) - 12
		oldPx := func() uint32 {
			return uiuxPx(tt.Image(), float32(x), oldOpt.Bounds.Y+oldOpt.Bounds.H/2)
		}
		newPx := func() uint32 {
			return uiuxPx(tt.Image(), float32(x), newOpt.Bounds.Y+newOpt.Bounds.H/2)
		}
		if oldPx() != 0xe6f4ff || newPx() != 0xffffff {
			t.Fatalf("多选改选前旧/新=%06x/%06x", oldPx(), newPx())
		}
		tags.Set([]string{"设计"})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("SelectMulti 改 selected 应启动 300ms 选项背景过渡并请求帧")
		}
		var olds, news []uint32
		for i := 0; i < 24 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			olds = append(olds, oldPx())
			news = append(news, newPx())
		}
		if tt.FrameRequested() {
			t.Fatal("SelectMulti 改 selected 选项背景过渡超过预期帧仍未停稳")
		}
		if olds[len(olds)-1] != 0xffffff || news[len(news)-1] != 0xe6f4ff {
			t.Errorf("多选旧/新 option 终态=%06x/%06x，want ffffff/e6f4ff", olds[len(olds)-1], news[len(news)-1])
		}
		if !containsOtherThan(olds, 0xe6f4ff, 0xffffff) || !containsOtherThan(news, 0xffffff, 0xe6f4ff) {
			t.Errorf("SelectMulti 选中切换应经中间色：olds=%06x news=%06x", olds, news)
		}
	})

	t.Run("selectsearch hover", func(t *testing.T) {
		city := ui.NewSignal("")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
				ant.SelectSearch(city, []string{"北京", "上海", "广州"})
			})
		}, 360, 330)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click(ant.CurrentLocale().SelectSearchLabel); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		assertSelectOptionHoverFades(t, tt, "上海")
	})

	t.Run("autocomplete hover", func(t *testing.T) {
		q := ui.NewSignal("")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(40)).Children(func() {
				ant.Autocomplete(q, []string{"北京", "北海", "上海"})
			})
		}, 360, 330)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.ClickAt(ui.Point{X: 120, Y: 56})
		tt.Frame()
		tt.Type("北")
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		assertSelectOptionHoverFades(t, tt, "北海")
	})

	t.Run("combobox hover", func(t *testing.T) {
		q := ui.NewSignal("")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(40)).Children(func() {
				ant.Combobox(q, []string{"重启服务", "重启网关"})
			})
		}, 360, 330)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.ClickAt(ui.Point{X: 120, Y: 56})
		tt.Frame()
		tt.Type("重")
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		assertSelectOptionHoverFades(t, tt, "重启网关")
	})
}
