package widgets_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
	widgets "github.com/lishuangquan1987/mygo-antdesign/internal/widgets"
)

// TestKeyboardSelect 选择类控件的键盘导航：↓ 移动候选、Enter 确认、
// Esc 关闭候选面板。
func TestKeyboardSelect(t *testing.T) {
	sel := ""
	changed := 0
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Select(c, &sel, []string{"北京", "上海", "广州"}, widgets.OnChange(func() { changed++ }))
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()

	rect, ok := tt.Find("请选择")
	if !ok {
		t.Fatal("未找到 Select 触发器")
	}
	tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	tt.Frame()
	if !tt.HasText("北京") {
		t.Fatal("候选面板未打开")
	}

	// ↓ 高亮首个候选，Enter 确认。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sel != "北京" {
		t.Errorf("键盘选择 = %q, want 北京", sel)
	}
	if changed != 1 {
		t.Errorf("OnChange 触发 %d 次, want 1", changed)
	}

	// Esc 关闭面板。
	tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("上海") {
		t.Error("Esc 后候选面板未关闭")
	}
}

// TestKeyboardCombobox 键入过滤 + Enter 选定候选。
func TestKeyboardCombobox(t *testing.T) {
	sel := ""
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Combobox(c, &sel, []string{"上海", "北京", "广州"})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	// Combobox 的输入框无占位（空值渲染为空文本），点击触发器区域中心。
	rect, ok := tt.Find("请选择")
	if !ok {
		// 空值输入框：直接点击画布上输入框位置（左上第一行控件）。
		tt.ClickAt(60, 16)
	} else {
		tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	}
	tt.Type("上")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sel != "上海" {
		t.Errorf("键入过滤后 Enter 选择 = %q, want 上海", sel)
	}
}
