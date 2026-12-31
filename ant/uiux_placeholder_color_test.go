package ant_test

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// placeholderColorCase 覆盖 PlaceholderColor 声明支持的输入控件。empty 用于
// 验证占位文字实际着色；filled 用于验证已有内容时自定义占位色不出现在正文。
// clearBeforeCheck 只给 NumberInput：数字信号始终有值，需要聚焦后清空编辑缓冲。
type placeholderColorCase struct {
	name             string
	empty            func(...ant.ControlOption) ui.Element
	filled           func(...ant.ControlOption) ui.Element
	clearBeforeCheck bool
	checkDisabled    bool
}

func placeholderColorCases() []placeholderColorCase {
	nodes := []ant.TreeNode{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}}
	return []placeholderColorCase{
		{
			name:          "TextInput",
			empty:         func(o ...ant.ControlOption) ui.Element { return ant.TextInput(ui.NewSignal(""), o...) },
			filled:        func(o ...ant.ControlOption) ui.Element { return ant.TextInput(ui.NewSignal("已有值"), o...) },
			checkDisabled: true,
		},
		{
			name:          "PasswordInput",
			empty:         func(o ...ant.ControlOption) ui.Element { return ant.PasswordInput(ui.NewSignal(""), o...) },
			filled:        func(o ...ant.ControlOption) ui.Element { return ant.PasswordInput(ui.NewSignal("已有值"), o...) },
			checkDisabled: true,
		},
		{
			name:          "SearchInput",
			empty:         func(o ...ant.ControlOption) ui.Element { return ant.SearchInput(ui.NewSignal(""), o...) },
			filled:        func(o ...ant.ControlOption) ui.Element { return ant.SearchInput(ui.NewSignal("已有值"), o...) },
			checkDisabled: true,
		},
		{
			name:          "TextArea",
			empty:         func(o ...ant.ControlOption) ui.Element { return ant.TextArea(ui.NewSignal(""), o...) },
			filled:        func(o ...ant.ControlOption) ui.Element { return ant.TextArea(ui.NewSignal("已有值"), o...) },
			checkDisabled: true,
		},
		{
			name: "Mentions",
			empty: func(o ...ant.ControlOption) ui.Element {
				return ant.Mentions(ui.NewSignal(""), []string{"张三"}, o...)
			},
			filled: func(o ...ant.ControlOption) ui.Element {
				return ant.Mentions(ui.NewSignal("已有值"), []string{"张三"}, o...)
			},
			checkDisabled: true,
		},
		{
			name:             "NumberInput",
			empty:            func(o ...ant.ControlOption) ui.Element { return ant.NumberInput(ui.NewSignal(1.0), o...) },
			filled:           func(o ...ant.ControlOption) ui.Element { return ant.NumberInput(ui.NewSignal(1.0), o...) },
			clearBeforeCheck: true,
		},
		{
			name: "TextInputBuffer",
			empty: func(o ...ant.ControlOption) ui.Element {
				return ant.TextInputBuffer(ui.NewTextBuffer(""), o...)
			},
			filled: func(o ...ant.ControlOption) ui.Element {
				return ant.TextInputBuffer(ui.NewTextBuffer("已有值"), o...)
			},
			checkDisabled: true,
		},
		{
			name: "TextAreaBuffer",
			empty: func(o ...ant.ControlOption) ui.Element {
				return ant.TextAreaBuffer(ui.NewTextBuffer(""), o...)
			},
			filled: func(o ...ant.ControlOption) ui.Element {
				return ant.TextAreaBuffer(ui.NewTextBuffer("已有值"), o...)
			},
			checkDisabled: true,
		},
		{
			name: "TreeSelectShowSearch",
			empty: func(o ...ant.ControlOption) ui.Element {
				all := append([]ant.ControlOption{ant.TreeSelectShowSearch()}, o...)
				return ant.TreeSelect(ui.NewSignal(""), nodes, all...)
			},
			filled: func(o ...ant.ControlOption) ui.Element {
				all := append([]ant.ControlOption{ant.TreeSelectShowSearch()}, o...)
				return ant.TreeSelect(ui.NewSignal("a"), nodes, all...)
			},
			checkDisabled: true,
		},
	}
}

func placeholderColorMount(t *testing.T, token *ant.AntToken, build func(...ant.ControlOption) ui.Element, opts ...ant.ControlOption) *ui.Tester {
	t.Helper()
	all := []ant.ControlOption{ant.Placeholder("占位提示"), ant.AriaLabel("probe")}
	all = append(all, opts...)
	tt := ui.NewTester(func() {
		ant.Apply(token)
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			build(all...)
		})
	}, 480, 220)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	return tt
}

func placeholderColorClearNumber(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Focus("probe"); err != nil {
		t.Fatalf("聚焦 NumberInput 失败: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
}

// TestPlaceholderColorAppliesToInputs：每个声明支持的输入控件在亮、暗主题
// 下，空值渲染时设置红色 PlaceholderColor 都应真实改变占位文字像素；未设置
// 时画面保持无红色，说明只重着占位文字而没有污染边框等其它部分。
func TestPlaceholderColorAppliesToInputs(t *testing.T) {
	red := s.RGB(255, 0, 0)
	themes := []struct {
		name  string
		token func() *ant.AntToken
	}{
		{"light", func() *ant.AntToken { return ant.Light() }},
		{"dark", func() *ant.AntToken { return ant.Dark() }},
	}
	for _, th := range themes {
		for _, tc := range placeholderColorCases() {
			t.Run(th.name+"/"+tc.name, func(t *testing.T) {
				plain := placeholderColorMount(t, th.token(), tc.empty)
				defer plain.Close()
				custom := placeholderColorMount(t, th.token(), tc.empty, ant.PlaceholderColor(red))
				defer custom.Close()
				if tc.clearBeforeCheck {
					placeholderColorClearNumber(t, plain)
					placeholderColorClearNumber(t, custom)
				}
				if n := countRedPixels(plain.Image()); n != 0 {
					t.Fatalf("未指定 PlaceholderColor 时不应出现红色占位像素: n=%d", n)
				}
				if n := countRedPixels(custom.Image()); n == 0 {
					t.Fatal("指定红色 PlaceholderColor 后未能渲染出占位文字")
				}
			})
		}
	}
}

// TestPlaceholderColorDisabledAndFilledKeepSemantics：禁用时 colorTextDisabled
// 优先于自定义占位色；已有内容不显示占位文字，因此自定义色必须完全不改变
// 这两种状态的整图（不能连带改正文或禁用态）。
func TestPlaceholderColorDisabledAndFilledKeepSemantics(t *testing.T) {
	red := s.RGB(255, 0, 0)
	for _, tc := range placeholderColorCases() {
		t.Run(tc.name+"/filled", func(t *testing.T) {
			plain := placeholderColorMount(t, ant.Light(), tc.filled)
			defer plain.Close()
			custom := placeholderColorMount(t, ant.Light(), tc.filled, ant.PlaceholderColor(red))
			defer custom.Close()
			if !bytes.Equal(plain.Image().Pix, custom.Image().Pix) {
				t.Error("已有内容时自定义占位色不应改变整图")
			}
			if n := countRedPixels(custom.Image()); n != 0 {
				t.Errorf("已有内容时不应渲染红色占位文字: n=%d", n)
			}
		})
		if tc.checkDisabled {
			t.Run(tc.name+"/disabled", func(t *testing.T) {
				plain := placeholderColorMount(t, ant.Light(), tc.empty, ant.Disabled(true))
				defer plain.Close()
				custom := placeholderColorMount(t, ant.Light(), tc.empty, ant.Disabled(true), ant.PlaceholderColor(red))
				defer custom.Close()
				if !bytes.Equal(plain.Image().Pix, custom.Image().Pix) {
					t.Error("禁用时自定义占位色不应改变整图（应继续使用 colorTextDisabled）")
				}
				if n := countRedPixels(custom.Image()); n != 0 {
					t.Errorf("禁用态不应渲染红色占位文字: n=%d", n)
				}
			})
		}
	}
}

// placeholderColorTextInputContrast 按 #17 的取像素方式测量 TextInput 内占位
// 文字相对输入底色（字段内最亮/最暗像素）的 WCAG 对比度。
func placeholderColorTextInputContrast(t *testing.T, token *ant.AntToken, custom bool) float64 {
	t.Helper()
	sig := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ant.Apply(token)
		opts := []ant.ControlOption{ant.Placeholder("placeholder"), ant.AriaLabel("probe")}
		if custom {
			opts = append(opts, ant.PlaceholderColor(ui.Current().Theme().TextMuted))
		}
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.TextInput(sig, opts...)
		})
	}, 360, 100)
	defer tt.Close()
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "probe")
	if !ok {
		t.Fatal("找不到 probe TextField")
	}
	linear := func(v uint8) float64 {
		q := float64(v) / 255
		if q <= 0.04045 {
			return q / 12.92
		}
		return math.Pow((q+0.055)/1.055, 2.4)
	}
	img := tt.Image()
	b := field.Bounds
	minL, maxL := math.Inf(1), 0.0
	for y := int(b.Y) + 5; y < int(b.Y+b.H)-5; y++ {
		for x := int(b.X) + 16; x < int(b.X+b.W)-16; x++ {
			c := img.RGBAAt(x, y)
			l := 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
			if l < minL {
				minL = l
			}
			if l > maxL {
				maxL = l
			}
		}
	}
	return (maxL + 0.05) / (minL + 0.05)
}

// TestPlaceholderColorTextMutedRaisesRenderedContrast：默认亮/暗主题的占位色
// 保持 antd 低对比 token；传 ui.Theme.TextMuted 后真实渲染像素应达到 4.5:1。
func TestPlaceholderColorTextMutedRaisesRenderedContrast(t *testing.T) {
	for _, tc := range []struct {
		name  string
		token func() *ant.AntToken
	}{
		{"light", func() *ant.AntToken { return ant.Light() }},
		{"dark", func() *ant.AntToken { return ant.Dark() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			low := placeholderColorTextInputContrast(t, tc.token(), false)
			high := placeholderColorTextInputContrast(t, tc.token(), true)
			t.Logf("placeholder contrast: default %.2f:1, PlaceholderColor(TextMuted) %.2f:1", low, high)
			if low >= 4.5 {
				t.Fatalf("默认占位对比度应保持 antd 低对比 token（<4.5），实际 %.2f:1", low)
			}
			if high < 4.5 {
				t.Fatalf("PlaceholderColor(TextMuted) 对比度 %.2f:1，未达到 4.5:1", high)
			}
		})
	}
}
