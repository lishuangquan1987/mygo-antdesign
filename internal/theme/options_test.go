package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
)

// TestTokenOptions 验证直接改动度量的 Option（WithRadius / WithSpacing）
// 与禁用焦点环（WithoutFocusRing）真的写进了 Token 与桥接后的 ui.Theme。
func TestTokenOptions(t *testing.T) {
	tok := theme.Light(theme.WithRadius(10), theme.WithSpacing(5), theme.WithoutFocusRing())
	if tok.Radius != 10 {
		t.Errorf("WithRadius: Radius = %v, want 10", tok.Radius)
	}
	if tok.Spacing != 5 {
		t.Errorf("WithSpacing: Spacing = %v, want 5", tok.Spacing)
	}

	var focus ui.Color
	view := func(c *ui.Context) {
		theme.Apply(c, tok)
		focus = c.Theme().Focus
		ui.Text(c, "正文")
	}
	ui.NewTester(view, 200, 80).Frame()
	if focus != ui.Transparent {
		t.Errorf("WithoutFocusRing: Focus = %+v, want 透明", focus)
	}
}
