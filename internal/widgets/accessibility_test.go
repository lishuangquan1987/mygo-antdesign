package widgets_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
	widgets "github.com/lishuangquan1987/mygo-antdesign/internal/widgets"
)

// TestAccessibilityRoles 关键纯组合控件的可访问语义：Switch 应有 Switch
// 角色，分页箭头应有朗读名。
func TestAccessibilityRoles(t *testing.T) {
	on := true
	page := 1
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Switch(c, &on)
		widgets.Pagination(c, &page, 42, widgets.PaginationQuickJumper(true))
	}
	tt := ui.NewTester(view, 640, 200)
	tt.Frame()

	a, ok := tt.AccessByRole(ui.RoleSwitch, "开关")
	if !ok {
		t.Error("Switch 未以 RoleSwitch + 名称「开关」暴露")
	} else if a.Name != "开关" {
		t.Errorf("Switch 名称 = %q, want 开关", a.Name)
	}
	for _, want := range []string{"上一页", "下一页"} {
		found := false
		for _, a := range tt.AccessAll() {
			if a.Name == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("分页箭头 %q 无可访问名", want)
		}
	}
}
