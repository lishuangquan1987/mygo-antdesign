package ant

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestScaleOfIsThemeInstanceIndependent 色板索引只取决于主题的明暗：Apply / Sub
// 每帧都会经 toTheme 生成新的 *ui.Theme，索引若以主题指针为键会每帧新增
// 条目且永不回收（曾经的 scaleCache 泄漏）。
func TestScaleOfIsThemeInstanceIndependent(t *testing.T) {
	a := ui.LightTheme()
	b := ui.LightTheme()
	if a == b {
		t.Fatal("测试前提：两次 LightTheme() 应返回不同的主题指针")
	}
	base := scaleBlue.Light.Base
	sa, okA := scaleOf(a, base)
	sb, okB := scaleOf(b, base)
	if !okA || !okB || sa != sb {
		t.Fatalf("同明暗的两个主题实例应查到同一色板：%v/%v vs %v/%v", sa, okA, sb, okB)
	}
	d, ok := scaleOf(ui.DarkTheme(), scaleBlue.Dark.Base)
	if !ok {
		t.Fatal("暗色主题的主色基色应在暗色索引内")
	}
	if d == sa {
		t.Fatal("暗色主题应查到暗色色板")
	}
	if _, ok := scaleOf(a, s.Hex("#123456")); ok {
		t.Fatal("非官方色板的颜色不应命中索引")
	}
	if sa.Hover != HoverColor(a, base) {
		t.Fatal("HoverColor 应与索引的 Hover 阶一致")
	}
}
