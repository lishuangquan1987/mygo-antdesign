package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tag 选项矩阵构建冒烟（5 色 × 2 填充 × 圆角）。
func TestTagMatrix(t *testing.T) {
	view := func() {
		for _, co := range []ColorKind{ColorDefault, ColorPrimary, ColorSuccess, ColorWarning, ColorDanger} {
			for _, f := range []FillKind{FillSolid, FillOutline} {
				Tag("标签", TagColor(co), TagFill(f))
				Tag("标签", TagColor(co), TagFill(f), TagRound(true))
			}
		}
	}
	ui.NewTester(view, 390, 300).Frame()
}

// Tag 点击回调。
func TestTagClick(t *testing.T) {
	clicked := false
	view := func() {
		Tag("点我", TagOnClick(func() { clicked = true }))
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	if err := tt.Click("点我"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !clicked {
		t.Error("点击应触发 TagOnClick")
	}
}

// Badge 独立与钉在锚上。
func TestBadge(t *testing.T) {
	view := func() {
		Badge("5")
		Badge("") // 圆点
		BadgeCountOn(3, func() { Icon(IconAppOutline) })
	}
	ui.NewTester(view, 200, 200).Frame()
}

// Badge 徽标文字可用于定位（朗读与测试）。
func TestBadgeLocatable(t *testing.T) {
	view := func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			BadgeCountOn(7, func() { Icon(IconAppOutline) })
		})
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	if err := tt.Click("7"); err != nil {
		t.Errorf("徽标数字应可定位: %v", err)
	}
}

// Avatar 三种内容形态构建。
func TestAvatar(t *testing.T) {
	view := func() {
		AvatarText("李")
		AvatarText("W", AvatarSizeDIP(32))
		AvatarIcon(Icon(IconUserOutline))
	}
	ui.NewTester(view, 200, 200).Frame()
}
