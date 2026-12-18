package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Divider 三种形态构建 + 文字定位。
func TestDivider(t *testing.T) {
	view := func() {
		Divider("")
		Divider("分割线")
		Divider("左", DividerTextPosition("left"))
		Divider("右", DividerTextPosition("right"))
		DividerVertical(true)
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if err := tt.Click("分割线"); err != nil {
		t.Errorf("带文字分隔线应可定位: %v", err)
	}
}

// Space 横竖排布与点击。
func TestSpaceLayout(t *testing.T) {
	clicked := false
	view := func() {
		Space(func() {
			Tag("A")
			Tag("B")
		})
		Space(func() {
			Tag("C")
		}, SpaceVertical(true), SpaceGap(3), SpaceBlock(true))
		Space(func() { Tag("点") }, SpaceOnClick(func() { clicked = true }))
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if err := tt.Click("点"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !clicked {
		t.Error("点击应触发 SpaceOnClick")
	}
}

// Grid 栅格行列分配。
func TestGrid(t *testing.T) {
	seen := 0
	view := func() {
		Grid(3, func(i int) { seen++; Tag(string(rune('A' + i))) }, 7)
	}
	ui.NewTester(view, 390, 200).Frame()
	if seen != 7 {
		t.Errorf("Grid 回调次数 = %d, want 7", seen)
	}
}

// AutoCenter 构建。
func TestAutoCenter(t *testing.T) {
	view := func() {
		AutoCenter(func() { Tag("居中") })
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if err := tt.Click("居中"); err != nil {
		t.Errorf("居中内容应可定位: %v", err)
	}
}
