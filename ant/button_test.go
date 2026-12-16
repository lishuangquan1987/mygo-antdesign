package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestButtonRendersAllVariants(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8))
		col.Children(func() {
			ant.Button("默认")
			ant.Button("主要", ant.Primary())
			ant.Button("虚线", ant.Dashed())
			ant.Button("文字", ant.ButtonText())
			ant.Button("链接", ant.ButtonLink())
			ant.Button("删除", ant.Primary(), ant.Danger())
		})
	}
	tt := ui.NewTester(view, 320, 400)
	tt.Frame()
	for _, want := range []string{"默认", "主要", "虚线", "文字", "链接", "删除"} {
		if !tt.HasText(want) {
			t.Errorf("变体按钮 %q 未渲染", want)
		}
	}
}

func TestButtonOnClick(t *testing.T) {
	n := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Button("计数", ant.OnClick(func() { n++ }))
	}
	tt := ui.NewTester(view, 240, 120)
	if err := tt.Click("计数"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if n != 1 {
		t.Errorf("OnClick 触发 %d 次, want 1（一次点击上升沿一次）", n)
	}
	if err := tt.Click("计数"); err != nil {
		t.Fatalf("第二次点击失败: %v", err)
	}
	if n != 2 {
		t.Errorf("OnClick 累计 %d 次, want 2", n)
	}
}

func TestButtonDisabled(t *testing.T) {
	n := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Button("禁用", ant.Disabled(true), ant.OnClick(func() { n++ }))
	}
	tt := ui.NewTester(view, 240, 120)
	_ = tt.Click("禁用")
	if n != 0 {
		t.Errorf("禁用按钮仍触发了 OnClick")
	}
}

func TestButtonLoadingBlocksClick(t *testing.T) {
	n := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Button("加载", ant.Loading(true), ant.OnClick(func() { n++ }))
	}
	tt := ui.NewTester(view, 240, 120)
	tt.Frame()
	if !tt.HasText("加载") {
		t.Fatal("loading 按钮未渲染")
	}
	_ = tt.Click("加载")
	if n != 0 {
		t.Errorf("loading 按钮不应触发 OnClick")
	}
}

func TestButtonFollowsThemeAndDensity(t *testing.T) {
	// 标准 / 紧凑两种密度、亮 / 暗两种主题下渲染均不应 panic，
	// 且主题切换后新主题生效（Apply 的闭环已在 theme_test.go 验证）。
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		view := func() {
			ant.Apply(token)
			ant.Button("保存", ant.Primary(), ant.Size(ant.Large))
			ant.Button("取消", ant.Size(ant.Small))
		}
		tt := ui.NewTester(view, 320, 200)
		tt.Frame()
		if !tt.HasText("保存") || !tt.HasText("取消") {
			t.Errorf("密度 %v 下按钮未渲染完整", token.Density)
		}
	}
}
