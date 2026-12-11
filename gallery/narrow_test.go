package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestNarrowLayout wasm 窄屏（手机 / 窄浏览器窗口）不渲染固定侧栏，
// 改由顶栏汉堡按钮承载导航。
func TestNarrowLayout(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("打开导航") {
		t.Fatal("窄屏未渲染汉堡导航按钮")
	}
	if tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Fatal("窄屏不应渲染固定侧栏搜索框")
	}
	if !tt.HasText("组件总览") {
		t.Fatal("窄屏总览页标题丢失")
	}
}

// TestNarrowDrawerNavigation 点汉堡→抽屉渲染侧栏→点导航项切页→抽屉自动关闭。
func TestNarrowDrawerNavigation(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("打开导航"); err != nil {
		t.Fatalf("点击导航按钮失败: %v", err)
	}
	tt.Frame()
	// 等抽屉滑入动画结束（面板从右缘外进入）。
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("控件导航") || !tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Fatal("抽屉未渲染复用侧栏内容")
	}
	if err := tt.Click("Button"); err != nil {
		t.Fatalf("点击抽屉导航项失败: %v", err)
	}
	tt.Frame()
	if g.selected != "Button" {
		t.Errorf("导航未切页: selected=%q", g.selected)
	}
	if g.navOpen {
		t.Error("点导航项后抽屉应自动关闭")
	}
	if tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Error("抽屉关闭后侧栏内容不应残留")
	}
}

// TestWideLayoutUnchanged 桌面 / 宽窗口保持原固定侧栏布局（像素基线不变）。
func TestWideLayoutUnchanged(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 1280, 800)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if tt.HasText("打开导航") {
		t.Error("宽屏不应渲染汉堡导航按钮")
	}
	if !tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Error("宽屏固定侧栏搜索框丢失")
	}
}

// TestNarrowBreakpoint 断点边界：767 窄屏，768 宽屏（antd md）。
func TestNarrowBreakpoint(t *testing.T) {
	for _, tc := range []struct {
		w       int
		wantNav bool
	}{
		{767, true},
		{768, false},
	} {
		g := newTestGallery()
		tt := ui.NewTester(g.View, tc.w, 800)
		tt.Frame()
		if got := tt.HasText("打开导航"); got != tc.wantNav {
			t.Errorf("宽度 %d: 汉堡按钮=%v，期望 %v", tc.w, got, tc.wantNav)
		}
	}
}
