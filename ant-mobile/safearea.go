package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SafeArea（antd-mobile 布局组件，docs/design/16 §6.2）：在刘海 / 状态栏 /
// 手势条一侧垫出系统 inset 的占位。桌面与纯 ui.Tester 下 inset 恒为 0，
// 组件不占空间。position 单选一边；antd-mobile 的 full 模式用四边组合表达。

// SafeAreaPosition 垫高的边。
type SafeAreaPosition string

const (
	SafeAreaTop    SafeAreaPosition = "top"
	SafeAreaBottom SafeAreaPosition = "bottom"
	SafeAreaLeft   SafeAreaPosition = "left"
	SafeAreaRight  SafeAreaPosition = "right"
)

// SafeArea 返回一个透明占位元素：高度（或宽度）等于当前窗口该边的系统 inset，
// 随 inset 变化（键盘弹出、旋转）自动重排。无 inset 时零占位：
//
//	ui.Column().Children(func() {
//	    antmobile.SafeArea(antmobile.SafeAreaTop)   // 状态栏
//	    antmobile.NavBar("标题")
//	    // ...
//	    antmobile.SafeArea(antmobile.SafeAreaBottom) // 手势条
//	})
func SafeArea(position SafeAreaPosition) ui.Element {
	ins := ui.Current().SafeArea()
	box := ui.Box()
	// 主轴方向策略静态、inset 尺寸动态：键盘弹出 / 旋转时自动重排。
	switch position {
	case SafeAreaTop, SafeAreaBottom:
		box.Style(s.Width(s.Fill), s.Shrink(0))
	default:
		box.Style(s.Height(s.Fill), s.Shrink(0))
	}
	box.Style(s.Dynamic(func() s.Attr {
		v := ins.Get()
		switch position {
		case SafeAreaTop:
			return s.Height(v.Top)
		case SafeAreaBottom:
			return s.Height(v.Bottom)
		case SafeAreaLeft:
			return s.Width(v.Left)
		default:
			return s.Width(v.Right)
		}
	}))
	return box
}

// SafeAreaInset 返回当前窗口指定边的系统 inset 数值（供 NavBar / TabBar 等
// 需要把 inset 计入自身高度的组件取用）。
func SafeAreaInset(position SafeAreaPosition) float32 {
	ins := ui.Current().SafeArea().Peek()
	switch position {
	case SafeAreaTop:
		return ins.Top
	case SafeAreaBottom:
		return ins.Bottom
	case SafeAreaLeft:
		return ins.Left
	case SafeAreaRight:
		return ins.Right
	}
	return 0
}
